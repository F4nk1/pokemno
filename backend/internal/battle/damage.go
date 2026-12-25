package battle

import (
	"math"
	"math/rand"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// CheckAccuracy evaluates move accuracy (0 = never misses) adjusted by Acc/Eva stages,
// No Guard, Compound Eyes, and Wide Lens.
func CheckAccuracy(atk, def *Combatant, mv gamedata.Move, rng *rand.Rand) bool {
	return CheckAccuracyWithCatalog(nil, atk, def, mv, rng)
}

func CheckAccuracyWithCatalog(cat *gamedata.Catalog, atk, def *Combatant, mv gamedata.Move, rng *rand.Rand) bool {
	if (atk != nil && atk.EffectiveAbility() == "ABILITY_NO_GUARD") || (def != nil && def.EffectiveAbility() == "ABILITY_NO_GUARD") {
		if mv.Effect == "EFFECT_OHKO" {
			if atk.Level < def.Level || effectiveDefAbility(atk, def) == "ABILITY_STURDY" || (mv.Type == "TYPE_ICE" && hasType(def, "TYPE_ICE")) {
				return false
			}
		}
		return true
	}
	if mv.Effect == "EFFECT_OHKO" {
		if atk.Level < def.Level {
			return false
		}
		if effectiveDefAbility(atk, def) == "ABILITY_STURDY" {
			return false
		}
		if mv.Type == "TYPE_ICE" && hasType(def, "TYPE_ICE") {
			return false
		}
		hitChance := 30 + (atk.Level - def.Level)
		if hitChance >= 100 {
			return true
		}
		return rng.Intn(100) < hitChance
	}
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
	if atk.EffectiveAbility() == "ABILITY_COMPOUND_EYES" {
		mult *= 1.3
	}
	if hasHoldEffect(cat, atk, "HOLD_EFFECT_WIDE_LENS") {
		mult *= 1.1
	}
	hitChance := int(math.Round(float64(mv.Accuracy) * mult))
	if hitChance >= 100 {
		return true
	}
	return rng.Intn(100) < hitChance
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
	if eff == 0 || isAbilityImmuneForAttack(atk, def, mv) || isGroundImmuneByItem(cat, def, mv) {
		return 0, 0, false
	}
	if effectiveDefAbility(atk, def) == "ABILITY_WONDER_GUARD" && eff < 2.0 && mv.Type != "TYPE_MYSTERY" {
		return 0, 0, false
	}

	critStage := mv.CritStage
	if atk.CritBoosted {
		critStage += 2
	}
	if hasHoldEffect(cat, atk, "HOLD_EFFECT_SCOPE_LENS") {
		critStage++
	}
	critDenom := 24
	if critStage == 1 {
		critDenom = 8
	} else if critStage == 2 {
		critDenom = 2
	} else if critStage >= 3 {
		critDenom = 1
	}
	crit = rng.Intn(critDenom) == 0

	atkStat, defStat := computeAttackDefenseStats(cat, atk, def, mv, crit)

	power := computeEffectivePowerWithField(cat, field, atk, def, mv)
	base := (power*atkStat*float64(2*atk.Level/5+2))/defStat/50.0 + 2.0
	mult := computeDamageMultiplier(cat, field, atk, def, mv, defSide, eff, crit)

	roll := float64(85+rng.Intn(16)) / 100.0
	dmg = int(math.Floor(base * mult * roll))
	if dmg < 1 {
		dmg = 1
	}
	return dmg, eff, crit
}

func computeAttackDefenseStats(cat *gamedata.Catalog, atk, def *Combatant, mv gamedata.Move, crit bool) (float64, float64) {
	atkBase := float64(atk.Atk)
	atkStage := atk.Stages.Atk
	defBase := float64(def.Def)
	defStage := def.Stages.Def
	if mv.Category == "special" {
		atkBase = float64(atk.SpAtk)
		atkStage = atk.Stages.SpAtk
		defBase = float64(def.SpDef)
		defStage = def.Stages.SpDef
	}
	if mv.Effect == "EFFECT_PSYSHOCK" {
		defBase = float64(def.Def)
		defStage = def.Stages.Def
	}
	atkAb := atk.EffectiveAbility()
	defAb := effectiveDefAbility(atk, def)
	if atkAb == "ABILITY_UNAWARE" {
		defStage = 0
	}
	if defAb == "ABILITY_UNAWARE" {
		atkStage = 0
	}
	// Critical hits ignore ONLY unfavorable stat stages, keeping all ability & held-item modifiers intact.
	if crit {
		if atkStage < 0 {
			atkStage = 0
		}
		if defStage > 0 {
			defStage = 0
		}
	}
	atkStat := atkBase * StageMultiplier(atkStage)
	defStat := defBase * StageMultiplier(defStage)
	if defStat < 1 {
		defStat = 1
	}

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
	if cat != nil && def.HeldItemID != "" && mv.Category == "special" && mv.Effect != "EFFECT_PSYSHOCK" {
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
	return atkStat, defStat
}

func sheerForceApplies(mv gamedata.Move) bool {
	if mv.Power <= 0 || mv.AdditionalEffect == "" || mv.AdditionalChance <= 0 {
		return false
	}
	if mv.AdditionalEffect == "MOVE_EFFECT_RECHARGE" {
		return false
	}
	if mv.AdditionalSelf {
		eff := mv.AdditionalEffect
		if strings.Contains(eff, "MINUS") || strings.Contains(eff, "DOWN") ||
			strings.Contains(eff, "RECOIL") || strings.Contains(eff, "RECHARGE") ||
			strings.Contains(eff, "THRASH") || strings.Contains(eff, "CONFUSION") {
			return false
		}
	}
	return true
}

func computeEffectivePower(cat *gamedata.Catalog, atk, def *Combatant, mv gamedata.Move) float64 {
	return computeEffectivePowerWithField(cat, nil, atk, def, mv)
}

func computeEffectivePowerWithField(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, mv gamedata.Move) float64 {
	power := float64(mv.Power)
	atkAb := atk.EffectiveAbility()
	if atkAb == "ABILITY_TECHNICIAN" && mv.Power <= 60 {
		power *= 1.5
	}
	if atkAb == "ABILITY_SHEER_FORCE" && sheerForceApplies(mv) {
		power *= 1.3
	}
	if atkAb == "ABILITY_TOUGH_CLAWS" && mv.MakesContact {
		power *= 1.3
	}
	if atkAb == "ABILITY_FLASH_FIRE" && atk.FlashFireBoost && mv.Type == "TYPE_FIRE" {
		power *= 1.5
	}
	if mv.Effect == "EFFECT_SOLAR_BEAM" && field != nil && (field.Weather == "rain" || field.Weather == "sand" || field.Weather == "hail") {
		power *= 0.5
	}
	if mv.Effect == "EFFECT_KNOCK_OFF" && CanKnockOffItem(cat, def) {
		power *= 1.5
	}
	if def != nil && def.SemiInvulnState != "" {
		if _, dbl := canHitSemiInvuln(atk, def, mv, resolveMoveID(cat, mv)); dbl {
			power *= 2.0
		}
	}
	if atk.HP*3 <= atk.MaxHP {
		if (atkAb == "ABILITY_BLAZE" && mv.Type == "TYPE_FIRE") ||
			(atkAb == "ABILITY_TORRENT" && mv.Type == "TYPE_WATER") ||
			(atkAb == "ABILITY_OVERGROW" && mv.Type == "TYPE_GRASS") ||
			(atkAb == "ABILITY_SWARM" && mv.Type == "TYPE_BUG") {
			power *= 1.5
		}
	}
	return power
}

func computeDamageMultiplier(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, mv gamedata.Move, defSide string, eff float64, crit bool) float64 {
	atkAb := atk.EffectiveAbility()
	defAb := effectiveDefAbility(atk, def)
	rawDefAb := def.EffectiveAbility()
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
			} else if it.HoldEffect == "HOLD_EFFECT_TYPE_POWER" && it.HoldType != "" && it.HoldEffectParam > 0 {
				if mv.Type == it.HoldType {
					mult *= 1.0 + float64(it.HoldEffectParam)/100.0
				}
			} else if it.HoldEffect == "HOLD_EFFECT_PLATE" && it.HoldType != "" {
				if mv.Type == it.HoldType {
					boost := it.HoldEffectParam
					if boost <= 0 {
						boost = 20
					}
					mult *= 1.0 + float64(boost)/100.0
				}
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
	if defAb == "ABILITY_DRY_SKIN" && mv.Type == "TYPE_FIRE" {
		mult *= 1.25
	}
	if eff >= 2.0 && (defAb == "ABILITY_FILTER" || defAb == "ABILITY_SOLID_ROCK" || rawDefAb == "ABILITY_PRISM_ARMOR") {
		mult *= 0.75
	}
	return mult * FieldDamageModifier(field, atk, def, mv, defSide, crit)
}
