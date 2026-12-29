// PBH Ref: src/battle_ai_switch.c, include/battle_ai_switch.h
package ai

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// ShouldSwitchScenario enumera los 31 escenarios de cambio inteligente de PBH (include/battle_ai_switch.h).
type ShouldSwitchScenario uint8

const (
	ShouldSwitchWonderGuard ShouldSwitchScenario = iota
	ShouldSwitchAbsorbsMove
	ShouldSwitchTrapper
	ShouldSwitchFreeTurn
	ShouldSwitchTruant
	ShouldSwitchAllMovesBad
	ShouldSwitchPerishSong
	ShouldSwitchYawn
	ShouldSwitchBadlyPoisoned
	ShouldSwitchBadlyPoisonedStatsRaised
	ShouldSwitchCursed
	ShouldSwitchCursedStatsRaised
	ShouldSwitchNightmare
	ShouldSwitchNightmareStatsRaised
	ShouldSwitchSeeded
	ShouldSwitchSeededStatsRaised
	ShouldSwitchInfatuation
	ShouldSwitchHasBadOdds
	ShouldSwitchNaturalCureStrong
	ShouldSwitchNaturalCureStrongStatsRaised
	ShouldSwitchNaturalCureWeak
	ShouldSwitchNaturalCureWeakStatsRaised
	ShouldSwitchRegenerator
	ShouldSwitchRegeneratorStatsRaised
	ShouldSwitchEncoreStatus
	ShouldSwitchEncoreDamage
	ShouldSwitchChoiceLocked
	ShouldSwitchAttackingStatMinusTwo
	ShouldSwitchAttackingStatMinusThreePlus
	ShouldSwitchAllScoresBad
	ShouldSwitchDynFunc
)

// SwitchType clasifica la situación de relevo (PBH: enum SwitchType).
type SwitchType uint8

const (
	SwitchAfterKO SwitchType = iota
	SwitchMidBattleForced
	SwitchMidBattleOptional
)

type incomingHealInfo struct {
	healAmount        uint16
	wishCounter       uint8
	hasHealing        bool
	healBeforeHazards bool
	healAfterHazards  bool
	healEndOfTurn     bool
	curesStatus       bool
}

// GetSwitchChance devuelve el porcentaje configurado (0..100) para el escenario de cambio (PBH: GetSwitchChance).
func GetSwitchChance(cfg config.AIConfig, scenario ShouldSwitchScenario) int {
	switch scenario {
	case ShouldSwitchWonderGuard:
		return cfg.ShouldSwitchWonderGuardPercentage
	case ShouldSwitchAbsorbsMove:
		return cfg.ShouldSwitchAbsorbsMovePercentage
	case ShouldSwitchTrapper:
		return cfg.ShouldSwitchTrapperPercentage
	case ShouldSwitchFreeTurn:
		return cfg.ShouldSwitchFreeTurnPercentage
	case ShouldSwitchTruant:
		return cfg.ShouldSwitchTruantPercentage
	case ShouldSwitchAllMovesBad:
		return cfg.ShouldSwitchAllMovesBadPercentage
	case ShouldSwitchPerishSong:
		return cfg.ShouldSwitchPerishSongPercentage
	case ShouldSwitchYawn:
		return cfg.ShouldSwitchYawnPercentage
	case ShouldSwitchBadlyPoisoned:
		return cfg.ShouldSwitchBadlyPoisonedPercentage
	case ShouldSwitchBadlyPoisonedStatsRaised:
		return cfg.ShouldSwitchBadlyPoisonedStatsRaisedPercentage
	case ShouldSwitchCursed:
		return cfg.ShouldSwitchCursedPercentage
	case ShouldSwitchCursedStatsRaised:
		return cfg.ShouldSwitchCursedStatsRaisedPercentage
	case ShouldSwitchNightmare:
		return cfg.ShouldSwitchNightmarePercentage
	case ShouldSwitchNightmareStatsRaised:
		return cfg.ShouldSwitchNightmareStatsRaisedPercentage
	case ShouldSwitchSeeded:
		return cfg.ShouldSwitchSeededPercentage
	case ShouldSwitchSeededStatsRaised:
		return cfg.ShouldSwitchSeededStatsRaisedPercentage
	case ShouldSwitchInfatuation:
		return cfg.ShouldSwitchInfatuationPercentage
	case ShouldSwitchHasBadOdds:
		return cfg.ShouldSwitchHasBadOddsPercentage
	case ShouldSwitchNaturalCureStrong:
		return cfg.ShouldSwitchNaturalCureStrongPercentage
	case ShouldSwitchNaturalCureStrongStatsRaised:
		return cfg.ShouldSwitchNaturalCureStrongStatsRaisedPercentage
	case ShouldSwitchNaturalCureWeak:
		return cfg.ShouldSwitchNaturalCureWeakPercentage
	case ShouldSwitchNaturalCureWeakStatsRaised:
		return cfg.ShouldSwitchNaturalCureWeakStatsRaisedPercentage
	case ShouldSwitchRegenerator:
		return cfg.ShouldSwitchRegeneratorPercentage
	case ShouldSwitchRegeneratorStatsRaised:
		return cfg.ShouldSwitchRegeneratorStatsRaisedPercentage
	case ShouldSwitchEncoreStatus:
		return cfg.ShouldSwitchEncoreStatusPercentage
	case ShouldSwitchEncoreDamage:
		return cfg.ShouldSwitchEncoreDamagePercentage
	case ShouldSwitchChoiceLocked:
		return cfg.ShouldSwitchChoiceLockedPercentage
	case ShouldSwitchAttackingStatMinusTwo:
		return cfg.ShouldSwitchAttackingStatMinusTwoPercentage
	case ShouldSwitchAttackingStatMinusThreePlus:
		return cfg.ShouldSwitchAttackingStatMinusThreePlusPercentage
	case ShouldSwitchAllScoresBad:
		return cfg.ShouldSwitchAllScoresBadPercentage
	case ShouldSwitchDynFunc:
		return cfg.ShouldSwitchDynFuncPercentage
	default:
		return 100
	}
}

func countPartyInSide(s *state.BattleState, battler constants.BattlerID) int {
	party := s.GetBattlerParty(battler)
	if party == nil {
		return 0
	}
	first, last := GetAIPartyIndexes(s, battler)
	cnt := 0
	for i := first; i < last; i++ {
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone {
			cnt++
		}
	}
	return cnt
}

// IsAceMon indica si monPartyID está reservado como Pokémon As del entrenador (PBH: IsAceMon).
func IsAceMon(s *state.BattleState, battler constants.BattlerID, monPartyID int) bool {
	if s.ProtectStructs[battler].ForcedSwitch {
		return false
	}
	first, _ := GetAIPartyIndexes(s, battler)
	sideCount := countPartyInSide(s, battler)
	if sideCount == 0 {
		return false
	}
	lastIdx := first + sideCount - 1
	if IsAIFlagPresent(s, battler, constants.AIFlagAcePokemon) && monPartyID == lastIdx {
		return true
	}
	if IsAIFlagPresent(s, battler, constants.AIFlagDoubleAcePokemon) &&
		(monPartyID == lastIdx || (sideCount >= 2 && monPartyID == lastIdx-1)) {
		return true
	}
	return false
}

func areStatsRaised(s *state.BattleState, battler constants.BattlerID) bool {
	return int(CountPositiveStatStages(s, battler)) > s.AICfg.StayInStatsRaised
}

func setSwitchinAndSwitch(s *state.BattleState, battler constants.BattlerID, switchinID uint8) bool {
	s.Struct.AIMonToSwitchIntoID[battler] = switchinID
	return true
}

func canBattlerConsiderSwitch(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !s.IsBattlerAlive(battler) {
		return false
	}
	if s.BattleTypeFlags&constants.BattleTypeArena != 0 {
		return false
	}
	if !eng.CanBattlerSwitch(battler) {
		return false
	}
	return true
}

func aiDoesChoiceEffectBlockMove(eng *engine.Engine, battler constants.BattlerID, move constants.Move) bool {
	s := eng.S
	last := s.AILogic.LastUsedMove[battler]
	if last != constants.MoveNone && last != move &&
		((bag.IsHoldEffectChoice(s.AILogic.HoldEffects[battler]) && IsBattlerItemEnabled(eng, battler)) ||
			s.AILogic.Abilities[battler] == constants.AbilityGorillaTactics) {
		return true
	}
	return false
}

func canBattlerWin1v1(hitsToKOAI, hitsToKOPlayer uint32, aiFirst bool) bool {
	if hitsToKOAI == UnknownNoOfHits && hitsToKOPlayer != UnknownNoOfHits {
		return true
	}
	if hitsToKOPlayer == UnknownNoOfHits {
		return false
	}
	if aiFirst {
		return hitsToKOAI >= hitsToKOPlayer
	}
	return hitsToKOAI > hitsToKOPlayer
}

func getIncomingHealInfo(s *state.BattleState, battler constants.BattlerID) incomingHealInfo {
	var info incomingHealInfo
	if s.Struct.BattlerState[battler].StoredHealingWish || s.Struct.BattlerState[battler].StoredLunarDance {
		info.hasHealing = true
		info.healBeforeHazards = true
		info.curesStatus = true
	}
	if s.Struct.ZMove.HealReplacement != 0 {
		info.hasHealing = true
		info.healAfterHazards = true
	}
	if s.Struct.Wish[battler].Counter > 0 {
		info.hasHealing = true
		info.healEndOfTurn = true
		info.wishCounter = uint8(s.Struct.Wish[battler].Counter)
		var wishHeal uint32
		if s.BattleCfg.WishHPSource >= constants.Gen5 {
			party := s.GetBattlerParty(battler)
			if party != nil && int(s.Struct.Wish[battler].PartyID) < constants.PartySize {
				wishHeal = uint32(party[s.Struct.Wish[battler].PartyID].MaxHP) / 2
			}
		} else {
			wishHeal = uint32(s.BattleMons[battler].MaxHP) / 2
		}
		info.healAmount = uint16(wishHeal)
	}
	return info
}

func getSwitchinHazardsDamage(eng *engine.Engine, battler constants.BattlerID) uint32 {
	s := eng.S
	he := s.AILogic.HoldEffects[battler]
	ab := s.AILogic.Abilities[battler]
	if !eng.IsBattlerAffectedByHazards(battler, he, true) || ab == constants.AbilityMagicGuard {
		return 0
	}
	side := s.GetBattlerSide(battler)
	maxHP := uint32(s.BattleMons[battler].MaxHP)
	var total uint32
	for i := uint8(0); i < s.Struct.NumHazards[side]; i++ {
		switch s.Struct.HazardsQueue[side][i] {
		case constants.HazardsStealthRock:
			dmg := eng.GetStealthHazardDamage(constants.TypeSideHazardPointedStones, battler)
			if dmg > 0 {
				total += uint32(dmg)
			}
		case constants.HazardsSteelsurge:
			dmg := eng.GetStealthHazardDamage(constants.TypeSideHazardSharpSteel, battler)
			if dmg > 0 {
				total += uint32(dmg)
			}
		case constants.HazardsSpikes:
			if AIIsBattlerGrounded(eng, battler) {
				layers := s.SideTimers[side].SpikesAmount
				switch layers {
				case 1:
					total += max(1, maxHP/8)
				case 2:
					total += max(1, maxHP/6)
				default:
					if layers >= 3 {
						total += max(1, maxHP/4)
					}
				}
			}
		}
	}
	return total
}

func getBattlerTypeMatchup(eng *engine.Engine, opposing, battler constants.BattlerID) mathutil.UQ4_12 {
	best := mathutil.UQ4_12(0)
	for _, t := range eng.S.BattleMons[opposing].Types {
		if t == constants.TypeNone || t == constants.TypeMystery {
			continue
		}
		m := mathutil.UQ4_12One
		for _, dt := range eng.S.BattleMons[battler].Types {
			if dt != constants.TypeNone && dt != constants.TypeMystery {
				m = mathutil.UQ4_12Multiply(m, eng.GetTypeModifier(t, dt))
			}
		}
		if m > best {
			best = m
		}
	}
	return best
}

func initializeSwitchinCandidate(eng *engine.Engine, battler constants.BattlerID, mon *entity.Pokemon) {
	s := eng.S
	state.PokemonToBattleMon(s.Snap, mon, &s.BattleMons[battler])
	s.AIThinking.Saved[battler].Saved = true
	SetBattlerAIData(eng, battler, &s.AILogic)
	w := AIGetSwitchinWeather(eng, battler)
	fs := AIGetSwitchinFieldStatus(eng, battler)
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if b == battler || !s.IsBattlerAlive(b) {
			continue
		}
		CalcBattlerAIMovesData(eng, &s.AILogic, battler, b, w, fs)
		CalcBattlerAIMovesData(eng, &s.AILogic, b, battler, w, fs)
	}
	s.AIThinking.Saved[battler].Saved = false
}

// --- Escenarios individuales de ShouldSwitch ---

func shouldSwitchIfWonderGuard(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	opp := s.GetOppositeBattler(battler)
	if !s.IsBattlerAlive(opp) || s.AILogic.Abilities[opp] != constants.AbilityWonderGuard {
		return false
	}
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		mv := s.BattleMons[battler].Moves[i]
		if !IsMoveUnusable(i, mv, s.AILogic.MoveLimitations[battler]) &&
			AIGetDamage(s, battler, opp, i, AIAttacking, &s.AILogic) > 0 {
			return false
		}
	}
	return s.RNG.RandomPercentage(rng.RNGAISwitchWonderGuard, GetSwitchChance(s.AICfg, ShouldSwitchWonderGuard))
}

func canMonSurviveHazardSwitchin(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	idx := s.AILogic.MostSuitableMonID[battler]
	if idx >= constants.PartySize {
		return true
	}
	party := s.GetBattlerParty(battler)
	if party == nil || !IsValidForBattle(&party[idx]) {
		return false
	}
	savedMons := s.BattleMons
	savedLogic := s.AILogic
	initializeSwitchinCandidate(eng, battler, &party[idx])
	dmg := getSwitchinHazardsDamage(eng, battler)
	hp := uint32(s.BattleMons[battler].HP)
	s.BattleMons = savedMons
	s.AILogic = savedLogic
	return dmg < hp
}

func shouldSwitchIfTruant(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if s.AILogic.Abilities[battler] != constants.AbilityTruant || !s.BattleMons[battler].Volatiles.TruantCounter {
		return false
	}
	if areStatsRaised(s, battler) {
		return false
	}
	return s.RNG.RandomPercentage(rng.RNGAISwitchTruant, GetSwitchChance(s.AICfg, ShouldSwitchTruant))
}

func shouldSwitchIfAllMovesBad(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	opp := s.GetOppositeBattler(battler)
	if !s.IsBattlerAlive(opp) {
		return false
	}
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		mv := s.BattleMons[battler].Moves[i]
		if IsMoveUnusable(i, mv, s.AILogic.MoveLimitations[battler]) {
			continue
		}
		if eng.IsBattleMoveStatus(mv) && !s.AICfg.AllMovesBadStatusMovesBad {
			return false
		}
		if AIGetDamage(s, battler, opp, i, AIAttacking, &s.AILogic) > 0 &&
			s.AILogic.Effectiveness[battler][opp][i] >= mathutil.UQ4_12One {
			return false
		}
	}
	if s.AICfg.AllMovesBadNeedsGoodSwitchin && s.AILogic.MostSuitableMonID[battler] >= constants.PartySize {
		return false
	}
	return s.RNG.RandomPercentage(rng.RNGAISwitchAllMovesBad, GetSwitchChance(s.AICfg, ShouldSwitchAllMovesBad))
}

func shouldSwitchIfBadlyStatused(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) {
		return false
	}
	bm := &s.BattleMons[battler]
	raised := areStatsRaised(s, battler)
	if bm.Volatiles.PerishSongTimer == 1 {
		return s.RNG.RandomPercentage(rng.RNGAISwitchPerishSong, GetSwitchChance(s.AICfg, ShouldSwitchPerishSong))
	}
	if bm.Volatiles.Yawn == 1 && !raised {
		return s.RNG.RandomPercentage(rng.RNGAISwitchYawn, GetSwitchChance(s.AICfg, ShouldSwitchYawn))
	}
	if bm.Status1&constants.Status1ToxicPoison != 0 && s.AILogic.Abilities[battler] != constants.AbilityPoisonHeal &&
		s.AILogic.Abilities[battler] != constants.AbilityMagicGuard && s.AILogic.Abilities[battler] != constants.AbilityGuts {
		sc := ShouldSwitchBadlyPoisoned
		if raised {
			sc = ShouldSwitchBadlyPoisonedStatsRaised
		}
		if s.RNG.RandomPercentage(rng.RNGAISwitchBadlyPoisoned, GetSwitchChance(s.AICfg, sc)) {
			return true
		}
	}
	if bm.Volatiles.Cursed && s.AILogic.Abilities[battler] != constants.AbilityMagicGuard {
		sc := ShouldSwitchCursed
		if raised {
			sc = ShouldSwitchCursedStatsRaised
		}
		if s.RNG.RandomPercentage(rng.RNGAISwitchCursed, GetSwitchChance(s.AICfg, sc)) {
			return true
		}
	}
	if bm.Volatiles.Nightmare && bm.Status1&constants.Status1Sleep != 0 {
		sc := ShouldSwitchNightmare
		if raised {
			sc = ShouldSwitchNightmareStatsRaised
		}
		if s.RNG.RandomPercentage(rng.RNGAISwitchNightmare, GetSwitchChance(s.AICfg, sc)) {
			return true
		}
	}
	if bm.Volatiles.LeechSeed != 0 && s.AILogic.Abilities[battler] != constants.AbilityMagicGuard {
		sc := ShouldSwitchSeeded
		if raised {
			sc = ShouldSwitchSeededStatsRaised
		}
		if s.RNG.RandomPercentage(rng.RNGAISwitchSeeded, GetSwitchChance(s.AICfg, sc)) {
			return true
		}
	}
	if bm.Volatiles.Infatuation != 0 && !raised {
		return s.RNG.RandomPercentage(rng.RNGAISwitchInfatuation, GetSwitchChance(s.AICfg, ShouldSwitchInfatuation))
	}
	return false
}

func shouldSwitchIfAbilityBenefit(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) {
		return false
	}
	ab := s.AILogic.Abilities[battler]
	raised := areStatsRaised(s, battler)
	if ab == constants.AbilityNaturalCure && s.BattleMons[battler].Status1 != 0 {
		strong := s.BattleMons[battler].Status1&(constants.Status1Sleep|constants.Status1Freeze|constants.Status1ToxicPoison) != 0
		var sc ShouldSwitchScenario
		switch {
		case strong && raised:
			sc = ShouldSwitchNaturalCureStrongStatsRaised
		case strong:
			sc = ShouldSwitchNaturalCureStrong
		case raised:
			sc = ShouldSwitchNaturalCureWeakStatsRaised
		default:
			sc = ShouldSwitchNaturalCureWeak
		}
		return s.RNG.RandomPercentage(rng.RNGAISwitchNaturalCure, GetSwitchChance(s.AICfg, sc))
	}
	if ab == constants.AbilityRegenerator && s.AILogic.HPPercents[battler] <= 50 {
		sc := ShouldSwitchRegenerator
		if raised {
			sc = ShouldSwitchRegeneratorStatsRaised
		}
		return s.RNG.RandomPercentage(rng.RNGAISwitchRegenerator, GetSwitchChance(s.AICfg, sc))
	}
	return false
}

func shouldSwitchIfEncored(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) || s.BattleMons[battler].Volatiles.EncoreTimer == 0 {
		return false
	}
	encMove := s.BattleMons[battler].Volatiles.EncoredMove
	if eng.IsBattleMoveStatus(encMove) {
		return s.RNG.RandomPercentage(rng.RNGAISwitchEncore, GetSwitchChance(s.AICfg, ShouldSwitchEncoreStatus))
	}
	opp := s.GetOppositeBattler(battler)
	if AIGetMoveEffectiveness(eng, encMove, battler, opp) < mathutil.UQ4_12One {
		return s.RNG.RandomPercentage(rng.RNGAISwitchEncore, GetSwitchChance(s.AICfg, ShouldSwitchEncoreDamage))
	}
	return false
}

func shouldSwitchIfBadChoiceLock(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) {
		return false
	}
	last := s.AILogic.LastUsedMove[battler]
	if last == constants.MoveNone {
		return false
	}
	if !bag.IsHoldEffectChoice(s.AILogic.HoldEffects[battler]) && s.AILogic.Abilities[battler] != constants.AbilityGorillaTactics {
		return false
	}
	if eng.IsBattleMoveStatus(last) {
		return s.RNG.RandomPercentage(rng.RNGAISwitchChoiceLocked, GetSwitchChance(s.AICfg, ShouldSwitchChoiceLocked))
	}
	opp := s.GetOppositeBattler(battler)
	if AIGetMoveEffectiveness(eng, last, battler, opp) == 0 {
		return s.RNG.RandomPercentage(rng.RNGAISwitchChoiceLocked, GetSwitchChance(s.AICfg, ShouldSwitchChoiceLocked))
	}
	return false
}

func shouldSwitchIfAttackingStatsLowered(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) {
		return false
	}
	bm := &s.BattleMons[battler]
	atkDrop := int(constants.DefaultStatStage) - int(bm.StatStages[constants.StatAtk])
	spAtkDrop := int(constants.DefaultStatStage) - int(bm.StatStages[constants.StatSpAtk])
	worstDrop := 0
	if HasMoveWithCategory(eng, battler, constants.DamageCategoryPhysical) && atkDrop > worstDrop {
		worstDrop = atkDrop
	}
	if HasMoveWithCategory(eng, battler, constants.DamageCategorySpecial) && spAtkDrop > worstDrop {
		worstDrop = spAtkDrop
	}
	if worstDrop >= 3 {
		return s.RNG.RandomPercentage(rng.RNGAISwitchStatsLowered, GetSwitchChance(s.AICfg, ShouldSwitchAttackingStatMinusThreePlus))
	}
	if worstDrop == 2 {
		return s.RNG.RandomPercentage(rng.RNGAISwitchStatsLowered, GetSwitchChance(s.AICfg, ShouldSwitchAttackingStatMinusTwo))
	}
	return false
}

func shouldSwitchIfHasBadOdds(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) || s.IsDoubleBattle() {
		return false
	}
	opp := s.GetOppositeBattler(battler)
	if !s.IsBattlerAlive(opp) || s.AILogic.MostSuitableMonID[battler] >= constants.PartySize {
		return false
	}
	hitsToKOAI := GetBestNoOfHitsToKO(eng, opp, battler, AIDefending)
	hitsToKOPlayer := GetBestNoOfHitsToKO(eng, battler, opp, AIAttacking)
	aiFirst := AIIsFaster(eng, battler, opp, constants.MoveNone, constants.MoveNone, DontConsiderPriority)
	if canBattlerWin1v1(hitsToKOAI, hitsToKOPlayer, aiFirst) {
		return false
	}
	if areStatsRaised(s, battler) {
		return false
	}
	if hitsToKOAI <= 2 && hitsToKOPlayer >= 3 {
		return s.RNG.RandomPercentage(rng.RNGAISwitchHasbadodds, GetSwitchChance(s.AICfg, ShouldSwitchHasBadOdds))
	}
	return false
}

// ShouldSwitch evalúa si battler debe cambiar antes de puntuar movimientos (PBH: ShouldSwitch en src/battle_ai_switch.c:1269-1360).
func (c *Controller) ShouldSwitch(eng *engine.Engine, battler constants.BattlerID) bool {
	s := eng.S
	if !canBattlerConsiderSwitch(eng, battler) {
		return false
	}
	if IsAIFlagPresent(s, battler, constants.AIFlagSequenceSwitching) {
		return false
	}
	if CountUsablePartyMons(s, battler) == 0 {
		return false
	}
	if c != nil && c.DynamicSwitchFunc != nil && c.DynamicSwitchFunc(eng, battler) {
		return true
	}
	if shouldSwitchIfWonderGuard(eng, battler) {
		return true
	}
	if IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) && !canMonSurviveHazardSwitchin(eng, battler) {
		return false
	}
	if shouldSwitchIfTruant(eng, battler) {
		return true
	}
	if shouldSwitchIfAllMovesBad(eng, battler) {
		return true
	}
	if shouldSwitchIfBadlyStatused(eng, battler) {
		return true
	}
	if shouldSwitchIfAbilityBenefit(eng, battler) {
		return true
	}
	if shouldSwitchIfHasBadOdds(eng, battler) {
		return true
	}
	if shouldSwitchIfEncored(eng, battler) {
		return true
	}
	if shouldSwitchIfBadChoiceLock(eng, battler) {
		return true
	}
	if shouldSwitchIfAttackingStatsLowered(eng, battler) {
		return true
	}
	return false
}

// ShouldSwitchIfAllScoresBad dispara cambio si todos los movimientos obtuvieron puntuación <= AIBadScoreThreshold.
func ShouldSwitchIfAllScoresBad(s *state.BattleState, battler constants.BattlerID) bool {
	if !IsAIFlagPresent(s, battler, constants.AIFlagSmartSwitching) {
		return false
	}
	opp := s.GetOppositeBattler(battler)
	for i := 0; i < constants.MaxMonMoves; i++ {
		if s.IsDoubleBattle() {
			s1 := s.AIBattle.FinalScore[battler][opp][i]
			s2 := s.AIBattle.FinalScore[battler][constants.BattlePartner(opp)][i]
			if int(s1) > s.AICfg.AIBadScoreThreshold || int(s2) > s.AICfg.AIBadScoreThreshold {
				return false
			}
		} else if int(s.AIBattle.FinalScore[battler][opp][i]) > s.AICfg.AIBadScoreThreshold {
			return false
		}
	}
	if s.AICfg.AllScoresBadNeedsGoodSwitchin && s.AILogic.MostSuitableMonID[battler] >= constants.PartySize {
		return false
	}
	return s.RNG.RandomPercentage(rng.RNGAISwitchAllScoresBad, GetSwitchChance(s.AICfg, ShouldSwitchAllScoresBad))
}

// ShouldStayInToUseMove mantiene al Pokémon en campo si tiene Plegaria Vital o movimiento de relevo con buena puntuación.
func ShouldStayInToUseMove(s *state.BattleState, battler constants.BattlerID) bool {
	opp := s.GetOppositeBattler(battler)
	for i := 0; i < constants.MaxMonMoves; i++ {
		mv := s.BattleMons[battler].Moves[i]
		eff := s.Snap.GetMoveEffect(mv)
		if eff == constants.EffectRevivalBlessing || IsSwitchOutEffect(eff) {
			if int(s.AIBattle.FinalScore[battler][opp][i]) > s.AICfg.AIGoodScoreThreshold ||
				(s.IsDoubleBattle() && int(s.AIBattle.FinalScore[battler][constants.BattlePartner(opp)][i]) > s.AICfg.AIGoodScoreThreshold) {
				return true
			}
		}
	}
	return false
}

// ModifySwitchAfterMoveScoring ajusta la bandera ShouldSwitch tras calcular las puntuaciones de movimiento
// (PBH: ModifySwitchAfterMoveScoring en src/battle_ai_switch.c:1416-1462).
func ModifySwitchAfterMoveScoring(eng *engine.Engine, battler constants.BattlerID) {
	s := eng.S
	if !canBattlerConsiderSwitch(eng, battler) || IsAIFlagPresent(s, battler, constants.AIFlagSequenceSwitching) {
		return
	}
	if CountUsablePartyMons(s, battler) == 0 {
		return
	}
	if ShouldSwitchIfAllScoresBad(s, battler) {
		s.AILogic.ShouldSwitch |= 1 << uint(battler)
	} else if ShouldStayInToUseMove(s, battler) {
		s.AILogic.ShouldSwitch &^= 1 << uint(battler)
	}
}

// IsSwitchinValid comprueba en dobles que el compañero no haya elegido ya el mismo Pokémon de reserva
// (PBH: IsSwitchinValid en src/battle_ai_switch.c:1464-1486).
func IsSwitchinValid(s *state.BattleState, battler constants.BattlerID) bool {
	if !s.IsDoubleBattle() {
		return true
	}
	partner := constants.BattlePartner(battler)
	if s.AILogic.ShouldSwitch&(1<<uint(partner)) == 0 {
		return true
	}
	targetMon := s.Struct.AIMonToSwitchIntoID[battler]
	if targetMon >= constants.PartySize {
		targetMon = s.AILogic.MostSuitableMonID[battler]
	}
	return s.AILogic.MonToSwitchInID[partner] != targetMon
}

// --- Selección del mejor relevo (PBH: GetMostSuitableMonToSwitchInto / AI_SelectRevivalBlessingMon) ---

func getNextMonInParty(s *state.BattleState, party *[constants.PartySize]entity.Pokemon, first, last int, b1, b2 constants.BattlerID) uint8 {
	for i := first; i < last; i++ {
		if IsValidForBattle(&party[i]) && !IsPartyMonOnFieldOrChosenToSwitch(s, i, b1, b2) {
			return uint8(i)
		}
	}
	return constants.PartySize
}

// GetMostSuitableMonToSwitchInto elige el índice de equipo más adecuado para entrar por battler
// (PBH: GetMostSuitableMonToSwitchInto en src/battle_ai_switch.c:2478-2515).
func GetMostSuitableMonToSwitchInto(eng *engine.Engine, battler constants.BattlerID, switchType SwitchType) uint8 {
	s := eng.S
	if s.Struct.MonToSwitchIntoID[battler] < constants.PartySize {
		return s.Struct.MonToSwitchIntoID[battler]
	}
	if s.BattleTypeFlags&constants.BattleTypeArena != 0 {
		return uint8(s.BattlerPartyIndexes[battler] + 1)
	}
	party := s.GetBattlerParty(battler)
	if party == nil {
		return constants.PartySize
	}
	opp, b1, b2 := GetActiveBattlerIds(s, battler)
	first, last := GetAIPartyIndexes(s, battler)

	if IsAIFlagPresent(s, battler, constants.AIFlagSequenceSwitching) {
		return getNextMonInParty(s, party, first, last, b1, b2)
	}

	savedMons := s.BattleMons
	savedLogic := s.AILogic
	healInfo := getIncomingHealInfo(s, battler)
	smart := IsAIFlagPresent(s, battler, constants.AIFlagSmartMonChoices) && !s.IsDoubleBattle()

	var bestIdx uint8 = constants.PartySize
	bestScore := int32(-1_000_000)
	var aceFallback uint8 = constants.PartySize
	var tieCandidates []uint8

	for i := first; i < last; i++ {
		if !IsValidForBattle(&party[i]) || IsPartyMonOnFieldOrChosenToSwitch(s, i, b1, b2) {
			continue
		}
		if IsAceMon(s, battler, i) {
			if aceFallback >= constants.PartySize {
				aceFallback = uint8(i)
			}
			continue
		}

		initializeSwitchinCandidate(eng, battler, &party[i])
		hazDmg := getSwitchinHazardsDamage(eng, battler)
		effHP := uint32(s.BattleMons[battler].HP)
		if healInfo.healBeforeHazards {
			effHP = uint32(s.BattleMons[battler].MaxHP)
		}
		if hazDmg >= effHP {
			// Evitar entrar a morir por trampas si hay otra opción
			if bestIdx >= constants.PartySize {
				bestIdx = uint8(i)
				bestScore = -500_000
			}
			continue
		}

		var score int32
		if smart {
			hitsTaken := GetBestNoOfHitsToKO(eng, opp, battler, AIDefending)
			hitsDealt := GetBestNoOfHitsToKO(eng, battler, opp, AIAttacking)
			aiFaster := AIIsFaster(eng, battler, opp, constants.MoveNone, constants.MoveNone, DontConsiderPriority)

			if switchType == SwitchAfterKO && hitsDealt == 1 && aiFaster {
				score += 500 // Revenge killer rápido
			}
			if canBattlerWin1v1(hitsTaken, hitsDealt, aiFaster) {
				score += 300
			}
			if int(hitsTaken) >= s.AICfg.AIDefensiveKOThreshold {
				score += 150
			}
			if hitsDealt <= 2 {
				score += 120
			}
			if healInfo.healEndOfTurn && healInfo.wishCounter == 1 &&
				uint32(s.BattleMons[battler].MaxHP-s.BattleMons[battler].HP) >= uint32(s.BattleMons[battler].MaxHP)/uint32(max(1, s.AICfg.AIWishHealThreshold)) {
				score += 100
			}
			matchup := getBattlerTypeMatchup(eng, opp, battler)
			if matchup < mathutil.UQ4_12(s.AICfg.AITypeMatchupThreshold) {
				score += 50
			} else if matchup > mathutil.UQ4_12(s.AICfg.AITypeMatchupThreshold) {
				score -= 80
			}
			score += int32(GetBestDmgFromBattler(s, battler, opp, AIAttacking))
			score -= int32(hazDmg)
		} else {
			// Selección vanilla: mejor efectividad ofensiva menos debilidad defensiva
			bestEff := mathutil.UQ4_12(0)
			for m := 0; m < constants.MaxMonMoves; m++ {
				if e := s.AILogic.Effectiveness[battler][opp][m]; e > bestEff {
					bestEff = e
				}
			}
			matchup := getBattlerTypeMatchup(eng, opp, battler)
			score = int32(bestEff) - int32(matchup)/2 - int32(hazDmg)
		}

		if score > bestScore {
			bestScore = score
			bestIdx = uint8(i)
			tieCandidates = tieCandidates[:0]
			tieCandidates = append(tieCandidates, uint8(i))
		} else if score == bestScore {
			tieCandidates = append(tieCandidates, uint8(i))
		}
	}

	s.BattleMons = savedMons
	s.AILogic = savedLogic

	if bestIdx < constants.PartySize && len(tieCandidates) > 1 && IsAIFlagPresent(s, battler, constants.AIFlagRandomizeSwitchin) {
		tag := rng.RNGAIRandomSwitchinPostKO
		if switchType != SwitchAfterKO {
			tag = rng.RNGAIRandomSwitchinMidBattle
		}
		pick := s.RNG.RandomUniform(tag, 0, uint32(len(tieCandidates)-1))
		bestIdx = tieCandidates[pick]
	}
	if bestIdx >= constants.PartySize && aceFallback < constants.PartySize {
		bestIdx = aceFallback
	}
	return bestIdx
}

// AISelectRevivalBlessingMon elige el Pokémon debilitado más valioso para revivir con Plegaria Vital
// (PBH: AI_SelectRevivalBlessingMon en src/battle_ai_switch.c:2517-2598).
func AISelectRevivalBlessingMon(eng *engine.Engine, battler constants.BattlerID) uint8 {
	s := eng.S
	party := s.GetBattlerParty(battler)
	if party == nil {
		return constants.PartySize
	}
	opp := s.GetOppositeBattler(battler)
	if s.IsDoubleBattle() && !s.IsBattlerAlive(opp) {
		opp ^= constants.BitFlank
	}

	savedMons := s.BattleMons
	savedLogic := s.AILogic
	first, last := GetAIPartyIndexes(s, battler)

	var bestID uint8 = constants.PartySize
	bestScore := int32(-1)

	for i := first; i < last; i++ {
		sp := party[i].Box.EffectiveSpecies()
		if sp == constants.SpeciesNone || sp == constants.SpeciesEgg || party[i].Box.IsEgg || party[i].HP != 0 {
			continue
		}
		isAce := IsAceMon(s, battler, i)
		initializeSwitchinCandidate(eng, battler, &party[i])
		s.BattleMons[battler].HP = max(1, s.BattleMons[battler].MaxHP/2)
		s.BattleMons[battler].Status1 = 0

		if getSwitchinHazardsDamage(eng, battler) >= uint32(s.BattleMons[battler].HP) {
			continue
		}
		bestDmg := int32(GetBestDmgFromBattler(s, battler, opp, AIAttacking))
		matchup := getBattlerTypeMatchup(eng, opp, battler)
		maxHP := int32(s.BattleMons[battler].MaxHP)
		score := bestDmg + maxHP
		if isAce {
			score += maxHP / 3
		}
		if matchup < mathutil.UQ4_12One {
			score += maxHP / 4
		} else if matchup > mathutil.UQ4_12(4<<12) {
			score -= maxHP / 4
		}
		if score > bestScore {
			bestScore = score
			bestID = uint8(i)
		}
	}

	s.BattleMons = savedMons
	s.AILogic = savedLogic
	SetBattlerAIData(eng, battler, &s.AILogic)

	if bestID >= constants.PartySize {
		bestID = GetFirstFaintedPartyIndex(s, battler)
	}
	return bestID
}
