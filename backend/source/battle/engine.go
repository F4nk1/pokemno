package battle

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/F4nk1/pokemno/backend/source/gamedata"
)

type MoveSlot struct {
	Slot   int
	MoveID string
	PP     int
	MaxPP  int
}

type StatStages struct {
	Atk   int
	Def   int
	SpAtk int
	SpDef int
	Spd   int
	Acc   int
	Eva   int
}

func (s *StatStages) Reset() {
	*s = StatStages{}
}

func (s *StatStages) ClampAll() {
	cl := func(v *int) {
		if *v > 6 {
			*v = 6
		}
		if *v < -6 {
			*v = -6
		}
	}
	cl(&s.Atk)
	cl(&s.Def)
	cl(&s.SpAtk)
	cl(&s.SpDef)
	cl(&s.Spd)
	cl(&s.Acc)
	cl(&s.Eva)
}

func StageMultiplier(stage int) float64 {
	if stage > 6 {
		stage = 6
	}
	if stage < -6 {
		stage = -6
	}
	if stage >= 0 {
		return float64(2+stage) / 2.0
	}
	return 2.0 / float64(2-stage)
}

type Combatant struct {
	ID             string
	Species        *gamedata.Species
	ActiveMega     *gamedata.MegaForm
	Nickname       string
	Level          int
	Exp            int
	HP             int
	MaxHP          int
	Atk            int
	Def            int
	SpAtk          int
	SpDef          int
	Spd            int
	IVs            gamedata.BaseStats
	EVs            gamedata.BaseStats
	Nature         string
	AbilityID      string
	Gender         string
	Status         string // "none" | "par" | "brn" | "psn" | "tox" | "slp" | "frz"
	SleepTurns     int
	ToxicTurns     int
	ConfusionTurns int
	Protected      bool
	Flinched       bool
	LeechSeeded    bool
	TauntTurns     int
	Stages         StatStages
	IsShiny        bool
	HeldItemID     string
	HasMegaEvolved bool
	Moves          []MoveSlot
}

func (c *Combatant) EffectiveTypes() []string {
	if c.ActiveMega != nil && len(c.ActiveMega.Types) > 0 {
		return c.ActiveMega.Types
	}
	return c.Species.Types
}

func (c *Combatant) EffectiveAbility() string {
	if c.ActiveMega != nil && len(c.ActiveMega.Abilities) > 0 {
		return c.ActiveMega.Abilities[0]
	}
	return c.AbilityID
}

func (c *Combatant) EffectiveName() string {
	if c.ActiveMega != nil {
		return c.ActiveMega.Name
	}
	return c.Nickname
}

func (c *Combatant) ClearTurnVolatiles() {
	c.Protected = false
	c.Flinched = false
}

func (c *Combatant) ClearSwitchVolatiles() {
	if c.HP > 0 && c.EffectiveAbility() == "ABILITY_REGENERATOR" {
		c.HP = min(c.MaxHP, c.HP+max(1, c.MaxHP/3))
	}
	c.Stages.Reset()
	c.ConfusionTurns = 0
	c.Protected = false
	c.Flinched = false
	c.LeechSeeded = false
	c.TauntTurns = 0
	c.ToxicTurns = 0
}

func (c *Combatant) RecalculateStats(cat *gamedata.Catalog) {
	if c.Species == nil {
		return
	}
	base := c.Species.BaseStats
	if c.ActiveMega != nil {
		base = c.ActiveMega.BaseStats
	}
	var nat gamedata.Nature
	if cat != nil {
		nat = cat.NatureByName[c.Nature]
	}
	st := ComputeStatsFull(c.Species.SpeciesID, base, c.IVs, c.EVs, nat, c.Level)
	c.MaxHP = st.MaxHP
	c.Atk = st.Atk
	c.Def = st.Def
	c.SpAtk = st.SpAtk
	c.SpDef = st.SpDef
	c.Spd = st.Spd
	if c.HP > c.MaxHP {
		c.HP = c.MaxHP
	}
}

func (c *Combatant) EffectiveSpeed(cat *gamedata.Catalog) int {
	spd := float64(c.Spd) * StageMultiplier(c.Stages.Spd)
	if c.Status == "par" {
		spd *= 0.5
	}
	if cat != nil && c.HeldItemID != "" {
		if it, ok := cat.Items[c.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_CHOICE_SCARF" {
			spd *= 1.5
		}
	}
	if spd < 1 {
		spd = 1
	}
	return int(spd)
}

func (c *Combatant) HasAnyPP() bool {
	for _, mv := range c.Moves {
		if mv.PP > 0 {
			return true
		}
	}
	return false
}

func (c *Combatant) CanMegaEvolve() *gamedata.MegaForm {
	if c.HasMegaEvolved || c.HeldItemID == "" || c.Species == nil {
		return nil
	}
	for i := range c.Species.MegaEvolutions {
		if c.Species.MegaEvolutions[i].StoneItem == c.HeldItemID {
			return &c.Species.MegaEvolutions[i]
		}
	}
	return nil
}

func (c *Combatant) ApplyMega(m *gamedata.MegaForm, cat *gamedata.Catalog) {
	c.ActiveMega = m
	c.HasMegaEvolved = true
	var nat gamedata.Nature
	if cat != nil {
		nat = cat.NatureByName[c.Nature]
	}
	st := ComputeStatsFull(c.Species.SpeciesID, m.BaseStats, c.IVs, c.EVs, nat, c.Level)
	c.Atk = st.Atk
	c.Def = st.Def
	c.SpAtk = st.SpAtk
	c.SpDef = st.SpDef
	c.Spd = st.Spd
}

// TriggerEntryAbility handles authentic switch-in abilities like Intimidate.
func TriggerEntryAbility(cat *gamedata.Catalog, entrant, opp *Combatant, entrantSide, oppSide string) []Event {
	if entrant == nil || opp == nil || entrant.HP <= 0 || opp.HP <= 0 {
		return nil
	}
	switch entrant.EffectiveAbility() {
	case "ABILITY_INTIMIDATE":
		ev := changeStat(opp, oppSide, "atk", -1)
		ev.Text = fmt.Sprintf("¡Intimidación de %s! %s", entrant.EffectiveName(), ev.Text)
		return []Event{ev}
	}
	return nil
}

// StruggleMove returns the canonical Struggle move used when all PP are depleted.
func StruggleMove(cat *gamedata.Catalog) gamedata.Move {
	if cat != nil {
		if mv, ok := cat.Moves["MOVE_STRUGGLE"]; ok && mv.Name != "" {
			mv.Type = "TYPE_MYSTERY" // Typeless neutral damage
			mv.Accuracy = 0
			mv.Power = 50
			mv.Category = "physical"
			mv.Effect = "EFFECT_STRUGGLE"
			return mv
		}
	}
	return gamedata.Move{
		Name: "Combate", Type: "TYPE_MYSTERY", Category: "physical",
		Effect: "EFFECT_STRUGGLE", Power: 50, Accuracy: 0, PP: 1,
	}
}

type Event struct {
	Kind          string
	Text          string
	HPAfter       int
	Side          string
	Caught        bool
	Shakes        int
	MoveType      string
	MoveCategory  string
	Effectiveness int
	MaxHP         int
}

// PlayerGoesFirst determines turn order by priority -> effective speed -> random tie-break.
func PlayerGoesFirst(cat *gamedata.Catalog, player, opp *Combatant, pMv, oMv gamedata.Move, rng *rand.Rand) bool {
	return PlayerGoesFirstWithField(cat, nil, player, opp, pMv, oMv, rng)
}

// PlayerGoesFirstWithField accounts for Prankster priority, Tailwind, weather speed abilities, and Trick Room.
func PlayerGoesFirstWithField(cat *gamedata.Catalog, field *BattleField, player, opp *Combatant, pMv, oMv gamedata.Move, rng *rand.Rand) bool {
	pPrio := pMv.Priority
	oPrio := oMv.Priority
	if pMv.Category == "status" && player.EffectiveAbility() == "ABILITY_PRANKSTER" {
		pPrio++
	}
	if oMv.Category == "status" && opp.EffectiveAbility() == "ABILITY_PRANKSTER" {
		oPrio++
	}
	if pPrio != oPrio {
		return pPrio > oPrio
	}
	pSpd := int(float64(player.EffectiveSpeed(cat)) * FieldSpeedModifier(field, player, "player"))
	oSpd := int(float64(opp.EffectiveSpeed(cat)) * FieldSpeedModifier(field, opp, "opponent"))
	if pSpd != oSpd {
		if field != nil && field.TrickRoomTurns > 0 {
			return pSpd < oSpd
		}
		return pSpd > oSpd
	}
	return rng.Intn(2) == 0
}

// ChooseAIMove selects a tactical move for wild/trainer opponents instead of pure random choice.
func ChooseAIMove(cat *gamedata.Catalog, ai, target *Combatant, isTrainer bool, rng *rand.Rand) int {
	if len(ai.Moves) == 0 {
		return -1
	}
	usable := make([]int, 0, len(ai.Moves))
	for i, ms := range ai.Moves {
		if ms.PP > 0 {
			usable = append(usable, i)
		}
	}
	if len(usable) == 0 {
		return -1 // triggers Struggle
	}
	if !isTrainer || len(usable) == 1 {
		return usable[rng.Intn(len(usable))]
	}
	bestIdx := usable[0]
	bestScore := -1.0
	for _, idx := range usable {
		mv := cat.Moves[ai.Moves[idx].MoveID]
		score := 15.0 + float64(rng.Intn(15))
		if mv.Power > 0 {
			eff := cat.TypeEffectiveness(mv.Type, target.EffectiveTypes())
			if eff == 0 || isAbilityImmune(target, mv.Type) {
				score = 0.0
			} else {
				stab := 1.0
				if hasType(ai, mv.Type) {
					stab = 1.5
				}
				score = float64(mv.Power)*eff*stab + float64(rng.Intn(18))
				if mv.Priority > 0 && target.HP <= target.MaxHP/3 {
					score += 45.0
				}
			}
		} else if mv.Effect == "EFFECT_RESTORE_HP" || mv.Effect == "EFFECT_SOFTBOILED" {
			if ai.HP < ai.MaxHP/2 {
				score = 95.0
			} else {
				score = 2.0
			}
		} else if mv.StatusEffect != "" && target.Status == "none" {
			score = 60.0 + float64(rng.Intn(20))
		}
		if score > bestScore {
			bestScore = score
			bestIdx = idx
		}
	}
	return bestIdx
}

func isAbilityImmune(def *Combatant, moveType string) bool {
	ab := def.EffectiveAbility()
	switch ab {
	case "ABILITY_LEVITATE", "ABILITY_EARTH_EATER":
		return moveType == "TYPE_GROUND"
	case "ABILITY_FLASH_FIRE":
		return moveType == "TYPE_FIRE"
	case "ABILITY_WATER_ABSORB", "ABILITY_DRY_SKIN", "ABILITY_STORM_DRAIN":
		return moveType == "TYPE_WATER"
	case "ABILITY_VOLT_ABSORB", "ABILITY_LIGHTNING_ROD", "ABILITY_MOTOR_DRIVE":
		return moveType == "TYPE_ELECTRIC"
	case "ABILITY_SAP_SIPPER":
		return moveType == "TYPE_GRASS"
	}
	return false
}

// CheckAccuracy evaluates move accuracy (0 = never misses) adjusted by Acc/Eva stages.
func CheckAccuracy(atk, def *Combatant, mv gamedata.Move, rng *rand.Rand) bool {
	if mv.Accuracy <= 0 || mv.Target == "TARGET_USER" {
		return true
	}
	stage := atk.Stages.Acc - def.Stages.Eva
	var mult float64
	if stage >= 0 {
		mult = float64(3+min(stage, 6)) / 3.0
	} else {
		mult = 3.0 / float64(3-max(stage, -6))
	}
	hitChance := int(math.Round(float64(mv.Accuracy) * mult))
	if hitChance >= 100 {
		return true
	}
	return rng.Intn(100) < hitChance
}

// CanActThisTurn handles flinch, sleep, freeze, paralysis, and confusion before a move.
func CanActThisTurn(c *Combatant, side string, rng *rand.Rand) (canAct bool, evs []Event) {
	if c.Flinched {
		c.Flinched = false
		return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s retrocedió y no pudo moverse!", c.EffectiveName())}}
	}
	switch c.Status {
	case "slp":
		if c.SleepTurns > 0 {
			c.SleepTurns--
			return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está dormido!", c.EffectiveName())}}
		}
		c.Status = "none"
		evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s se despertó!", c.EffectiveName())})
	case "frz":
		if rng.Intn(100) < 20 {
			c.Status = "none"
			evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s se descongeló!", c.EffectiveName())})
		} else {
			return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está congelado!", c.EffectiveName())}}
		}
	case "par":
		if rng.Intn(100) < 25 {
			return false, []Event{{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está paralizado! No se puede mover.", c.EffectiveName())}}
		}
	}
	if c.ConfusionTurns > 0 {
		c.ConfusionTurns--
		if c.ConfusionTurns == 0 {
			evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s salió de la confusión!", c.EffectiveName())})
		} else {
			evs = append(evs, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡%s está confuso!", c.EffectiveName())})
			if rng.Intn(3) == 0 {
				selfDmg := max(1, ((2*c.Level/5+2)*40*c.Atk/max(1, c.Def))/50+2)
				c.HP = max(0, c.HP-selfDmg)
				evs = append(evs, Event{Kind: "damage", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡Tan confuso está %s que se hirió a sí mismo!", c.EffectiveName())})
				return false, evs
			}
		}
	}
	return true, evs
}

// ComputeDamage mirrors CalculateBaseDamage from Pokeemerald-Base-Hispana with stat stages,
// abilities, held items, burn physical penalty, STAB, effectiveness, and modern crit stages.
func ComputeDamage(cat *gamedata.Catalog, atk, def *Combatant, mv gamedata.Move, rng *rand.Rand) (dmg int, eff float64, crit bool) {
	return ComputeDamageWithField(cat, nil, atk, def, mv, "opponent", rng)
}

func ComputeDamageWithField(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, mv gamedata.Move, defSide string, rng *rand.Rand) (dmg int, eff float64, crit bool) {
	if mv.Power <= 0 {
		return 0, 1.0, false
	}
	eff = 1.0
	if mv.Type != "TYPE_MYSTERY" {
		eff = cat.TypeEffectiveness(mv.Type, def.EffectiveTypes())
	}
	if eff == 0 || isAbilityImmune(def, mv.Type) {
		return 0, 0, false
	}
	if def.EffectiveAbility() == "ABILITY_WONDER_GUARD" && eff < 2.0 && mv.Type != "TYPE_MYSTERY" {
		return 0, 0, false
	}

	atkStat := float64(atk.Atk) * StageMultiplier(atk.Stages.Atk)
	defStat := float64(def.Def) * StageMultiplier(def.Stages.Def)
	if mv.Category == "special" {
		atkStat = float64(atk.SpAtk) * StageMultiplier(atk.Stages.SpAtk)
		defStat = float64(def.SpDef) * StageMultiplier(def.Stages.SpDef)
	}
	if mv.Effect == "EFFECT_PSYSHOCK" {
		defStat = float64(def.Def) * StageMultiplier(def.Stages.Def)
	}
	if defStat < 1 {
		defStat = 1
	}

	// Ability & held-item offensive/defensive stat modifiers
	atkAb := atk.EffectiveAbility()
	defAb := def.EffectiveAbility()
	if mv.Category == "physical" && (atkAb == "ABILITY_HUGE_POWER" || atkAb == "ABILITY_PURE_POWER") {
		atkStat *= 2.0
	}
	if defAb == "ABILITY_THICK_FAT" && (mv.Type == "TYPE_FIRE" || mv.Type == "TYPE_ICE") {
		atkStat *= 0.5
	}
	if cat != nil && atk.HeldItemID != "" {
		if it, ok := cat.Items[atk.HeldItemID]; ok {
			if it.HoldEffect == "HOLD_EFFECT_CHOICE_BAND" && mv.Category == "physical" {
				atkStat *= 1.5
			} else if it.HoldEffect == "HOLD_EFFECT_CHOICE_SPECS" && mv.Category == "special" {
				atkStat *= 1.5
			}
		}
	}
	if cat != nil && def.HeldItemID != "" && def.Species != nil && len(def.Species.Evolutions) > 0 {
		if it, ok := cat.Items[def.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_EVIOLITE" {
			defStat *= 1.5
		}
	}
	if cat != nil && def.HeldItemID != "" && mv.Category == "special" {
		if it, ok := cat.Items[def.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_ASSAULT_VEST" {
			defStat *= 1.5
		}
	}
	if atkAb == "ABILITY_GUTS" && atk.Status != "none" && mv.Category == "physical" {
		atkStat *= 1.5
	}
	if defAb == "ABILITY_MARVEL_SCALE" && def.Status != "none" && mv.Category == "physical" {
		defStat *= 1.5
	}

	critDenom := 24
	if mv.CritStage >= 1 {
		critDenom = 8
	}
	if mv.CritStage >= 2 {
		critDenom = 2
	}
	crit = rng.Intn(critDenom) == 0

	if crit && mv.Category == "physical" {
		if atk.Stages.Atk < 0 {
			atkStat = float64(atk.Atk)
		}
		if def.Stages.Def > 0 {
			defStat = float64(def.Def)
		}
	} else if crit && mv.Category == "special" {
		if atk.Stages.SpAtk < 0 {
			atkStat = float64(atk.SpAtk)
		}
		if def.Stages.SpDef > 0 {
			defStat = float64(def.SpDef)
		}
	}

	power := float64(mv.Power)
	if atkAb == "ABILITY_TECHNICIAN" && mv.Power <= 60 {
		power *= 1.5
	}
	if atkAb == "ABILITY_SHEER_FORCE" && mv.AdditionalChance > 0 {
		power *= 1.3
	}
	if mv.Effect == "EFFECT_KNOCK_OFF" && def.HeldItemID != "" {
		power *= 1.5
	}
	// Pinch starter abilities (Blaze/Torrent/Overgrow/Swarm)
	if atk.HP*3 <= atk.MaxHP {
		if (atkAb == "ABILITY_BLAZE" && mv.Type == "TYPE_FIRE") ||
			(atkAb == "ABILITY_TORRENT" && mv.Type == "TYPE_WATER") ||
			(atkAb == "ABILITY_OVERGROW" && mv.Type == "TYPE_GRASS") ||
			(atkAb == "ABILITY_SWARM" && mv.Type == "TYPE_BUG") {
			power *= 1.5
		}
	}

	base := (power*atkStat*float64(2*atk.Level/5+2))/defStat/50.0 + 2.0
	mult := eff
	for _, t := range atk.EffectiveTypes() {
		if t == mv.Type {
			if atkAb == "ABILITY_ADAPTABILITY" {
				mult *= 2.0
			} else {
				mult *= 1.5
			}
			break
		}
	}
	if crit {
		mult *= 1.5
	}
	if atk.Status == "brn" && mv.Category == "physical" && atkAb != "ABILITY_GUTS" {
		mult *= 0.5
	}
	if cat != nil && atk.HeldItemID != "" {
		if it, ok := cat.Items[atk.HeldItemID]; ok {
			if it.HoldEffect == "HOLD_EFFECT_LIFE_ORB" {
				mult *= 1.3
			} else if it.HoldEffect == "HOLD_EFFECT_EXPERT_BELT" && eff >= 2.0 {
				mult *= 1.2
			} else if it.HoldEffect == "HOLD_EFFECT_MUSCLE_BAND" && mv.Category == "physical" {
				mult *= 1.1
			} else if it.HoldEffect == "HOLD_EFFECT_WISE_GLASSES" && mv.Category == "special" {
				mult *= 1.1
			} else if strings.HasSuffix(it.HoldEffect, "_POWER") && it.HoldEffectParam > 0 {
				typeSuffix := strings.TrimPrefix(strings.TrimSuffix(it.HoldEffect, "_POWER"), "HOLD_EFFECT_")
				if mv.Type == "TYPE_"+typeSuffix {
					mult *= 1.0 + float64(it.HoldEffectParam)/100.0
				}
			}
		}
	}
	if (defAb == "ABILITY_MULTISCALE" || defAb == "ABILITY_SHADOW_SHIELD") && def.HP == def.MaxHP {
		mult *= 0.5
	}
	mult *= FieldDamageModifier(field, atk, def, mv, defSide, crit)

	roll := float64(85+rng.Intn(16)) / 100.0
	dmg = int(math.Floor(base * mult * roll))
	if dmg < 1 {
		dmg = 1
	}
	return dmg, eff, crit
}

// ExecuteMoveTurn resolves one combatant's move including pre-move status, protection,
// ability immunities, multi-hit, fixed/level damage, drain/recoil, contact abilities, and secondary effects.
func ExecuteMoveTurn(
	cat *gamedata.Catalog,
	atk, def *Combatant,
	atkSide, defSide string,
	mv gamedata.Move,
	rng *rand.Rand,
) []Event {
	return ExecuteMoveTurnWithField(cat, nil, atk, def, atkSide, defSide, mv, rng)
}

func ExecuteMoveTurnWithField(
	cat *gamedata.Catalog,
	field *BattleField,
	atk, def *Combatant,
	atkSide, defSide string,
	mv gamedata.Move,
	rng *rand.Rand,
) []Event {
	var events []Event
	canAct, statusEvs := CanActThisTurn(atk, atkSide, rng)
	events = append(events, statusEvs...)
	if !canAct || atk.HP <= 0 {
		return events
	}

	// Taunt & Assault Vest block status moves
	if mv.Category == "status" {
		if atk.TauntTurns > 0 {
			events = append(events, Event{Kind: "miss", Side: atkSide, Text: fmt.Sprintf("¡%s no puede usar %s debido a la Mofa!", atk.EffectiveName(), mv.Name)})
			return events
		}
		if cat != nil && atk.HeldItemID != "" {
			if it, ok := cat.Items[atk.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_ASSAULT_VEST" {
				events = append(events, Event{Kind: "miss", Side: atkSide, Text: fmt.Sprintf("¡El Chaleco Asalto impide a %s usar %s!", atk.EffectiveName(), mv.Name)})
				return events
			}
		}
	}

	// Grass-type immunity to powder/spore moves
	if mv.Target != "TARGET_USER" && isPowderMove(mv) && hasType(def, "TYPE_GRASS") {
		events = append(events, Event{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero no afectó a %s!", atk.EffectiveName(), mv.Name, def.EffectiveName())})
		return events
	}

	// Self-targeting / Protect moves bypass opponent Protect
	if mv.Effect == "EFFECT_PROTECT" {
		atk.Protected = true
		events = append(events, Event{Kind: "status_move", Side: atkSide, Text: fmt.Sprintf("¡%s se protegió!", atk.EffectiveName())})
		return events
	}

	if def.Protected && mv.Target != "TARGET_USER" {
		events = append(events, Event{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡%s usó %s, pero %s se protegió!", atk.EffectiveName(), mv.Name, def.EffectiveName())})
		return events
	}

	if !CheckAccuracy(atk, def, mv, rng) {
		events = append(events, Event{Kind: "miss", Side: defSide, Text: fmt.Sprintf("¡El ataque de %s falló!", atk.EffectiveName())})
		return events
	}

	// Ability type immunities / absorbs (Levitate, Water Absorb, Volt Absorb, Flash Fire, Sap Sipper)
	if mv.Target != "TARGET_USER" && mv.Power > 0 && isAbilityImmune(def, mv.Type) {
		abName := cat.AbilityName(def.EffectiveAbility())
		if (def.EffectiveAbility() == "ABILITY_WATER_ABSORB" || def.EffectiveAbility() == "ABILITY_VOLT_ABSORB" || def.EffectiveAbility() == "ABILITY_EARTH_EATER") && def.HP < def.MaxHP {
			heal := max(1, def.MaxHP/4)
			def.HP = min(def.MaxHP, def.HP+heal)
			events = append(events, Event{Kind: "heal", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s recuperó PS gracias a %s!", def.EffectiveName(), abName)})
		} else {
			events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, Text: fmt.Sprintf("¡%s usó %s, pero %s de %s lo anuló!", atk.EffectiveName(), mv.Name, abName, def.EffectiveName())})
		}
		return events
	}

	// Fixed-damage & Level-damage attacks (Sonic Boom, Dragon Rage, Night Shade, Seismic Toss, OHKO)
	if mv.Effect == "EFFECT_LEVEL_DAMAGE" || mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" || mv.Effect == "EFFECT_OHKO" {
		eff := cat.TypeEffectiveness(mv.Type, def.EffectiveTypes())
		if eff == 0 {
			events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó al rival.", atk.EffectiveName(), mv.Name)})
			return events
		}
		dmg := atk.Level
		if mv.Effect == "EFFECT_OHKO" {
			dmg = def.HP
		} else if mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" && mv.Power > 0 {
			dmg = mv.Power
		}
		def.HP = max(0, def.HP-dmg)
		events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Text: fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)})
		return events
	}

	// Pure status / stat / field moves
	if mv.Power <= 0 {
		events = append(events, Event{Kind: "status_move", Side: atkSide, MoveType: mv.Type, MoveCategory: "status", Text: fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)})
		if handled, fEvs := ApplyFieldMoveEffect(field, atk, def, atkSide, defSide, mv); handled {
			events = append(events, fEvs...)
			return events
		}
		events = append(events, applyMovePrimaryEffect(cat, atk, def, atkSide, defSide, mv, rng)...)
		return events
	}

	// Multi-hit count (Double Kick, Bullet Seed, Rock Blast, etc.)
	hits := 1
	if mv.StrikeCount >= 2 {
		hits = mv.StrikeCount
	} else if mv.Effect == "EFFECT_DOUBLE_HIT" {
		hits = 2
	} else if mv.Effect == "EFFECT_MULTI_HIT" {
		r := rng.Intn(20)
		switch {
		case r < 7:
			hits = 2
		case r < 14:
			hits = 3
		case r < 17:
			hits = 4
		default:
			hits = 5
		}
	}

	totalDmg := 0
	actualHits := 0
	var lastEff float64 = 1.0
	anyCrit := false
	sturdied := false
	sashed := false

	for h := 0; h < hits && def.HP > 0; h++ {
		dmg, eff, crit := ComputeDamageWithField(cat, field, atk, def, mv, defSide, rng)
		if eff == 0 {
			events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: -1, Text: fmt.Sprintf("¡%s usó %s! No afectó al rival.", atk.EffectiveName(), mv.Name)})
			return events
		}
		lastEff = eff
		if crit {
			anyCrit = true
		}
		// Sturdy / Focus Sash survive lethal blow from full HP
		if def.HP == def.MaxHP && dmg >= def.HP {
			if def.EffectiveAbility() == "ABILITY_STURDY" {
				dmg = def.HP - 1
				sturdied = true
			} else if cat != nil && def.HeldItemID != "" {
				if it, ok := cat.Items[def.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_FOCUS_SASH" {
					dmg = def.HP - 1
					def.HeldItemID = ""
					sashed = true
				}
			}
		}
		if mv.Effect == "EFFECT_FALSE_SWIPE" && dmg >= def.HP {
			dmg = def.HP - 1
		}
		def.HP = max(0, def.HP-dmg)
		totalDmg += dmg
		actualHits++
	}

	msg := fmt.Sprintf("¡%s usó %s!", atk.EffectiveName(), mv.Name)
	effCode := 0
	if actualHits > 1 {
		msg += fmt.Sprintf(" (Golpeó %d veces)", actualHits)
	}
	if lastEff >= 2.0 {
		msg += " ¡Es muy eficaz!"
		effCode = 2
	} else if lastEff < 1.0 {
		msg += " No es muy eficaz..."
		effCode = 1
	}
	if anyCrit {
		msg += " ¡Un golpe crítico!"
	}
	events = append(events, Event{Kind: "damage", Side: defSide, HPAfter: def.HP, MaxHP: def.MaxHP, MoveType: mv.Type, MoveCategory: mv.Category, Effectiveness: effCode, Text: msg})
	if sturdied {
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s aguantó el golpe gracias a Robustez!", def.EffectiveName())})
	} else if sashed {
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s aguantó con su Banda Focus!", def.EffectiveName())})
	}

	// Knock Off removes opponent's held item; Rapid Spin clears attacker's side hazards + +1 Spd
	if mv.Effect == "EFFECT_KNOCK_OFF" && def.HeldItemID != "" && !strings.Contains(def.HeldItemID, "ITE") {
		itName := def.HeldItemID
		if cat != nil {
			if it, ok := cat.Items[def.HeldItemID]; ok && it.Name != "" {
				itName = it.Name
			}
		}
		def.HeldItemID = ""
		events = append(events, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s dejó caer su %s!", def.EffectiveName(), itName)})
	}
	if mv.Effect == "EFFECT_RAPID_SPIN" && atk.HP > 0 {
		if sc := field.Side(atkSide); sc != nil {
			sc.StealthRock, sc.Spikes, sc.ToxicSpikes, sc.StickyWeb = false, 0, 0, false
		}
		atk.LeechSeeded = false
		events = append(events, changeStat(atk, atkSide, "spd", 1))
	}
	// Contact retaliation: Rough Skin / Iron Barbs / Rocky Helmet
	if mv.MakesContact && totalDmg > 0 && atk.HP > 0 {
		defAb := def.EffectiveAbility()
		if defAb == "ABILITY_ROUGH_SKIN" || defAb == "ABILITY_IRON_BARBS" {
			chip := max(1, atk.MaxHP/8)
			atk.HP = max(0, atk.HP-chip)
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se hirió con %s de %s!", atk.EffectiveName(), cat.AbilityName(defAb), def.EffectiveName())})
		}
		if atk.HP > 0 && cat != nil && def.HeldItemID != "" {
			if it, ok := cat.Items[def.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_ROCKY_HELMET" {
				chip := max(1, atk.MaxHP/6)
				atk.HP = max(0, atk.HP-chip)
				events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se dañó con el Casco Dentado!", atk.EffectiveName())})
			}
		}
	}

	// Self-KO Explosion / Self-Destruct
	if mv.Effect == "EFFECT_EXPLOSION" {
		atk.HP = 0
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: 0, Text: fmt.Sprintf("¡%s se debilitó por la explosión!", atk.EffectiveName())})
	}

	// Drain moves
	if mv.Effect == "EFFECT_ABSORB" && totalDmg > 0 && atk.HP > 0 && atk.HP < atk.MaxHP {
		pct := mv.AbsorbPct
		if pct <= 0 {
			pct = 50
		}
		heal := max(1, (totalDmg*pct)/100)
		atk.HP = min(atk.MaxHP, atk.HP+heal)
		events = append(events, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s absorbió energía!", atk.EffectiveName())})
	}

	// Recoil & Struggle recoil
	if mv.Effect == "EFFECT_STRUGGLE" && atk.HP > 0 {
		recoil := max(1, atk.MaxHP/4)
		atk.HP = max(0, atk.HP-recoil)
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se dañó por el retroceso!", atk.EffectiveName())})
	} else if (mv.Effect == "EFFECT_RECOIL" || mv.RecoilPct > 0) && totalDmg > 0 && atk.HP > 0 && atk.EffectiveAbility() != "ABILITY_ROCK_HEAD" {
		pct := mv.RecoilPct
		if pct <= 0 {
			pct = 25
		}
		recoil := max(1, (totalDmg*pct)/100)
		atk.HP = max(0, atk.HP-recoil)
		events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s también se hirió por el retroceso!", atk.EffectiveName())})
	}

	// Life Orb recoil
	if cat != nil && atk.HP > 0 && totalDmg > 0 && atk.HeldItemID != "" {
		if it, ok := cat.Items[atk.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_LIFE_ORB" {
			orbDmg := max(1, atk.MaxHP/10)
			atk.HP = max(0, atk.HP-orbDmg)
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s perdió PS por la Vidasfera!", atk.EffectiveName())})
		}
	}

	// Contact defense abilities (Static, Flame Body, Poison Point, Rough Skin)
	if mv.MakesContact && atk.HP > 0 && def.HP > 0 {
		switch def.EffectiveAbility() {
		case "ABILITY_STATIC":
			if rng.Intn(100) < 30 {
				if ev := applyMoveEffectToken(atk, def, atkSide, defSide, "MOVE_EFFECT_PARALYSIS", rng); ev != nil {
					events = append(events, *ev)
				}
			}
		case "ABILITY_FLAME_BODY":
			if rng.Intn(100) < 30 {
				if ev := applyMoveEffectToken(atk, def, atkSide, defSide, "MOVE_EFFECT_BURN", rng); ev != nil {
					events = append(events, *ev)
				}
			}
		case "ABILITY_POISON_POINT":
			if rng.Intn(100) < 30 {
				if ev := applyMoveEffectToken(atk, def, atkSide, defSide, "MOVE_EFFECT_POISON", rng); ev != nil {
					events = append(events, *ev)
				}
			}
		case "ABILITY_ROUGH_SKIN", "ABILITY_IRON_BARBS":
			chip := max(1, atk.MaxHP/8)
			atk.HP = max(0, atk.HP-chip)
			events = append(events, Event{Kind: "damage", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se hirió al tocar a %s!", atk.EffectiveName(), def.EffectiveName())})
		}
	}

	// Secondary effects (burn, flinch, confusion, stat drops/boosts)
	if mv.AdditionalEffect != "" && mv.AdditionalChance > 0 && rng.Intn(100) < mv.AdditionalChance {
		if mv.AdditionalSelf {
			if atk.HP > 0 {
				if ev := applyMoveEffectToken(atk, def, atkSide, defSide, mv.AdditionalEffect, rng); ev != nil {
					events = append(events, *ev)
				}
			}
		} else if def.HP > 0 {
			if ev := applyMoveEffectToken(def, atk, defSide, atkSide, mv.AdditionalEffect, rng); ev != nil {
				events = append(events, *ev)
			}
		}
	}

	return events
}

func applyMovePrimaryEffect(cat *gamedata.Catalog, atk, def *Combatant, atkSide, defSide string, mv gamedata.Move, rng *rand.Rand) []Event {
	var out []Event
	switch mv.Effect {
	case "EFFECT_NON_VOLATILE_STATUS":
		if ev := applyMoveEffectToken(def, atk, defSide, atkSide, mv.StatusEffect, rng); ev != nil {
			out = append(out, *ev)
		} else {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		}
	case "EFFECT_CONFUSE", "EFFECT_SWAGGER", "EFFECT_FLATTER":
		if ev := applyMoveEffectToken(def, atk, defSide, atkSide, "MOVE_EFFECT_CONFUSION", rng); ev != nil {
			out = append(out, *ev)
		}
		if mv.Effect == "EFFECT_SWAGGER" {
			out = append(out, changeStat(def, defSide, "atk", 2))
		} else if mv.Effect == "EFFECT_FLATTER" {
			out = append(out, changeStat(def, defSide, "spAtk", 1))
		}
	case "EFFECT_LEECH_SEED":
		if hasType(def, "TYPE_GRASS") || def.LeechSeeded {
			out = append(out, Event{Kind: "status", Side: defSide, Text: "No tuvo efecto."})
		} else {
			def.LeechSeeded = true
			out = append(out, Event{Kind: "status", Side: defSide, Text: fmt.Sprintf("¡%s fue infectado con drenadoras!", def.EffectiveName())})
		}
	case "EFFECT_ATTACK_DOWN":
		out = append(out, changeStat(def, defSide, "atk", -1))
	case "EFFECT_ATTACK_DOWN_2":
		out = append(out, changeStat(def, defSide, "atk", -2))
	case "EFFECT_DEFENSE_DOWN":
		out = append(out, changeStat(def, defSide, "def", -1))
	case "EFFECT_DEFENSE_DOWN_2":
		out = append(out, changeStat(def, defSide, "def", -2))
	case "EFFECT_SPEED_DOWN":
		out = append(out, changeStat(def, defSide, "spd", -1))
	case "EFFECT_SPEED_DOWN_2":
		out = append(out, changeStat(def, defSide, "spd", -2))
	case "EFFECT_SPECIAL_ATTACK_DOWN":
		out = append(out, changeStat(def, defSide, "spAtk", -1))
	case "EFFECT_SPECIAL_ATTACK_DOWN_2":
		out = append(out, changeStat(def, defSide, "spAtk", -2))
	case "EFFECT_SPECIAL_DEFENSE_DOWN":
		out = append(out, changeStat(def, defSide, "spDef", -1))
	case "EFFECT_SPECIAL_DEFENSE_DOWN_2":
		out = append(out, changeStat(def, defSide, "spDef", -2))
	case "EFFECT_ACCURACY_DOWN":
		out = append(out, changeStat(def, defSide, "acc", -1))
	case "EFFECT_EVASION_UP":
		out = append(out, changeStat(atk, atkSide, "eva", 1))
	case "EFFECT_EVASION_UP_2":
		out = append(out, changeStat(atk, atkSide, "eva", 2))
	case "EFFECT_ATTACK_UP":
		out = append(out, changeStat(atk, atkSide, "atk", 1))
	case "EFFECT_DEFENSE_UP", "EFFECT_DEFENSE_CURL":
		out = append(out, changeStat(atk, atkSide, "def", 1))
	case "EFFECT_SPEED_UP":
		out = append(out, changeStat(atk, atkSide, "spd", 1))
	case "EFFECT_SPECIAL_ATTACK_UP":
		out = append(out, changeStat(atk, atkSide, "spAtk", 1))
	case "EFFECT_SPECIAL_DEFENSE_UP":
		out = append(out, changeStat(atk, atkSide, "spDef", 1))
	case "EFFECT_ATTACK_UP_2":
		out = append(out, changeStat(atk, atkSide, "atk", 2))
	case "EFFECT_DEFENSE_UP_2":
		out = append(out, changeStat(atk, atkSide, "def", 2))
	case "EFFECT_SPEED_UP_2":
		out = append(out, changeStat(atk, atkSide, "spd", 2))
	case "EFFECT_SPECIAL_ATTACK_UP_2":
		out = append(out, changeStat(atk, atkSide, "spAtk", 2))
	case "EFFECT_SPECIAL_DEFENSE_UP_2":
		out = append(out, changeStat(atk, atkSide, "spDef", 2))
	case "EFFECT_BULK_UP":
		out = append(out, changeStat(atk, atkSide, "atk", 1), changeStat(atk, atkSide, "def", 1))
	case "EFFECT_CALM_MIND":
		out = append(out, changeStat(atk, atkSide, "spAtk", 1), changeStat(atk, atkSide, "spDef", 1))
	case "EFFECT_DRAGON_DANCE":
		out = append(out, changeStat(atk, atkSide, "atk", 1), changeStat(atk, atkSide, "spd", 1))
	case "EFFECT_GROWTH", "EFFECT_ATTACK_SPATK_UP":
		out = append(out, changeStat(atk, atkSide, "atk", 1), changeStat(atk, atkSide, "spAtk", 1))
	case "EFFECT_COSMIC_POWER":
		out = append(out, changeStat(atk, atkSide, "def", 1), changeStat(atk, atkSide, "spDef", 1))
	case "EFFECT_QUIVER_DANCE":
		out = append(out, changeStat(atk, atkSide, "spAtk", 1), changeStat(atk, atkSide, "spDef", 1), changeStat(atk, atkSide, "spd", 1))
	case "EFFECT_SHELL_SMASH":
		out = append(out, changeStat(atk, atkSide, "def", -1), changeStat(atk, atkSide, "spDef", -1), changeStat(atk, atkSide, "atk", 2), changeStat(atk, atkSide, "spAtk", 2), changeStat(atk, atkSide, "spd", 2))
	case "EFFECT_RESTORE_HP", "EFFECT_SOFTBOILED", "EFFECT_MORNING_SUN", "EFFECT_SYNTHESIS", "EFFECT_MOONLIGHT", "EFFECT_ROOST":
		if atk.HP >= atk.MaxHP {
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s ya tiene todos sus PS!", atk.EffectiveName())})
		} else {
			atk.HP = min(atk.MaxHP, atk.HP+max(1, atk.MaxHP/2))
			out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s recuperó PS!", atk.EffectiveName())})
		}
	case "EFFECT_REST":
		atk.HP = atk.MaxHP
		atk.Status = "slp"
		atk.SleepTurns = 2
		out = append(out, Event{Kind: "heal", Side: atkSide, HPAfter: atk.HP, Text: fmt.Sprintf("¡%s se durmió y recuperó todos sus PS!", atk.EffectiveName())})
	default:
		if mv.StatusEffect != "" {
			if ev := applyMoveEffectToken(def, atk, defSide, atkSide, mv.StatusEffect, rng); ev != nil {
				out = append(out, *ev)
			}
		} else if mv.AdditionalEffect != "" {
			tgt, tSide := def, defSide
			if mv.AdditionalSelf {
				tgt, tSide = atk, atkSide
			}
			if ev := applyMoveEffectToken(tgt, atk, tSide, atkSide, mv.AdditionalEffect, rng); ev != nil {
				out = append(out, *ev)
			}
		}
		_ = cat
	}
	return out
}

func applyMoveEffectToken(target, self *Combatant, tSide, sSide, token string, rng *rand.Rand) *Event {
	switch token {
	case "MOVE_EFFECT_BURN":
		if target.Status != "none" || hasType(target, "TYPE_FIRE") {
			return nil
		}
		target.Status = "brn"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha quemado!", target.EffectiveName())}
	case "MOVE_EFFECT_PARALYSIS":
		if target.Status != "none" || hasType(target, "TYPE_ELECTRIC") {
			return nil
		}
		target.Status = "par"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s está paralizado!", target.EffectiveName())}
	case "MOVE_EFFECT_POISON":
		if target.Status != "none" || hasType(target, "TYPE_POISON") || hasType(target, "TYPE_STEEL") {
			return nil
		}
		target.Status = "psn"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s fue envenenado!", target.EffectiveName())}
	case "MOVE_EFFECT_TOXIC":
		if target.Status != "none" || hasType(target, "TYPE_POISON") || hasType(target, "TYPE_STEEL") {
			return nil
		}
		target.Status = "tox"
		target.ToxicTurns = 1
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s fue gravemente envenenado!", target.EffectiveName())}
	case "MOVE_EFFECT_FREEZE":
		if target.Status != "none" || hasType(target, "TYPE_ICE") {
			return nil
		}
		target.Status = "frz"
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha congelado!", target.EffectiveName())}
	case "MOVE_EFFECT_SLEEP":
		if target.Status != "none" || target.EffectiveAbility() == "ABILITY_INSOMNIA" || target.EffectiveAbility() == "ABILITY_VITAL_SPIRIT" {
			return nil
		}
		target.Status = "slp"
		target.SleepTurns = 1 + rng.Intn(3)
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se ha quedado dormido!", target.EffectiveName())}
	case "MOVE_EFFECT_FLINCH":
		if target.EffectiveAbility() == "ABILITY_INNER_FOCUS" {
			return nil
		}
		target.Flinched = true
		return nil
	case "MOVE_EFFECT_CONFUSION":
		if target.ConfusionTurns > 0 || target.EffectiveAbility() == "ABILITY_OWN_TEMPO" {
			return nil
		}
		target.ConfusionTurns = 2 + rng.Intn(3)
		return &Event{Kind: "status", Side: tSide, Text: fmt.Sprintf("¡%s se confundió!", target.EffectiveName())}
	case "MOVE_EFFECT_ATK_MINUS_1":
		ev := changeStat(target, tSide, "atk", -1)
		return &ev
	case "MOVE_EFFECT_ATK_MINUS_2":
		ev := changeStat(target, tSide, "atk", -2)
		return &ev
	case "MOVE_EFFECT_DEF_MINUS_1":
		ev := changeStat(target, tSide, "def", -1)
		return &ev
	case "MOVE_EFFECT_DEF_MINUS_2":
		ev := changeStat(target, tSide, "def", -2)
		return &ev
	case "MOVE_EFFECT_SPD_MINUS_1":
		ev := changeStat(target, tSide, "spd", -1)
		return &ev
	case "MOVE_EFFECT_SP_ATK_MINUS_1":
		ev := changeStat(target, tSide, "spAtk", -1)
		return &ev
	case "MOVE_EFFECT_SP_DEF_MINUS_1":
		ev := changeStat(target, tSide, "spDef", -1)
		return &ev
	case "MOVE_EFFECT_ACC_MINUS_1":
		ev := changeStat(target, tSide, "acc", -1)
		return &ev
	case "MOVE_EFFECT_ATK_PLUS_1":
		ev := changeStat(self, sSide, "atk", 1)
		return &ev
	case "MOVE_EFFECT_DEF_PLUS_1":
		ev := changeStat(self, sSide, "def", 1)
		return &ev
	case "MOVE_EFFECT_SPD_PLUS_1":
		ev := changeStat(self, sSide, "spd", 1)
		return &ev
	case "MOVE_EFFECT_SP_ATK_PLUS_1":
		ev := changeStat(self, sSide, "spAtk", 1)
		return &ev
	}
	return nil
}

func changeStat(c *Combatant, side, stat string, delta int) Event {
	label := ""
	switch stat {
	case "atk":
		c.Stages.Atk += delta
		label = "el Ataque"
	case "def":
		c.Stages.Def += delta
		label = "la Defensa"
	case "spAtk":
		c.Stages.SpAtk += delta
		label = "el Ataque Especial"
	case "spDef":
		c.Stages.SpDef += delta
		label = "la Defensa Especial"
	case "spd":
		c.Stages.Spd += delta
		label = "la Velocidad"
	case "acc":
		c.Stages.Acc += delta
		label = "la Precisión"
	case "eva":
		c.Stages.Eva += delta
		label = "la Evasión"
	}
	c.Stages.ClampAll()
	verb := "bajó"
	if delta >= 2 {
		verb = "subió mucho"
	} else if delta > 0 {
		verb = "subió"
	} else if delta <= -2 {
		verb = "bajó mucho"
	}
	return Event{Kind: "stat", Side: side, Text: fmt.Sprintf("¡%s de %s %s!", capitalizeUTF8(label), c.EffectiveName(), verb)}
}

// ApplyEndOfTurnEffects handles Leftovers, healing berries, Leech Seed, burn, poison, and escalating Toxic.
func ApplyEndOfTurnEffects(cat *gamedata.Catalog, c, opp *Combatant, side, oppSide string) []Event {
	var out []Event
	if c.HP <= 0 {
		return out
	}
	// Leftovers / Black Sludge / Healing & Cure Berries / Orbs / Speed Boost
	if c.TauntTurns > 0 {
		c.TauntTurns--
	}
	if c.EffectiveAbility() == "ABILITY_SPEED_BOOST" && c.Stages.Spd < 6 {
		out = append(out, changeStat(c, side, "spd", 1))
	}
	if cat != nil && c.HeldItemID != "" {
		if it, ok := cat.Items[c.HeldItemID]; ok {
			if it.HoldEffect == "HOLD_EFFECT_LEFTOVERS" && c.HP < c.MaxHP {
				heal := max(1, c.MaxHP/16)
				c.HP = min(c.MaxHP, c.HP+heal)
				out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s recuperó PS con sus Restos!", c.EffectiveName())})
			} else if it.HoldEffect == "HOLD_EFFECT_BLACK_SLUDGE" {
				if hasType(c, "TYPE_POISON") && c.HP < c.MaxHP {
					heal := max(1, c.MaxHP/16)
					c.HP = min(c.MaxHP, c.HP+heal)
					out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s recuperó PS con Lodo Negro!", c.EffectiveName())})
				} else if !hasType(c, "TYPE_POISON") {
					dmg := max(1, c.MaxHP/8)
					c.HP = max(0, c.HP-dmg)
					out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El Lodo Negro dañó a %s!", c.EffectiveName())})
				}
			} else if it.HoldEffect == "HOLD_EFFECT_RESTORE_HP" && c.HP*2 <= c.MaxHP {
				heal := it.HoldEffectParam
				if heal <= 0 {
					heal = max(1, c.MaxHP/4)
				}
				c.HP = min(c.MaxHP, c.HP+heal)
				c.HeldItemID = ""
				out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y recuperó PS!", c.EffectiveName(), it.Name)})
			} else if c.Status != "none" && (it.HoldEffect == "HOLD_EFFECT_CURE_STATUS" ||
				(it.HoldEffect == "HOLD_EFFECT_CURE_PAR" && c.Status == "par") ||
				(it.HoldEffect == "HOLD_EFFECT_CURE_PSN" && (c.Status == "psn" || c.Status == "tox")) ||
				(it.HoldEffect == "HOLD_EFFECT_CURE_BRN" && c.Status == "brn") ||
				(it.HoldEffect == "HOLD_EFFECT_CURE_SLP" && c.Status == "slp") ||
				(it.HoldEffect == "HOLD_EFFECT_CURE_FRZ" && c.Status == "frz")) {
				c.Status = "none"
				c.HeldItemID = ""
				out = append(out, Event{Kind: "heal", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s comió su %s y se curó!", c.EffectiveName(), it.Name)})
			} else if it.HoldEffect == "HOLD_EFFECT_FLAME_ORB" && c.Status == "none" && !hasType(c, "TYPE_FIRE") {
				c.Status = "brn"
				out = append(out, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡La Llamasfera quemó a %s!", c.EffectiveName())})
			} else if it.HoldEffect == "HOLD_EFFECT_TOXIC_ORB" && c.Status == "none" && !hasType(c, "TYPE_POISON") && !hasType(c, "TYPE_STEEL") {
				c.Status = "tox"
				c.ToxicTurns = 1
				out = append(out, Event{Kind: "status", Side: side, Text: fmt.Sprintf("¡La Toxisfera intoxicó a %s!", c.EffectiveName())})
			}
		}
	}
	// Leech Seed
	if c.LeechSeeded && c.HP > 0 && opp != nil && opp.HP > 0 {
		drain := max(1, c.MaxHP/8)
		c.HP = max(0, c.HP-drain)
		opp.HP = min(opp.MaxHP, opp.HP+drain)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡Las drenadoras robaron PS a %s!", c.EffectiveName())})
	}
	if c.HP <= 0 {
		return out
	}
	// Non-volatile status damage
	switch c.Status {
	case "brn":
		dmg := max(1, c.MaxHP/16)
		c.HP = max(0, c.HP-dmg)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡%s se resiente de la quemadura!", c.EffectiveName())})
	case "psn":
		dmg := max(1, c.MaxHP/8)
		c.HP = max(0, c.HP-dmg)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El veneno resta PS a %s!", c.EffectiveName())})
	case "tox":
		if c.ToxicTurns < 1 {
			c.ToxicTurns = 1
		}
		dmg := max(1, (c.MaxHP*c.ToxicTurns)/16)
		c.ToxicTurns++
		c.HP = max(0, c.HP-dmg)
		out = append(out, Event{Kind: "status_dmg", Side: side, HPAfter: c.HP, Text: fmt.Sprintf("¡El veneno grave daña a %s!", c.EffectiveName())})
	}
	return out
}

// ApplyEndOfTurnStatus retained for unit test compatibility.
func ApplyEndOfTurnStatus(c *Combatant, side string) *Event {
	evs := ApplyEndOfTurnEffects(nil, c, nil, side, "")
	if len(evs) == 0 {
		return nil
	}
	return &evs[0]
}

// ApplyMedicineEffect applies a data-driven medicine item (from item_effects.h) to a target.
// Strictly blocks non-revive items on fainted (HP == 0) Pokémon!
func ApplyMedicineEffect(it gamedata.Item, hp, maxHP int, status string) (newHP int, newStatus string, msg string, ok bool) {
	newHP = hp
	newStatus = status

	if it.Revive {
		if hp > 0 {
			return hp, status, "Ese Pokémon no está debilitado.", false
		}
		if it.HealFull {
			newHP = maxHP
		} else {
			newHP = max(1, maxHP/2)
		}
		newStatus = "none"
		return newHP, newStatus, "revivió con energía", true
	}

	// Non-revive medicine CANNOT be used on fainted Pokémon!
	if hp <= 0 {
		return hp, status, "No puedes usar ese objeto en un Pokémon debilitado. Necesitas Revivir.", false
	}

	changed := false
	if it.HealFull && hp < maxHP {
		newHP = maxHP
		changed = true
	} else if it.HealHalf && hp < maxHP {
		newHP = min(maxHP, hp+max(1, maxHP/2))
		changed = true
	} else if it.HealHP > 0 && hp < maxHP {
		newHP = min(maxHP, hp+it.HealHP)
		changed = true
	}

	if status != "none" && status != "" {
		for _, cs := range it.CureStatus {
			if cs == status {
				newStatus = "none"
				changed = true
				break
			}
		}
	}

	if !changed {
		return hp, status, "No tendría ningún efecto sobre ese Pokémon.", false
	}
	if newHP > hp && newStatus != status {
		return newHP, newStatus, "recuperó PS y se curó de su estado", true
	}
	if newHP > hp {
		return newHP, newStatus, "recuperó PS", true
	}
	return newHP, newStatus, "se curó de su problema de estado", true
}

func hasType(c *Combatant, t string) bool {
	for _, ct := range c.EffectiveTypes() {
		if ct == t {
			return true
		}
	}
	return false
}

func capitalizeUTF8(s string) string {
	if s == "" {
		return s
	}
	r, size := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[size:]
}

// ComputeBallShakeOdds mirrors ComputeBallShakeOdds from Pokeemerald-Base-Hispana/src/battle_script_commands.c.
func ComputeBallShakeOdds(maxHP, curHP, catchRate int, ballMult float64, status string) int {
	if maxHP < 1 {
		maxHP = 1
	}
	statusBonus := 1.0
	switch status {
	case "slp", "frz":
		statusBonus = 2.5
	case "psn", "tox", "brn", "par":
		statusBonus = 1.5
	}
	a := int((((float64(3*maxHP - 2*curHP)) * float64(catchRate) * ballMult) / float64(3*maxHP)) * statusBonus)
	if a >= 255 {
		return 65535
	}
	if a < 1 {
		a = 1
	}
	root := math.Sqrt(math.Sqrt(16711680.0 / float64(a)))
	if root < 1 {
		root = 1
	}
	return int(1048560.0 / root)
}

type CatchResult struct {
	Caught bool
	Shakes int
	Event  Event
}

// ResolvePokeball evaluates Poké Ball capture dynamically from catalog item BallID/BallMult
// while strictly enforcing the first-encounter-per-route + Shiny Clause rules.
func ResolvePokeball(
	cat *gamedata.Catalog,
	wild *Combatant,
	ballItemID string,
	routeLocked bool,
	shinyClauseActive bool,
	turn int,
	rng *rand.Rand,
) CatchResult {
	ballName := "Poké Ball"
	ballMult := 1.0
	ballID := "BALL_POKE"
	if item, ok := cat.Items[ballItemID]; ok {
		if item.Name != "" {
			ballName = item.Name
		}
		if item.BallMult > 0 {
			ballMult = item.BallMult
		}
		if item.BallID != "" {
			ballID = item.BallID
		}
	}

	if routeLocked && !shinyClauseActive {
		return CatchResult{
			Caught: false,
			Shakes: 1,
			Event: Event{
				Kind:    "catch_attempt",
				Side:    "opponent",
				Caught:  false,
				Shakes:  1,
				HPAfter: wild.HP,
				Text:    fmt.Sprintf("¡Lanzaste una %s, pero %s escapó! Ya agotaste tu oportunidad en esta ruta.", ballName, wild.EffectiveName()),
			},
		}
	}

	// Dynamic conditional ball bonuses
	switch ballID {
	case "BALL_MASTER":
		return CatchResult{
			Caught: true,
			Shakes: 3,
			Event: Event{
				Kind:    "catch_attempt",
				Side:    "opponent",
				Caught:  true,
				Shakes:  3,
				HPAfter: wild.HP,
				Text:    fmt.Sprintf("¡%s ha sido capturado!", wild.EffectiveName()),
			},
		}
	case "BALL_QUICK":
		if turn <= 1 {
			ballMult = 5.0
		} else {
			ballMult = 1.0
		}
	case "BALL_TIMER":
		ballMult = math.Min(4.0, 1.0+float64(max(0, turn-1))*0.3)
	case "BALL_NET":
		if hasType(wild, "TYPE_WATER") || hasType(wild, "TYPE_BUG") {
			ballMult = 3.5
		} else {
			ballMult = 1.0
		}
	case "BALL_NEST":
		if wild.Level < 30 {
			ballMult = math.Max(1.0, float64(41-wild.Level)/10.0)
		} else {
			ballMult = 1.0
		}
	}

	odds := ComputeBallShakeOdds(wild.MaxHP, wild.HP, wild.Species.CatchRate, ballMult, wild.Status)
	shakes := 0
	for shakes < 3 {
		if rng.Intn(65536) >= odds {
			break
		}
		shakes++
	}
	if shakes == 3 {
		return CatchResult{
			Caught: true,
			Shakes: 3,
			Event: Event{
				Kind:    "catch_attempt",
				Side:    "opponent",
				Caught:  true,
				Shakes:  3,
				HPAfter: wild.HP,
				Text:    fmt.Sprintf("¡%s ha sido capturado!", wild.EffectiveName()),
			},
		}
	}
	return CatchResult{
		Caught: false,
		Shakes: shakes,
		Event: Event{
			Kind:    "catch_attempt",
			Side:    "opponent",
			Caught:  false,
			Shakes:  shakes,
			HPAfter: wild.HP,
			Text:    fmt.Sprintf("¡%s se liberó de la %s!", wild.EffectiveName(), ballName),
		},
	}
}
