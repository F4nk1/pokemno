// PBH Ref: src/battle_script_commands.c (BS_* nativos S..W y utilidades de soporte)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

func (e *Engine) execNativeCommandPartB(ins state.ScriptInstr, nextPC uint32) {
	switch ins.NativeID {
	case state.Native_BS_SaveAttacker:
		if int(e.S.Struct.SavedAttackerCount) < len(e.S.Struct.SavedBattlerAttacker) {
			e.S.Struct.SavedBattlerAttacker[e.S.Struct.SavedAttackerCount] = e.S.BattlerAttacker
			e.S.Struct.SavedAttackerCount++
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_SaveBattlerItem:
		e.S.History.HeldItems[e.S.BattlerTarget] = e.S.BattleMons[e.S.BattlerTarget].Item
		e.setCursorPC(nextPC)
	case state.Native_BS_SaveTarget:
		if int(e.S.Struct.SavedTargetCount) < len(e.S.Struct.SavedBattlerTarget) {
			e.S.Struct.SavedBattlerTarget[e.S.Struct.SavedTargetCount] = e.S.BattlerTarget
			e.S.Struct.SavedTargetCount++
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_SetAlreadyStatusedMoveAttempt:
		e.S.Struct.BattlerState[e.S.BattlerAttacker].AlreadyStatusedMoveAttempt = true
		e.setCursorPC(nextPC)
	case state.Native_BS_SetAttackerToStickyWebUser:
		e.S.BattlerAttacker = e.S.BattlerTarget
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 1, true)
		side := e.S.GetBattlerSide(e.S.BattlerTarget)
		if id := e.S.SideTimers[side].StickyWebBattlerID; id != 0xFF {
			e.S.BattlerAttacker = id
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_SetAuroraVeil:
		e.bsSetAuroraVeil(nextPC)
	case state.Native_BS_SetLastUsedItem:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		e.S.LastUsedItem = e.S.BattleMons[b].Item
		e.setCursorPC(nextPC)
	case state.Native_BS_SetLuckyChant:
		side := e.S.GetBattlerSide(e.S.BattlerAttacker)
		if e.S.SideStatuses[side]&constants.SideStatusLuckyChant == 0 {
			e.S.SideStatuses[side] |= constants.SideStatusLuckyChant
			e.S.SideTimers[side].LuckyChantTimer = 5
			e.setCursorPC(nextPC)
		} else {
			e.jumpToTarget(ins)
		}
	case state.Native_BS_SetMagicCoatTarget:
		e.S.Struct.AttackerBeforeBounce = e.S.BattlerAttacker
		e.S.Scripting.Battler = e.S.BattlerAttacker
		e.S.BattlerAttacker = e.S.BattlerTarget
		e.S.BattlerTarget = e.S.Struct.AttackerBeforeBounce
		e.S.Struct.EventState.AtkCanceler = 0
		e.S.Struct.EventState.AtkCancelerBattler = 0
		e.setCursorPC(nextPC)
	case state.Native_BS_SetMoveResultFlags:
		e.S.Struct.MoveResultFlags[e.S.BattlerTarget] = constants.MoveResult(ins.Args[0])
		e.setCursorPC(nextPC)
	case state.Native_BS_SetPledge:
		e.bsSetPledge(ins, nextPC)
	case state.Native_BS_SetPledgeStatus:
		e.bsSetPledgeStatus(ins, nextPC)
	case state.Native_BS_SetPoltergeistMessage:
		item := e.S.BattleMons[e.S.BattlerTarget].Item
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffItem, ItemID: item}
		e.S.LastUsedItem = item
		e.setCursorPC(nextPC)
	case state.Native_BS_SetSteelsurge:
		side := e.S.GetBattlerSide(e.S.BattlerTarget)
		if e.isHazardOnSide(side, constants.HazardsSteelsurge) {
			e.jumpToTarget(ins)
		} else {
			e.pushHazardToQueue(side, constants.HazardsSteelsurge)
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_SetTeleportOutcome:
		e.bsSetTeleportOutcome(ins, nextPC)
	case state.Native_BS_SetTerrain:
		e.bsSetTerrain(ins, nextPC)
	case state.Native_BS_SetTracedAbility:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		traced := e.S.Struct.TracedAbility[b]
		e.S.BattleMons[b].Ability = traced
		e.S.BattleMons[b].Volatiles.OverwrittenAbility = traced
		e.setCursorPC(nextPC)
	case state.Native_BS_SetZEffect:
		e.SetZEffect()
	case state.Native_BS_ShowAbilityPopup, state.Native_BS_UpdateAbilityPopup,
		state.Native_BS_UpdateNick, state.Native_BS_VolumeDown, state.Native_BS_VolumeUp,
		state.Native_BS_WaitCry, state.Native_BS_WaitFanfare:
		e.setCursorPC(nextPC)
	case state.Native_BS_SkyDropYawn:
		e.bsSkyDropYawn(nextPC)
	case state.Native_BS_SpectralThiefPrintStats:
		e.bsSpectralThiefPrintStats(nextPC)
	case state.Native_BS_StatTextBuffer:
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: e.S.BattleCommunication[0]}
		e.setCursorPC(nextPC)
	case state.Native_BS_StoreHealingWish:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if e.S.Snap.GetMoveEffect(e.S.CurrentMove) == constants.EffectLunarDance {
			e.S.Struct.BattlerState[b].StoredLunarDance = true
		} else {
			e.S.Struct.BattlerState[b].StoredHealingWish = true
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_SwapStats:
		e.bsSwapStats(ins, nextPC)
	case state.Native_BS_SwitchinAbilities:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		ab := e.GetBattlerAbility(b)
		e.setCursorPC(nextPC)
		e.AbilityBattleEffects(state.AbilityEffectTeraShift, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectNeutralizingGas, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectUnnerve, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectOnSwitchIn, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectImmunity, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectCommander, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectOnWeather, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectOnTerrain, b, ab, constants.MoveNone, true)
		e.AbilityBattleEffects(state.AbilityEffectOpportunist, b, ab, constants.MoveNone, true)
	case state.Native_BS_TryActivateAbilityShield:
		e.bsTryActivateAbilityShield(ins, nextPC)
	case state.Native_BS_TryActivateAbilityWithAbilityShield:
		e.bsTryActivateAbilityWithAbilityShield(ins, nextPC)
	case state.Native_BS_TryActivateReceiver:
		e.bsTryActivateReceiver(ins, nextPC)
	case state.Native_BS_TryActivateSoulheart:
		e.bsTryActivateSoulheart(nextPC)
	case state.Native_BS_TryAcupressure:
		e.bsTryAcupressure(ins, nextPC)
	case state.Native_BS_TryAfterYou:
		e.bsTryAfterYou(ins, nextPC)
	case state.Native_BS_TryAllySwitch:
		e.bsTryAllySwitch(ins, nextPC)
	case state.Native_BS_TryAutotomize:
		if e.GetBattlerWeight(e.S.BattlerAttacker) > 1 {
			e.S.BattleMons[e.S.BattlerAttacker].Volatiles.AutotomizeCount++
			e.setCursorPC(nextPC)
		} else {
			e.jumpToTarget(ins)
		}
	case state.Native_BS_TryBestow:
		e.bsTryBestow(ins, nextPC)
	case state.Native_BS_TryBoosterEnergy:
		onFieldStatus := uint8(ins.Args[0])
		triggered := false
		for orderNum := uint8(0); orderNum < e.S.BattlersCount; orderNum++ {
			b := e.S.BattlerByTurnOrder[orderNum]
			he := e.GetBattlerHoldEffect(b)
			if he != constants.HoldEffectBoosterEnergy {
				continue
			}
			ab := e.GetBattlerAbility(b)
			if !(ab == constants.AbilityProtosynthesis && onFieldStatus != 2) &&
				!(ab == constants.AbilityQuarkDrive && onFieldStatus != 1) {
				continue
			}
			if e.ItemBattleEffects(b, 0, he, TimingOnEffect) != state.ItemNoEffect {
				triggered = true
				break
			}
		}
		if !triggered {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_TryDefog:
		e.bsTryDefog(ins, nextPC)
	case state.Native_BS_TryElectrify:
		if e.HasBattlerActedThisTurn(e.S.BattlerTarget) {
			e.jumpToTarget(ins)
		} else {
			e.S.BattleMons[e.S.BattlerTarget].Volatiles.Electrified = true
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_TryEndNeutralizingGas:
		e.bsTryEndNeutralizingGas(nextPC)
	case state.Native_BS_TryEntrainment:
		e.bsTryEntrainment(ins, nextPC)
	case state.Native_BS_TryFlingHoldEffect:
		e.bsTryFlingHoldEffect(nextPC)
	case state.Native_BS_TryFriskMessage:
		e.bsTryFriskMessage(nextPC)
	case state.Native_BS_TryHealPulse:
		e.bsTryHealPulse(ins, nextPC)
	case state.Native_BS_TryHealQuarterHealth:
		e.bsTryHealQuarterHealth(ins, nextPC)
	case state.Native_BS_TryIllusionOff:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if e.tryClearIllusion(b) {
			return
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_TryInstruct:
		e.bsTryInstruct(ins, nextPC)
	case state.Native_BS_TryPsychoShift:
		e.bsTryPsychoShift(ins, nextPC)
	case state.Native_BS_TryQuash:
		e.bsTryQuash(ins, nextPC)
	case state.Native_BS_TryRecycleBerry:
		e.bsTryRecycleBerry(ins, nextPC)
	case state.Native_BS_TryReflectType:
		e.bsTryReflectType(ins, nextPC)
	case state.Native_BS_TryRevertWeatherForm:
		t := e.S.BattlerTarget
		if e.S.IsBattlerAlive(t) && e.TryBattleFormChange(t, constants.FormChangeBattleWeather, e.GetBattlerAbility(t)) {
			e.S.Scripting.Battler = t
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_TargetFormChangeWithStringNoPopup)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_TryRevivalBlessing:
		e.bsTryRevivalBlessing(ins, nextPC)
	case state.Native_BS_TryRoomService:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		he := e.GetBattlerHoldEffect(b)
		if he != constants.HoldEffectRoomService || e.ItemBattleEffects(b, 0, he, TimingOnEffect) == state.ItemNoEffect {
			e.jumpToTarget(ins)
		}
	case state.Native_BS_TrySetConfusion:
		e.bsTrySetConfusion(ins, nextPC)
	case state.Native_BS_TrySetEffectSpore:
		e.bsTrySetEffectSpore(ins, nextPC)
	case state.Native_BS_TrySetEscapePrevention:
		t := e.S.BattlerTarget
		if !e.S.BattleMons[t].Volatiles.EscapePrevention {
			e.S.BattleMons[t].Volatiles.EscapePrevention = true
			e.S.BattleMons[t].Volatiles.BattlerPreventingEscape = e.S.BattlerAttacker
			e.S.EffectBattler = t
			e.setCursorPC(nextPC)
		} else {
			e.jumpToTarget(ins)
		}
	case state.Native_BS_TrySetFairyLock:
		if e.S.FieldStatuses&constants.StatusFieldFairyLock != 0 {
			e.jumpToTarget(ins)
		} else {
			e.S.FieldStatuses |= constants.StatusFieldFairyLock
			e.S.FieldTimers.FairyLockTimer = 2
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_TrySetInfatuation:
		e.bsTrySetInfatuation(ins, nextPC)
	case state.Native_BS_TrySetOctolock:
		t := e.S.BattlerTarget
		if e.S.BattleMons[t].Volatiles.Octolock {
			e.jumpToTarget(ins)
		} else {
			e.S.BattleMons[t].Volatiles.Octolock = true
			e.S.BattleMons[t].Volatiles.OctolockedBy = e.S.BattlerAttacker
			e.S.BattleMons[t].Volatiles.EscapePrevention = true
			e.S.BattleMons[t].Volatiles.BattlerPreventingEscape = e.S.BattlerAttacker
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_TrySetParalysis:
		e.trySetParalysis(ins, nextPC)
	case state.Native_BS_TrySetPoison:
		e.trySetPoison(ins, nextPC)
	case state.Native_BS_TrySetPoisonParalyzis:
		if e.S.RNG.RandomUniform(rng.RNGGMaxStunShock, 0, 1) == 0 {
			e.trySetParalysis(ins, nextPC)
		} else {
			e.trySetPoison(ins, nextPC)
		}
	case state.Native_BS_TrySetTorment:
		t := e.S.BattlerTarget
		if !e.S.BattleMons[t].Volatiles.Torment && e.IsAbilityOnSide(t, constants.AbilityAromaVeil) == 0 {
			e.S.BattleMons[t].Volatiles.Torment = true
			e.S.BattleMons[t].Volatiles.TormentTimer = e.S.BattleCfg.TormentTimer
			e.S.EffectBattler = t
			e.setCursorPC(nextPC)
		} else {
			e.jumpToTarget(ins)
		}
	case state.Native_BS_TrySoak:
		e.bsTrySoak(ins, nextPC)
	case state.Native_BS_TrySymbiosis:
		e.bsTrySymbiosis(ins, nextPC)
	case state.Native_BS_TryTarShot:
		t := e.S.BattlerTarget
		if e.S.BattleMons[t].Volatiles.TarShot || e.GetActiveGimmick(t) == state.GimmickTera {
			e.jumpToTarget(ins)
		} else {
			e.S.BattleMons[t].Volatiles.TarShot = true
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_TryTerrainSeed:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		he := e.GetBattlerHoldEffect(b)
		if he != constants.HoldEffectTerrainSeed || e.ItemBattleEffects(b, 0, he, TimingOnEffect) == state.ItemNoEffect {
			e.jumpToTarget(ins)
		}
	case state.Native_BS_TryThirdType:
		e.bsTryThirdType(ins, nextPC)
	case state.Native_BS_TryTidyUp:
		e.bsTryTidyUp(ins, nextPC)
	case state.Native_BS_TryToClearPrimalWeather:
		e.bsTryToClearPrimalWeather(nextPC)
	case state.Native_BS_TryTrainerSlideDynamaxMsg,
		state.Native_BS_TryTrainerSlideMegaEvolutionMsg,
		state.Native_BS_TryTrainerSlideMsgFirstOff,
		state.Native_BS_TryTrainerSlideMsgLastOn,
		state.Native_BS_TryTrainerSlideZMoveMsg,
		state.Native_BS_TryTriggerStatusForm:
		e.setCursorPC(nextPC)
	case state.Native_BS_TryWindRiderPower:
		e.bsTryWindRiderPower(ins, nextPC)
	case state.Native_BS_UndoDynamax:
		e.bsUndoDynamax(ins, nextPC)
	case state.Native_BS_UpdateChoiceMoveOnLvlUp:
		e.bsUpdateChoiceMoveOnLvlUp(nextPC)
	case state.Native_BS_UpdateDynamax:
		e.bsUpdateDynamax(nextPC)
	default:
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsSetAuroraVeil(nextPC uint32) {
	atk := e.S.BattlerAttacker
	side := e.S.GetBattlerSide(atk)
	if e.S.SideStatuses[side]&constants.SideStatusAuroraVeil != 0 {
		e.S.Struct.MoveResultFlags[e.S.BattlerTarget] |= constants.MoveResultMissed
		e.S.BattleCommunication[constants.MultistringChooser] = 0
	} else {
		e.S.SideStatuses[side] |= constants.SideStatusAuroraVeil
		if e.GetBattlerHoldEffect(atk) == constants.HoldEffectLightClay {
			e.S.SideTimers[side].AuroraVeilTimer = 8
		} else {
			e.S.SideTimers[side].AuroraVeilTimer = 5
		}
		e.S.BattleCommunication[constants.MultistringChooser] = 5
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsSetPledge(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	partner := constants.BattlePartner(atk)
	partnerMove := e.S.ChosenMoveByBattler[partner]
	if e.S.Struct.PledgeMove && !e.S.Struct.UnableToUseMove {
		switch {
		case (e.S.CurrentMove == constants.MoveGrassPledge && partnerMove == constants.MoveWaterPledge) ||
			(e.S.CurrentMove == constants.MoveWaterPledge && partnerMove == constants.MoveGrassPledge):
			e.S.CurrentMove = constants.MoveGrassPledge
			e.setCursorScript(state.Script_BattleScript_EffectCombinedPledge_Grass)
		case (e.S.CurrentMove == constants.MoveFirePledge && partnerMove == constants.MoveGrassPledge) ||
			(e.S.CurrentMove == constants.MoveGrassPledge && partnerMove == constants.MoveFirePledge):
			e.S.CurrentMove = constants.MoveFirePledge
			e.setCursorScript(state.Script_BattleScript_EffectCombinedPledge_Fire)
		case (e.S.CurrentMove == constants.MoveWaterPledge && partnerMove == constants.MoveFirePledge) ||
			(e.S.CurrentMove == constants.MoveFirePledge && partnerMove == constants.MoveWaterPledge):
			e.S.CurrentMove = constants.MoveWaterPledge
			e.setCursorScript(state.Script_BattleScript_EffectCombinedPledge_Water)
		default:
			e.setCursorPC(nextPC)
		}
		e.S.BattleCommunication[constants.MsgDisplay] = 0
		return
	}
	if e.S.ChosenActionByBattler[partner] == state.BActionUseMove &&
		e.S.IsDoubleBattle() && e.S.IsBattlerAlive(partner) &&
		!e.HasBattlerActedThisTurn(partner) && !e.S.Struct.UnableToUseMove &&
		e.S.CurrentMove != partnerMove &&
		e.S.Snap.GetMoveEffect(partnerMove) == constants.EffectPledge {
		var currIdx uint8
		for i := uint8(0); i < e.S.BattlersCount; i++ {
			if e.S.BattlerByTurnOrder[i] == atk {
				currIdx = i + 1
				break
			}
		}
		var newOrder [constants.MaxBattlersCount]constants.BattlerID
		k := 0
		for i := currIdx; i < e.S.BattlersCount; i++ {
			if e.S.BattlerByTurnOrder[i] != partner {
				newOrder[k] = e.S.BattlerByTurnOrder[i]
				k++
			}
		}
		if currIdx < e.S.BattlersCount {
			e.S.BattlerByTurnOrder[currIdx] = partner
			currIdx++
			for i := 0; i < k && currIdx < e.S.BattlersCount; i++ {
				e.S.BattlerByTurnOrder[currIdx] = newOrder[i]
				currIdx++
			}
		}
		e.S.Struct.PledgeMove = true
		e.S.Scripting.Battler = partner
		e.setCursorPC(nextPC)
		return
	}
	e.S.Struct.PledgeMove = false
	e.jumpToTarget(ins)
}

func (e *Engine) bsSetPledgeStatus(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	side := e.S.GetBattlerSide(b)
	flag := constants.SideStatus(ins.Args[1])
	e.S.Struct.PledgeMove = false
	if e.S.SideStatuses[side]&flag == 0 {
		e.S.SideStatuses[side] |= flag
		switch flag {
		case constants.SideStatusRainbow:
			e.S.SideTimers[side].RainbowTimer = 4
		case constants.SideStatusSeaOfFire:
			e.S.SideTimers[side].SeaOfFireTimer = 4
		case constants.SideStatusSwamp:
			e.S.SideTimers[side].SwampTimer = 4
		}
		e.setCursorPC(nextPC)
	} else {
		e.setCursorScript(state.Script_BattleScript_MoveEnd)
	}
}

func (e *Engine) bsSetTeleportOutcome(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if !e.S.IsOnPlayerSide(b) && e.S.IsBattlerAlive(constants.BattlePartner(b)) {
		e.S.AbsentBattlerFlags |= 1 << uint(b)
		e.S.HitMarker |= constants.HitMarkerFainted(b)
		e.S.BattleMons[b].HP = 0
		if mon := e.S.GetBattlerMon(b); mon != nil {
			mon.HP = 0
		}
		e.FaintClearSetData(b)
	} else if e.S.IsOnPlayerSide(b) {
		e.S.BattleOutcome = constants.BOutcomePlayerTeleported
	} else {
		e.S.BattleOutcome = constants.BOutcomeMonTeleported
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsSetTerrain(ins state.ScriptInstr, nextPC uint32) {
	var flag constants.FieldStatus
	switch e.S.Snap.GetMoveEffect(e.S.CurrentMove) {
	case constants.EffectMistyTerrain:
		if e.S.FieldStatuses&constants.StatusFieldMistyTerrain == 0 {
			flag = constants.StatusFieldMistyTerrain
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgTerrainSetMisty)
		}
	case constants.EffectGrassyTerrain:
		if e.S.FieldStatuses&constants.StatusFieldGrassyTerrain == 0 {
			flag = constants.StatusFieldGrassyTerrain
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgTerrainSetGrassy)
		}
	case constants.EffectElectricTerrain:
		if e.S.FieldStatuses&constants.StatusFieldElectricTerrain == 0 {
			flag = constants.StatusFieldElectricTerrain
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgTerrainSetElectric)
		}
	case constants.EffectPsychicTerrain:
		if e.S.FieldStatuses&constants.StatusFieldPsychicTerrain == 0 {
			flag = constants.StatusFieldPsychicTerrain
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgTerrainSetPsychic)
		}
	}
	if e.S.Struct.IsSkyBattle || flag == 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.FieldStatuses &^= constants.StatusFieldTerrainAny
	e.S.FieldStatuses |= flag
	if e.GetBattlerHoldEffect(e.S.BattlerAttacker) == constants.HoldEffectTerrainExtender {
		e.S.FieldTimers.TerrainTimer = 8
	} else {
		e.S.FieldTimers.TerrainTimer = 5
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsSkyDropYawn(nextPC uint32) {
	eff := e.S.EffectBattler
	skyTarget := e.S.Struct.SkyDropTargets[eff]
	if skyTarget != state.SkyDropNoTarget && e.S.BattleMons[eff].Volatiles.SemiInvulnerable != constants.StateSkyDrop {
		targetID := constants.BattlerID(skyTarget)
		e.S.EffectBattler = targetID
		if targetID < constants.MaxBattlersCount {
			if back := constants.BattlerID(e.S.Struct.SkyDropTargets[targetID]); back < constants.MaxBattlersCount {
				e.S.Struct.SkyDropTargets[back] = state.SkyDropNoTarget
			}
			e.S.Struct.SkyDropTargets[targetID] = state.SkyDropNoTarget
		}
		if e.S.BattleMons[e.S.EffectBattler].Volatiles.RampageTurns != 0 && e.CanBeConfused(e.S.EffectBattler) {
			e.S.BattleMons[e.S.EffectBattler].Volatiles.RampageTurns = 0
			e.S.BattlerAttacker = e.S.EffectBattler
			e.S.BattleMons[e.S.BattlerTarget].Volatiles.ConfusionTurns = uint8(e.S.RNG.RandomUniform(rng.RNGConfusionTurns, 2, uint32(e.S.BattleCfg.ConfusionTurns)))
			e.setCursorScript(state.Script_BattleScript_ThrashConfuses)
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsSpectralThiefPrintStats(nextPC uint32) {
	for stat := constants.StatAtk; stat < constants.NumBattleStats; stat++ {
		if e.S.Struct.StolenStats[0]&(1<<uint(stat)) != 0 {
			e.S.Struct.StolenStats[0] &^= 1 << uint(stat)
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat), e.S.Struct.StolenStats[stat], false)
			delta := state.StatBuffValueWithSign(e.S.Scripting.StatChanger)
			if e.ChangeStatBuffs(e.S.BattlerAttacker, delta, stat, uint16(constants.StatChangeCertain), 0, nextPC) == statChangeWorked {
				e.pushPC(e.S.ScriptCursor.AbsPC)
				e.setCursorScript(state.Script_BattleScript_StatUp)
				return
			}
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsSwapStats(ins state.ScriptInstr, nextPC uint32) {
	stat := constants.Stat(ins.Args[0])
	a := &e.S.BattleMons[e.S.BattlerAttacker]
	t := &e.S.BattleMons[e.S.BattlerTarget]
	switch stat {
	case constants.StatHP:
		a.HP, t.HP = t.HP, a.HP
	case constants.StatAtk:
		a.Attack, t.Attack = t.Attack, a.Attack
	case constants.StatDef:
		a.Defense, t.Defense = t.Defense, a.Defense
	case constants.StatSpeed:
		a.Speed, t.Speed = t.Speed, a.Speed
	case constants.StatSpAtk:
		a.SpAttack, t.SpAttack = t.SpAttack, a.SpAttack
	case constants.StatSpDef:
		a.SpDefense, t.SpDefense = t.SpDefense, a.SpDefense
	}
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: uint8(stat)}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryActivateAbilityShield(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.setCursorPC(nextPC)
	ab := e.GetBattlerAbility(b)
	if ab != constants.AbilityNone && e.GetBattlerHoldEffectIgnoreAbility(b) == constants.HoldEffectAbilityShield &&
		e.GetBattlerAbilityNoAbilityShield(b) != ab {
		e.S.LastUsedItem = e.S.BattleMons[b].Item
		if e.S.Snap != nil {
			e.S.RecordItemEffectBattle(b, e.S.Snap.Items[e.S.LastUsedItem].HoldEffect)
		}
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_AbilityShieldProtects)
	}
}

func (e *Engine) bsTryActivateAbilityWithAbilityShield(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	switched := ins.Args[1] != 0
	e.setCursorPC(nextPC)
	if switched {
		aHas := e.GetBattlerHoldEffectIgnoreAbility(e.S.BattlerAttacker) == constants.HoldEffectAbilityShield
		tHas := e.GetBattlerHoldEffectIgnoreAbility(e.S.BattlerTarget) == constants.HoldEffectAbilityShield
		if aHas == tHas {
			return
		}
		if aHas {
			b = e.S.BattlerAttacker
		} else {
			b = e.S.BattlerTarget
		}
	} else if e.GetBattlerHoldEffectIgnoreAbility(b) != constants.HoldEffectAbilityShield {
		return
	}
	if e.GetBattlerAbilityNoAbilityShield(b) == constants.AbilityNone && e.GetBattlerAbility(b) != constants.AbilityNone {
		e.S.Scripting.Battler = b
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_ActivateSwitchInAbility)
	}
}

func (e *Engine) bsTryActivateReceiver(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	partner := constants.BattlePartner(b)
	e.S.BattlerAbility = partner
	partnerAb := e.GetBattlerAbility(partner)
	cantCopy := e.S.Snap != nil && e.S.Snap.Abilities[e.S.BattleMons[b].Ability].CantBeCopied
	if e.S.IsBattlerAlive(partner) &&
		(partnerAb == constants.AbilityReceiver || partnerAb == constants.AbilityPowerOfAlchemy) &&
		e.GetBattlerHoldEffectIgnoreAbility(b) != constants.HoldEffectAbilityShield &&
		!cantCopy {
		e.S.Struct.TracedAbility[partner] = e.S.BattleMons[b].Ability
		e.S.Scripting.Battler = b
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_ReceiverActivates)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsTryActivateSoulheart(nextPC uint32) {
	for uint8(e.S.Struct.SoulheartBattlerID) < e.S.BattlersCount {
		b := e.S.Struct.SoulheartBattlerID
		e.S.Struct.SoulheartBattlerID++
		e.S.Scripting.Battler = b
		ab := e.GetBattlerAbility(b)
		if ab == constants.AbilitySoulHeart && e.S.IsBattlerAlive(b) && !e.NoAliveMonsForEitherParty() &&
			e.CompareStat(b, constants.StatSpAtk, constants.MaxStatStage, constants.CmpLessThan, ab) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpAtk), 1, false)
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: uint8(constants.StatSpAtk)}
			e.pushPC(e.S.ScriptCursor.AbsPC)
			e.setCursorScript(state.Script_BattleScript_ScriptingAbilityStatRaise)
			return
		}
	}
	e.S.Struct.SoulheartBattlerID = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryAcupressure(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	ab := e.GetBattlerAbility(t)
	var bits uint32
	for stat := constants.StatAtk; stat < constants.NumBattleStats; stat++ {
		if e.CompareStat(t, stat, constants.MaxStatStage, constants.CmpLessThan, ab) {
			bits |= 1 << uint(stat)
		}
	}
	if bits == 0 {
		e.jumpToTarget(ins)
		return
	}
	var statID constants.Stat
	for {
		statID = constants.Stat((e.S.RNG.Random() % uint16(constants.NumBattleStats-1)) + 1)
		if bits&(1<<uint(statID)) != 0 {
			break
		}
	}
	e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), 2, false)
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryAfterYou(ins state.ScriptInstr, nextPC uint32) {
	if e.changeOrderTargetAfterAttacker() {
		e.S.SpecialStatuses[e.S.BattlerTarget].AfterYou = true
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsTryAllySwitch(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	if !e.S.IsBattlerAlive(constants.BattlePartner(atk)) {
		e.jumpToTarget(ins)
		return
	}
	if e.S.BattleCfg.AllySwitchFailChance >= constants.Gen9 {
		if e.canUseConsecutiveMove(atk) {
			e.S.BattleMons[atk].Volatiles.ConsecutiveMoveUses++
			e.setCursorPC(nextPC)
		} else {
			e.S.BattleMons[atk].Volatiles.ConsecutiveMoveUses = 0
			e.jumpToTarget(ins)
		}
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryBestow(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	t := e.S.BattlerTarget
	item := e.S.BattleMons[atk].Item
	if item == constants.ItemNone || e.S.BattleMons[t].Item != constants.ItemNone ||
		!e.CanBattlerGetOrLoseItem(atk, t, item) || !e.CanBattlerGetOrLoseItem(t, atk, item) ||
		e.S.GetBattlerPartyState(t).IsKnockedOff {
		e.jumpToTarget(ins)
		return
	}
	e.bestowItem(atk, t)
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryDefog(ins state.ScriptInstr, nextPC uint32) {
	clear := ins.Args[0] != 0
	if clear {
		if e.tryDefogClear(e.S.EffectBattler, true) {
			return
		}
		e.setCursorPC(nextPC)
		return
	}
	if e.tryDefogClear(e.S.BattlerAttacker, false) {
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsTryEndNeutralizingGas(nextPC uint32) {
	t := e.S.BattlerTarget
	if e.S.SpecialStatuses[t].NeutralizingGasRemoved {
		e.S.SpecialStatuses[t].NeutralizingGasRemoved = false
		e.S.BattleMons[t].Volatiles.NeutralizingGas = false
		if !e.IsNeutralizingGasOnField() {
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_NeutralizingGasExits)
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryEntrainment(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	t := e.S.BattlerTarget
	atkAb := e.S.BattleMons[atk].Ability
	tgtAb := e.S.BattleMons[t].Ability
	cantCopy := e.S.Snap != nil && e.S.Snap.Abilities[atkAb].CantBeCopied
	cantOver := e.S.Snap != nil && e.S.Snap.Abilities[tgtAb].CantBeOverwritten
	if cantCopy || cantOver {
		e.S.RecordAbilityBattle(t, tgtAb)
		e.jumpToTarget(ins)
		return
	}
	if e.GetBattlerHoldEffectIgnoreAbility(t) == constants.HoldEffectAbilityShield {
		e.pushScript(state.Script_BattleScript_MoveEnd)
		e.setCursorScript(state.Script_BattleScript_AbilityShieldProtects)
		return
	}
	if tgtAb == atkAb || e.GetActiveGimmick(t) == state.GimmickDynamax {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[t].Ability = atkAb
	e.S.BattleMons[t].Volatiles.OverwrittenAbility = atkAb
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryFlingHoldEffect(nextPC uint32) {
	item := e.S.Struct.FlingItem
	var he constants.HoldEffect
	if e.S.Snap != nil {
		he = e.S.Snap.Items[item].HoldEffect
	}
	if e.getItemPocket(item) == constants.PocketBerries {
		e.setCursorScript(state.Script_BattleScript_EffectFlingConsumeBerry)
		return
	}
	if e.GetBattlerAbility(e.S.BattlerTarget) == constants.AbilityShieldDust {
		e.setCursorScript(state.Script_BattleScript_FlingBlockedByShieldDust)
		return
	}
	switch he {
	case constants.HoldEffectFlameOrb:
		e.SetMoveEffect(e.S.BattlerAttacker, e.S.BattlerTarget, constants.MoveEffectBurn, nextPC, 0)
	case constants.HoldEffectToxicOrb:
		e.SetMoveEffect(e.S.BattlerAttacker, e.S.BattlerTarget, constants.MoveEffectToxic, nextPC, 0)
	case constants.HoldEffectLightBall:
		e.SetMoveEffect(e.S.BattlerAttacker, e.S.BattlerTarget, constants.MoveEffectParalysis, nextPC, 0)
	case constants.HoldEffectTypePower:
		if e.S.Snap != nil && constants.Type(e.S.Snap.Items[item].SecondaryID) == constants.TypePoison {
			e.SetMoveEffect(e.S.BattlerAttacker, e.S.BattlerTarget, constants.MoveEffectPoison, nextPC, 0)
		} else {
			e.setCursorPC(nextPC)
		}
	case constants.HoldEffectFlinch:
		e.SetMoveEffect(e.S.BattlerAttacker, e.S.BattlerTarget, constants.MoveEffectFlinch, nextPC, 0)
	case constants.HoldEffectMentalHerb, constants.HoldEffectWhiteHerb:
		if e.ItemBattleEffects(e.S.BattlerTarget, 0, he, TimingOnFling) == state.ItemNoEffect {
			e.setCursorPC(nextPC)
		}
	default:
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsTryFriskMessage(nextPC uint32) {
	for uint8(e.S.Struct.FriskedBattler) < e.S.BattlersCount {
		t := e.S.Struct.FriskedBattler
		e.S.Struct.FriskedBattler++
		e.S.BattlerTarget = t
		if !e.S.IsBattlerAlly(e.S.BattlerAttacker, t) && e.S.IsBattlerAlive(t) && e.S.BattleMons[t].Item != constants.ItemNone {
			e.S.LastUsedItem = e.S.BattleMons[t].Item
			e.S.RecordItemEffectBattle(t, e.GetBattlerHoldEffectIgnoreNegation(t))
			e.pushPC(e.S.ScriptCursor.AbsPC)
			if e.S.Struct.FriskedAbility {
				e.setCursorScript(state.Script_BattleScript_FriskMsg)
			} else {
				e.S.Struct.FriskedAbility = true
				e.setCursorScript(state.Script_BattleScript_FriskMsgWithPopup)
			}
			return
		}
	}
	e.S.Struct.FriskedBattler = 0
	e.S.Struct.FriskedAbility = false
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryHealPulse(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if e.S.BattleMons[t].HP >= e.S.BattleMons[t].MaxHP {
		e.jumpToTarget(ins)
		return
	}
	maxHP := e.GetNonDynamaxMaxHP(t)
	var heal int16
	if e.GetBattlerAbility(e.S.BattlerAttacker) == constants.AbilityMegaLauncher && e.S.Snap.IsPulseMove(e.S.CurrentMove) {
		heal = int16(maxHP * 75 / 100)
	} else if e.S.FieldStatuses&constants.StatusFieldGrassyTerrain != 0 && e.S.CurrentMove == constants.MoveFloralHealing {
		heal = int16(maxHP * 2 / 3)
	} else {
		heal = int16(maxHP / 2)
	}
	if heal < 1 {
		heal = 1
	}
	e.S.Struct.PassiveHPUpdate[t] = -heal
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryHealQuarterHealth(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	heal := int16(e.GetNonDynamaxMaxHP(b) / 4)
	if heal < 1 {
		heal = 1
	}
	e.S.Struct.PassiveHPUpdate[b] = -heal
	if e.S.BattleMons[b].HP >= e.S.BattleMons[b].MaxHP {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsTryInstruct(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	mv := e.S.LastPrintedMoves[t]
	eff := e.S.Snap.GetMoveEffect(mv)
	if mv == constants.MoveNone || mv == constants.MoveUnavailable ||
		e.S.BattleMons[t].Volatiles.BideTurns != 0 ||
		e.S.BattleMons[t].Volatiles.SemiInvulnerable == constants.StateSkyDrop ||
		e.GetActiveGimmick(t) == state.GimmickDynamax ||
		IsMaxMove(mv) ||
		eff == constants.EffectInstruct {
		e.jumpToTarget(ins)
		return
	}
	found := -1
	for i := 0; i < constants.MaxMonMoves; i++ {
		if e.S.BattleMons[t].Moves[i] == mv {
			found = i
			break
		}
	}
	if found < 0 || e.S.BattleMons[t].PP[found] == 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.SpecialStatuses[t].InstructedChosenTarget = constants.BattlerID(uint8(e.S.Struct.MoveTarget[t]) | 0x4)
	e.S.CalledMove = mv
	e.S.CurrMovePos = uint8(found)
	e.S.EffectBattler = e.S.Struct.BattlerState[t].LastMoveTarget
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryPsychoShift(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	t := e.S.BattlerTarget
	st := e.S.BattleMons[atk].Status1
	abAtk := e.GetBattlerAbility(atk)
	abDef := e.GetBattlerAbility(t)
	if e.S.BattleMons[t].Status1 != 0 {
		e.jumpToTarget(ins)
		return
	}
	switch {
	case st&constants.Status1Poison != 0 && e.CanBePoisoned(atk, t, abAtk, abDef):
		e.S.BattleCommunication[constants.MultistringChooser] = 0
	case st&constants.Status1ToxicPoison != 0 && e.CanBePoisoned(atk, t, abAtk, abDef):
		e.S.BattleCommunication[constants.MultistringChooser] = 1
	case st&constants.Status1Burn != 0 && e.CanBeBurned(atk, t, abDef):
		e.S.BattleCommunication[constants.MultistringChooser] = 2
	case st&constants.Status1Paralysis != 0 && e.CanBeParalyzed(atk, t, abDef):
		e.S.BattleCommunication[constants.MultistringChooser] = 3
	case st&constants.Status1Sleep != 0 && e.CanBeSlept(atk, t, abDef, state.BlockedBySleepClause):
		e.S.BattleCommunication[constants.MultistringChooser] = 4
	case st&constants.Status1Frostbite != 0 && e.CanBeFrozen(atk, t, abDef):
		e.S.BattleCommunication[constants.MultistringChooser] = 5
	default:
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[t].Status1 = st & constants.Status1Any
	if mon := e.S.GetBattlerMon(t); mon != nil {
		mon.Status = e.S.BattleMons[t].Status1
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryQuash(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if e.HasBattlerActedThisTurn(t) {
		e.jumpToTarget(ins)
		return
	}
	e.S.ProtectStructs[t].Quash = true
	var cv state.BattleCalcValues
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		cv.Abilities[b] = e.GetBattlerAbility(b)
		cv.HoldEffects[b] = e.GetBattlerHoldEffect(b)
	}
	i := e.getBattlerTurnOrderNum(t)
	for j := i + 1; j < e.S.BattlersCount; j++ {
		cv.BattlerAtk = e.S.BattlerByTurnOrder[i]
		cv.BattlerDef = e.S.BattlerByTurnOrder[j]
		if e.S.BattleCfg.QuashTurnOrder < constants.Gen8 || e.GetWhichBattlerFaster(&cv, false) == -1 {
			e.S.BattlerByTurnOrder[i], e.S.BattlerByTurnOrder[j] = e.S.BattlerByTurnOrder[j], e.S.BattlerByTurnOrder[i]
			e.S.ActionsByTurnOrder[i], e.S.ActionsByTurnOrder[j] = e.S.ActionsByTurnOrder[j], e.S.ActionsByTurnOrder[i]
			i++
		} else {
			break
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryRecycleBerry(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	ps := e.S.GetBattlerPartyState(t)
	if e.S.BattleMons[t].Item == constants.ItemNone && e.getItemPocket(ps.UsedHeldItem) == constants.PocketBerries {
		e.S.LastUsedItem = ps.UsedHeldItem
		ps.UsedHeldItem = constants.ItemNone
		e.S.BattleMons[t].Item = e.S.LastUsedItem
		if mon := e.S.GetBattlerMon(t); mon != nil {
			mon.Box.HeldItem = e.S.LastUsedItem
		}
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsTryReflectType(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	t := e.S.BattlerTarget
	baseSpecies := entity.GetBaseSpeciesID(e.S.Snap, e.S.BattleMons[t].Species)
	types := e.GetBattlerTypes(t, false)
	if baseSpecies == constants.SpeciesArceus || baseSpecies == constants.SpeciesSilvally ||
		e.GetActiveGimmick(atk) == state.GimmickTera ||
		(types[0] == constants.TypeMystery && types[1] == constants.TypeMystery && types[2] == constants.TypeMystery) {
		e.jumpToTarget(ins)
		return
	}
	switch {
	case types[0] == constants.TypeMystery && types[1] == constants.TypeMystery && types[2] != constants.TypeMystery:
		e.S.BattleMons[atk].Types = [3]constants.Type{constants.TypeNormal, constants.TypeNormal, types[2]}
	case types[0] == constants.TypeMystery && types[1] != constants.TypeMystery:
		e.S.BattleMons[atk].Types = [3]constants.Type{types[1], types[1], types[2]}
	case types[0] != constants.TypeMystery && types[1] == constants.TypeMystery:
		e.S.BattleMons[atk].Types = [3]constants.Type{types[0], types[0], types[2]}
	default:
		e.S.BattleMons[atk].Types = types
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryRevivalBlessing(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	party := e.S.GetBattlerParty(atk)
	if party == nil {
		e.jumpToTarget(ins)
		return
	}
	firstFainted := constants.PartySize
	for i := 0; i < constants.PartySize; i++ {
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone && !party[i].Box.IsEgg && party[i].HP == 0 {
			firstFainted = i
			break
		}
	}
	if firstFainted == constants.PartySize {
		e.jumpToTarget(ins)
		return
	}
	sel := firstFainted
	if idx := int(e.S.Struct.ScriptPartyIdx); idx < constants.PartySize && party[idx].HP == 0 {
		sel = idx
	}
	hp := party[sel].MaxHP / 2
	if hp < 1 {
		hp = 1
	}
	party[sel].HP = hp
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffSpecies, SpeciesID: party[sel].Box.EffectiveSpecies()}
	partner := constants.BattlePartner(atk)
	if e.S.IsDoubleBattle() && e.S.BattlerPartyIndexes[partner] == uint16(sel) {
		e.S.AbsentBattlerFlags &^= 1 << uint(partner)
		e.S.Struct.MonToSwitchIntoID[partner] = uint8(sel)
		e.S.Scripting.Battler = partner
		e.S.BattleCommunication[constants.MultiuseState] = 1
	}
	e.S.Struct.ScriptPartyIdx = constants.PartySize
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTrySetConfusion(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if e.CanBeConfused(t) {
		e.S.BattleMons[t].Volatiles.ConfusionTurns = uint8(e.S.RNG.RandomUniform(rng.RNGConfusionTurns, 2, uint32(e.S.BattleCfg.ConfusionTurns)))
		e.S.BattleCommunication[constants.MultiuseState] = 1
		e.S.EffectBattler = t
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsTrySetEffectSpore(ins state.ScriptInstr, nextPC uint32) {
	switch e.S.RNG.RandomUniform(rng.RNGGMaxBefuddle, 0, 2) {
	case 0:
		e.trySetParalysis(ins, nextPC)
	case 1:
		e.trySetPoison(ins, nextPC)
	default:
		e.trySetSleep(ins, nextPC)
	}
}

func (e *Engine) bsTrySetInfatuation(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	t := e.S.BattlerTarget
	if e.S.BattleMons[t].Volatiles.Infatuation == 0 &&
		e.S.BattleMons[t].Ability != constants.AbilityOblivious &&
		e.IsAbilityOnSide(t, constants.AbilityAromaVeil) == 0 &&
		e.areBattlersOfOppositeGender(atk, t) {
		e.S.BattleMons[t].Volatiles.Infatuation = 1 << uint(atk)
		e.S.BattleCommunication[constants.MultiuseState] = 2
		e.S.EffectBattler = t
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsTrySoak(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	types := e.GetBattlerTypes(t, false)
	typeToSet := constants.TypeWater
	if e.S.CurrentMove == constants.MoveMagicPowder {
		typeToSet = constants.TypePsychic
	}
	if (types[0] == typeToSet && types[1] == typeToSet) || e.GetActiveGimmick(t) == state.GimmickTera {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[t].Types = [3]constants.Type{typeToSet, typeToSet, constants.TypeMystery}
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffType, TypeID: typeToSet}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTrySymbiosis(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	partner := constants.BattlePartner(b)
	if e.S.IsDoubleBattle() && e.S.IsBattlerAlive(b) && e.S.IsBattlerAlive(partner) &&
		e.GetBattlerAbility(partner) == constants.AbilitySymbiosis &&
		e.S.BattleMons[b].Item == constants.ItemNone &&
		e.S.BattleMons[partner].Item != constants.ItemNone &&
		e.CanBattlerGetOrLoseItem(partner, b, e.S.BattleMons[partner].Item) &&
		e.CanBattlerGetOrLoseItem(b, partner, e.S.BattleMons[partner].Item) {
		e.bestowItem(partner, b)
		e.S.LastUsedAbility = constants.AbilitySymbiosis
		e.S.Scripting.Battler = partner
		e.S.BattlerAbility = partner
		e.S.EffectBattler = b
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_SymbiosisActivates)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryThirdType(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	tp := constants.TypeGrass
	if e.S.CurrentMove == constants.MoveTrickOrTreat {
		tp = constants.TypeGhost
	}
	if e.HasAnyType(t, false, tp) || e.GetActiveGimmick(t) == state.GimmickTera {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[t].Types[2] = tp
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffType, TypeID: tp}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryTidyUp(ins state.ScriptInstr, nextPC uint32) {
	clear := ins.Args[0] != 0
	if clear {
		if e.tryTidyUpClear(e.S.EffectBattler, true) {
			return
		}
		e.setCursorPC(nextPC)
		return
	}
	if e.tryTidyUpClear(e.S.BattlerAttacker, false) {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsTryToClearPrimalWeather(nextPC uint32) {
	shouldNotClear := false
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if !e.S.IsBattlerAlive(i) {
			continue
		}
		ab := e.GetBattlerAbility(i)
		if (ab == constants.AbilityDesolateLand && e.S.BattleWeather&constants.BWeatherSunPrimal != 0) ||
			(ab == constants.AbilityPrimordialSea && e.S.BattleWeather&constants.BWeatherRainPrimal != 0) ||
			(ab == constants.AbilityDeltaStream && e.S.BattleWeather&constants.BWeatherStrongWinds != 0) {
			shouldNotClear = true
		}
	}
	if !shouldNotClear {
		switch {
		case e.S.BattleWeather&constants.BWeatherSunPrimal != 0:
			e.S.BattleWeather &^= constants.BWeatherSunPrimal
			e.S.EmitEvent(state.BattleEvent{Kind: state.EventString, Battler: e.S.BattlerAttacker, StringID: constants.StringIDExtremesunlightfaded})
			e.S.BattleCommunication[constants.MsgDisplay] = 1
		case e.S.BattleWeather&constants.BWeatherRainPrimal != 0:
			e.S.BattleWeather &^= constants.BWeatherRainPrimal
			e.S.EmitEvent(state.BattleEvent{Kind: state.EventString, Battler: e.S.BattlerAttacker, StringID: constants.StringIDHeavyrainlifted})
			e.S.BattleCommunication[constants.MsgDisplay] = 1
		case e.S.BattleWeather&constants.BWeatherStrongWinds != 0:
			e.S.BattleWeather &^= constants.BWeatherStrongWinds
			e.S.EmitEvent(state.BattleEvent{Kind: state.EventString, Battler: e.S.BattlerAttacker, StringID: constants.StringIDStrongwindsdissipated})
			e.S.BattleCommunication[constants.MsgDisplay] = 1
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsTryWindRiderPower(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	ab := e.GetBattlerAbility(b)
	if e.S.IsBattlerAlly(b, e.S.BattlerAttacker) && (ab == constants.AbilityWindRider || ab == constants.AbilityWindPower) {
		e.S.LastUsedAbility = ab
		e.S.RecordAbilityBattle(b, ab)
		e.S.BattlerAbility = b
		e.S.Scripting.Battler = b
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsUndoDynamax(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if e.GetActiveGimmick(b) == state.GimmickDynamax {
		e.UndoDynamax(b)
		e.S.Scripting.Battler = b
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_DynamaxEnds_Ret)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsUpdateChoiceMoveOnLvlUp(nextPC uint32) {
	idx := uint16(e.S.Struct.ExpGetterMonID)
	var b constants.BattlerID
	found := false
	if e.S.BattlerPartyIndexes[0] == idx {
		b = 0
		found = true
	} else if e.S.BattlerPartyIndexes[2] == idx {
		b = 2
		found = true
	}
	if found {
		has := false
		for i := 0; i < constants.MaxMonMoves; i++ {
			if e.S.BattleMons[b].Moves[i] == e.S.Struct.ChoicedMove[b] {
				has = true
				break
			}
		}
		if !has {
			e.S.Struct.ChoicedMove[b] = constants.MoveNone
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsUpdateDynamax(nextPC uint32) {
	b := e.S.Scripting.Battler
	if mon := e.S.GetBattlerMon(b); mon != nil {
		if !e.IsGigantamaxed(b) {
			e.RecalcBattlerStats(b, mon, e.GetActiveGimmick(b) == state.GimmickDynamax)
		}
	}
	e.setCursorPC(nextPC)
}

// --- Helpers auxiliares de nativos BS_* ---

func (e *Engine) getBattleGenConfig(tag constants.ConfigTag) uint32 {
	cfg := &e.S.BattleCfg
	switch tag {
	case constants.ConfigBGhostsEscape:
		return uint32(cfg.GhostsEscape)
	case constants.ConfigBMinimizeEvasion:
		return uint32(cfg.MinimizeEvasion)
	case constants.ConfigBPartingShotSwitch:
		return uint32(cfg.PartingShotSwitch)
	case constants.ConfigBTeleportBehavior:
		return uint32(cfg.TeleportBehavior)
	case constants.ConfigBHealingWishSwitch:
		return uint32(cfg.HealingWishSwitch)
	case constants.ConfigBDefogEffectClearing:
		return uint32(cfg.DefogEffectClearing)
	case constants.ConfigBForesightFail:
		return uint32(cfg.ForesightFail)
	case constants.ConfigBMiracleEyeFail:
		return uint32(cfg.MiracleEyeFail)
	case constants.ConfigBWeakArmorSpeed:
		return uint32(cfg.WeakArmorSpeed)
	case constants.ConfigBDisguiseHPLoss:
		return uint32(cfg.DisguiseHPLoss)
	case constants.ConfigBStockpileRaisesDefs:
		return uint32(cfg.StockpileRaisesDefs)
	case constants.ConfigBChargeSpDefRaise:
		return uint32(cfg.ChargeSpDefRaise)
	case constants.ConfigBDarkVoidFail:
		return uint32(cfg.DarkVoidFail)
	case constants.ConfigBSkillSwap:
		return uint32(cfg.SkillSwap)
	case constants.ConfigBWhiteoutMoney:
		return uint32(cfg.WhiteoutMoney)
	case constants.ConfigBUpdatedIntimidate:
		return uint32(cfg.UpdatedIntimidate)
	case constants.ConfigBLeafGuardPreventsRest:
		return uint32(cfg.LeafGuardPreventsRest)
	case constants.ConfigBAllySwitchFailChance:
		return uint32(cfg.AllySwitchFailChance)
	case constants.ConfigBQuashTurnOrder:
		return uint32(cfg.QuashTurnOrder)
	default:
		return uint32(constants.GenLatest)
	}
}

func (e *Engine) trySetParalysis(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if e.CanBeParalyzed(e.S.BattlerAttacker, t, e.GetBattlerAbility(t)) {
		e.S.BattleMons[t].Status1 = constants.Status1Paralysis
		if mon := e.S.GetBattlerMon(t); mon != nil {
			mon.Status = constants.Status1Paralysis
		}
		e.S.EffectBattler = t
		e.S.BattleCommunication[constants.MultiuseState] = 0
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) trySetPoison(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if e.CanBePoisoned(e.S.BattlerAttacker, t, e.GetBattlerAbility(e.S.BattlerAttacker), e.GetBattlerAbility(t)) {
		e.S.BattleMons[t].Status1 = constants.Status1Poison
		if mon := e.S.GetBattlerMon(t); mon != nil {
			mon.Status = constants.Status1Poison
		}
		e.S.EffectBattler = t
		e.S.BattleCommunication[constants.MultiuseState] = 0
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) trySetSleep(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if e.CanBeSlept(e.S.BattlerAttacker, t, e.GetBattlerAbility(t), state.BlockedBySleepClause) {
		var turns uint32
		if e.S.BattleCfg.SleepTurns >= constants.Gen5 {
			turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 4)
		} else {
			turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 5)
		}
		e.S.BattleMons[t].Status1 = constants.Status1(turns)
		if mon := e.S.GetBattlerMon(t); mon != nil {
			mon.Status = constants.Status1(turns)
		}
		e.S.EffectBattler = t
		e.S.BattleCommunication[constants.MultiuseState] = 0
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) applyBattlerVisualsForTeraAnim(battler constants.BattlerID) {
	e.SetActiveGimmick(battler, state.GimmickTera)
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventGimmickActivate, Battler: battler, Gimmick: state.GimmickTera})
}

func (e *Engine) isTeatimeAffected(b constants.BattlerID) bool {
	return e.S.IsBattlerAlive(b) &&
		e.S.BattleMons[b].Volatiles.SemiInvulnerable == constants.StateNone &&
		e.getItemPocket(e.S.BattleMons[b].Item) == constants.PocketBerries
}

func (e *Engine) isRototillerAffected(b constants.BattlerID, move constants.Move) bool {
	if !e.S.IsBattlerAlive(b) || e.S.BattleMons[b].Volatiles.SemiInvulnerable != constants.StateNone {
		return false
	}
	if !e.HasAnyType(b, false, constants.TypeGrass) {
		return false
	}
	if move == constants.MoveRototiller && !e.IsBattlerGrounded(b, e.GetBattlerAbility(b), e.GetBattlerHoldEffect(b)) {
		return false
	}
	return true
}

func (e *Engine) isRunningFromBattleImpossible(b constants.BattlerID) uint8 {
	if e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0 {
		return 1
	}
	if e.worldFlagGet(e.S.BattleCfg.FlagNoRunning) {
		return 1
	}
	if e.S.BattleCfg.GhostsEscape >= constants.Gen6 && e.HasAnyType(b, false, constants.TypeGhost) {
		return 0
	}
	if e.GetBattlerHoldEffect(b) == constants.HoldEffectCanAlwaysRun || e.GetBattlerAbility(b) == constants.AbilityRunAway {
		return 0
	}
	if e.S.BattleMons[b].Volatiles.EscapePrevention || e.S.BattleMons[b].Volatiles.Wrapped || e.S.BattleMons[b].Volatiles.Root {
		return 1
	}
	if e.S.FieldStatuses&constants.StatusFieldFairyLock != 0 {
		return 1
	}
	return 0
}

func (e *Engine) itemHealMonVolatile(b constants.BattlerID, item constants.Item) bool {
	if e.S.Snap == nil {
		return false
	}
	changed := false
	if item == constants.ItemFullHeal || item == constants.ItemFullRestore || item == constants.ItemLavaCookie ||
		item == constants.ItemOldGateau || item == constants.ItemCasteliacone || item == constants.ItemLumioseGalette ||
		item == constants.ItemShalourSable || item == constants.ItemBigMalasada || item == constants.ItemPewterCrunchies ||
		item == constants.ItemRageCandyBar || item == constants.ItemHealPowder || item == constants.ItemLumBerry ||
		item == constants.ItemPersimBerry {
		if e.S.BattleMons[b].Volatiles.ConfusionTurns > 0 {
			e.S.BattleMons[b].Volatiles.ConfusionTurns = 0
			changed = true
		}
	}
	return changed
}

func (e *Engine) getItemStatus1Mask(item constants.Item) constants.Status1 {
	switch item {
	case constants.ItemAntidote, constants.ItemPechaBerry:
		return constants.Status1PsnAny
	case constants.ItemBurnHeal, constants.ItemRawstBerry:
		return constants.Status1Burn
	case constants.ItemIceHeal, constants.ItemAspearBerry:
		return constants.Status1Freeze | constants.Status1Frostbite
	case constants.ItemAwakening, constants.ItemChestoBerry, constants.ItemBlueFlute:
		return constants.Status1Sleep
	case constants.ItemParalyzeHeal, constants.ItemCheriBerry:
		return constants.Status1Paralysis
	case constants.ItemFullHeal, constants.ItemFullRestore, constants.ItemHealPowder,
		constants.ItemLavaCookie, constants.ItemOldGateau, constants.ItemCasteliacone,
		constants.ItemLumioseGalette, constants.ItemShalourSable, constants.ItemBigMalasada,
		constants.ItemPewterCrunchies, constants.ItemRageCandyBar, constants.ItemLumBerry:
		return constants.Status1Any
	default:
		return 0
	}
}

func (e *Engine) getItemHealHPAmount(item constants.Item, maxHP uint16) uint16 {
	switch item {
	case constants.ItemPotion:
		return 20
	case constants.ItemSuperPotion:
		if e.S.ItemCfg.HealthRecovery >= constants.Gen7 {
			return 60
		}
		return 50
	case constants.ItemHyperPotion:
		if e.S.ItemCfg.HealthRecovery >= constants.Gen7 {
			return 120
		}
		return 200
	case constants.ItemMaxPotion, constants.ItemFullRestore, constants.ItemMaxRevive:
		return maxHP
	case constants.ItemRevive, constants.ItemRevivalHerb:
		if maxHP/2 < 1 {
			return 1
		}
		return maxHP / 2
	case constants.ItemFreshWater:
		return 30
	case constants.ItemSodaPop:
		return 50
	case constants.ItemLemonade:
		return 70
	case constants.ItemMoomooMilk:
		return 100
	case constants.ItemEnergyPowder:
		return 60
	case constants.ItemEnergyRoot:
		return 120
	case constants.ItemOranBerry:
		return 10
	case constants.ItemSitrusBerry:
		if maxHP/4 < 1 {
			return 1
		}
		return maxHP / 4
	default:
		return 20
	}
}

func (e *Engine) getItemHealPPAmount(item constants.Item) uint8 {
	switch item {
	case constants.ItemMaxEther, constants.ItemMaxElixir:
		return 0x7F
	default:
		return 10
	}
}

func (e *Engine) isSingleMovePPItem(item constants.Item) bool {
	return item == constants.ItemEther || item == constants.ItemMaxEther || item == constants.ItemLeppaBerry
}

func (e *Engine) bestowItem(from, to constants.BattlerID) {
	item := e.S.BattleMons[from].Item
	e.S.LastUsedItem = item
	e.S.BattleMons[from].Item = constants.ItemNone
	e.S.BattleMons[to].Item = item
	if m := e.S.GetBattlerMon(from); m != nil {
		m.Box.HeldItem = constants.ItemNone
	}
	if m := e.S.GetBattlerMon(to); m != nil {
		m.Box.HeldItem = item
	}
}

func (e *Engine) tryDefogClear(battler constants.BattlerID, clear bool) bool {
	atkSide := e.S.GetBattlerSide(battler)
	tgtSide := constants.BattleSide(uint8(atkSide) ^ 1)
	screenMask := constants.SideStatusReflect | constants.SideStatusLightScreen |
		constants.SideStatusSafeguard | constants.SideStatusMist | constants.SideStatusAuroraVeil
	hasTargetScreens := e.S.SideStatuses[tgtSide]&screenMask != 0
	hasTargetHazards := e.hasAnyHazardsOnSide(tgtSide)
	hasOwnHazards := e.S.BattleCfg.DefogEffectClearing >= constants.Gen6 && e.hasAnyHazardsOnSide(atkSide)
	hasTerrain := e.S.BattleCfg.DefogEffectClearing >= constants.Gen8 && e.S.FieldStatuses&constants.StatusFieldTerrainAny != 0
	if !clear {
		return hasTargetScreens || hasTargetHazards || hasOwnHazards || hasTerrain
	}
	if hasTargetScreens {
		e.S.SideStatuses[tgtSide] &^= screenMask
		e.S.SideTimers[tgtSide].ReflectTimer = 0
		e.S.SideTimers[tgtSide].LightScreenTimer = 0
		e.S.SideTimers[tgtSide].SafeguardTimer = 0
		e.S.SideTimers[tgtSide].MistTimer = 0
		e.S.SideTimers[tgtSide].AuroraVeilTimer = 0
	}
	if hasTargetHazards {
		e.clearSideHazards(tgtSide)
	}
	if hasOwnHazards {
		e.clearSideHazards(atkSide)
	}
	if hasTerrain {
		e.S.FieldStatuses &^= constants.StatusFieldTerrainAny
		e.S.FieldTimers.TerrainTimer = 0
	}
	return false
}

func (e *Engine) tryTidyUpClear(battler constants.BattlerID, clear bool) bool {
	hasSub := false
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.BattleMons[b].Volatiles.Substitute {
			hasSub = true
			if clear {
				e.S.BattleMons[b].Volatiles.Substitute = false
				e.S.BattleMons[b].Volatiles.SubstituteHP = 0
			}
		}
	}
	hasHazards := e.hasAnyHazardsOnSide(constants.BSidePlayer) || e.hasAnyHazardsOnSide(constants.BSideOpponent)
	if !clear {
		return hasSub || hasHazards
	}
	if hasHazards {
		e.clearSideHazards(constants.BSidePlayer)
		e.clearSideHazards(constants.BSideOpponent)
	}
	return false
}

func (e *Engine) hasAnyHazardsOnSide(side constants.BattleSide) bool {
	return e.S.Struct.NumHazards[side] > 0
}

func (e *Engine) clearSideHazards(side constants.BattleSide) {
	e.S.Struct.HazardsQueue[side] = [constants.HazardsMaxCount]constants.Hazards{}
	e.S.Struct.NumHazards[side] = 0
	e.S.SideTimers[side].SpikesAmount = 0
	e.S.SideTimers[side].ToxicSpikesAmount = 0
}

func (e *Engine) tryClearIllusion(b constants.BattlerID) bool {
	if e.S.Struct.Illusion[b].State != state.IllusionOn {
		return false
	}
	e.ClearIllusionMon(b)
	e.S.Scripting.Battler = b
	e.pushPC(e.S.ScriptCursor.AbsPC + 1)
	e.setCursorScript(state.Script_BattleScript_IllusionOff)
	return true
}

func (e *Engine) changeOrderTargetAfterAttacker() bool {
	atk := e.S.BattlerAttacker
	t := e.S.BattlerTarget
	if e.HasBattlerActedThisTurn(t) {
		return false
	}
	atkPos := e.getBattlerTurnOrderNum(atk)
	tgtPos := e.getBattlerTurnOrderNum(t)
	if tgtPos <= atkPos+1 {
		return e.S.BattleCfg.AfterYouTurnOrder >= constants.Gen8
	}
	b := e.S.BattlerByTurnOrder[tgtPos]
	a := e.S.ActionsByTurnOrder[tgtPos]
	for i := tgtPos; i > atkPos+1; i-- {
		e.S.BattlerByTurnOrder[i] = e.S.BattlerByTurnOrder[i-1]
		e.S.ActionsByTurnOrder[i] = e.S.ActionsByTurnOrder[i-1]
	}
	e.S.BattlerByTurnOrder[atkPos+1] = b
	e.S.ActionsByTurnOrder[atkPos+1] = a
	return true
}

func (e *Engine) getBattlerTurnOrderNum(b constants.BattlerID) uint8 {
	for i := uint8(0); i < e.S.BattlersCount; i++ {
		if e.S.BattlerByTurnOrder[i] == b {
			return i
		}
	}
	return e.S.BattlersCount
}

func (e *Engine) canUseConsecutiveMove(b constants.BattlerID) bool {
	uses := e.S.BattleMons[b].Volatiles.ConsecutiveMoveUses
	if uses == 0 {
		return true
	}
	denom := uint32(1)
	for i := uint8(0); i < uses && denom < 729; i++ {
		denom *= 3
	}
	return e.S.RNG.RandomUniform(rng.RNGProtectFail, 0, denom-1) == 0
}

func (e *Engine) areBattlersOfOppositeGender(a, b constants.BattlerID) bool {
	ga := e.getBattlerGender(a)
	gb := e.getBattlerGender(b)
	return (ga == constants.MonMale && gb == constants.MonFemale) ||
		(ga == constants.MonFemale && gb == constants.MonMale)
}

func (e *Engine) getBattlerGender(b constants.BattlerID) constants.MonGender {
	if e.S.Snap == nil {
		return constants.MonGenderless
	}
	info := e.S.Snap.Species[e.S.BattleMons[b].Species]
	ratio := constants.MonGender(info.GenderRatio)
	if ratio == constants.MonGenderless {
		return constants.MonGenderless
	}
	if ratio == constants.MonMale {
		return constants.MonMale
	}
	if ratio == constants.MonFemale {
		return constants.MonFemale
	}
	if uint8(e.S.BattleMons[b].Personality&0xFF) < uint8(info.GenderRatio) {
		return constants.MonFemale
	}
	return constants.MonMale
}

func (e *Engine) tryDeactivateSleepClause(side constants.BattleSide, partyIdx uint16) {
	if e.S.Struct.MonCausingSleepClause[side] == uint8(partyIdx)+1 {
		e.S.Struct.MonCausingSleepClause[side] = 0
	}
}
