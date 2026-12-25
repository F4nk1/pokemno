package battle

import (
	"fmt"
	"math"
	"math/rand"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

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

// CanApplyPPRestoreItem validates whether a PP-restoring item (Ether / Elixir / Leppa Berry)
// can be applied to target without mutating any move PP.
func CanApplyPPRestoreItem(it gamedata.Item, target *Combatant, moveSlot int) (msg string, ok bool) {
	if target == nil || target.HP <= 0 {
		return "No puedes restaurar PP de un Pokémon debilitado.", false
	}
	if it.PPRestore <= 0 {
		return "Este objeto no restaura PP.", false
	}
	if it.PPAll {
		for i := range target.Moves {
			if target.Moves[i].PP < target.Moves[i].MaxPP {
				return "", true
			}
		}
		return "Todos los movimientos ya tienen sus PP al máximo.", false
	}
	if moveSlot < 0 || moveSlot >= len(target.Moves) {
		return "Movimiento no válido.", false
	}
	if target.Moves[moveSlot].PP >= target.Moves[moveSlot].MaxPP {
		return "Ese movimiento ya tiene sus PP al máximo.", false
	}
	return "", true
}

// ApplyPPRestoreItem restores PP for a single move slot (Ether / Leppa Berry) or all moves (Elixir).
func ApplyPPRestoreItem(it gamedata.Item, target *Combatant, moveSlot int) (msg string, ok bool) {
	if errMsg, can := CanApplyPPRestoreItem(it, target, moveSlot); !can {
		return errMsg, false
	}
	amt := it.PPRestore
	if it.PPAll {
		for i := range target.Moves {
			if target.Moves[i].PP < target.Moves[i].MaxPP {
				target.Moves[i].PP = min(target.Moves[i].MaxPP, target.Moves[i].PP+amt)
			}
		}
		return "recuperó PP en sus movimientos", true
	}
	mv := &target.Moves[moveSlot]
	mv.PP = min(mv.MaxPP, mv.PP+amt)
	return "recuperó PP en ese movimiento", true
}

// CanApplyBattleStatItem validates whether an X-item, Dire Hit, or Guard Spec can be applied
// without mutating Stages, CritBoosted, or MistTurns.
func CanApplyBattleStatItem(it gamedata.Item, active *Combatant, sideCond *SideConditions) (msg string, ok bool) {
	if active == nil || active.HP <= 0 {
		return "Tu Pokémon no puede usar ese objeto ahora.", false
	}
	switch it.BattleStatBoost {
	case "atk":
		if active.Stages.Atk >= 6 {
			return fmt.Sprintf("¡El Ataque de %s no puede subir más!", active.EffectiveName()), false
		}
		return "", true
	case "def":
		if active.Stages.Def >= 6 {
			return fmt.Sprintf("¡La Defensa de %s no puede subir más!", active.EffectiveName()), false
		}
		return "", true
	case "spAtk":
		if active.Stages.SpAtk >= 6 {
			return fmt.Sprintf("¡El Ataque Especial de %s no puede subir más!", active.EffectiveName()), false
		}
		return "", true
	case "spDef":
		if active.Stages.SpDef >= 6 {
			return fmt.Sprintf("¡La Defensa Especial de %s no puede subir más!", active.EffectiveName()), false
		}
		return "", true
	case "spd":
		if active.Stages.Spd >= 6 {
			return fmt.Sprintf("¡La Velocidad de %s no puede subir más!", active.EffectiveName()), false
		}
		return "", true
	case "acc":
		if active.Stages.Acc >= 6 {
			return fmt.Sprintf("¡La Precisión de %s no puede subir más!", active.EffectiveName()), false
		}
		return "", true
	case "crit":
		if active.CritBoosted {
			return fmt.Sprintf("¡%s ya tiene el índice crítico aumentado!", active.EffectiveName()), false
		}
		return "", true
	case "guard":
		if sideCond != nil && sideCond.MistTurns > 0 {
			return "¡Tu equipo ya está protegido por la Neblina!", false
		}
		return "", true
	default:
		return "Objeto de combate no válido.", false
	}
}

// ApplyBattleStatItem applies X-items (+2 stage), Dire Hit (CritBoosted), or Guard Spec (MistTurns).
func ApplyBattleStatItem(it gamedata.Item, active *Combatant, sideCond *SideConditions) (ev Event, ok bool) {
	if errMsg, can := CanApplyBattleStatItem(it, active, sideCond); !can {
		return Event{Text: errMsg}, false
	}
	stages := it.BattleStatStages
	if stages <= 0 {
		stages = 2
	}
	switch it.BattleStatBoost {
	case "atk", "def", "spAtk", "spDef", "spd", "acc":
		return changeStat(active, "player", it.BattleStatBoost, stages), true
	case "crit":
		active.CritBoosted = true
		return Event{Kind: "stat", Side: "player", Text: fmt.Sprintf("¡%s se prepara para asestar golpes críticos!", active.EffectiveName())}, true
	case "guard":
		if sideCond != nil {
			sideCond.MistTurns = 5
		}
		return Event{Kind: "screen", Side: "player", Text: "¡Tu equipo queda protegido contra reducciones de estadísticas!"}, true
	default:
		return Event{Text: "Objeto de combate no válido."}, false
	}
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

type CatchContext struct {
	Player            *Combatant
	RouteLocked       bool
	ShinyClauseActive bool
	Turn              int
	BattleEnv         string // "tall_grass", "long_grass", "cave", "pond_water", "sand", "building"
	MapType           string // "MAP_TYPE_UNDERGROUND", "MAP_TYPE_UNDERWATER", etc.
	EncounterKind     string // "land", "water", "fish", "rock_smash"
	DayPhase          string // "day", "dusk", "night"
	AlreadyCaught     bool
}

type CatchResult struct {
	Caught bool
	Shakes int
	Event  Event
}

// ResolvePokeball preserves backward compatibility for callers/tests without full battle context.
func ResolvePokeball(
	cat *gamedata.Catalog,
	wild *Combatant,
	ballItemID string,
	routeLocked bool,
	shinyClauseActive bool,
	turn int,
	rng *rand.Rand,
) CatchResult {
	return ResolvePokeballWithContext(cat, wild, ballItemID, CatchContext{
		RouteLocked:       routeLocked,
		ShinyClauseActive: shinyClauseActive,
		Turn:              turn,
	}, rng)
}

// ResolvePokeballWithContext evaluates Poké Ball capture dynamically from catalog item BallID/BallMult
// and live battle context while strictly enforcing first-encounter-per-route + Shiny Clause rules.
func ResolvePokeballWithContext(
	cat *gamedata.Catalog,
	wild *Combatant,
	ballItemID string,
	ctx CatchContext,
	rng *rand.Rand,
) CatchResult {
	if ballItemID == "" {
		ballItemID = "ITEM_POKE_BALL"
	}
	ballName := "Poké Ball"
	ballMult := 1.0
	ballID := "BALL_POKE"
	if cat != nil {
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
	}

	if ctx.RouteLocked && !ctx.ShinyClauseActive {
		return CatchResult{
			Caught: false,
			Shakes: 1,
			Event: Event{
				Kind:    "catch_attempt",
				Side:    "opponent",
				Caught:  false,
				Shakes:  1,
				HPAfter: wild.HP,
				ItemID:  ballItemID,
				Text:    fmt.Sprintf("¡Lanzaste una %s, pero %s escapó! Ya agotaste tu oportunidad en esta ruta.", ballName, wild.EffectiveName()),
			},
		}
	}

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
				ItemID:  ballItemID,
				Text:    fmt.Sprintf("¡%s ha sido capturado!", wild.EffectiveName()),
			},
		}
	case "BALL_QUICK":
		if ctx.Turn <= 1 {
			ballMult = 5.0
		} else {
			ballMult = 1.0
		}
	case "BALL_TIMER":
		ballMult = math.Min(4.0, 1.0+float64(max(0, ctx.Turn-1))*0.3)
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
	case "BALL_DUSK":
		if ctx.DayPhase == "night" || ctx.BattleEnv == "cave" || ctx.MapType == "MAP_TYPE_UNDERGROUND" {
			ballMult = 3.0
		} else {
			ballMult = 1.0
		}
	case "BALL_DIVE":
		if ctx.EncounterKind == "water" || ctx.EncounterKind == "fish" ||
			ctx.EncounterKind == "fish_old" || ctx.EncounterKind == "fish_good" || ctx.EncounterKind == "fish_super" ||
			ctx.BattleEnv == "pond_water" || ctx.MapType == "MAP_TYPE_UNDERWATER" {
			ballMult = 3.5
		} else {
			ballMult = 1.0
		}
	case "BALL_LURE":
		if ctx.EncounterKind == "fish" || ctx.EncounterKind == "fish_old" ||
			ctx.EncounterKind == "fish_good" || ctx.EncounterKind == "fish_super" {
			ballMult = 4.0
		} else {
			ballMult = 1.0
		}
	case "BALL_REPEAT":
		if ctx.AlreadyCaught {
			ballMult = 3.5
		} else {
			ballMult = 1.0
		}
	case "BALL_DREAM":
		if wild.Status == "slp" {
			ballMult = 4.0
		} else {
			ballMult = 1.0
		}
	case "BALL_FAST":
		if wild.Species != nil && wild.Species.BaseStats.Spd >= 100 {
			ballMult = 4.0
		} else {
			ballMult = 1.0
		}
	case "BALL_LEVEL":
		ballMult = 1.0
		if ctx.Player != nil {
			switch {
			case ctx.Player.Level >= wild.Level*4:
				ballMult = 8.0
			case ctx.Player.Level >= wild.Level*2:
				ballMult = 4.0
			case ctx.Player.Level > wild.Level:
				ballMult = 2.0
			}
		}
	case "BALL_LOVE":
		ballMult = 1.0
		if ctx.Player != nil && ctx.Player.Species != nil && wild.Species != nil &&
			ctx.Player.Species.SpeciesID == wild.Species.SpeciesID &&
			((ctx.Player.Gender == "male" && wild.Gender == "female") ||
				(ctx.Player.Gender == "female" && wild.Gender == "male")) {
			ballMult = 8.0
		}
	case "BALL_MOON":
		if evolvesWithMoonStone(cat, wild.Species) {
			ballMult = 4.0
		} else {
			ballMult = 1.0
		}
	}

	odds := ComputeBallShakeOdds(wild.MaxHP, wild.HP, wild.Species.CatchRate, ballMult, wild.Status)
	checks := 0
	for checks < 4 {
		if rng.Intn(65536) >= odds {
			break
		}
		checks++
	}
	if checks == 4 {
		return CatchResult{
			Caught: true,
			Shakes: 3,
			Event: Event{
				Kind:    "catch_attempt",
				Side:    "opponent",
				Caught:  true,
				Shakes:  3,
				HPAfter: wild.HP,
				ItemID:  ballItemID,
				Text:    fmt.Sprintf("¡%s ha sido capturado!", wild.EffectiveName()),
			},
		}
	}
	return CatchResult{
		Caught: false,
		Shakes: checks,
		Event: Event{
			Kind:    "catch_attempt",
			Side:    "opponent",
			Caught:  false,
			Shakes:  checks,
			HPAfter: wild.HP,
			ItemID:  ballItemID,
			Text:    fmt.Sprintf("¡%s se liberó de la %s!", wild.EffectiveName(), ballName),
		},
	}
}

func evolvesWithMoonStone(cat *gamedata.Catalog, sp *gamedata.Species) bool {
	if sp == nil {
		return false
	}
	for _, ev := range sp.Evolutions {
		if ev.Item == "ITEM_MOON_STONE" {
			return true
		}
	}
	if cat == nil || sp.FamilyRootID <= 0 {
		return false
	}
	for _, other := range cat.SpeciesByID {
		if other == nil || other.FamilyRootID != sp.FamilyRootID {
			continue
		}
		for _, ev := range other.Evolutions {
			if ev.Item == "ITEM_MOON_STONE" {
				return true
			}
		}
	}
	return false
}

// TryEscapeWild evaluates wild battle flee odds using Pokeemerald-Base-Hispana rules:
// Ghost types, Run Away, and Smoke Ball always escape (bypassing traps);
// Shadow Tag, Arena Trap (grounded targets), and Magnet Pull (Steel targets) block escape;
// otherwise speed comparison + ((playerSpd * 128) / max(1, wildSpd) + 30 * escapeAttempts) vs 256.
func TryEscapeWild(cat *gamedata.Catalog, player, wild *Combatant, escapeAttempts int, rng *rand.Rand) (escaped bool, trapMsg string) {
	if player == nil || wild == nil {
		return true, ""
	}
	if hasType(player, "TYPE_GHOST") || player.EffectiveAbility() == "ABILITY_RUN_AWAY" {
		return true, ""
	}
	if cat != nil && player.HeldItemID != "" {
		if it, ok := cat.Items[player.HeldItemID]; ok && it.HoldEffect == "HOLD_EFFECT_CAN_ALWAYS_RUN" {
			return true, ""
		}
	}

	wildAb := wild.EffectiveAbility()
	switch wildAb {
	case "ABILITY_SHADOW_TAG":
		if player.EffectiveAbility() != "ABILITY_SHADOW_TAG" {
			return false, fmt.Sprintf("¡No puedes escapar por %s de %s!", cat.AbilityName(wildAb), wild.EffectiveName())
		}
	case "ABILITY_ARENA_TRAP":
		if !hasType(player, "TYPE_FLYING") && player.EffectiveAbility() != "ABILITY_LEVITATE" {
			return false, fmt.Sprintf("¡No puedes escapar por %s de %s!", cat.AbilityName(wildAb), wild.EffectiveName())
		}
	case "ABILITY_MAGNET_PULL":
		if hasType(player, "TYPE_STEEL") {
			return false, fmt.Sprintf("¡No puedes escapar por %s de %s!", cat.AbilityName(wildAb), wild.EffectiveName())
		}
	}

	playerSpd := max(1, player.EffectiveSpeed(cat))
	wildSpd := max(1, wild.EffectiveSpeed(cat))
	if playerSpd >= wildSpd {
		return true, ""
	}
	odds := (playerSpd*128)/max(1, wildSpd) + 30*max(1, escapeAttempts)
	if odds >= 256 || rng.Intn(256) < odds {
		return true, ""
	}
	return false, ""
}
