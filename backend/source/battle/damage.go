package battle

import (
	"math"
	"math/rand"
	"strings"

	"github.com/F4nk1/pokemno/backend/source/gamedata"
)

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
		return -1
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

	atkStat, defStat := computeAttackDefenseStats(cat, atk, def, mv)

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

	power := computeEffectivePower(atk, def, mv)
	base := (power*atkStat*float64(2*atk.Level/5+2))/defStat/50.0 + 2.0
	mult := computeDamageMultiplier(cat, field, atk, def, mv, defSide, eff, crit)

	roll := float64(85+rng.Intn(16)) / 100.0
	dmg = int(math.Floor(base * mult * roll))
	if dmg < 1 {
		dmg = 1
	}
	return dmg, eff, crit
}

func computeAttackDefenseStats(cat *gamedata.Catalog, atk, def *Combatant, mv gamedata.Move) (float64, float64) {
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
	return atkStat, defStat
}

func computeEffectivePower(atk, def *Combatant, mv gamedata.Move) float64 {
	power := float64(mv.Power)
	atkAb := atk.EffectiveAbility()
	if atkAb == "ABILITY_TECHNICIAN" && mv.Power <= 60 {
		power *= 1.5
	}
	if atkAb == "ABILITY_SHEER_FORCE" && mv.AdditionalChance > 0 {
		power *= 1.3
	}
	if mv.Effect == "EFFECT_KNOCK_OFF" && def.HeldItemID != "" {
		power *= 1.5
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
	defAb := def.EffectiveAbility()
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
	return mult * FieldDamageModifier(field, atk, def, mv, defSide, crit)
}
