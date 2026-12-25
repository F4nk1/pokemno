package battle

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

var moldBreakerIgnoredAbilities = map[string]bool{
	"ABILITY_LEVITATE":      true,
	"ABILITY_STURDY":        true,
	"ABILITY_MULTISCALE":    true,
	"ABILITY_SHADOW_SHIELD": true,
	"ABILITY_WONDER_GUARD":  true,
	"ABILITY_FLASH_FIRE":    true,
	"ABILITY_WATER_ABSORB":  true,
	"ABILITY_VOLT_ABSORB":   true,
	"ABILITY_EARTH_EATER":   true,
	"ABILITY_LIGHTNING_ROD": true,
	"ABILITY_MOTOR_DRIVE":   true,
	"ABILITY_SAP_SIPPER":    true,
	"ABILITY_STORM_DRAIN":   true,
	"ABILITY_DRY_SKIN":      true,
	"ABILITY_THICK_FAT":     true,
	"ABILITY_FILTER":        true,
	"ABILITY_SOLID_ROCK":    true,
	"ABILITY_CLEAR_BODY":    true,
	"ABILITY_OVERCOAT":      true,
	"ABILITY_DISGUISE":      true,
}

var soundMoveIDs = map[string]bool{
	"MOVE_HYPER_VOICE":    true,
	"MOVE_BUG_BUZZ":       true,
	"MOVE_BOOMBURST":      true,
	"MOVE_UPROAR":         true,
	"MOVE_SNORE":          true,
	"MOVE_DISARMING_VOICE": true,
	"MOVE_OVERDRIVE":      true,
	"MOVE_SPARKLING_ARIA": true,
	"MOVE_ROUND":          true,
	"MOVE_ECHOED_VOICE":   true,
	"MOVE_CHATTER":        true,
	"MOVE_CLANGING_SCALES": true,
	"MOVE_RELIC_SONG":     true,
	"MOVE_TORCH_SONG":     true,
	"MOVE_ALLURING_VOICE": true,
	"MOVE_PSYCHIC_NOISE":  true,
	"MOVE_GROWL":          true,
	"MOVE_ROAR":           true,
	"MOVE_SING":           true,
	"MOVE_SUPERSONIC":     true,
	"MOVE_SCREECH":        true,
	"MOVE_PERISH_SONG":    true,
	"MOVE_GRASS_WHISTLE":  true,
	"MOVE_METAL_SOUND":    true,
	"MOVE_PARTING_SHOT":   true,
	"MOVE_NOBLE_ROAR":     true,
	"MOVE_CONFIDE":        true,
	"MOVE_HEAL_BELL":      true,
}

var fallbackHoldEffectByItemID = map[string]string{
	"ITEM_AIR_BALLOON":     "HOLD_EFFECT_AIR_BALLOON",
	"ITEM_WEAKNESS_POLICY": "HOLD_EFFECT_WEAKNESS_POLICY",
	"ITEM_SHELL_BELL":      "HOLD_EFFECT_SHELL_BELL",
	"ITEM_LIGHT_CLAY":      "HOLD_EFFECT_LIGHT_CLAY",
	"ITEM_POWER_HERB":      "HOLD_EFFECT_POWER_HERB",
	"ITEM_WHITE_HERB":      "HOLD_EFFECT_WHITE_HERB",
	"ITEM_QUICK_CLAW":      "HOLD_EFFECT_QUICK_CLAW",
	"ITEM_SCOPE_LENS":      "HOLD_EFFECT_SCOPE_LENS",
	"ITEM_RAZOR_CLAW":      "HOLD_EFFECT_SCOPE_LENS",
	"ITEM_WIDE_LENS":       "HOLD_EFFECT_WIDE_LENS",
	"ITEM_SAFETY_GOGGLES":  "HOLD_EFFECT_SAFETY_GOGGLES",
	"ITEM_LIFE_ORB":        "HOLD_EFFECT_LIFE_ORB",
	"ITEM_FOCUS_SASH":      "HOLD_EFFECT_FOCUS_SASH",
	"ITEM_ROCKY_HELMET":    "HOLD_EFFECT_ROCKY_HELMET",
	"ITEM_ASSAULT_VEST":    "HOLD_EFFECT_ASSAULT_VEST",
}

func hasHoldEffect(cat *gamedata.Catalog, c *Combatant, want string) bool {
	if c == nil || c.HeldItemID == "" {
		return false
	}
	if cat != nil {
		if it, ok := cat.Items[c.HeldItemID]; ok {
			return it.HoldEffect == want
		}
	}
	return fallbackHoldEffectByItemID[c.HeldItemID] == want
}

func moldBreakerActive(atk *Combatant) bool {
	if atk == nil {
		return false
	}
	ab := atk.EffectiveAbility()
	return ab == "ABILITY_MOLD_BREAKER" || ab == "ABILITY_TERAVOLT" || ab == "ABILITY_TURBOBLAZE"
}

// effectiveDefAbility returns def's ability unless suppressed by atk's Mold Breaker.
func effectiveDefAbility(atk, def *Combatant) string {
	if def == nil {
		return ""
	}
	ab := def.EffectiveAbility()
	if moldBreakerActive(atk) && moldBreakerIgnoredAbilities[ab] {
		return ""
	}
	return ab
}

func resolveMoveID(cat *gamedata.Catalog, mv gamedata.Move) string {
	if mv.MoveID != "" {
		return mv.MoveID
	}
	if cat != nil && mv.Name != "" {
		for id, cmv := range cat.Moves {
			if cmv.Name == mv.Name && cmv.Effect == mv.Effect && cmv.Type == mv.Type {
				return id
			}
		}
	}
	return ""
}

func isTwoTurnMove(mv gamedata.Move) bool {
	return mv.Effect == "EFFECT_SEMI_INVULNERABLE" ||
		mv.Effect == "EFFECT_SOLAR_BEAM" ||
		mv.Effect == "EFFECT_TWO_TURNS_ATTACK"
}

func semiInvulnStateForMove(moveID string) string {
	switch moveID {
	case "MOVE_FLY", "MOVE_BOUNCE", "MOVE_SKY_DROP":
		return "air"
	case "MOVE_DIG":
		return "underground"
	case "MOVE_DIVE":
		return "underwater"
	default:
		return ""
	}
}

func chargeMessageForMove(atk *Combatant, moveID string, mv gamedata.Move) string {
	switch moveID {
	case "MOVE_FLY":
		return fmt.Sprintf("¡%s voló muy alto!", atk.EffectiveName())
	case "MOVE_BOUNCE":
		return fmt.Sprintf("¡%s dio un salto enorme!", atk.EffectiveName())
	case "MOVE_DIG":
		return fmt.Sprintf("¡%s excavó bajo tierra!", atk.EffectiveName())
	case "MOVE_DIVE":
		return fmt.Sprintf("¡%s se sumergió bajo el agua!", atk.EffectiveName())
	case "MOVE_SOLAR_BEAM", "MOVE_SOLAR_BLADE":
		return fmt.Sprintf("¡%s absorbió luz solar!", atk.EffectiveName())
	case "MOVE_SKULL_BASH":
		return fmt.Sprintf("¡%s agachó la cabeza para embestir!", atk.EffectiveName())
	default:
		return fmt.Sprintf("¡%s está cargando %s!", atk.EffectiveName(), mv.Name)
	}
}

func canHitSemiInvuln(atk, def *Combatant, mv gamedata.Move, mvID string) (canHit bool, doubleDmg bool) {
	if def == nil || def.SemiInvulnState == "" {
		return true, false
	}
	if (atk != nil && atk.EffectiveAbility() == "ABILITY_NO_GUARD") || def.EffectiveAbility() == "ABILITY_NO_GUARD" {
		return true, false
	}
	switch def.SemiInvulnState {
	case "air":
		switch mvID {
		case "MOVE_THUNDER", "MOVE_HURRICANE", "MOVE_SKY_UPPERCUT":
			return true, false
		case "MOVE_TWISTER", "MOVE_GUST":
			return true, true
		}
	case "underground":
		if mvID == "MOVE_EARTHQUAKE" || mvID == "MOVE_MAGNITUDE" || mv.Effect == "EFFECT_EARTHQUAKE" || mv.Effect == "EFFECT_MAGNITUDE" {
			return true, true
		}
	case "underwater":
		if mvID == "MOVE_SURF" || mvID == "MOVE_WHIRLPOOL" {
			return true, true
		}
	}
	return false, false
}

func isSoundMove(mvID string) bool {
	return soundMoveIDs[mvID]
}

func bypassesSubstitute(atk *Combatant, mvID string) bool {
	if atk != nil && atk.EffectiveAbility() == "ABILITY_INFILTRATOR" {
		return true
	}
	return isSoundMove(mvID)
}

func isGroundImmuneByItem(cat *gamedata.Catalog, def *Combatant, mv gamedata.Move) bool {
	return hasHoldEffect(cat, def, "HOLD_EFFECT_AIR_BALLOON") && mv.Type == "TYPE_GROUND" && (mv.Power > 0 || mv.Effect == "EFFECT_OHKO")
}

// TryTriggerWhiteHerb restores all negative stat stages to 0 and consumes White Herb when held.
func TryTriggerWhiteHerb(cat *gamedata.Catalog, c *Combatant, side string) []Event {
	if c == nil || c.HP <= 0 || !hasHoldEffect(cat, c, "HOLD_EFFECT_WHITE_HERB") {
		return nil
	}
	restored := false
	resetIfNeg := func(v *int) {
		if *v < 0 {
			*v = 0
			restored = true
		}
	}
	resetIfNeg(&c.Stages.Atk)
	resetIfNeg(&c.Stages.Def)
	resetIfNeg(&c.Stages.SpAtk)
	resetIfNeg(&c.Stages.SpDef)
	resetIfNeg(&c.Stages.Spd)
	resetIfNeg(&c.Stages.Acc)
	resetIfNeg(&c.Stages.Eva)
	if !restored {
		return nil
	}
	c.HeldItemID = ""
	return []Event{{Kind: "stat", Side: side, Text: fmt.Sprintf("¡%s restauró sus estadísticas con su Hierba Blanca!", c.EffectiveName())}}
}

// ResolveTurnMove resolves the authoritative move for atk this turn, enforcing MustRecharge,
// 2-turn ChargingMoveID (no extra PP), Encore lock, Choice lock, and PP consumption.
func ResolveTurnMove(cat *gamedata.Catalog, atk *Combatant, requestedSlot int) (mv gamedata.Move, errMsg string) {
	if atk == nil {
		return StruggleMove(cat), ""
	}
	if atk.MustRecharge {
		return gamedata.Move{MoveID: "MOVE_RECHARGE", Name: "Recarga", Category: "status"}, ""
	}
	if atk.ChargingMoveID != "" {
		if cat != nil {
			if cmv, ok := cat.Moves[atk.ChargingMoveID]; ok {
				return cmv, ""
			}
		}
		return gamedata.Move{MoveID: atk.ChargingMoveID}, ""
	}
	if atk.EncoreTurns > 0 && atk.EncoreMoveID != "" {
		for i := range atk.Moves {
			if atk.Moves[i].MoveID == atk.EncoreMoveID {
				if atk.Moves[i].PP > 0 {
					atk.Moves[i].PP--
					if cat != nil {
						return cat.Moves[atk.Moves[i].MoveID], ""
					}
					return gamedata.Move{MoveID: atk.Moves[i].MoveID}, ""
				}
				break
			}
		}
		// Encored move ran out of PP -> release Encore cleanly.
		atk.EncoreTurns = 0
		atk.EncoreMoveID = ""
	}
	if !atk.HasUsablePP(cat) {
		return StruggleMove(cat), ""
	}
	if requestedSlot < 0 || requestedSlot >= len(atk.Moves) {
		requestedSlot = 0
	}
	chosen := &atk.Moves[requestedSlot]
	if atk.HasChoiceItem(cat) && atk.LockedMoveID != "" && chosen.MoveID != atk.LockedMoveID {
		lockedName := atk.LockedMoveID
		if cat != nil && cat.Moves[atk.LockedMoveID].Name != "" {
			lockedName = cat.Moves[atk.LockedMoveID].Name
		}
		return gamedata.Move{}, fmt.Sprintf("Tu objeto Elección solo te permite usar %s hasta cambiar de Pokémon.", lockedName)
	}
	if chosen.PP <= 0 {
		return gamedata.Move{}, "¡No quedan PP para ese movimiento!"
	}
	chosen.PP--
	if atk.HasChoiceItem(cat) {
		atk.LockedMoveID = chosen.MoveID
	}
	if cat != nil {
		return cat.Moves[chosen.MoveID], ""
	}
	return gamedata.Move{MoveID: chosen.MoveID}, ""
}
