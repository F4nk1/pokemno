package battle

import (
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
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
	Friendship     int
	Atk            int
	Def            int
	SpAtk          int
	SpDef          int
	Spd            int
	IVs            gamedata.BaseStats
	EVs            gamedata.BaseStats
	Nature         string
	AbilityID      string
	AbilitySlot    int
	Gender         string
	Status         string // "none" | "par" | "brn" | "psn" | "tox" | "slp" | "frz"
	SleepTurns     int
	ToxicTurns     int
	ConfusionTurns int
	Protected      bool
	ProtectStreak  int
	Flinched       bool
	LeechSeeded    bool
	TauntTurns      int
	CritBoosted     bool
	FlashFireBoost  bool
	PendingPivot    bool
	ChargingMoveID  string
	SemiInvulnState string // "" | "air" | "underground" | "underwater"
	MustRecharge    bool
	SubstituteHP    int
	LastUsedMoveID  string
	EncoreMoveID    string
	EncoreTurns     int
	YawnTurns       int
	Roosted         bool
	DisguiseBusted  bool
	Stages          StatStages
	IsShiny        bool
	HeldItemID     string
	LockedMoveID   string
	HasMegaEvolved bool
	Moves          []MoveSlot
}

func (c *Combatant) EffectiveTypes() []string {
	var base []string
	if c.ActiveMega != nil && len(c.ActiveMega.Types) > 0 {
		base = c.ActiveMega.Types
	} else if c.Species != nil {
		base = c.Species.Types
	}
	if !c.Roosted {
		return base
	}
	filtered := make([]string, 0, len(base))
	for _, t := range base {
		if t != "TYPE_FLYING" {
			filtered = append(filtered, t)
		}
	}
	if len(filtered) == 0 {
		return []string{"TYPE_NORMAL"}
	}
	return filtered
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
	c.PendingPivot = false
	c.Roosted = false
}

func (c *Combatant) ClearSwitchVolatiles() {
	if c.HP > 0 && c.EffectiveAbility() == "ABILITY_REGENERATOR" {
		c.HP = min(c.MaxHP, c.HP+max(1, c.MaxHP/3))
	}
	if c.HP > 0 && c.EffectiveAbility() == "ABILITY_NATURAL_CURE" && c.Status != "none" {
		c.Status = "none"
		c.SleepTurns = 0
		c.ToxicTurns = 0
	}
	c.Stages.Reset()
	c.ConfusionTurns = 0
	c.Protected = false
	c.ProtectStreak = 0
	c.Flinched = false
	c.LeechSeeded = false
	c.TauntTurns = 0
	c.CritBoosted = false
	c.FlashFireBoost = false
	c.PendingPivot = false
	c.ChargingMoveID = ""
	c.SemiInvulnState = ""
	c.MustRecharge = false
	c.SubstituteHP = 0
	c.LastUsedMoveID = ""
	c.EncoreMoveID = ""
	c.EncoreTurns = 0
	c.YawnTurns = 0
	c.Roosted = false
	c.ToxicTurns = 0
	c.LockedMoveID = ""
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

// HasUsablePP reports whether the combatant can legally select at least one move
// (accounting for Choice-item move locking so 0-PP locked moves fall back to Struggle).
func (c *Combatant) HasUsablePP(cat *gamedata.Catalog) bool {
	if c.HasChoiceItem(cat) && c.LockedMoveID != "" {
		for _, mv := range c.Moves {
			if mv.MoveID == c.LockedMoveID && mv.PP > 0 {
				return true
			}
		}
		return false
	}
	return c.HasAnyPP()
}

// HasChoiceItem reports whether the combatant currently holds Choice Band, Specs, or Scarf.
func (c *Combatant) HasChoiceItem(cat *gamedata.Catalog) bool {
	if cat == nil || c.HeldItemID == "" {
		return false
	}
	it, ok := cat.Items[c.HeldItemID]
	if !ok {
		return false
	}
	return it.HoldEffect == "HOLD_EFFECT_CHOICE_BAND" ||
		it.HoldEffect == "HOLD_EFFECT_CHOICE_SPECS" ||
		it.HoldEffect == "HOLD_EFFECT_CHOICE_SCARF"
}

// CanKnockOffItem reports whether the defender's held item can be removed by Knock Off
// according to PBH rules (blocking Mega Stones, Primal Orbs, and Z-Crystals, while allowing
// items like Eviolite and White Herb).
func CanKnockOffItem(cat *gamedata.Catalog, def *Combatant) bool {
	if def == nil || def.HeldItemID == "" {
		return false
	}
	if def.Species != nil {
		for _, mega := range def.Species.MegaEvolutions {
			if mega.StoneItem == def.HeldItemID {
				return false
			}
		}
	}
	if cat != nil {
		if it, ok := cat.Items[def.HeldItemID]; ok {
			if it.IsMegaStone ||
				it.HoldEffect == "HOLD_EFFECT_MEGA_STONE" ||
				it.HoldEffect == "HOLD_EFFECT_PRIMAL_ORB" ||
				it.HoldEffect == "HOLD_EFFECT_Z_CRYSTAL" {
				return false
			}
		}
	}
	return true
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
	return TriggerEntryAbilityWithField(cat, nil, entrant, opp, entrantSide, oppSide)
}

// TriggerEntryAbilityWithField handles switch-in abilities while respecting side protections like Mist.
func TriggerEntryAbilityWithField(cat *gamedata.Catalog, field *BattleField, entrant, opp *Combatant, entrantSide, oppSide string) []Event {
	if entrant == nil || opp == nil || entrant.HP <= 0 || opp.HP <= 0 {
		return nil
	}
	switch entrant.EffectiveAbility() {
	case "ABILITY_INTIMIDATE":
		evs := changeStatWithContext(cat, field, entrant, opp, oppSide, "atk", -1, true)
		if len(evs) > 0 {
			evs[0].Text = fmt.Sprintf("¡Intimidación de %s! %s", entrant.EffectiveName(), evs[0].Text)
		}
		return evs
	}
	return nil
}

// StruggleMove returns the canonical Struggle move used when all PP are depleted.
func StruggleMove(cat *gamedata.Catalog) gamedata.Move {
	if cat != nil {
		if mv, ok := cat.Moves["MOVE_STRUGGLE"]; ok && mv.Name != "" {
			mv.MoveID = "MOVE_STRUGGLE"
			mv.Type = "TYPE_MYSTERY"
			mv.Accuracy = 0
			mv.Power = 50
			mv.Category = "physical"
			mv.Effect = "EFFECT_STRUGGLE"
			return mv
		}
	}
	return gamedata.Move{
		MoveID: "MOVE_STRUGGLE", Name: "Combate", Type: "TYPE_MYSTERY", Category: "physical",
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
	ItemID        string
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
