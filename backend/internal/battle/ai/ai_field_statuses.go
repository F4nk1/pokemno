// PBH Ref: src/battle_ai_field_statuses.c, include/battle_ai_field_statuses.h
package ai

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// FieldEffectOutcome clasifica la conveniencia de un clima o estado de campo para un combatiente
// (PBH: enum FieldEffectOutcome en include/battle_ai_field_statuses.h).
type FieldEffectOutcome uint8

const (
	FieldEffectPositive FieldEffectOutcome = iota
	FieldEffectNeutral
	FieldEffectNegative
	FieldEffectBlocked
)

func hasBattlerTerrainBoostMove(s *state.BattleState, battler constants.BattlerID, terrain constants.FieldStatus) bool {
	if !s.IsBattlerAlive(battler) {
		return false
	}
	for _, mv := range GetMovesArray(s, battler) {
		info := s.Snap.GetMoveInfo(mv)
		if info.Effect == constants.EffectTerrainBoost &&
			info.Argument.TerrainBoost != nil &&
			constants.FieldStatus(info.Argument.TerrainBoost.Terrain) == terrain {
			return true
		}
	}
	return false
}

// WeatherChecker evalúa si el bando de battler se beneficia o perjudica del clima weather
// (PBH: WeatherChecker en src/battle_ai_field_statuses.c:62-97).
func WeatherChecker(eng *engine.Engine, battler constants.BattlerID, weather constants.BattleWeatherFlag, desired FieldEffectOutcome) bool {
	s := eng.S
	if IsWeatherActive(s, constants.BWeatherPrimalAny) != WeatherInactive {
		return desired == FieldEffectBlocked
	}
	result := FieldEffectNeutral
	firstResult := FieldEffectNeutral
	battlersOnSide := 1
	if HasPartner(s, battler) {
		battlersOnSide = 2
	}
	cur := battler
	for i := 0; i < battlersOnSide; i++ {
		switch {
		case weather&constants.BWeatherRain != 0:
			result = benefitsFromRain(eng, cur)
		case weather&constants.BWeatherSun != 0:
			result = benefitsFromSun(eng, cur)
		case weather&constants.BWeatherSandstorm != 0:
			result = benefitsFromSandstorm(eng, cur)
		case weather&constants.BWeatherIcyAny != 0:
			result = benefitsFromHailOrSnow(eng, cur, weather)
		}
		cur = constants.BattlePartner(cur)
		if result != FieldEffectNeutral && weather&constants.BWeatherDamagingAny != 0 && i == 0 && battlersOnSide == 2 {
			firstResult = result
		}
	}
	if firstResult != FieldEffectNeutral {
		return firstResult == result && result == desired
	}
	return result == desired
}

// FieldStatusChecker evalúa si el bando de battler se beneficia o perjudica de fieldStatus
// (PBH: FieldStatusChecker en src/battle_ai_field_statuses.c:99-138).
func FieldStatusChecker(eng *engine.Engine, battler constants.BattlerID, fieldStatus constants.FieldStatus, desired FieldEffectOutcome) bool {
	s := eng.S
	result := FieldEffectNeutral
	firstResult := FieldEffectNeutral
	battlersOnSide := 1
	if HasPartner(s, battler) {
		battlersOnSide = 2
	}
	cur := battler
	for i := 0; i < battlersOnSide; i++ {
		if fieldStatus&constants.StatusFieldElectricTerrain != 0 {
			result = benefitsFromElectricTerrain(eng, cur)
		}
		if fieldStatus&constants.StatusFieldGrassyTerrain != 0 {
			result = benefitsFromGrassyTerrain(eng, cur)
		}
		if fieldStatus&constants.StatusFieldMistyTerrain != 0 {
			result = benefitsFromMistyTerrain(eng, cur)
		}
		if fieldStatus&constants.StatusFieldPsychicTerrain != 0 {
			result = benefitsFromPsychicTerrain(eng, cur)
		}
		if fieldStatus&constants.StatusFieldGravity != 0 {
			result = benefitsFromGravity(eng, cur)
		}
		if fieldStatus&constants.StatusFieldTrickRoom != 0 {
			result = benefitsFromTrickRoom(eng, cur)
		}
		cur = constants.BattlePartner(cur)
		if result != FieldEffectNeutral && fieldStatus&constants.StatusFieldTrickRoom != 0 && i == 0 && battlersOnSide == 2 {
			firstResult = result
		}
	}
	if firstResult != FieldEffectNeutral {
		return firstResult == result && result == desired
	}
	return result == desired
}

// ShouldSetWeather indica si el bando de battler quiere activar weather.
func ShouldSetWeather(eng *engine.Engine, battler constants.BattlerID, weather constants.BattleWeatherFlag) bool {
	return WeatherChecker(eng, battler, weather, FieldEffectPositive)
}

// ShouldClearWeather indica si el bando de battler quiere eliminar weather.
func ShouldClearWeather(eng *engine.Engine, battler constants.BattlerID, weather constants.BattleWeatherFlag) bool {
	return WeatherChecker(eng, battler, weather, FieldEffectNegative)
}

// ShouldSetFieldStatus indica si el bando de battler quiere activar fieldStatus.
func ShouldSetFieldStatus(eng *engine.Engine, battler constants.BattlerID, fieldStatus constants.FieldStatus) bool {
	return FieldStatusChecker(eng, battler, fieldStatus, FieldEffectPositive)
}

// ShouldClearFieldStatus indica si el bando de battler quiere eliminar fieldStatus.
func ShouldClearFieldStatus(eng *engine.Engine, battler constants.BattlerID, fieldStatus constants.FieldStatus) bool {
	return FieldStatusChecker(eng, battler, fieldStatus, FieldEffectNegative)
}

func doesAbilityBenefitFromWeather(ability constants.Ability, weather constants.BattleWeatherFlag) bool {
	switch ability {
	case constants.AbilityForecast:
		return weather&(constants.BWeatherRain|constants.BWeatherSun|constants.BWeatherIcyAny) != 0
	case constants.AbilityMagicGuard, constants.AbilityOvercoat:
		return weather&constants.BWeatherDamagingAny != 0
	case constants.AbilitySandForce, constants.AbilitySandRush, constants.AbilitySandVeil:
		return weather&constants.BWeatherSandstorm != 0
	case constants.AbilityIceBody, constants.AbilityIceFace, constants.AbilitySnowCloak:
		return weather&constants.BWeatherIcyAny != 0
	case constants.AbilitySlushRush:
		return weather&constants.BWeatherSnow != 0
	case constants.AbilityDrySkin, constants.AbilityHydration, constants.AbilityRainDish, constants.AbilitySwiftSwim:
		return weather&constants.BWeatherRain != 0
	case constants.AbilityChlorophyll, constants.AbilityFlowerGift, constants.AbilityHarvest,
		constants.AbilityLeafGuard, constants.AbilityOrichalcumPulse, constants.AbilityProtosynthesis,
		constants.AbilitySolarPower:
		return weather&constants.BWeatherSun != 0
	}
	return false
}

func doesAbilityBenefitFromFieldStatus(ability constants.Ability, fieldStatus constants.FieldStatus) bool {
	switch ability {
	case constants.AbilityMimicry:
		return fieldStatus&constants.StatusFieldTerrainAny != 0
	case constants.AbilityHadronEngine, constants.AbilityQuarkDrive, constants.AbilitySurgeSurfer:
		return fieldStatus&constants.StatusFieldElectricTerrain != 0
	case constants.AbilityGrassPelt:
		return fieldStatus&constants.StatusFieldGrassyTerrain != 0
	}
	return false
}

func isLightSensitiveMove(s *state.BattleState, move constants.Move) bool {
	switch s.Snap.GetMoveEffect(move) {
	case constants.EffectSolarBeam, constants.EffectMorningSun, constants.EffectSynthesis,
		constants.EffectMoonlight, constants.EffectGrowth:
		return true
	}
	return false
}

func hasLightSensitiveMove(s *state.BattleState, battler constants.BattlerID) bool {
	for _, mv := range GetMovesArray(s, battler) {
		if mv != constants.MoveNone && mv != constants.MoveUnavailable && isLightSensitiveMove(s, mv) {
			return true
		}
	}
	return false
}

func benefitsFromSun(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	ab := s.AILogic.Abilities[battler]
	if s.AILogic.HoldEffects[battler] == constants.HoldEffectUtilityUmbrella {
		if ab == constants.AbilityOrichalcumPulse || ab == constants.AbilityProtosynthesis {
			return FieldEffectPositive
		}
		return FieldEffectNeutral
	}
	if doesAbilityBenefitFromWeather(ab, constants.BWeatherSun) ||
		hasLightSensitiveMove(s, battler) ||
		HasDamagingMoveOfType(eng, battler, constants.TypeFire) ||
		HasMoveWithEffect(s, battler, constants.EffectHydroSteam) {
		return FieldEffectPositive
	}
	if HasMoveWithFlag(s, battler, func(m constants.Move) bool { return s.Snap.GetMoveInfo(m).AlwaysHitsInRain }) ||
		HasDamagingMoveOfType(eng, battler, constants.TypeWater) ||
		ab == constants.AbilityDrySkin {
		return FieldEffectNegative
	}
	return FieldEffectNeutral
}

func benefitsFromSandstorm(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	if doesAbilityBenefitFromWeather(s.AILogic.Abilities[battler], constants.BWeatherSandstorm) ||
		eng.HasAnyType(battler, false, constants.TypeRock) {
		return FieldEffectPositive
	}
	if s.AILogic.HoldEffects[battler] == constants.HoldEffectSafetyGoggles ||
		eng.HasAnyType(battler, false, constants.TypeRock, constants.TypeGround, constants.TypeSteel) {
		foe := leftFoe(battler)
		if !eng.HasAnyType(foe, false, constants.TypeRock, constants.TypeGround, constants.TypeSteel) ||
			s.AILogic.HoldEffects[foe] == constants.HoldEffectSafetyGoggles ||
			doesAbilityBenefitFromWeather(s.AILogic.Abilities[foe], constants.BWeatherSandstorm) {
			return FieldEffectPositive
		}
		return FieldEffectNeutral
	}
	return FieldEffectNegative
}

func benefitsFromHailOrSnow(eng *engine.Engine, battler constants.BattlerID, weather constants.BattleWeatherFlag) FieldEffectOutcome {
	s := eng.S
	if doesAbilityBenefitFromWeather(s.AILogic.Abilities[battler], weather) ||
		eng.HasAnyType(battler, false, constants.TypeIce) ||
		HasMoveWithFlag(s, battler, func(m constants.Move) bool { return s.Snap.GetMoveInfo(m).AlwaysHitsInHailSnow }) ||
		HasBattlerSideMoveWithEffect(s, battler, constants.EffectAuroraVeil) {
		return FieldEffectPositive
	}
	if weather&constants.BWeatherDamagingAny != 0 && s.AILogic.HoldEffects[battler] != constants.HoldEffectSafetyGoggles {
		return FieldEffectNegative
	}
	if hasLightSensitiveMove(s, battler) {
		return FieldEffectNegative
	}
	if HasMoveWithFlag(s, leftFoe(battler), func(m constants.Move) bool { return s.Snap.GetMoveInfo(m).AlwaysHitsInHailSnow }) {
		return FieldEffectNegative
	}
	return FieldEffectNeutral
}

func benefitsFromRain(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	if s.AILogic.HoldEffects[battler] == constants.HoldEffectUtilityUmbrella {
		return FieldEffectNeutral
	}
	if doesAbilityBenefitFromWeather(s.AILogic.Abilities[battler], constants.BWeatherRain) ||
		HasMoveWithFlag(s, battler, func(m constants.Move) bool { return s.Snap.GetMoveInfo(m).AlwaysHitsInRain }) ||
		HasDamagingMoveOfType(eng, battler, constants.TypeWater) {
		return FieldEffectPositive
	}
	if hasLightSensitiveMove(s, battler) || HasDamagingMoveOfType(eng, battler, constants.TypeFire) {
		return FieldEffectNegative
	}
	if HasMoveWithFlag(s, leftFoe(battler), func(m constants.Move) bool { return s.Snap.GetMoveInfo(m).AlwaysHitsInRain }) {
		return FieldEffectNegative
	}
	return FieldEffectNeutral
}

func benefitsFromElectricTerrain(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	if doesAbilityBenefitFromFieldStatus(s.AILogic.Abilities[battler], constants.StatusFieldElectricTerrain) ||
		hasBattlerTerrainBoostMove(s, battler, constants.StatusFieldElectricTerrain) {
		return FieldEffectPositive
	}
	lFoe := leftFoe(battler)
	rFoe := rightFoe(battler)
	if (HasMoveWithEffect(s, lFoe, constants.EffectRest) && AIIsBattlerGrounded(eng, lFoe)) ||
		(s.IsDoubleBattle() && HasMoveWithEffect(s, rFoe, constants.EffectRest) && AIIsBattlerGrounded(eng, rFoe)) {
		return FieldEffectPositive
	}
	grounded := AIIsBattlerGrounded(eng, battler)
	if grounded && HasBattlerSideMoveWithAdditionalEffect(s, lFoe, constants.MoveEffectSleep) {
		return FieldEffectPositive
	}
	if grounded && (s.BattleMons[battler].Status1&constants.Status1Sleep != 0 ||
		s.BattleMons[battler].Volatiles.Yawn != 0 ||
		HasDamagingMoveOfType(eng, battler, constants.TypeElectric)) {
		return FieldEffectPositive
	}
	if hasBattlerTerrainBoostMove(s, lFoe, constants.StatusFieldElectricTerrain) ||
		(s.IsDoubleBattle() && hasBattlerTerrainBoostMove(s, rFoe, constants.StatusFieldElectricTerrain)) {
		return FieldEffectNegative
	}
	return FieldEffectNeutral
}

func benefitsFromGrassyTerrain(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	if doesAbilityBenefitFromFieldStatus(s.AILogic.Abilities[battler], constants.StatusFieldGrassyTerrain) ||
		HasBattlerSideMoveWithEffect(s, battler, constants.EffectGrassyGlide) ||
		HasMoveWithAdditionalEffect(s, battler, constants.MoveEffectFloralHealing) {
		return FieldEffectPositive
	}
	grounded := AIIsBattlerGrounded(eng, battler)
	lFoe := leftFoe(battler)
	if grounded && (HasBattlerSideMoveWithEffect(s, lFoe, constants.EffectEarthquake) ||
		HasBattlerSideMoveWithEffect(s, lFoe, constants.EffectMagnitude)) {
		return FieldEffectPositive
	}
	if grounded && HasDamagingMoveOfType(eng, battler, constants.TypeGrass) {
		return FieldEffectPositive
	}
	if HasBattlerSideMoveWithEffect(s, lFoe, constants.EffectGrassyGlide) {
		return FieldEffectNegative
	}
	return FieldEffectNeutral
}

func benefitsFromMistyTerrain(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	if doesAbilityBenefitFromFieldStatus(s.AILogic.Abilities[battler], constants.StatusFieldMistyTerrain) ||
		hasBattlerTerrainBoostMove(s, battler, constants.StatusFieldMistyTerrain) ||
		(HasPartnerIgnoreFlags(s, battler) && hasBattlerTerrainBoostMove(s, constants.BattlePartner(battler), constants.StatusFieldMistyTerrain)) {
		return FieldEffectPositive
	}
	grounded := AIIsBattlerGrounded(eng, battler)
	allyGrounded := HasPartner(s, battler) && AIIsBattlerGrounded(eng, constants.BattlePartner(battler))
	lFoe := leftFoe(battler)
	rFoe := rightFoe(battler)
	if (HasMoveWithEffect(s, lFoe, constants.EffectRest) && AIIsBattlerGrounded(eng, lFoe)) ||
		(s.IsDoubleBattle() && HasMoveWithEffect(s, rFoe, constants.EffectRest) && AIIsBattlerGrounded(eng, rFoe)) {
		return FieldEffectPositive
	}
	if (grounded || allyGrounded) && (HasDamagingMoveOfType(eng, lFoe, constants.TypeDragon) ||
		(s.IsDoubleBattle() && HasDamagingMoveOfType(eng, rFoe, constants.TypeDragon))) {
		return FieldEffectPositive
	}
	if (grounded || allyGrounded) && (HasNonVolatileMoveEffect(s, lFoe, constants.MoveEffectSleep) ||
		(s.IsDoubleBattle() && HasNonVolatileMoveEffect(s, rFoe, constants.MoveEffectSleep))) {
		return FieldEffectPositive
	}
	if grounded && (s.BattleMons[battler].Status1&constants.Status1Sleep != 0 || s.BattleMons[battler].Volatiles.Yawn != 0) {
		return FieldEffectPositive
	}
	return FieldEffectNeutral
}

func benefitsFromPsychicTerrain(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	if doesAbilityBenefitFromFieldStatus(s.AILogic.Abilities[battler], constants.StatusFieldPsychicTerrain) ||
		hasBattlerTerrainBoostMove(s, battler, constants.StatusFieldPsychicTerrain) ||
		(HasPartnerIgnoreFlags(s, battler) && hasBattlerTerrainBoostMove(s, constants.BattlePartner(battler), constants.StatusFieldPsychicTerrain)) {
		return FieldEffectPositive
	}
	grounded := AIIsBattlerGrounded(eng, battler)
	allyGrounded := HasPartner(s, battler) && AIIsBattlerGrounded(eng, constants.BattlePartner(battler))
	lFoe := leftFoe(battler)
	rFoe := rightFoe(battler)
	if (grounded || allyGrounded) &&
		(AIIsAbilityOnSide(s, lFoe, constants.AbilityGaleWings) ||
			AIIsAbilityOnSide(s, lFoe, constants.AbilityTriage) ||
			AIIsAbilityOnSide(s, lFoe, constants.AbilityPrankster)) {
		return FieldEffectPositive
	}
	if grounded && HasDamagingMoveOfType(eng, battler, constants.TypePsychic) {
		return FieldEffectPositive
	}
	if hasBattlerTerrainBoostMove(s, lFoe, constants.StatusFieldPsychicTerrain) ||
		(s.IsDoubleBattle() && hasBattlerTerrainBoostMove(s, rFoe, constants.StatusFieldPsychicTerrain)) {
		return FieldEffectNegative
	}
	if AIIsAbilityOnSide(s, battler, constants.AbilityGaleWings) ||
		AIIsAbilityOnSide(s, battler, constants.AbilityTriage) ||
		AIIsAbilityOnSide(s, battler, constants.AbilityPrankster) {
		return FieldEffectNegative
	}
	return FieldEffectNeutral
}

func benefitsFromGravity(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	if !AIIsBattlerGrounded(eng, battler) {
		return FieldEffectNegative
	}
	if AIIsAbilityOnSide(s, battler, constants.AbilityHustle) {
		return FieldEffectPositive
	}
	if HasMoveWithFlag(s, battler, func(m constants.Move) bool { return s.Snap.GetMoveInfo(m).GravityBanned }) {
		return FieldEffectNegative
	}
	lFoe := leftFoe(battler)
	if s.IsBattlerAlive(lFoe) &&
		(HasMoveWithLowAccuracy(s, battler, lFoe, uint8(s.AICfg.LowAccuracyThreshold), false) ||
			(!AIIsBattlerGrounded(eng, lFoe) && HasDamagingMoveOfType(eng, battler, constants.TypeGround))) {
		return FieldEffectPositive
	}
	if s.IsDoubleBattle() {
		rFoe := rightFoe(battler)
		if s.IsBattlerAlive(rFoe) &&
			(HasMoveWithLowAccuracy(s, battler, rFoe, uint8(s.AICfg.LowAccuracyThreshold), false) ||
				(!AIIsBattlerGrounded(eng, rFoe) && HasDamagingMoveOfType(eng, battler, constants.TypeGround))) {
			return FieldEffectPositive
		}
	}
	return FieldEffectNeutral
}

func benefitsFromTrickRoom(eng *engine.Engine, battler constants.BattlerID) FieldEffectOutcome {
	s := eng.S
	lFoe := leftFoe(battler)
	if IsBattle1v1(s) {
		if s.AILogic.SpeedStats[battler] < s.AILogic.SpeedStats[lFoe] {
			return FieldEffectPositive
		}
		if s.AILogic.SpeedStats[battler] == s.AILogic.SpeedStats[lFoe] {
			return FieldEffectNeutral
		}
		return FieldEffectNegative
	}
	if s.FieldStatuses&constants.StatusFieldPsychicTerrain == 0 {
		for _, mv := range GetMovesArray(s, battler) {
			if mv != constants.MoveNone &&
				eng.GetBattleMovePriority(battler, s.AILogic.Abilities[battler], mv) > 0 &&
				!(s.Snap.GetMovePriority(mv) > 0 && eng.IsBattleMoveStatus(mv)) {
				return FieldEffectPositive
			}
		}
	}
	if s.AILogic.SpeedStats[battler] >= s.AILogic.SpeedStats[lFoe] ||
		(s.IsDoubleBattle() && s.AILogic.SpeedStats[battler] >= s.AILogic.SpeedStats[rightFoe(battler)]) {
		return FieldEffectNegative
	}
	return FieldEffectPositive
}

// CalcWeatherScore calcula la puntuación adicional por invocar un clima (PBH: CalcWeatherScore).
func CalcWeatherScore(eng *engine.Engine, battlerAtk, battlerDef constants.BattlerID, move constants.Move, aiData *state.AiLogicData) int32 {
	s := eng.S
	var score int32
	switch constants.BattleWeather(s.Snap.GetMoveInfo(move).Argument.WeatherType) {
	case constants.BattleWeatherRain:
		if ShouldSetWeather(eng, battlerAtk, constants.BWeatherRain) {
			score += int32(DecentEffect)
			if HasBattlerSideMoveWithEffect(s, battlerAtk, constants.EffectWeatherBall) {
				score += int32(WeakEffect)
			}
			if aiData.HoldEffects[battlerAtk] == constants.HoldEffectDampRock {
				score += int32(WeakEffect)
			}
			if HasBattlerSideMoveWithEffect(s, battlerDef, constants.EffectMorningSun) ||
				HasBattlerSideMoveWithEffect(s, battlerDef, constants.EffectSynthesis) ||
				HasBattlerSideMoveWithEffect(s, battlerDef, constants.EffectSolarBeam) ||
				HasBattlerSideMoveWithEffect(s, battlerDef, constants.EffectMoonlight) {
				score += int32(WeakEffect)
			}
			if HasDamagingMoveOfType(eng, battlerDef, constants.TypeFire) ||
				(s.IsDoubleBattle() && HasDamagingMoveOfType(eng, constants.BattlePartner(battlerDef), constants.TypeFire)) {
				score += int32(WeakEffect)
			}
		}
	case constants.BattleWeatherSun:
		if ShouldSetWeather(eng, battlerAtk, constants.BWeatherSun) {
			score += int32(DecentEffect)
			if HasBattlerSideMoveWithEffect(s, battlerAtk, constants.EffectWeatherBall) {
				score += int32(WeakEffect)
			}
			if aiData.HoldEffects[battlerAtk] == constants.HoldEffectHeatRock {
				score += int32(WeakEffect)
			}
			if HasDamagingMoveOfType(eng, battlerDef, constants.TypeWater) ||
				(s.IsDoubleBattle() && HasDamagingMoveOfType(eng, constants.BattlePartner(battlerDef), constants.TypeWater)) {
				score += int32(WeakEffect)
			}
		}
	case constants.BattleWeatherSandstorm:
		if ShouldSetWeather(eng, battlerAtk, constants.BWeatherSandstorm) {
			score += int32(DecentEffect)
			if HasBattlerSideMoveWithEffect(s, battlerAtk, constants.EffectWeatherBall) {
				score += int32(WeakEffect)
			}
			if aiData.HoldEffects[battlerAtk] == constants.HoldEffectSmoothRock {
				score += int32(WeakEffect)
			}
			if HasMoveWithEffect(s, battlerDef, constants.EffectMorningSun) ||
				HasMoveWithEffect(s, battlerDef, constants.EffectSynthesis) ||
				HasMoveWithEffect(s, battlerDef, constants.EffectMoonlight) {
				score += int32(WeakEffect)
			}
		}
	case constants.BattleWeatherHail, constants.BattleWeatherSnow:
		wFlag := constants.BWeatherHail
		if constants.BattleWeather(s.Snap.GetMoveInfo(move).Argument.WeatherType) == constants.BattleWeatherSnow {
			wFlag = constants.BWeatherSnow
		}
		if ShouldSetWeather(eng, battlerAtk, wFlag) {
			score += int32(DecentEffect)
			if HasBattlerSideMoveWithEffect(s, battlerAtk, constants.EffectAuroraVeil) &&
				ShouldSetScreen(eng, battlerAtk, battlerDef, constants.EffectAuroraVeil) {
				score += int32(GoodEffect)
			}
			if HasBattlerSideMoveWithEffect(s, battlerAtk, constants.EffectWeatherBall) {
				score += int32(WeakEffect)
			}
			if aiData.HoldEffects[battlerAtk] == constants.HoldEffectIcyRock {
				score += int32(WeakEffect)
			}
			if HasMoveWithEffect(s, battlerDef, constants.EffectMorningSun) ||
				HasMoveWithEffect(s, battlerDef, constants.EffectSynthesis) ||
				HasMoveWithEffect(s, battlerDef, constants.EffectMoonlight) {
				score += int32(WeakEffect)
			}
		}
	}
	return score
}
