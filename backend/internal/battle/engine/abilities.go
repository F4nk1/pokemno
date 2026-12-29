// PBH Ref: src/battle_util.c (AbilityBattleEffects: los 19 triggers de habilidad en campo, entrada, ataque y fin de turno)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
)

// AbilityBattleEffects despacha los 19 casos de state.AbilityEffect de PBH
// (PBH: AbilityBattleEffects en src/battle_util.c:3037-4870).
func (e *Engine) AbilityBattleEffects(caseID state.AbilityEffect, battler constants.BattlerID, ability constants.Ability, move constants.Move, shouldTrigger bool) bool {
	if ability == constants.AbilityNone || !shouldTrigger {
		return false
	}

	switch caseID {
	case state.AbilityEffectTeraShift:
		if ability == constants.AbilityTeraShift && e.TryBattleFormChange(battler, constants.FormChangeBattleSwitchIn, ability) {
			e.S.Scripting.Battler = battler
			e.S.BattlerAbility = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_BattlerFormChangeWithString)
			return true
		}

	case state.AbilityEffectNeutralizingGas:
		if ability == constants.AbilityNeutralizingGas && !e.S.BattleMons[battler].Volatiles.NeutralizingGas && e.S.IsBattlerAlive(battler) {
			e.S.BattleMons[battler].Volatiles.NeutralizingGas = true
			e.S.BattlerAbility = battler
			e.S.Scripting.Battler = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinNeutralizingGas)
			e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
			return true
		}

	case state.AbilityEffectUnnerve:
		if e.S.IsBattlerAlive(battler) && !e.S.BattleMons[battler].Volatiles.UnnerveActivated {
			switch ability {
			case constants.AbilityUnnerve:
				e.S.BattleMons[battler].Volatiles.UnnerveActivated = true
				e.S.BattlerAbility = battler
				e.S.Scripting.Battler = battler
				e.S.LastUsedAbility = ability
				e.S.RecordAbilityBattle(battler, ability)
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinUnnerve)
				e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
				return true
			case constants.AbilityAsOneIceRider, constants.AbilityAsOneShadowRider:
				e.S.BattleMons[battler].Volatiles.UnnerveActivated = true
				e.S.BattlerAbility = battler
				e.S.Scripting.Battler = battler
				e.S.LastUsedAbility = ability
				e.S.RecordAbilityBattle(battler, ability)
				e.BattleScriptCall(state.Script_BattleScript_ActivateAsOne)
				return true
			}
		}

	case state.AbilityEffectOnSwitchIn:
		return e.abilityEffectOnSwitchIn(battler, ability)

	case state.AbilityEffectSwitchInFormChange:
		if e.S.IsBattlerAlive(battler) && e.TryBattleFormChange(battler, constants.FormChangeBattleSwitchIn, ability) {
			e.S.Scripting.Battler = battler
			e.S.BattlerAbility = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_BattlerFormChange)
			return true
		}

	case state.AbilityEffectImmunity:
		return e.abilityEffectImmunity(battler, ability)

	case state.AbilityEffectOnWeather:
		return e.abilityEffectOnWeather(battler, ability)

	case state.AbilityEffectOnTerrain:
		return e.abilityEffectOnTerrain(battler, ability)

	case state.AbilityEffectCommander:
		return e.abilityEffectCommander(battler, ability)

	case state.AbilityEffectOpportunist:
		if ability == constants.AbilityOpportunist && e.S.IsBattlerAlive(battler) && e.S.QueuedStatBoosts[battler].Stats != 0 {
			e.S.Scripting.Battler = battler
			e.S.BattlerAbility = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_OpportunistCopyStatChange)
			return true
		}

	case state.AbilityEffectEndTurn:
		return e.abilityEffectEndTurn(battler, ability)

	case state.AbilityEffectMoveEnd:
		return e.abilityEffectMoveEnd(battler, ability, move)

	case state.AbilityEffectMoveEndAttacker:
		return e.abilityEffectMoveEndAttacker(battler, ability, move)

	case state.AbilityEffectFormChangeOnHit:
		return e.abilityEffectFormChangeOnHit(battler, ability)

	case state.AbilityEffectColorChange:
		return e.abilityEffectColorChange(battler, ability, move)

	case state.AbilityEffectMoveEndFoesFainted:
		return e.abilityEffectMoveEndFoesFainted(battler, ability)

	case state.AbilityEffectMoveEndOther:
		if ability == constants.AbilityDancer && e.S.BattleMons[battler].Volatiles.ActivateDancer && e.S.IsBattlerAlive(battler) {
			e.S.BattleMons[battler].Volatiles.ActivateDancer = false
			e.S.BattlerAttacker = battler
			e.S.BattlerAbility = battler
			e.S.Scripting.Battler = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_DancerActivates)
			return true
		}

	case state.AbilityEffectSynchronize, state.AbilityEffectAtkSynchronize:
		if ability == constants.AbilitySynchronize && e.S.Struct.SynchronizeMoveEffect != constants.MoveEffectNone {
			eff := e.S.Struct.SynchronizeMoveEffect
			e.S.Struct.SynchronizeMoveEffect = constants.MoveEffectNone
			if eff == constants.MoveEffectToxic && e.S.BattleCfg.SynchronizeToxic < constants.Gen5 {
				eff = constants.MoveEffectPoison
			}
			var tgt constants.BattlerID
			if caseID == state.AbilityEffectSynchronize {
				tgt = e.S.BattlerAttacker
			} else {
				tgt = e.S.BattlerTarget
			}
			if tgt != battler && e.S.IsBattlerAlive(tgt) &&
				e.CanSetNonVolatileStatus(battler, tgt, ability, e.GetBattlerAbility(tgt), eff, state.ResultCheckTrigger) {
				e.S.EffectBattler = tgt
				e.S.Scripting.Battler = battler
				e.S.BattlerAbility = battler
				e.S.LastUsedAbility = ability
				e.S.Scripting.MoveEffect = eff
				e.S.RecordAbilityBattle(battler, ability)
				e.BattleScriptCall(state.Script_BattleScript_SynchronizeActivates)
				return true
			}
		}
	}

	return false
}

func (e *Engine) abilityEffectOnSwitchIn(battler constants.BattlerID, ability constants.Ability) bool {
	if !e.S.IsBattlerAlive(battler) {
		return false
	}
	e.S.BattlerAbility = battler
	e.S.Scripting.Battler = battler
	e.S.LastUsedAbility = ability

	switch ability {
	case constants.AbilityMoldBreaker:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinMoldbreaker)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityTeravolt:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinTeravolt)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityTurboblaze:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinTurboblaze)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilitySlowStart:
		e.S.BattleMons[battler].Volatiles.SlowStartTimer = e.S.BattleCfg.SlowStartTimer
		if e.S.BattleMons[battler].Volatiles.SlowStartTimer == 0 {
			e.S.BattleMons[battler].Volatiles.SlowStartTimer = 5
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinSlowstart)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityPressure:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinPressure)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityDarkAura:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinDarkaura)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityFairyAura:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinFairyaura)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityAuraBreak:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinAurabreak)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityComatose:
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinComatose)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityScreenCleaner:
		for side := constants.BattleSide(0); side < constants.NumBattleSides; side++ {
			e.S.SideStatuses[side] &^= constants.SideStatusScreenAny
			e.S.SideTimers[side].ReflectTimer = 0
			e.S.SideTimers[side].LightScreenTimer = 0
			e.S.SideTimers[side].AuroraVeilTimer = 0
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinScreencleaner)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
		return true
	case constants.AbilityCuriousMedicine:
		partner := constants.BattlePartner(battler)
		if e.S.IsDoubleBattle() && e.S.IsBattlerAlive(partner) {
			for i := 0; i < int(constants.NumBattleStats); i++ {
				e.S.BattleMons[partner].StatStages[i] = constants.DefaultStatStage
			}
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSwitchinCuriousMedicine)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_SwitchInAbilityMsg)
			return true
		}
	case constants.AbilityIntimidate:
		e.S.RecordAbilityBattle(battler, ability)
		e.S.BattlerAttacker = battler
		e.BattleScriptCall(state.Script_BattleScript_IntimidateActivates)
		return true
	case constants.AbilitySupersweetSyrup:
		ps := e.S.GetBattlerPartyState(battler)
		if !ps.SupersweetSyrup {
			ps.SupersweetSyrup = true
			e.S.RecordAbilityBattle(battler, ability)
			e.S.BattlerAttacker = battler
			e.BattleScriptCall(state.Script_BattleScript_SupersweetSyrupActivates)
			return true
		}
	case constants.AbilityDownload:
		var defSum, spDefSum uint32
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if !e.S.IsBattlerAlly(battler, b) && e.S.IsBattlerAlive(b) {
				defSum += uint32(e.S.BattleMons[b].Defense)
				spDefSum += uint32(e.S.BattleMons[b].SpDefense)
			}
		}
		if defSum > 0 || spDefSum > 0 {
			stat := constants.StatAtk
			if defSum >= spDefSum {
				stat = constants.StatSpAtk
			}
			e.S.BattlerAttacker = battler
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat), 1, false)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_AttackerAbilityStatRaiseEnd3)
			return true
		}
	case constants.AbilityIntrepidSword:
		ps := e.S.GetBattlerPartyState(battler)
		if e.S.BattleCfg.IntrepidSword < constants.Gen9 || !ps.IntrepidSwordBoost {
			ps.IntrepidSwordBoost = true
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatAtk), 1, false)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_BattlerAbilityStatRaiseOnSwitchIn)
			return true
		}
	case constants.AbilityDauntlessShield:
		ps := e.S.GetBattlerPartyState(battler)
		if e.S.BattleCfg.DauntlessShield < constants.Gen9 || !ps.DauntlessShieldBoost {
			ps.DauntlessShieldBoost = true
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatDef), 1, false)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_BattlerAbilityStatRaiseOnSwitchIn)
			return true
		}
	case constants.AbilityDrizzle:
		return e.tryAbilityWeather(battler, ability, constants.BWeatherRainNormal, constants.HoldEffectDampRock, constants.BMsgStartedDrizzle)
	case constants.AbilitySandStream:
		return e.tryAbilityWeather(battler, ability, constants.BWeatherSandstorm, constants.HoldEffectSmoothRock, constants.BMsgStartedSandStream)
	case constants.AbilityDrought, constants.AbilityOrichalcumPulse:
		return e.tryAbilityWeather(battler, ability, constants.BWeatherSunNormal, constants.HoldEffectHeatRock, constants.BMsgStartedDrought)
	case constants.AbilitySnowWarning:
		if e.S.BattleCfg.SnowWarning >= constants.Gen9 {
			return e.tryAbilityWeather(battler, ability, constants.BWeatherSnow, constants.HoldEffectIcyRock, constants.BMsgStartedSnowWarning)
		}
		return e.tryAbilityWeather(battler, ability, constants.BWeatherHail, constants.HoldEffectIcyRock, constants.BMsgStartedHailWarning)
	case constants.AbilityDesolateLand:
		e.S.BattleWeather = constants.BWeatherSunPrimal
		e.S.Struct.WeatherDuration = 0
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedDesolateLand)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_WeatherAbilityActivates)
		return true
	case constants.AbilityPrimordialSea:
		e.S.BattleWeather = constants.BWeatherRainPrimal
		e.S.Struct.WeatherDuration = 0
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedPrimordialSea)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_WeatherAbilityActivates)
		return true
	case constants.AbilityDeltaStream:
		e.S.BattleWeather = constants.BWeatherStrongWinds
		e.S.Struct.WeatherDuration = 0
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedStrongWinds)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_WeatherAbilityActivates)
		return true
	case constants.AbilityElectricSurge, constants.AbilityHadronEngine:
		if e.S.FieldStatuses&constants.StatusFieldElectricTerrain == 0 {
			e.setAbilityTerrain(battler, constants.StatusFieldElectricTerrain)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_ElectricSurgeActivates)
			return true
		}
	case constants.AbilityGrassySurge:
		if e.S.FieldStatuses&constants.StatusFieldGrassyTerrain == 0 {
			e.setAbilityTerrain(battler, constants.StatusFieldGrassyTerrain)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_GrassySurgeActivates)
			return true
		}
	case constants.AbilityMistySurge:
		if e.S.FieldStatuses&constants.StatusFieldMistyTerrain == 0 {
			e.setAbilityTerrain(battler, constants.StatusFieldMistyTerrain)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_MistySurgeActivates)
			return true
		}
	case constants.AbilityPsychicSurge:
		if e.S.FieldStatuses&constants.StatusFieldPsychicTerrain == 0 {
			e.setAbilityTerrain(battler, constants.StatusFieldPsychicTerrain)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_PsychicSurgeActivates)
			return true
		}
	case constants.AbilityCloudNine, constants.AbilityAirLock:
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_AnnounceAirLockCloudNine)
		return true
	case constants.AbilityFrisk:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if !e.S.IsBattlerAlly(battler, b) && e.S.IsBattlerAlive(b) && e.S.BattleMons[b].Item != constants.ItemNone {
				e.S.BattlerAttacker = battler
				e.S.Struct.FriskedBattler = 0
				e.S.Struct.FriskedAbility = false
				e.S.RecordAbilityBattle(battler, ability)
				e.BattleScriptCall(state.Script_BattleScript_FriskActivates)
				return true
			}
		}
	case constants.AbilityTrace:
		var candidates []constants.BattlerID
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if !e.S.IsBattlerAlly(battler, b) && e.S.IsBattlerAlive(b) {
				tgtAb := e.S.BattleMons[b].Ability
				if tgtAb != constants.AbilityNone && (e.S.Snap == nil || !e.S.Snap.Abilities[tgtAb].CantBeCopied) {
					candidates = append(candidates, b)
				}
			}
		}
		if len(candidates) > 0 {
			pick := candidates[e.S.RNG.RandomUniform(rng.RNGTrace, 0, uint32(len(candidates)-1))]
			e.S.Struct.TracedAbility[battler] = e.S.BattleMons[pick].Ability
			e.S.EffectBattler = pick
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_TraceActivates)
			return true
		}
	case constants.AbilityVesselOfRuin, constants.AbilitySwordOfRuin, constants.AbilityTabletsOfRuin, constants.AbilityBeadsOfRuin:
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_RuinAbilityActivates)
		return true
	case constants.AbilitySupremeOverlord:
		fainted := e.GetBattlerSideFaintCounter(battler)
		if fainted > 5 {
			fainted = 5
		}
		if fainted > 0 {
			e.S.Struct.SupremeOverlordCounter[battler] = fainted
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_SupremeOverlordActivates)
			return true
		}
	case constants.AbilityEmbodyAspectTealMask, constants.AbilityEmbodyAspectHearthflameMask,
		constants.AbilityEmbodyAspectWellspringMask, constants.AbilityEmbodyAspectCornerstoneMask:
		stat := constants.StatSpeed
		switch ability {
		case constants.AbilityEmbodyAspectHearthflameMask:
			stat = constants.StatAtk
		case constants.AbilityEmbodyAspectWellspringMask:
			stat = constants.StatSpDef
		case constants.AbilityEmbodyAspectCornerstoneMask:
			stat = constants.StatDef
		}
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat), 1, false)
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_BattlerAbilityStatRaiseOnSwitchIn)
		return true
	}

	return false
}

func (e *Engine) tryAbilityWeather(battler constants.BattlerID, ability constants.Ability, weather constants.BattleWeatherFlag, rock constants.HoldEffect, msg constants.AbilityWeatherChangeStringID) bool {
	if e.S.BattleWeather&constants.BWeatherPrimalAny != 0 {
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_BlockedByPrimalWeather)
		return true
	}
	if e.S.BattleWeather == weather {
		return false
	}
	e.S.BattleWeather = weather
	if e.S.BattleCfg.AbilityWeather >= constants.Gen6 {
		if e.GetBattlerHoldEffect(battler) == rock {
			e.S.Struct.WeatherDuration = 8
		} else {
			e.S.Struct.WeatherDuration = 5
		}
	} else {
		e.S.Struct.WeatherDuration = 0
	}
	e.S.BattleCommunication[constants.MultistringChooser] = uint8(msg)
	e.S.RecordAbilityBattle(battler, ability)
	e.BattleScriptCall(state.Script_BattleScript_WeatherAbilityActivates)
	return true
}

func (e *Engine) setAbilityTerrain(battler constants.BattlerID, flag constants.FieldStatus) {
	e.S.FieldStatuses &^= constants.StatusFieldTerrainAny
	e.S.FieldStatuses |= flag
	if e.GetBattlerHoldEffect(battler) == constants.HoldEffectTerrainExtender {
		e.S.FieldTimers.TerrainTimer = 8
	} else {
		e.S.FieldTimers.TerrainTimer = 5
	}
}

func (e *Engine) abilityEffectImmunity(battler constants.BattlerID, ability constants.Ability) bool {
	if !e.S.IsBattlerAlive(battler) {
		return false
	}
	bm := &e.S.BattleMons[battler]
	cured := false
	switch ability {
	case constants.AbilityLimber:
		if bm.Status1&constants.Status1Paralysis != 0 {
			bm.Status1 &^= constants.Status1Paralysis
			cured = true
		}
	case constants.AbilityImmunity:
		if bm.Status1&constants.Status1PsnAny != 0 {
			bm.Status1 &^= constants.Status1PsnAny | constants.Status1ToxicCounter
			cured = true
		}
	case constants.AbilityWaterVeil, constants.AbilityWaterBubble, constants.AbilityThermalExchange:
		if bm.Status1&constants.Status1Burn != 0 {
			bm.Status1 &^= constants.Status1Burn
			cured = true
		}
	case constants.AbilityMagmaArmor:
		if bm.Status1&(constants.Status1Freeze|constants.Status1Frostbite) != 0 {
			bm.Status1 &^= constants.Status1Freeze | constants.Status1Frostbite
			cured = true
		}
	case constants.AbilityInsomnia, constants.AbilityVitalSpirit:
		if bm.Status1&constants.Status1Sleep != 0 {
			bm.Status1 &^= constants.Status1Sleep
			bm.Volatiles.Nightmare = false
			cured = true
		}
	case constants.AbilityOwnTempo:
		if bm.Volatiles.ConfusionTurns > 0 {
			e.RemoveConfusionStatus(battler)
			cured = true
		}
	case constants.AbilityOblivious:
		if bm.Volatiles.Infatuation != 0 {
			bm.Volatiles.Infatuation = 0
			cured = true
		}
	}
	if cured {
		if mon := e.S.GetBattlerMon(battler); mon != nil {
			mon.Status = bm.Status1
		}
		e.S.BattlerAbility = battler
		e.S.Scripting.Battler = battler
		e.S.LastUsedAbility = ability
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_AbilityCuredStatus)
		return true
	}
	return false
}

func (e *Engine) abilityEffectOnWeather(battler constants.BattlerID, ability constants.Ability) bool {
	if !e.S.IsBattlerAlive(battler) {
		return false
	}
	switch ability {
	case constants.AbilityForecast, constants.AbilityFlowerGift, constants.AbilityIceFace:
		if e.TryBattleFormChange(battler, constants.FormChangeBattleWeather, ability) {
			e.S.Scripting.Battler = battler
			e.S.BattlerAbility = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_BattlerFormChangeWithString)
			return true
		}
	case constants.AbilityProtosynthesis:
		if e.S.BattleWeather&constants.BWeatherSun != 0 && e.HasWeatherEffect() &&
			e.S.BattleMons[battler].Volatiles.ParadoxBoostedStat == 0 && !e.S.BattleMons[battler].Volatiles.Transformed {
			stat := e.GetParadoxHighestStatID(battler)
			e.S.BattleMons[battler].Volatiles.ParadoxBoostedStat = stat
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: uint8(stat)}
			e.S.BattlerAbility = battler
			e.S.Scripting.Battler = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_ProtosynthesisActivates)
			return true
		}
	}
	return false
}

func (e *Engine) abilityEffectOnTerrain(battler constants.BattlerID, ability constants.Ability) bool {
	if !e.S.IsBattlerAlive(battler) {
		return false
	}
	switch ability {
	case constants.AbilityQuarkDrive:
		if e.S.FieldStatuses&constants.StatusFieldElectricTerrain != 0 &&
			e.S.BattleMons[battler].Volatiles.ParadoxBoostedStat == 0 && !e.S.BattleMons[battler].Volatiles.Transformed {
			stat := e.GetParadoxHighestStatID(battler)
			e.S.BattleMons[battler].Volatiles.ParadoxBoostedStat = stat
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: uint8(stat)}
			e.S.BattlerAbility = battler
			e.S.Scripting.Battler = battler
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_QuarkDriveActivates)
			return true
		}
	}
	return false
}

func (e *Engine) abilityEffectCommander(battler constants.BattlerID, ability constants.Ability) bool {
	if !e.S.IsDoubleBattle() || !e.S.IsBattlerAlive(battler) {
		return false
	}
	partner := constants.BattlePartner(battler)
	if !e.S.IsBattlerAlive(partner) {
		return false
	}
	switch ability {
	case constants.AbilityHospitality:
		if !e.S.IsBattlerAtMaxHP(partner) {
			e.S.SetHealAmount(partner, int32(e.GetNonDynamaxMaxHP(partner)/4))
			e.S.BattlerAbility = battler
			e.S.Scripting.Battler = partner
			e.S.LastUsedAbility = ability
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptCall(state.Script_BattleScript_HospitalityActivates)
			return true
		}
	case constants.AbilityCostar:
		e.S.BattleMons[battler].StatStages = e.S.BattleMons[partner].StatStages
		e.S.BattlerAbility = battler
		e.S.Scripting.Battler = battler
		e.S.LastUsedAbility = ability
		e.S.RecordAbilityBattle(battler, ability)
		e.BattleScriptCall(state.Script_BattleScript_CostarActivates)
		return true
	}
	return false
}

func (e *Engine) abilityEffectEndTurn(battler constants.BattlerID, ability constants.Ability) bool {
	if !e.S.IsBattlerAlive(battler) {
		return false
	}
	e.S.BattlerAbility = battler
	e.S.Scripting.Battler = battler
	e.S.LastUsedAbility = ability

	switch ability {
	case constants.AbilityIceBody:
		if e.S.BattleWeather&constants.BWeatherIcyAny != 0 && !e.S.IsBattlerAtMaxHP(battler) && !e.S.BattleMons[battler].Volatiles.HealBlock {
			e.S.SetHealAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/16))
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_IceBodyHeal)
			return true
		}
	case constants.AbilityRainDish:
		if e.S.BattleWeather&constants.BWeatherRain != 0 && !e.S.IsBattlerAtMaxHP(battler) && !e.S.BattleMons[battler].Volatiles.HealBlock {
			e.S.SetHealAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/16))
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_RainDishActivates)
			return true
		}
	case constants.AbilityDrySkin:
		if e.S.BattleWeather&constants.BWeatherRain != 0 {
			if !e.S.IsBattlerAtMaxHP(battler) && !e.S.BattleMons[battler].Volatiles.HealBlock {
				e.S.SetHealAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
				e.S.RecordAbilityBattle(battler, ability)
				e.BattleScriptExecute(state.Script_BattleScript_RainDishActivates)
				return true
			}
		} else if e.S.BattleWeather&constants.BWeatherSun != 0 {
			e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_SolarPowerActivates)
			return true
		}
	case constants.AbilitySolarPower:
		if e.S.BattleWeather&constants.BWeatherSun != 0 {
			e.S.SetPassiveDamageAmount(battler, int32(e.GetNonDynamaxMaxHP(battler)/8))
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_SolarPowerActivates)
			return true
		}
	case constants.AbilityHydration:
		if e.S.BattleWeather&constants.BWeatherRain != 0 && e.HasWeatherEffect() && e.S.BattleMons[battler].Status1 != 0 {
			e.S.BattleMons[battler].Status1 = 0
			if mon := e.S.GetBattlerMon(battler); mon != nil {
				mon.Status = 0
			}
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_ShedSkinActivates)
			return true
		}
	case constants.AbilityShedSkin:
		if e.S.BattleMons[battler].Status1 != 0 && e.S.RNG.RandomUniform(rng.RNGShedSkin, 0, 2) == 0 {
			e.S.BattleMons[battler].Status1 = 0
			if mon := e.S.GetBattlerMon(battler); mon != nil {
				mon.Status = 0
			}
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_ShedSkinActivates)
			return true
		}
	case constants.AbilitySpeedBoost:
		if e.S.Struct.BattlerState[battler].IsFirstTurn != 2 &&
			e.CompareStat(battler, constants.StatSpeed, constants.MaxStatStage, constants.CmpLessThan, ability) {
			e.S.BattlerAttacker = battler
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 1, false)
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_AttackerAbilityStatRaiseEnd2)
			return true
		}
	case constants.AbilitySlowStart:
		if e.S.BattleMons[battler].Volatiles.SlowStartTimer > 0 {
			e.S.BattleMons[battler].Volatiles.SlowStartTimer--
			if e.S.BattleMons[battler].Volatiles.SlowStartTimer == 0 {
				e.S.RecordAbilityBattle(battler, ability)
				e.BattleScriptExecute(state.Script_BattleScript_SlowStartEnds)
				return true
			}
		}
	case constants.AbilityTruant:
		if e.S.BattleMons[battler].Volatiles.TruantSwitchInHack {
			e.S.BattleMons[battler].Volatiles.TruantSwitchInHack = false
		} else {
			e.S.BattleMons[battler].Volatiles.TruantCounter = !e.S.BattleMons[battler].Volatiles.TruantCounter
		}
	case constants.AbilityBadDreams:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if !e.S.IsBattlerAlly(battler, b) && e.S.IsBattlerAlive(b) &&
				(e.S.BattleMons[b].Status1&constants.Status1Sleep != 0 || e.GetBattlerAbility(b) == constants.AbilityComatose) &&
				!e.IsAbilityAndRecord(b, e.GetBattlerAbility(b), constants.AbilityMagicGuard) {
				e.S.RecordAbilityBattle(battler, ability)
				e.S.BattlerAttacker = battler
				e.BattleScriptExecute(state.Script_BattleScript_BadDreamsActivates)
				return true
			}
		}
	case constants.AbilityHarvest:
		ps := e.S.GetBattlerPartyState(battler)
		if e.S.BattleMons[battler].Item == constants.ItemNone && e.getItemPocket(ps.UsedHeldItem) == constants.PocketBerries {
			if (e.S.BattleWeather&constants.BWeatherSun != 0 && e.HasWeatherEffect()) || e.S.RNG.RandomUniform(rng.RNGHarvest, 0, 1) == 0 {
				e.S.LastUsedItem = ps.UsedHeldItem
				e.S.BattleMons[battler].Item = ps.UsedHeldItem
				ps.UsedHeldItem = constants.ItemNone
				e.S.RecordAbilityBattle(battler, ability)
				e.BattleScriptExecute(state.Script_BattleScript_HarvestActivates)
				return true
			}
		}
	case constants.AbilityMoody:
		if e.S.Struct.BattlerState[battler].IsFirstTurn == 2 {
			break
		}
		maxStat := constants.NumBattleStats
		if e.S.BattleCfg.MoodyAccEvasion >= constants.Gen8 {
			maxStat = constants.NumStats
		}
		var upCands, downCands []constants.Stat
		for st := constants.StatAtk; st < maxStat; st++ {
			if e.CompareStat(battler, st, constants.MaxStatStage, constants.CmpLessThan, ability) {
				upCands = append(upCands, st)
			}
			if e.CompareStat(battler, st, constants.MinStatStage, constants.CmpGreaterThan, ability) {
				downCands = append(downCands, st)
			}
		}
		if len(upCands) > 0 || len(downCands) > 0 {
			var upStat, downStat constants.Stat
			if len(upCands) > 0 {
				upStat = upCands[e.S.RNG.RandomUniform(rng.RNGMoodyIncrease, 0, uint32(len(upCands)-1))]
				e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(upStat), 2, false)
			} else {
				e.S.Scripting.StatChanger = 0
			}
			var filteredDown []constants.Stat
			for _, st := range downCands {
				if st != upStat {
					filteredDown = append(filteredDown, st)
				}
			}
			if len(filteredDown) > 0 {
				downStat = filteredDown[e.S.RNG.RandomUniform(rng.RNGMoodyDecrease, 0, uint32(len(filteredDown)-1))]
				e.S.Scripting.SavedStatChanger = state.EncodeStatChanger(uint8(downStat), 1, true)
			} else {
				e.S.Scripting.SavedStatChanger = 0
			}
			e.S.BattlerAttacker = battler
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_MoodyActivates)
			return true
		}
	case constants.AbilityHealer:
		partner := constants.BattlePartner(battler)
		if e.S.IsDoubleBattle() && e.S.IsBattlerAlive(partner) && e.S.BattleMons[partner].Status1 != 0 &&
			e.S.RNG.RandomPercentage(rng.RNGHealer, 30) {
			e.S.EffectBattler = partner
			e.S.BattleMons[partner].Status1 = 0
			if mon := e.S.GetBattlerMon(partner); mon != nil {
				mon.Status = 0
			}
			e.S.RecordAbilityBattle(battler, ability)
			e.BattleScriptExecute(state.Script_BattleScript_HealerActivates)
			return true
		}
	}

	return false
}

func (e *Engine) abilityEffectMoveEnd(battlerDef constants.BattlerID, abilityDef constants.Ability, move constants.Move) bool {
	atk := e.S.BattlerAttacker
	if !e.S.IsBattlerTurnDamaged(battlerDef) {
		return false
	}
	abAtk := e.GetBattlerAbility(atk)
	heAtk := e.GetBattlerHoldEffect(atk)
	contact := e.IsMoveMakingContact(atk, battlerDef, abAtk, heAtk, move)
	moveType := e.GetBattleMoveType(move)

	e.S.BattlerAbility = battlerDef
	e.S.Scripting.Battler = battlerDef
	e.S.LastUsedAbility = abilityDef

	switch abilityDef {
	case constants.AbilityRoughSkin, constants.AbilityIronBarbs:
		if contact && e.S.IsBattlerAlive(atk) && !e.IsAbilityAndRecord(atk, abAtk, constants.AbilityMagicGuard) {
			div := uint32(8)
			if e.S.BattleCfg.RoughSkinDmg < constants.Gen4 {
				div = 16
			}
			e.S.SetPassiveDamageAmount(atk, int32(e.GetNonDynamaxMaxHP(atk)/div))
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_RoughSkinActivates)
			return true
		}
	case constants.AbilityAftermath:
		if contact && !e.S.IsBattlerAlive(battlerDef) && e.S.IsBattlerAlive(atk) {
			if damp := e.IsAbilityOnField(constants.AbilityDamp); damp != 0 {
				e.S.BattlerAbility = constants.BattlerID(damp - 1)
				e.S.LastUsedAbility = constants.AbilityDamp
				e.S.RecordAbilityBattle(e.S.BattlerAbility, constants.AbilityDamp)
				e.BattleScriptCall(state.Script_BattleScript_DampPreventsAftermath)
				return true
			}
			if !e.IsAbilityAndRecord(atk, abAtk, constants.AbilityMagicGuard) {
				e.S.SetPassiveDamageAmount(atk, int32(e.GetNonDynamaxMaxHP(atk)/4))
				e.S.RecordAbilityBattle(battlerDef, abilityDef)
				e.BattleScriptCall(state.Script_BattleScript_AftermathDmg)
				return true
			}
		}
	case constants.AbilityStatic:
		if contact && e.S.IsBattlerAlive(atk) && e.S.RNG.RandomPercentage(rng.RNGStatic, 30) &&
			e.CanBeParalyzed(battlerDef, atk, abAtk) {
			e.S.EffectBattler = atk
			e.S.Scripting.MoveEffect = constants.MoveEffectParalysis
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_AbilityStatusEffect)
			return true
		}
	case constants.AbilityFlameBody:
		if contact && e.S.IsBattlerAlive(atk) && e.S.RNG.RandomPercentage(rng.RNGFlameBody, 30) &&
			e.CanBeBurned(battlerDef, atk, abAtk) {
			e.S.EffectBattler = atk
			e.S.Scripting.MoveEffect = constants.MoveEffectBurn
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_AbilityStatusEffect)
			return true
		}
	case constants.AbilityPoisonPoint:
		if contact && e.S.IsBattlerAlive(atk) && e.S.RNG.RandomPercentage(rng.RNGPoisonPoint, 30) &&
			e.CanBePoisoned(battlerDef, atk, abilityDef, abAtk) {
			e.S.EffectBattler = atk
			e.S.Scripting.MoveEffect = constants.MoveEffectPoison
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_AbilityStatusEffect)
			return true
		}
	case constants.AbilityGooey, constants.AbilityTanglingHair:
		if contact && e.S.IsBattlerAlive(atk) && e.CompareStat(atk, constants.StatSpeed, constants.MinStatStage, constants.CmpGreaterThan, abAtk) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 1, true)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_GooeyActivates)
			return true
		}
	case constants.AbilityStamina:
		if e.S.IsBattlerAlive(battlerDef) && e.CompareStat(battlerDef, constants.StatDef, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatDef), 1, false)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_TargetAbilityStatRaiseRet)
			return true
		}
	case constants.AbilityJustified:
		if moveType == constants.TypeDark && e.S.IsBattlerAlive(battlerDef) && e.CompareStat(battlerDef, constants.StatAtk, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatAtk), 1, false)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_TargetAbilityStatRaiseRet)
			return true
		}
	case constants.AbilityRattled:
		if (moveType == constants.TypeBug || moveType == constants.TypeGhost || moveType == constants.TypeDark) &&
			e.S.IsBattlerAlive(battlerDef) && e.CompareStat(battlerDef, constants.StatSpeed, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 1, false)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_TargetAbilityStatRaiseRet)
			return true
		}
	case constants.AbilityWaterCompaction:
		if moveType == constants.TypeWater && e.S.IsBattlerAlive(battlerDef) && e.CompareStat(battlerDef, constants.StatDef, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatDef), 2, false)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_TargetAbilityStatRaiseRet)
			return true
		}
	case constants.AbilityWeakArmor:
		if e.IsBattleMovePhysical(move) && e.S.IsBattlerAlive(battlerDef) {
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_WeakArmorActivates)
			return true
		}
	case constants.AbilityMummy, constants.AbilityLingeringAroma:
		if contact && e.S.IsBattlerAlive(atk) && abAtk != abilityDef && (e.S.Snap == nil || !e.S.Snap.Abilities[abAtk].CantBeOverwritten) {
			e.S.BattleMons[atk].Ability = abilityDef
			e.S.BattleMons[atk].Volatiles.OverwrittenAbility = abilityDef
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_MummyActivates)
			return true
		}
	case constants.AbilitySteamEngine:
		if (moveType == constants.TypeFire || moveType == constants.TypeWater) && e.S.IsBattlerAlive(battlerDef) &&
			e.CompareStat(battlerDef, constants.StatSpeed, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 6, false)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_TargetAbilityStatRaiseRet)
			return true
		}
	case constants.AbilityThermalExchange:
		if moveType == constants.TypeFire && e.S.IsBattlerAlive(battlerDef) &&
			e.CompareStat(battlerDef, constants.StatAtk, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatAtk), 1, false)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_TargetAbilityStatRaiseRet)
			return true
		}
	case constants.AbilityAngerPoint:
		if e.S.SpecialStatuses[battlerDef].CriticalHit && e.S.IsBattlerAlive(battlerDef) &&
			e.CompareStat(battlerDef, constants.StatAtk, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.BattleMons[battlerDef].StatStages[constants.StatAtk] = constants.MaxStatStage
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_TargetsStatWasMaxedOut)
			return true
		}
	case constants.AbilityIllusion:
		if e.tryClearIllusion(battlerDef) {
			return true
		}
	}

	return false
}

func (e *Engine) abilityEffectMoveEndAttacker(battlerAtk constants.BattlerID, abilityAtk constants.Ability, move constants.Move) bool {
	def := e.S.BattlerTarget
	if !e.S.IsBattlerAlive(def) || !e.S.IsBattlerTurnDamaged(def) {
		return false
	}
	abDef := e.GetBattlerAbility(def)
	heAtk := e.GetBattlerHoldEffect(battlerAtk)

	switch abilityAtk {
	case constants.AbilityPoisonTouch:
		if e.IsMoveMakingContact(battlerAtk, def, abilityAtk, heAtk, move) &&
			e.S.RNG.RandomPercentage(rng.RNGPoisonTouch, 30) &&
			e.CanBePoisoned(battlerAtk, def, abilityAtk, abDef) {
			e.S.EffectBattler = def
			e.S.Scripting.Battler = battlerAtk
			e.S.BattlerAbility = battlerAtk
			e.S.LastUsedAbility = abilityAtk
			e.S.Scripting.MoveEffect = constants.MoveEffectPoison
			e.S.RecordAbilityBattle(battlerAtk, abilityAtk)
			e.BattleScriptCall(state.Script_BattleScript_AbilityStatusEffect)
			return true
		}
	case constants.AbilityToxicChain:
		if e.S.RNG.RandomPercentage(rng.RNGToxicChain, 30) && e.CanBePoisoned(battlerAtk, def, abilityAtk, abDef) {
			e.S.EffectBattler = def
			e.S.Scripting.Battler = battlerAtk
			e.S.BattlerAbility = battlerAtk
			e.S.LastUsedAbility = abilityAtk
			e.S.Scripting.MoveEffect = constants.MoveEffectToxic
			e.S.RecordAbilityBattle(battlerAtk, abilityAtk)
			e.BattleScriptCall(state.Script_BattleScript_AbilityStatusEffect)
			return true
		}
	case constants.AbilityStench:
		if e.S.RNG.RandomPercentage(rng.RNGStench, 10) && !e.HasBattlerActedThisTurn(def) {
			pc, _ := e.resolveCursorPC()
			e.SetMoveEffect(battlerAtk, def, constants.MoveEffectFlinch, pc, constants.EffectPrimary)
			return true
		}
	}
	return false
}

func (e *Engine) abilityEffectFormChangeOnHit(battlerDef constants.BattlerID, abilityDef constants.Ability) bool {
	if !e.S.IsBattlerAlive(battlerDef) {
		return false
	}
	if !e.TryBattleFormChange(battlerDef, constants.FormChangeBattleHitByMoveCategory, abilityDef) {
		return false
	}
	e.S.Scripting.Battler = battlerDef
	e.S.BattlerAbility = battlerDef
	e.S.LastUsedAbility = abilityDef
	e.S.RecordAbilityBattle(battlerDef, abilityDef)
	switch abilityDef {
	case constants.AbilityDisguise:
		e.BattleScriptCall(state.Script_BattleScript_BattlerFormChangeDisguise)
	case constants.AbilityIceFace:
		e.BattleScriptCall(state.Script_BattleScript_IceFaceNullsDamage)
	default:
		e.BattleScriptCall(state.Script_BattleScript_BattlerFormChange)
	}
	return true
}

func (e *Engine) abilityEffectColorChange(battlerDef constants.BattlerID, abilityDef constants.Ability, move constants.Move) bool {
	if !e.S.IsBattlerAlive(battlerDef) || !e.S.IsBattlerTurnDamaged(battlerDef) {
		return false
	}
	e.S.BattlerAbility = battlerDef
	e.S.Scripting.Battler = battlerDef
	e.S.LastUsedAbility = abilityDef

	switch abilityDef {
	case constants.AbilityColorChange:
		mt := e.GetBattleMoveType(move)
		if mt != constants.TypeMystery && mt != constants.TypeNone && !e.HasAnyType(battlerDef, false, mt) && e.GetActiveGimmick(battlerDef) != state.GimmickTera {
			e.S.BattleMons[battlerDef].SetType(mt)
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffType, TypeID: mt}
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_ColorChangeActivates)
			return true
		}
	case constants.AbilityBerserk:
		if e.HadMoreThanHalfHPNowDoesnt(battlerDef) && e.CompareStat(battlerDef, constants.StatSpAtk, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpAtk), 1, false)
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_BerserkActivates)
			return true
		}
	case constants.AbilityAngerShell:
		if e.HadMoreThanHalfHPNowDoesnt(battlerDef) {
			e.S.RecordAbilityBattle(battlerDef, abilityDef)
			e.BattleScriptCall(state.Script_BattleScript_AngerShellActivates)
			return true
		}
	}
	return false
}

func (e *Engine) abilityEffectMoveEndFoesFainted(battlerAtk constants.BattlerID, abilityAtk constants.Ability) bool {
	if !e.S.IsBattlerAlive(battlerAtk) || e.NoAliveMonsForEitherParty() {
		return false
	}
	e.S.BattlerAbility = battlerAtk
	e.S.Scripting.Battler = battlerAtk
	e.S.LastUsedAbility = abilityAtk

	switch abilityAtk {
	case constants.AbilityMoxie, constants.AbilityChillingNeigh, constants.AbilityAsOneIceRider:
		if n := e.NumFaintedBattlersByAttacker(battlerAtk); n > 0 &&
			e.CompareStat(battlerAtk, constants.StatAtk, constants.MaxStatStage, constants.CmpLessThan, abilityAtk) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatAtk), uint8(n), false)
			e.S.RecordAbilityBattle(battlerAtk, abilityAtk)
			e.BattleScriptCall(state.Script_BattleScript_RaiseStatOnFaintingTarget)
			return true
		}
	case constants.AbilityGrimNeigh, constants.AbilityAsOneShadowRider:
		if n := e.NumFaintedBattlersByAttacker(battlerAtk); n > 0 &&
			e.CompareStat(battlerAtk, constants.StatSpAtk, constants.MaxStatStage, constants.CmpLessThan, abilityAtk) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpAtk), uint8(n), false)
			e.S.RecordAbilityBattle(battlerAtk, abilityAtk)
			e.BattleScriptCall(state.Script_BattleScript_RaiseStatOnFaintingTarget)
			return true
		}
	case constants.AbilityBeastBoost:
		if n := e.NumFaintedBattlersByAttacker(battlerAtk); n > 0 {
			stat := e.GetParadoxHighestStatID(battlerAtk)
			if e.CompareStat(battlerAtk, stat, constants.MaxStatStage, constants.CmpLessThan, abilityAtk) {
				e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat), uint8(n), false)
				e.S.RecordAbilityBattle(battlerAtk, abilityAtk)
				e.BattleScriptCall(state.Script_BattleScript_RaiseStatOnFaintingTarget)
				return true
			}
		}
	case constants.AbilityMagician:
		def := e.S.BattlerTarget
		if e.S.BattleMons[battlerAtk].Item == constants.ItemNone && e.S.BattleMons[def].Item != constants.ItemNone &&
			e.S.IsBattlerTurnDamaged(def) &&
			e.CanBattlerGetOrLoseItem(battlerAtk, def, e.S.BattleMons[def].Item) &&
			e.CanBattlerGetOrLoseItem(def, battlerAtk, e.S.BattleMons[def].Item) {
			e.bestowItem(def, battlerAtk)
			e.S.RecordAbilityBattle(battlerAtk, abilityAtk)
			e.BattleScriptCall(state.Script_BattleScript_MagicianActivates)
			return true
		}
	}
	return false
}

// NumFaintedBattlersByAttacker cuenta los combatientes debilitados tras recibir daño este turno
// (PBH: NumFaintedBattlersByAttacker en src/battle_util.c:2291-2305).
func (e *Engine) NumFaintedBattlersByAttacker(battlerAtk constants.BattlerID) uint32 {
	var count uint32
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if b == battlerAtk {
			continue
		}
		if e.S.IsBattlerTurnDamaged(b) && !e.S.IsBattlerAlive(b) {
			count++
		}
	}
	return count
}
