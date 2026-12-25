package battle

import (
	"fmt"
	"math"
	"math/rand"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

const (
	AITierWild  = 0
	AITierBasic = 1
	AITierSmart = 2
)

var smartTrainerMarkers = []string{
	"SIDNEY",
	"PHOEBE",
	"GLACIA",
	"DRAKE",
	"WALLACE",
	"MAY_",
	"BRENDAN_",
	"WALLY_",
	"MAXIE",
	"ARCHIE",
	"SHELLY",
	"TABITHA",
	"MATT",
}

// ResolveTrainerAITier classifies trainers into Wild (0), Basic route trainers (1),
// or Smart tactical trainers (2: Gym Leaders, Elite Four, Champion, Rival, Wally, Team Admins/Leaders).
func ResolveTrainerAITier(tr *gamedata.TrainerDef) int {
	if tr == nil {
		return AITierWild
	}
	if tr.IsGymLeader || tr.BadgeOrder > 0 {
		return AITierSmart
	}
	id := strings.ToUpper(tr.TrainerID)
	for _, marker := range smartTrainerMarkers {
		if strings.Contains(id, marker) {
			return AITierSmart
		}
	}
	return AITierBasic
}

// ChooseAIMove selects a tactical move for wild/trainer opponents (backwards-compatible wrapper).
func ChooseAIMove(cat *gamedata.Catalog, ai, target *Combatant, isTrainer bool, rng *rand.Rand) int {
	tier := AITierWild
	if isTrainer {
		tier = AITierBasic
	}
	return ChooseAIMoveWithContext(cat, nil, ai, target, tier, 0, rng)
}

// EstimateMoveDamage computes deterministic minimum-roll expected damage (no RNG, no state mutation)
// for AI move scoring and KO detection.
func EstimateMoveDamage(cat *gamedata.Catalog, field *BattleField, atk, def *Combatant, mv gamedata.Move, defSide string) (estDmg int, eff float64) {
	if cat == nil || atk == nil || def == nil {
		return 0, 1.0
	}
	mvID := resolveMoveID(cat, mv)
	if def.SemiInvulnState != "" {
		if okHit, _ := canHitSemiInvuln(atk, def, mv, mvID); !okHit {
			return 0, 0
		}
	}
	eff = 1.0
	if mv.Type != "TYPE_MYSTERY" {
		eff = cat.TypeEffectiveness(mv.Type, def.EffectiveTypes())
	}
	if eff == 0 || isAbilityImmuneForAttack(atk, def, mv) || isGroundImmuneByItem(cat, def, mv) {
		return 0, 0
	}
	if mv.Effect == "EFFECT_LEVEL_DAMAGE" {
		return atk.Level, eff
	}
	if mv.Effect == "EFFECT_FIXED_HP_DAMAGE" && mv.FixedDamage > 0 {
		return mv.FixedDamage, eff
	}
	if mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" && mv.Power > 0 {
		return mv.Power, eff
	}
	if mv.Effect == "EFFECT_OHKO" {
		if effectiveDefAbility(atk, def) == "ABILITY_STURDY" || atk.Level < def.Level || (mv.Type == "TYPE_ICE" && hasType(def, "TYPE_ICE")) {
			return 0, 0
		}
		return def.HP / 3, eff
	}
	if mv.Power <= 0 {
		return 0, eff
	}
	if effectiveDefAbility(atk, def) == "ABILITY_WONDER_GUARD" && eff < 2.0 && mv.Type != "TYPE_MYSTERY" {
		return 0, 0
	}

	atkStat, defStat := computeAttackDefenseStats(cat, atk, def, mv, false)
	power := computeEffectivePowerWithField(cat, field, atk, def, mv)
	base := (power*atkStat*float64(2*atk.Level/5+2))/defStat/50.0 + 2.0
	mult := computeDamageMultiplier(cat, field, atk, def, mv, defSide, eff, false)
	perHit := int(math.Floor(base * mult * 0.85))
	if perHit < 1 {
		perHit = 1
	}

	hits := 1
	if mv.StrikeCount >= 2 {
		hits = mv.StrikeCount
	} else if mv.Effect == "EFFECT_DOUBLE_HIT" {
		hits = 2
	} else if mv.Effect == "EFFECT_MULTI_HIT" || mv.MultiHit {
		if atk.EffectiveAbility() == "ABILITY_SKILL_LINK" {
			hits = 5
		} else {
			hits = 3
		}
	}
	return perHit * hits, eff
}

func isStatusMoveBlocked(cat *gamedata.Catalog, field *BattleField, ai, target *Combatant, mv gamedata.Move, mvID string) bool {
	if target == nil {
		return false
	}
	if mv.Category == "status" && ai.EffectiveAbility() == "ABILITY_PRANKSTER" && targetsOpponent(mv) && hasType(target, "TYPE_DARK") {
		return true
	}
	if targetsOpponent(mv) && isPowderMove(mv) && (hasType(target, "TYPE_GRASS") || effectiveDefAbility(ai, target) == "ABILITY_OVERCOAT" || hasHoldEffect(cat, target, "HOLD_EFFECT_SAFETY_GOGGLES")) {
		return true
	}
	subBlocks := target.SubstituteHP > 0 && !bypassesSubstitute(ai, mvID)

	checkToken := func(tok string) bool {
		if target.Status != "none" || subBlocks {
			return true
		}
		switch tok {
		case "MOVE_EFFECT_BURN":
			return hasType(target, "TYPE_FIRE")
		case "MOVE_EFFECT_PARALYSIS":
			return hasType(target, "TYPE_ELECTRIC") || (mv.Type == "TYPE_ELECTRIC" && hasType(target, "TYPE_GROUND"))
		case "MOVE_EFFECT_POISON", "MOVE_EFFECT_TOXIC":
			return hasType(target, "TYPE_POISON") || hasType(target, "TYPE_STEEL")
		case "MOVE_EFFECT_SLEEP":
			ab := target.EffectiveAbility()
			if ab == "ABILITY_INSOMNIA" || ab == "ABILITY_VITAL_SPIRIT" {
				return true
			}
			if field != nil && (field.Terrain == "electric" || field.Terrain == "misty") && isGrounded(target) {
				return true
			}
		case "MOVE_EFFECT_FREEZE", "MOVE_EFFECT_FREEZE_OR_FROSTBITE":
			return hasType(target, "TYPE_ICE")
		}
		return false
	}

	switch mv.Effect {
	case "EFFECT_NON_VOLATILE_STATUS":
		return checkToken(mv.StatusEffect)
	case "EFFECT_YAWN":
		return target.YawnTurns > 0 || checkToken("MOVE_EFFECT_SLEEP")
	case "EFFECT_LEECH_SEED":
		return subBlocks || hasType(target, "TYPE_GRASS") || target.LeechSeeded
	case "EFFECT_CONFUSE", "EFFECT_SWAGGER", "EFFECT_FLATTER":
		return subBlocks || target.ConfusionTurns > 0 || target.EffectiveAbility() == "ABILITY_OWN_TEMPO"
	case "EFFECT_ATTACK_DOWN", "EFFECT_ATTACK_DOWN_2",
		"EFFECT_DEFENSE_DOWN", "EFFECT_DEFENSE_DOWN_2",
		"EFFECT_SPEED_DOWN", "EFFECT_SPEED_DOWN_2",
		"EFFECT_SPECIAL_ATTACK_DOWN", "EFFECT_SPECIAL_ATTACK_DOWN_2",
		"EFFECT_SPECIAL_DEFENSE_DOWN", "EFFECT_SPECIAL_DEFENSE_DOWN_2",
		"EFFECT_ACCURACY_DOWN":
		ab := effectiveDefAbility(ai, target)
		return subBlocks || ab == "ABILITY_CLEAR_BODY" || ab == "ABILITY_WHITE_SMOKE" || ab == "ABILITY_FULL_METAL_BODY"
	}
	if mv.Category == "status" && mv.StatusEffect != "" {
		return checkToken(mv.StatusEffect)
	}
	return false
}

func isRedundantMove(field *BattleField, ai, target *Combatant, mv gamedata.Move, mvID string) bool {
	switch mv.Effect {
	case "EFFECT_PROTECT":
		return ai.ProtectStreak > 0
	case "EFFECT_SUBSTITUTE":
		return ai.SubstituteHP > 0 || ai.HP <= ai.MaxHP/4
	case "EFFECT_TAUNT":
		return target == nil || target.TauntTurns > 0 || (target.SubstituteHP > 0 && !bypassesSubstitute(ai, mvID))
	case "EFFECT_ENCORE":
		return target == nil || target.EncoreTurns > 0 || target.LastUsedMoveID == ""
	case "EFFECT_STEALTH_ROCK":
		return field != nil && field.PlayerSide.StealthRock
	case "EFFECT_SPIKES":
		return field != nil && field.PlayerSide.Spikes >= 3
	case "EFFECT_TOXIC_SPIKES":
		return field != nil && field.PlayerSide.ToxicSpikes >= 2
	case "EFFECT_STICKY_WEB":
		return field != nil && field.PlayerSide.StickyWeb
	case "EFFECT_REFLECT":
		return field != nil && field.OpponentSide.ReflectTurns > 0
	case "EFFECT_LIGHT_SCREEN":
		return field != nil && field.OpponentSide.LightScreenTurns > 0
	case "EFFECT_AURORA_VEIL":
		return field == nil || field.Weather != "hail" || field.OpponentSide.AuroraVeilTurns > 0
	case "EFFECT_TAILWIND":
		return field != nil && field.OpponentSide.TailwindTurns > 0
	case "EFFECT_WISH":
		return field != nil && field.OpponentSide.WishTurns > 0
	}
	return false
}

func isSetupMove(mv gamedata.Move) (ok bool, relevantStage func(*Combatant) int) {
	switch mv.Effect {
	case "EFFECT_ATTACK_UP", "EFFECT_ATTACK_UP_2":
		return true, func(c *Combatant) int { return c.Stages.Atk }
	case "EFFECT_SPECIAL_ATTACK_UP", "EFFECT_SPECIAL_ATTACK_UP_2":
		return true, func(c *Combatant) int { return c.Stages.SpAtk }
	case "EFFECT_BULK_UP":
		return true, func(c *Combatant) int { return min(c.Stages.Atk, c.Stages.Def) }
	case "EFFECT_CALM_MIND":
		return true, func(c *Combatant) int { return min(c.Stages.SpAtk, c.Stages.SpDef) }
	case "EFFECT_DRAGON_DANCE":
		return true, func(c *Combatant) int { return min(c.Stages.Atk, c.Stages.Spd) }
	case "EFFECT_QUIVER_DANCE":
		return true, func(c *Combatant) int { return min(c.Stages.SpAtk, c.Stages.Spd) }
	case "EFFECT_SHELL_SMASH", "EFFECT_GROWTH", "EFFECT_ATTACK_SPATK_UP":
		return true, func(c *Combatant) int { return max(c.Stages.Atk, c.Stages.SpAtk) }
	case "EFFECT_COSMIC_POWER":
		return true, func(c *Combatant) int { return min(c.Stages.Def, c.Stages.SpDef) }
	case "EFFECT_SPEED_UP", "EFFECT_SPEED_UP_2":
		return true, func(c *Combatant) int { return c.Stages.Spd }
	case "EFFECT_DEFENSE_UP", "EFFECT_DEFENSE_UP_2", "EFFECT_DEFENSE_CURL":
		return true, func(c *Combatant) int { return c.Stages.Def }
	case "EFFECT_SPECIAL_DEFENSE_UP", "EFFECT_SPECIAL_DEFENSE_UP_2":
		return true, func(c *Combatant) int { return c.Stages.SpDef }
	default:
		return false, nil
	}
}

func targetThreatScore(cat *gamedata.Catalog, target, mon *Combatant) float64 {
	if cat == nil || target == nil || mon == nil {
		return 0
	}
	bestEff := 0.0
	for _, t := range target.EffectiveTypes() {
		dummy := gamedata.Move{Type: t, Power: 80, Category: "physical"}
		if isAbilityImmuneForAttack(target, mon, dummy) || isGroundImmuneByItem(cat, mon, dummy) {
			continue
		}
		eff := cat.TypeEffectiveness(t, mon.EffectiveTypes())
		if eff > bestEff {
			bestEff = eff
		}
	}
	return bestEff
}

// ChooseAIMoveWithContext selects the best move slot for an AI combatant based on AITier,
// full battlefield state, immunities, deterministic KO estimation, setup/healing discipline, and bench size.
func ChooseAIMoveWithContext(cat *gamedata.Catalog, field *BattleField, ai, target *Combatant, tier int, benchAlive int, rng *rand.Rand) int {
	if ai == nil || len(ai.Moves) == 0 {
		return -1
	}
	if ai.ChargingMoveID != "" {
		for i, ms := range ai.Moves {
			if ms.MoveID == ai.ChargingMoveID {
				return i
			}
		}
	}
	if ai.EncoreTurns > 0 && ai.EncoreMoveID != "" {
		for i, ms := range ai.Moves {
			if ms.MoveID == ai.EncoreMoveID && ms.PP > 0 {
				return i
			}
		}
	}
	if ai.HasChoiceItem(cat) && ai.LockedMoveID != "" {
		for i, ms := range ai.Moves {
			if ms.MoveID == ai.LockedMoveID && ms.PP > 0 {
				return i
			}
		}
		return -1
	}

	usable := make([]int, 0, len(ai.Moves))
	taunted := ai.TauntTurns > 0 || hasHoldEffect(cat, ai, "HOLD_EFFECT_ASSAULT_VEST")
	for i, ms := range ai.Moves {
		if ms.PP <= 0 {
			continue
		}
		if taunted && cat != nil && cat.Moves[ms.MoveID].Category == "status" {
			continue
		}
		usable = append(usable, i)
	}
	if len(usable) == 0 {
		// If Taunt/AV filtered out all moves, allow Struggle (-1).
		return -1
	}
	if tier <= AITierWild || len(usable) == 1 {
		return usable[rng.Intn(len(usable))]
	}

	// Pre-scan whether any non-selfDestruct move guarantees a KO.
	otherMoveCanKO := false
	for _, idx := range usable {
		mv := cat.Moves[ai.Moves[idx].MoveID]
		if mv.SelfDestruct || mv.Effect == "EFFECT_EXPLOSION" {
			continue
		}
		if est, _ := EstimateMoveDamage(cat, field, ai, target, mv, "player"); est >= target.HP && target.HP > 0 {
			otherMoveCanKO = true
			break
		}
	}

	aiSpd := int(float64(ai.EffectiveSpeed(cat)) * FieldSpeedModifier(field, ai, "opponent"))
	tgtSpd := 0
	if target != nil {
		tgtSpd = int(float64(target.EffectiveSpeed(cat)) * FieldSpeedModifier(field, target, "player"))
	}
	aiFaster := aiSpd > tgtSpd
	if field != nil && field.TrickRoomTurns > 0 {
		aiFaster = aiSpd < tgtSpd
	}
	threatEff := targetThreatScore(cat, target, ai)
	targetLethalThreat := threatEff >= 2.0 && ai.HP*100 < ai.MaxHP*75

	playerBenchAlive := 0
	if field != nil {
		for _, pm := range field.PlayerParty {
			if pm != nil && pm.HP > 0 && pm != target {
				playerBenchAlive++
			}
		}
	}

	bestIdx := usable[0]
	bestScore := -1e9
	for _, idx := range usable {
		mv := cat.Moves[ai.Moves[idx].MoveID]
		mvID := resolveMoveID(cat, mv)
		score := 10.0

		isDamaging := mv.Power > 0 || mv.Effect == "EFFECT_LEVEL_DAMAGE" || mv.Effect == "EFFECT_FIXED_HP_DAMAGE" || mv.Effect == "EFFECT_FIXED_DAMAGE_ARG" || mv.Effect == "EFFECT_OHKO"
		if isDamaging {
			estDmg, eff := EstimateMoveDamage(cat, field, ai, target, mv, "player")
			if estDmg <= 0 || eff == 0 {
				score = -100.0
			} else if tier == AITierBasic {
				stab := 1.0
				if hasType(ai, mv.Type) {
					stab = 1.5
				}
				score = float64(mv.Power)*eff*stab + float64(rng.Intn(8))
				if mv.Power <= 0 {
					score = float64(estDmg)
				}
				if estDmg >= target.HP {
					score += 60.0
				}
				if mv.Priority > 0 && target.HP*3 <= target.MaxHP {
					score += 35.0
				}
			} else {
				// AITierSmart: deterministic expected damage & guaranteed KO prioritization.
				dmgPct := (float64(estDmg) / float64(max(1, target.HP))) * 100.0
				accFactor := 1.0
				if mv.Accuracy > 0 && mv.Accuracy < 100 && ai.EffectiveAbility() != "ABILITY_NO_GUARD" && target.EffectiveAbility() != "ABILITY_NO_GUARD" {
					accFactor = 0.75 + 0.25*(float64(mv.Accuracy)/100.0)
				}
				if estDmg >= target.HP {
					score = 180.0 + min(40.0, dmgPct*0.1)*accFactor
					if mv.Priority > 0 {
						score += 45.0
					} else if aiFaster {
						score += 40.0
					}
					if mv.Accuracy == 0 || mv.Accuracy >= 100 {
						score += 10.0
					}
				} else {
					score = min(98.0, dmgPct) * accFactor
					if mv.Priority > 0 && !aiFaster && ai.HP*3 <= ai.MaxHP {
						score += 20.0
					}
					if mv.Effect == "EFFECT_HIT_ESCAPE" && benchAlive > 0 && threatEff >= 2.0 {
						score += 28.0
					}
				}
				if mv.SelfDestruct || mv.Effect == "EFFECT_EXPLOSION" {
					if ai.HP*3 <= ai.MaxHP && benchAlive > 0 && !otherMoveCanKO {
						score += 15.0
					} else {
						score = -80.0
					}
				}
				score += float64(rng.Intn(3))
			}
		} else {
			// Status / utility move scoring.
			if isRedundantMove(field, ai, target, mv, mvID) {
				score = -50.0
			} else if isStatusMoveBlocked(cat, field, ai, target, mv, mvID) {
				score = -50.0
			} else {
				switch mv.Effect {
				case "EFFECT_RESTORE_HP", "EFFECT_SOFTBOILED", "EFFECT_ROOST", "EFFECT_WISH", "EFFECT_REST":
					if ai.HP*100 >= ai.MaxHP*75 {
						score = -30.0
					} else if ai.HP*2 < ai.MaxHP {
						score = 105.0
					} else {
						score = 35.0
					}
				case "EFFECT_MORNING_SUN", "EFFECT_SYNTHESIS", "EFFECT_MOONLIGHT":
					if ai.HP*100 >= ai.MaxHP*75 {
						score = -30.0
					} else if ai.HP*2 < ai.MaxHP {
						if field != nil && (field.Weather == "rain" || field.Weather == "sand" || field.Weather == "hail") {
							score = 45.0
						} else {
							score = 105.0
						}
					} else {
						score = 30.0
					}
				case "EFFECT_STEALTH_ROCK", "EFFECT_SPIKES", "EFFECT_TOXIC_SPIKES", "EFFECT_STICKY_WEB":
					if tier == AITierSmart && (playerBenchAlive > 0 || ai.HP*100 >= ai.MaxHP*65) {
						score = 78.0
					} else {
						score = 25.0
					}
				case "EFFECT_REFLECT", "EFFECT_LIGHT_SCREEN", "EFFECT_AURORA_VEIL":
					if tier == AITierSmart && ai.HP*2 >= ai.MaxHP {
						score = 72.0
					} else {
						score = 25.0
					}
				case "EFFECT_SUBSTITUTE":
					if tier == AITierSmart && ai.HP*100 >= ai.MaxHP*60 && aiFaster {
						score = 65.0
					} else {
						score = 20.0
					}
				case "EFFECT_HEAL_BELL":
					if ai.Status != "none" {
						score = 80.0
					} else {
						score = -30.0
					}
				default:
					if isSetup, stageFn := isSetupMove(mv); isSetup {
						if tier == AITierSmart {
							if ai.HP*100 >= ai.MaxHP*60 && stageFn(ai) < 2 && !targetLethalThreat && !otherMoveCanKO {
								score = 88.0
							} else {
								score = -20.0
							}
						} else {
							if ai.HP*2 >= ai.MaxHP && stageFn(ai) < 1 {
								score = 45.0
							} else {
								score = 5.0
							}
						}
					} else if mv.Effect == "EFFECT_NON_VOLATILE_STATUS" || mv.Effect == "EFFECT_YAWN" || mv.StatusEffect != "" {
						score = 62.0
					} else {
						score = 22.0
					}
				}
				score += float64(rng.Intn(3))
			}
		}

		if score > bestScore {
			bestScore = score
			bestIdx = idx
		}
	}
	return bestIdx
}

// IsTrappedByOpponent reports whether mon is prevented from voluntarily switching out
// by the opponent's Arena Trap, Shadow Tag, or Magnet Pull.
func IsTrappedByOpponent(mon, opp *Combatant) bool {
	if mon == nil || opp == nil || opp.HP <= 0 {
		return false
	}
	if hasType(mon, "TYPE_GHOST") {
		return false
	}
	switch opp.EffectiveAbility() {
	case "ABILITY_SHADOW_TAG":
		return mon.EffectiveAbility() != "ABILITY_SHADOW_TAG"
	case "ABILITY_ARENA_TRAP":
		return isGrounded(mon)
	case "ABILITY_MAGNET_PULL":
		return hasType(mon, "TYPE_STEEL")
	}
	return false
}

// MatchupScore evaluates how favorable mon is against target based on offensive damage/KO potential,
// defensive type/ability resistances & immunities, remaining HP, and speed.
func MatchupScore(cat *gamedata.Catalog, field *BattleField, mon, target *Combatant) float64 {
	if cat == nil || mon == nil || mon.HP <= 0 || target == nil {
		return -999.0
	}
	score := 0.0

	// 1. Offensive potential across mon's available moves.
	bestDmg := 0
	bestEff := 0.0
	hasUsableAttack := false
	for _, ms := range mon.Moves {
		if ms.PP <= 0 {
			continue
		}
		mv := cat.Moves[ms.MoveID]
		if mv.Power <= 0 && mv.Effect != "EFFECT_FIXED_HP_DAMAGE" && mv.Effect != "EFFECT_LEVEL_DAMAGE" {
			continue
		}
		dmg, eff := EstimateMoveDamage(cat, field, mon, target, mv, "player")
		if dmg > 0 && eff > 0 {
			hasUsableAttack = true
		}
		if dmg > bestDmg {
			bestDmg = dmg
		}
		if eff > bestEff {
			bestEff = eff
		}
	}
	if !hasUsableAttack {
		score -= 40.0
	} else {
		dmgPct := min(100.0, (float64(bestDmg)/float64(max(1, target.HP)))*100.0)
		score += dmgPct * 0.75
		if bestDmg >= target.HP && target.HP > 0 {
			score += 40.0
		}
		if bestEff >= 2.0 {
			score += 22.0
		} else if bestEff < 1.0 {
			score -= 15.0
		}
	}

	// 2. Defensive matchup against target's STAB types.
	for _, t := range target.EffectiveTypes() {
		dummy := gamedata.Move{Type: t, Power: 80, Category: "physical"}
		if isAbilityImmuneForAttack(target, mon, dummy) || isGroundImmuneByItem(cat, mon, dummy) {
			score += 35.0
			continue
		}
		eff := cat.TypeEffectiveness(t, mon.EffectiveTypes())
		switch {
		case eff == 0:
			score += 35.0
		case eff >= 4.0:
			score -= 70.0
		case eff >= 2.0:
			score -= 45.0
		case eff <= 0.5:
			score += 20.0
		}
	}

	// 3. Low HP penalty & speed bonus.
	if mon.HP*5 < mon.MaxHP {
		score -= 45.0
	}
	if mon.EffectiveSpeed(cat) > target.EffectiveSpeed(cat) {
		score += 8.0
	}
	return score
}

// ChooseAITacticalSwitch decides whether an AITierSmart trainer should voluntarily switch out
// before attacking (strictly capped by switchStreak < 2 and respecting traps/charging/recharge).
func ChooseAITacticalSwitch(
	cat *gamedata.Catalog,
	field *BattleField,
	party []*Combatant,
	activeIdx int,
	target *Combatant,
	tier int,
	switchStreak int,
) int {
	if tier < AITierSmart || switchStreak >= 2 || target == nil || target.HP <= 0 {
		return -1
	}
	if activeIdx < 0 || activeIdx >= len(party) || party[activeIdx] == nil || party[activeIdx].HP <= 0 {
		return -1
	}
	active := party[activeIdx]
	if active.ChargingMoveID != "" || active.MustRecharge || IsTrappedByOpponent(active, target) {
		return -1
	}

	bestBenchIdx := -1
	bestBenchScore := -1e9
	for i, c := range party {
		if i == activeIdx || c == nil || c.HP <= 0 {
			continue
		}
		sc := MatchupScore(cat, field, c, target)
		if sc > bestBenchScore {
			bestBenchScore = sc
			bestBenchIdx = i
		}
	}
	if bestBenchIdx < 0 {
		return -1
	}

	// Case 1: Choice-locked into a move that target is completely immune to!
	if active.HasChoiceItem(cat) && active.LockedMoveID != "" && cat != nil {
		lockedMv := cat.Moves[active.LockedMoveID]
		est, eff := EstimateMoveDamage(cat, field, active, target, lockedMv, "player")
		if (lockedMv.Power > 0 && (est <= 0 || eff == 0)) || (lockedMv.Power <= 0 && isStatusMoveBlocked(cat, field, active, target, lockedMv, active.LockedMoveID)) {
			if bestBenchScore > -20.0 {
				return bestBenchIdx
			}
		}
	}

	// Case 2: Unfavorable matchup (no KO, no effective attack, threatened super-effectively) with a clearly better bench candidate.
	activeCanKO := false
	activeHasGoodAttack := false
	for _, ms := range active.Moves {
		if ms.PP <= 0 {
			continue
		}
		mv := cat.Moves[ms.MoveID]
		est, eff := EstimateMoveDamage(cat, field, active, target, mv, "player")
		if est >= target.HP && target.HP > 0 {
			activeCanKO = true
		}
		if eff >= 1.0 && est > 0 {
			activeHasGoodAttack = true
		}
	}
	if activeCanKO {
		return -1
	}
	threat := targetThreatScore(cat, target, active)
	currentScore := MatchupScore(cat, field, active, target)
	if (!activeHasGoodAttack || threat >= 2.0) && bestBenchScore >= currentScore+45.0 {
		return bestBenchIdx
	}
	return -1
}

// ChooseBestTrainerSwitchAfterKO selects the next trainer Pokémon after a KO (or pivot).
// Smart trainers pick the alive teammate with the highest MatchupScore; basic trainers pick sequentially.
func ChooseBestTrainerSwitchAfterKO(cat *gamedata.Catalog, field *BattleField, party []*Combatant, excludeIdx int, target *Combatant, tier int) int {
	bestIdx := -1
	bestScore := -1e9
	for i, c := range party {
		if i == excludeIdx || c == nil || c.HP <= 0 {
			continue
		}
		if tier < AITierSmart {
			return i
		}
		sc := MatchupScore(cat, field, c, target)
		if sc > bestScore {
			bestScore = sc
			bestIdx = i
		}
	}
	return bestIdx
}

// TryTrainerHealItem checks whether a trainer AI should spend its next healing item this turn.
func TryTrainerHealItem(cat *gamedata.Catalog, trainerName string, items []string, itemsUsed int, active *Combatant) (Event, bool) {
	if itemsUsed >= len(items) || active == nil || active.HP <= 0 || active.HP*4 > active.MaxHP {
		return Event{}, false
	}
	itemID := items[itemsUsed]
	it, ok := cat.Items[itemID]
	if !ok || !it.UsableInBattle || it.IsBall {
		return Event{}, false
	}
	newHP, newSt, verb, can := ApplyMedicineEffect(it, active.HP, active.MaxHP, active.Status)
	if !can {
		return Event{}, false
	}
	active.HP = newHP
	active.Status = newSt
	return Event{
		Kind:    "heal",
		Side:    "opponent",
		HPAfter: active.HP,
		Text:    fmt.Sprintf("¡%s usó %s! %s %s.", trainerName, it.Name, active.EffectiveName(), verb),
	}, true
}
