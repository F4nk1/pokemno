// PBH Ref: src/battle_script_commands.c (BS_* nativos A..R y despachador callnative)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// execNativeCommand despacha los 173 nativos BS_* de PBH (y el guard dinámico BS_JumpIfScriptConfig).
func (e *Engine) execNativeCommand(ins state.ScriptInstr, nextPC uint32) {
	switch ins.NativeID {
	// --- Nativos A..R (script_cmds_natives_a.go) ---
	case state.Native_BS_ActivateItemEffects:
		e.bsActivateItemEffects(nextPC)
	case state.Native_BS_ActivateTerrainChangeAbilities:
		e.bsActivateTerrainChangeAbilities(ins, nextPC)
	case state.Native_BS_ActivateWeatherChangeAbilities:
		e.bsActivateWeatherChangeAbilities(ins, nextPC)
	case state.Native_BS_AllySwitchSwapBattler:
		e.bsAllySwitchSwapBattler(nextPC)
	case state.Native_BS_ApplyTerastallization:
		e.bsApplyTerastallization(nextPC)
	case state.Native_BS_ArenaBothMonsLost:
		e.bsArenaBothMonsLost(nextPC)
	case state.Native_BS_ArenaJudgmentString:
		e.bsArenaJudgmentString(ins, nextPC)
	case state.Native_BS_ArenaJudgmentWindow:
		e.bsArenaJudgmentWindow(nextPC)
	case state.Native_BS_ArenaOpponentMonLost:
		e.bsArenaOpponentMonLost(nextPC)
	case state.Native_BS_ArenaPlayerMonLost:
		e.bsArenaPlayerMonLost(nextPC)
	case state.Native_BS_ArenaWaitMessage:
		e.setCursorPC(nextPC)
	case state.Native_BS_BattlerItemToLastUsedItem:
		e.S.BattleMons[e.S.BattlerTarget].Item = e.S.LastUsedItem
		e.setCursorPC(nextPC)
	case state.Native_BS_CanTarShotWork:
		e.bsCanTarShotWork(ins, nextPC)
	case state.Native_BS_CancelMultiTurnMoves:
		e.bsCancelMultiTurnMoves(nextPC)
	case state.Native_BS_CheckPokeFlute:
		e.bsCheckPokeFlute(nextPC)
	case state.Native_BS_CheckTeaTimeTargets:
		e.bsCheckTeaTimeTargets(ins, nextPC)
	case state.Native_BS_ClearMoveResultFlags:
		e.S.Struct.MoveResultFlags[e.S.BattlerTarget] &^= constants.MoveResult(ins.Args[0])
		e.setCursorPC(nextPC)
	case state.Native_BS_ClearSpecialStatuses:
		e.S.SpecialStatuses = [constants.MaxBattlersCount]state.SpecialStatus{}
		e.setCursorPC(nextPC)
	case state.Native_BS_ClearStatus:
		e.bsClearStatus(ins, nextPC)
	case state.Native_BS_ConsumeBerry:
		e.bsConsumeBerry(ins, nextPC)
	case state.Native_BS_CopyFoesStatIncrease:
		e.bsCopyFoesStatIncrease(ins, nextPC)
	case state.Native_BS_CourtChangeSwapSideStatuses:
		e.bsCourtChangeSwapSideStatuses(nextPC)
	case state.Native_BS_CureStatus:
		e.bsCureStatus(ins, nextPC)
	case state.Native_BS_CutOneThirdHpAndRaiseStats:
		e.bsCutOneThirdHpAndRaiseStats(ins, nextPC)
	case state.Native_BS_DestroyAbilityPopup:
		e.setCursorPC(nextPC)
	case state.Native_BS_DoStockpileStatChangesWearOff:
		e.bsDoStockpileStatChangesWearOff(ins, nextPC)
	case state.Native_BS_DrawArenaRefTextBox, state.Native_BS_EraseArenaRefTextBox:
		e.setCursorPC(nextPC)
	case state.Native_BS_ForfeitYesNoBox:
		e.S.EmitEvent(state.BattleEvent{Kind: state.EventString, Battler: e.S.BattlerAttacker})
		e.setCursorPC(nextPC)
	case state.Native_BS_GetBattlerFainted:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if e.S.HitMarker&constants.HitMarkerFainted(b) != 0 {
			e.S.BattleCommunication[0] = 1
		} else {
			e.S.BattleCommunication[0] = 0
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_GetBattlerSide:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		e.S.BattleCommunication[0] = uint8(e.S.GetBattlerSide(b))
		e.setCursorPC(nextPC)
	case state.Native_BS_GetMoveTarget:
		e.S.BattlerTarget = e.GetBattleMoveTarget(e.S.CurrentMove, constants.TargetNone)
		e.setCursorPC(nextPC)
	case state.Native_BS_GetRototillerTargets:
		e.bsGetRototillerTargets(ins, nextPC)
	case state.Native_BS_GetStatValue:
		e.bsGetStatValue(ins, nextPC)
	case state.Native_BS_GetTotemBoost:
		e.bsGetTotemBoost(ins, nextPC)
	case state.Native_BS_GravityOnAirborneMons:
		e.bsGravityOnAirborneMons(nextPC)
	case state.Native_BS_HandleFormChange:
		e.bsHandleFormChange(ins, nextPC)
	case state.Native_BS_HandleTrainerSlideMsg:
		e.bsHandleTrainerSlideMsg(ins, nextPC)
	case state.Native_BS_HealOneSixth:
		e.bsHealOneSixth(ins, nextPC)
	case state.Native_BS_InstantHpDrop:
		e.S.EmitEvent(state.BattleEvent{Kind: state.EventHPUpdate, Battler: e.S.BattlerAttacker})
		e.setCursorPC(nextPC)
	case state.Native_BS_InvertStatStages:
		e.bsInvertStatStages(nextPC)
	case state.Native_BS_IsRunningImpossible:
		e.S.BattleCommunication[0] = e.isRunningFromBattleImpossible(e.S.BattlerAttacker)
		e.setCursorPC(nextPC)
	case state.Native_BS_ItemCureStatus:
		e.bsItemCureStatus(ins, nextPC)
	case state.Native_BS_ItemIncreaseStat:
		e.bsItemIncreaseStat(nextPC)
	case state.Native_BS_ItemRestoreHP:
		e.bsItemRestoreHP(ins, nextPC)
	case state.Native_BS_ItemRestorePP:
		e.bsItemRestorePP(nextPC)
	case state.Native_BS_JumpIfAbilityCantBeReactivated:
		e.bsJumpIfAbilityCantBeReactivated(ins, nextPC)
	case state.Native_BS_JumpIfAbilityPreventsRest:
		e.bsJumpIfAbilityPreventsRest(ins, nextPC)
	case state.Native_BS_JumpIfAbsent:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if !e.S.IsBattlerAlive(b) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfBlockedBySoundproof:
		e.bsJumpIfBlockedBySoundproof(ins, nextPC)
	case state.Native_BS_JumpIfCanGigantamax:
		e.bsJumpIfCanGigantamax(ins, nextPC)
	case state.Native_BS_JumpIfCantLoseItem:
		e.bsJumpIfCantLoseItem(ins, nextPC)
	case state.Native_BS_JumpIfCommanderActive:
		e.bsJumpIfCommanderActive(ins, nextPC)
	case state.Native_BS_JumpIfDynamaxed:
		if e.GetActiveGimmick(e.S.BattlerTarget) == state.GimmickDynamax {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfFullHp:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if e.S.BattleMons[b].HP >= e.S.BattleMons[b].MaxHP {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfGenConfigLowerThan:
		tag := constants.ConfigTag(ins.Args[0])
		gen := uint32(ins.Args[1])
		if e.getBattleGenConfig(tag) < gen {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfHoldEffect:
		e.bsJumpIfHoldEffect(ins, nextPC)
	case state.Native_BS_JumpIfIntimidateAbilityPrevented:
		e.bsJumpIfIntimidateAbilityPrevented(nextPC)
	case state.Native_BS_JumpIfMoveResultFlags:
		if e.S.Struct.MoveResultFlags[e.S.BattlerTarget]&constants.MoveResult(ins.Args[0]) != 0 {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfNoAlly:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if !e.S.IsBattlerAlive(constants.BattlePartner(b)) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfNoBerry, state.Native_BS_JumpIfNotBerry:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if e.getItemPocket(e.S.BattleMons[b].Item) == constants.PocketBerries {
			e.setCursorPC(nextPC)
		} else {
			e.jumpToTarget(ins)
		}
	case state.Native_BS_JumpIfNoWhiteOut:
		if e.worldFlagGet(e.S.BattleCfg.FlagNoWhiteout) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfRoarFails:
		e.bsJumpIfRoarFails(ins, nextPC)
	case state.Native_BS_JumpIfScriptConfig:
		if !e.evalScriptConfigCond(state.ScriptConfigCond(ins.Args[0])) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfShellTrap:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		if e.S.ProtectStructs[b].ShellTrap {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfSpecies:
		if e.S.BattleMons[e.S.BattlerAttacker].Species == constants.SpeciesID(ins.Args[0]) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfTargetAlly:
		if e.S.IsBattlerAlly(e.S.BattlerAttacker, e.S.BattlerTarget) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_JumpIfTeamHealthy:
		e.bsJumpIfTeamHealthy(ins, nextPC)
	case state.Native_BS_JumpIfTerrainAffected:
		e.bsJumpIfTerrainAffected(ins, nextPC)
	case state.Native_BS_JumpIfWeatherAffected:
		if e.IsBattlerWeatherAffected(e.S.BattlerAttacker, constants.BattleWeatherFlag(ins.Args[0])) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	case state.Native_BS_MakeInvisible:
		e.setCursorPC(nextPC)
	case state.Native_BS_PalaceFlavorText:
		e.bsPalaceFlavorText(nextPC)
	case state.Native_BS_PalaceTryEscapeStatus:
		e.setCursorPC(nextPC)
	case state.Native_BS_PlayMoveAnimation:
		mv := constants.Move(ins.Args[0])
		if mv == constants.MoveNone {
			mv = e.S.CurrentMove
		}
		e.S.EmitEvent(state.BattleEvent{Kind: state.EventMoveAnimation, Battler: e.S.BattlerAttacker, Move: mv})
		e.setCursorPC(nextPC)
	case state.Native_BS_PlayTrainerDefeatedMusic:
		e.S.EmitEvent(state.BattleEvent{Kind: state.EventBattleAnimation, Battler: e.S.BattlerAttacker})
		e.setCursorPC(nextPC)
	case state.Native_BS_PowerTrick:
		bm := &e.S.BattleMons[e.S.BattlerAttacker]
		bm.Volatiles.PowerTrick = !bm.Volatiles.PowerTrick
		bm.Attack, bm.Defense = bm.Defense, bm.Attack
		e.setCursorPC(nextPC)
	case state.Native_BS_RemoveTerrain:
		e.S.FieldStatuses &^= constants.StatusFieldTerrainAny
		e.S.FieldTimers.TerrainTimer = 0
		e.setCursorPC(nextPC)
	case state.Native_BS_RemoveWeather:
		e.S.BattleWeather = 0
		e.S.Struct.WeatherDuration = 0
		e.setCursorPC(nextPC)
	case state.Native_BS_ResetPlayerFainted:
		if e.S.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeDouble) == 0 &&
			e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0 &&
			e.S.IsBattlerAlive(e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)) &&
			e.S.IsBattlerAlive(e.S.GetBattlerAtPosition(constants.BPositionOpponentLeft)) {
			e.S.HitMarker &^= constants.HitMarkerPlayerFainted
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_ResetSwitchInAbilityBits:
		e.setCursorPC(nextPC)
	case state.Native_BS_ResetTerrainAbilityFlags:
		for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
			e.S.BattleMons[i].Volatiles.TerrainAbilityDone = false
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_RestoreAttacker:
		if e.S.Struct.SavedAttackerCount > 0 {
			e.S.Struct.SavedAttackerCount--
			e.S.BattlerAttacker = e.S.Struct.SavedBattlerAttacker[e.S.Struct.SavedAttackerCount]
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_RestoreBattlerItem:
		e.S.BattleMons[e.S.BattlerTarget].Item = e.S.History.HeldItems[e.S.BattlerTarget]
		e.setCursorPC(nextPC)
	case state.Native_BS_RestoreMovePp:
		e.bsRestoreMovePp(ins, nextPC)
	case state.Native_BS_RestoreTarget:
		if e.S.Struct.SavedTargetCount > 0 {
			e.S.Struct.SavedTargetCount--
			e.S.BattlerTarget = e.S.Struct.SavedBattlerTarget[e.S.Struct.SavedTargetCount]
		}
		e.setCursorPC(nextPC)
	case state.Native_BS_ReturnOpponentMon1ToBall, state.Native_BS_ReturnOpponentMon2ToBall:
		e.setCursorPC(nextPC)

	// --- Nativos S..W (script_cmds_natives_b.go) ---
	default:
		e.execNativeCommandPartB(ins, nextPC)
	}
}

func (e *Engine) bsActivateItemEffects(nextPC uint32) {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if !e.S.IsBattlerAlive(b) {
			continue
		}
		if e.ItemBattleEffects(b, 0, e.GetBattlerHoldEffect(b), TimingForceTriggerItem) != state.ItemNoEffect {
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsActivateTerrainChangeAbilities(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.setCursorPC(nextPC)
	e.AbilityBattleEffects(state.AbilityEffectOnTerrain, b, e.GetBattlerAbility(b), constants.MoveNone, true)
}

func (e *Engine) bsActivateWeatherChangeAbilities(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.setCursorPC(nextPC)
	e.AbilityBattleEffects(state.AbilityEffectOnWeather, b, e.GetBattlerAbility(b), constants.MoveNone, true)
}

func (e *Engine) bsAllySwitchSwapBattler(nextPC uint32) {
	e.S.Scripting.Battler = e.S.BattlerAttacker
	e.S.BattlerAttacker ^= constants.BitFlank
	e.S.ProtectStructs[e.S.BattlerAttacker].UsedAllySwitch = true
	e.setCursorPC(nextPC)
}

func (e *Engine) bsApplyTerastallization(nextPC uint32) {
	e.applyBattlerVisualsForTeraAnim(e.S.BattlerAttacker)
	e.setCursorPC(nextPC)
}

func (e *Engine) bsArenaBothMonsLost(nextPC uint32) {
	e.bsArenaMarkLost(e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft), constants.BSidePlayer)
	e.bsArenaMarkLost(e.S.GetBattlerAtPosition(constants.BPositionOpponentLeft), constants.BSideOpponent)
	e.setCursorPC(nextPC)
}

func (e *Engine) bsArenaOpponentMonLost(nextPC uint32) {
	e.bsArenaMarkLost(e.S.GetBattlerAtPosition(constants.BPositionOpponentLeft), constants.BSideOpponent)
	e.setCursorPC(nextPC)
}

func (e *Engine) bsArenaPlayerMonLost(nextPC uint32) {
	e.bsArenaMarkLost(e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft), constants.BSidePlayer)
	e.setCursorPC(nextPC)
}

func (e *Engine) bsArenaMarkLost(battler constants.BattlerID, side constants.BattleSide) {
	idx := e.S.BattlerPartyIndexes[battler]
	if side == constants.BSidePlayer {
		e.S.Struct.ArenaLostPlayerMons |= 1 << idx
	} else {
		e.S.Struct.ArenaLostOpponentMons |= 1 << idx
	}
	e.S.BattleMons[battler].HP = 0
	e.S.HitMarker |= constants.HitMarkerFainted(battler)
}

func (e *Engine) bsArenaJudgmentString(ins state.ScriptInstr, nextPC uint32) {
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventString, Value: int32(ins.Args[0])})
	e.setCursorPC(nextPC)
}

func (e *Engine) bsArenaJudgmentWindow(nextPC uint32) {
	pB := e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)
	oB := e.S.GetBattlerAtPosition(constants.BPositionOpponentLeft)
	switch {
	case e.S.BattleMons[pB].HP > e.S.BattleMons[oB].HP:
		e.S.BattleCommunication[1] = 1
	case e.S.BattleMons[oB].HP > e.S.BattleMons[pB].HP:
		e.S.BattleCommunication[1] = 2
	default:
		e.S.BattleCommunication[1] = 3
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsCanTarShotWork(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if (!e.S.BattleMons[t].Volatiles.TarShot && e.GetActiveGimmick(t) != state.GimmickTera) ||
		e.CompareStat(t, constants.StatSpeed, constants.MaxStatStage, constants.CmpLessThan, e.GetBattlerAbility(t)) {
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsCancelMultiTurnMoves(nextPC uint32) {
	bm := &e.S.BattleMons[e.S.BattlerAttacker]
	bm.Volatiles.MultipleTurns = false
	bm.Volatiles.RampageTurns = 0
	bm.Volatiles.UproarTurns = 0
	bm.Volatiles.BideTurns = 0
	bm.Volatiles.SemiInvulnerable = constants.StateNone
	e.setCursorPC(nextPC)
}

func (e *Engine) bsCheckPokeFlute(nextPC uint32) {
	e.S.BattleCommunication[constants.MultistringChooser] = 0
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if e.GetBattlerAbility(i) != constants.AbilitySoundproof {
			e.S.BattleMons[i].Status1 &^= constants.Status1Sleep
			e.S.BattleMons[i].Volatiles.Nightmare = false
		}
	}
	e.updatePokeFlutePartyStatus(e.S.PlayerParty)
	e.updatePokeFlutePartyStatus(e.S.EnemyParty)
	e.setCursorPC(nextPC)
}

func (e *Engine) updatePokeFlutePartyStatus(party *[constants.PartySize]entity.Pokemon) {
	if party == nil {
		return
	}
	for i := 0; i < constants.PartySize; i++ {
		mon := &party[i]
		if mon.Box.EffectiveSpecies() == constants.SpeciesNone || mon.Box.IsEgg {
			continue
		}
		if mon.Status&constants.Status1Sleep != 0 {
			mon.Status &^= constants.Status1Sleep
		}
	}
}

func (e *Engine) bsCheckTeaTimeTargets(ins state.ScriptInstr, nextPC uint32) {
	var count uint32
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if e.isTeatimeAffected(i) {
			count++
		}
	}
	if count == 0 {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsClearStatus(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.S.BattleMons[b].Status1 = 0
	if mon := e.S.GetBattlerMon(b); mon != nil {
		mon.Status = 0
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsConsumeBerry(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	fromBattler := ins.Args[1] != 0
	if fromBattler {
		e.S.LastUsedItem = e.S.BattleMons[b].Item
	}
	if e.getItemPocket(e.S.LastUsedItem) != constants.PocketBerries {
		e.S.Scripting.OverrideBerryReqs = false
		e.setCursorPC(nextPC)
		return
	}
	e.S.Scripting.OverrideBerryReqs = true
	if ps := e.S.GetBattlerPartyState(b); ps != nil {
		ps.AteBerry = true
		if fromBattler {
			ps.UsedHeldItem = e.S.BattleMons[b].Item
		}
	}
	var he constants.HoldEffect
	if e.S.Snap != nil {
		he = e.S.Snap.Items[e.S.LastUsedItem].HoldEffect
	}
	e.setCursorPC(nextPC)
	res := e.ItemBattleEffects(b, 0, he, TimingOnBerry)
	e.S.Scripting.OverrideBerryReqs = false
	if res == state.ItemNoEffect && fromBattler {
		e.S.BattleMons[b].Item = constants.ItemNone
	}
}

func (e *Engine) bsCopyFoesStatIncrease(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	q := &e.S.QueuedStatBoosts[b]
	if q.Stats == 0 {
		for stat := 0; stat < int(constants.NumBattleStats)-1; stat++ {
			if q.StatChanges[stat] != 0 {
				q.Stats |= 1 << uint(stat)
			}
		}
		e.jumpToTarget(ins)
		return
	}
	for stat := 0; stat < int(constants.NumBattleStats)-1; stat++ {
		if q.Stats&(1<<uint(stat)) != 0 {
			chg := q.StatChanges[stat]
			if chg <= -1 {
				e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat+1), uint8(-chg), true)
			} else {
				e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(stat+1), uint8(chg), false)
			}
			q.Stats &^= 1 << uint(stat)
			e.setCursorPC(nextPC)
			return
		}
	}
	e.jumpToTarget(ins)
}

func (e *Engine) bsCourtChangeSwapSideStatuses(nextPC uint32) {
	p := constants.BSidePlayer
	o := constants.BSideOpponent
	swapFlag := func(flag constants.SideStatus, pTimer, oTimer *uint16) {
		hasP := e.S.SideStatuses[p]&flag != 0
		hasO := e.S.SideStatuses[o]&flag != 0
		if hasP != hasO {
			e.S.SideStatuses[p] ^= flag
			e.S.SideStatuses[o] ^= flag
		}
		*pTimer, *oTimer = *oTimer, *pTimer
	}
	stP := &e.S.SideTimers[p]
	stO := &e.S.SideTimers[o]
	swapFlag(constants.SideStatusReflect, &stP.ReflectTimer, &stO.ReflectTimer)
	swapFlag(constants.SideStatusLightScreen, &stP.LightScreenTimer, &stO.LightScreenTimer)
	swapFlag(constants.SideStatusMist, &stP.MistTimer, &stO.MistTimer)
	swapFlag(constants.SideStatusSafeguard, &stP.SafeguardTimer, &stO.SafeguardTimer)
	swapFlag(constants.SideStatusAuroraVeil, &stP.AuroraVeilTimer, &stO.AuroraVeilTimer)
	swapFlag(constants.SideStatusTailwind, &stP.TailwindTimer, &stO.TailwindTimer)
	swapFlag(constants.SideStatusLuckyChant, &stP.LuckyChantTimer, &stO.LuckyChantTimer)
	swapFlag(constants.SideStatusDamageNonTypes, &stP.DamageNonTypesTimer, &stO.DamageNonTypesTimer)
	swapFlag(constants.SideStatusRainbow, &stP.RainbowTimer, &stO.RainbowTimer)
	swapFlag(constants.SideStatusSeaOfFire, &stP.SeaOfFireTimer, &stO.SeaOfFireTimer)
	swapFlag(constants.SideStatusSwamp, &stP.SwampTimer, &stO.SwampTimer)

	e.S.Struct.HazardsQueue[p], e.S.Struct.HazardsQueue[o] = e.S.Struct.HazardsQueue[o], e.S.Struct.HazardsQueue[p]
	e.S.Struct.NumHazards[p], e.S.Struct.NumHazards[o] = e.S.Struct.NumHazards[o], e.S.Struct.NumHazards[p]
	stP.SpikesAmount, stO.SpikesAmount = stO.SpikesAmount, stP.SpikesAmount
	stP.ToxicSpikesAmount, stO.ToxicSpikesAmount = stO.ToxicSpikesAmount, stP.ToxicSpikesAmount
	stP.StickyWebBattlerID, stO.StickyWebBattlerID = stO.StickyWebBattlerID, stP.StickyWebBattlerID
	stP.StickyWebBattlerSide, stO.StickyWebBattlerSide = stO.StickyWebBattlerSide, stP.StickyWebBattlerSide
	stP.DamageNonTypesType, stO.DamageNonTypesType = stO.DamageNonTypesType, stP.DamageNonTypesType
	e.setCursorPC(nextPC)
}

func (e *Engine) bsCureStatus(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if e.S.BattleMons[b].Status1&constants.Status1Sleep != 0 {
		e.tryDeactivateSleepClause(e.S.GetBattlerSide(b), e.S.BattlerPartyIndexes[b])
	}
	e.S.BattleMons[b].Status1 = 0
	if mon := e.S.GetBattlerMon(b); mon != nil {
		mon.Status = 0
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsCutOneThirdHpAndRaiseStats(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	ab := e.GetBattlerAbility(atk)
	boostable := false
	for stat := constants.Stat(1); stat < constants.NumStats; stat++ {
		if e.CompareStat(atk, stat, constants.MaxStatStage, constants.CmpLessThan, ab) {
			boostable = true
			break
		}
	}
	if boostable {
		dmg := int32(e.GetNonDynamaxMaxHP(atk) / 3)
		if dmg < 1 {
			dmg = 1
		}
		e.S.Struct.PassiveHPUpdate[atk] = int16(dmg)
		e.setCursorPC(nextPC)
	} else {
		e.jumpToTarget(ins)
	}
}

func (e *Engine) bsDoStockpileStatChangesWearOff(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	vol := &e.S.BattleMons[b].Volatiles
	if vol.StockpileDef != 0 {
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatDef), vol.StockpileDef, true)
		vol.StockpileDef = 0
		e.pushPC(e.S.ScriptCursor.AbsPC)
		e.jumpToTarget(ins)
	} else if vol.StockpileSpDef != 0 {
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpDef), vol.StockpileSpDef, true)
		vol.StockpileSpDef = 0
		e.pushPC(e.S.ScriptCursor.AbsPC)
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsGetRototillerTargets(ins state.ScriptInstr, nextPC uint32) {
	var count uint32
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.isRototillerAffected(b, e.S.CurrentMove) {
			count++
		} else {
			e.S.Struct.MoveResultFlags[b] = constants.MoveResultNoEffect
		}
	}
	if count == 0 {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsGetStatValue(ins state.ScriptInstr, nextPC uint32) {
	stat := constants.Stat(ins.Args[0])
	bm := &e.S.BattleMons[e.S.BattlerTarget]
	var val uint32
	switch stat {
	case constants.StatAtk:
		val = uint32(bm.Attack)
	case constants.StatDef:
		val = uint32(bm.Defense)
	case constants.StatSpAtk:
		val = uint32(bm.SpAttack)
	case constants.StatSpDef:
		val = uint32(bm.SpDefense)
	case constants.StatSpeed:
		val = uint32(bm.Speed)
	default:
		e.setCursorPC(nextPC)
		return
	}
	num, den := StatStageRatio(int8(bm.StatStages[stat]))
	val = val * num / den
	e.S.Struct.PassiveHPUpdate[e.S.BattlerAttacker] = int16(val)
	e.setCursorPC(nextPC)
}

func (e *Engine) bsGetTotemBoost(ins state.ScriptInstr, nextPC uint32) {
	b := e.S.BattlerAttacker
	q := &e.S.QueuedStatBoosts[b]
	if q.Stats == 0 {
		e.setCursorPC(nextPC)
		return
	}
	for i := 0; i < int(constants.NumBattleStats)-1; i++ {
		if q.Stats&(1<<uint(i)) != 0 {
			chg := q.StatChanges[i]
			if chg <= -1 {
				e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(i+1), uint8(-chg), true)
			} else {
				e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(i+1), uint8(chg), false)
			}
			q.Stats &^= 1 << uint(i)
			e.S.Scripting.Battler = b
			e.S.BattlerTarget = b
			if q.Stats&0x80 != 0 {
				q.Stats &^= 0x80
				e.setCursorScript(state.Script_BattleScript_TotemFlaredToLife)
			} else {
				e.jumpToTarget(ins)
			}
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsGravityOnAirborneMons(nextPC uint32) {
	t := e.S.BattlerTarget
	if e.S.BattleMons[t].Volatiles.SemiInvulnerable == constants.StateOnAir {
		e.S.BattleMons[t].Volatiles.MultipleTurns = false
	}
	e.S.BattleMons[t].Volatiles.SemiInvulnerable = constants.StateNone
	e.S.BattleMons[t].Volatiles.MagnetRise = false
	e.S.BattleMons[t].Volatiles.Telekinesis = false
	e.setCursorPC(nextPC)
}

func (e *Engine) bsHandleFormChange(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	caseID := uint8(ins.Args[1])
	bufSpecies := ins.Args[2] != 0
	if caseID == 0 {
		if bufSpecies {
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffSpecies, SpeciesID: e.S.BattleMons[b].Species}
		}
		if mon := e.S.GetBattlerMon(b); mon != nil {
			mon.Box.Species = e.S.BattleMons[b].Species
		}
		e.S.EmitEvent(state.BattleEvent{Kind: state.EventBattleAnimation, Battler: b, Value: int32(e.S.BattleMons[b].Species)})
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsHandleTrainerSlideMsg(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if ins.Args[1] == 0 {
		e.S.EmitEvent(state.BattleEvent{Kind: state.EventTrainerSlide, Battler: b, StringID: constants.StringIDTrainerslide})
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsHealOneSixth(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	heal := int16(e.S.BattleMons[t].MaxHP / 6)
	if heal < 1 {
		heal = 1
	}
	e.S.Struct.PassiveHPUpdate[t] = -heal
	if e.S.BattleMons[t].HP >= e.S.BattleMons[t].MaxHP {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsInvertStatStages(nextPC uint32) {
	bm := &e.S.BattleMons[e.S.BattlerTarget]
	for i := 0; i < int(constants.NumBattleStats); i++ {
		if bm.StatStages[i] < constants.DefaultStatStage {
			bm.StatStages[i] = constants.DefaultStatStage + (constants.DefaultStatStage - bm.StatStages[i])
		} else if bm.StatStages[i] > constants.DefaultStatStage {
			bm.StatStages[i] = constants.DefaultStatStage - (bm.StatStages[i] - constants.DefaultStatStage)
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsItemCureStatus(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	party := e.S.GetBattlerParty(atk)
	if party == nil {
		e.jumpToTarget(ins)
		return
	}
	partyIdx := uint16(e.S.Struct.ItemPartyIndex[atk])
	if int(partyIdx) >= constants.PartySize {
		e.jumpToTarget(ins)
		return
	}
	targetBattler := constants.BattlerID(constants.MaxBattlersCount)
	statusChanged := false
	if partyIdx == e.S.BattlerPartyIndexes[atk] {
		targetBattler = atk
		statusChanged = e.itemHealMonVolatile(atk, e.S.LastUsedItem)
	} else if e.S.IsDoubleBattle() && partyIdx == e.S.BattlerPartyIndexes[constants.BattlePartner(atk)] {
		targetBattler = constants.BattlePartner(atk)
		statusChanged = e.itemHealMonVolatile(targetBattler, e.S.LastUsedItem)
	}
	mask := e.getItemStatus1Mask(e.S.LastUsedItem)
	mon := &party[partyIdx]
	if mon.Status&mask != 0 {
		mon.Status &^= mask
		if targetBattler < constants.MaxBattlersCount {
			e.S.BattleMons[targetBattler].Status1 &^= mask
			if mask&constants.Status1Sleep != 0 {
				e.S.BattleMons[targetBattler].Volatiles.Nightmare = false
			}
		}
		statusChanged = true
	}
	if !statusChanged {
		e.jumpToTarget(ins)
		return
	}
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffSpecies, SpeciesID: mon.Box.EffectiveSpecies()}
	if targetBattler == constants.MaxBattlersCount {
		e.setCursorPC(nextPC)
	} else {
		e.S.Scripting.Battler = targetBattler
		e.jumpToTarget2(ins)
	}
}

func (e *Engine) bsItemIncreaseStat(nextPC uint32) {
	item := e.S.LastUsedItem
	if e.S.Snap != nil {
		if info, ok := e.S.Snap.Items[item]; ok && constants.EffectItem(info.BattleUsage) == constants.EffectItemIncreaseStat {
			stages := info.HoldEffectParam
			if stages == 0 {
				if e.S.BattleCfg.XItemsBuff >= constants.Gen7 {
					stages = 2
				} else {
					stages = 1
				}
			}
			statID := constants.StatAtk
			switch item {
			case constants.ItemXAttack:
				statID = constants.StatAtk
			case constants.ItemXDefense:
				statID = constants.StatDef
			case constants.ItemXSpeed:
				statID = constants.StatSpeed
			case constants.ItemXSpAtk:
				statID = constants.StatSpAtk
			case constants.ItemXSpDef:
				statID = constants.StatSpDef
			case constants.ItemXAccuracy:
				statID = constants.StatAcc
			}
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), stages, false)
		}
	}
	if e.S.BattlerPartyIndexes[e.S.BattlerAttacker] != uint16(e.S.Struct.ItemPartyIndex[e.S.BattlerAttacker]) {
		e.S.BattlerAttacker = constants.BattlePartner(e.S.BattlerAttacker)
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsItemRestoreHP(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	party := e.S.GetBattlerParty(atk)
	if party == nil {
		e.jumpToTarget(ins)
		return
	}
	partyIdx := uint16(e.S.Struct.ItemPartyIndex[atk])
	if int(partyIdx) >= constants.PartySize {
		e.jumpToTarget(ins)
		return
	}
	mon := &party[partyIdx]
	e.S.BattleCommunication[constants.MultiuseState] = 0
	if mon.HP >= mon.MaxHP {
		e.jumpToTarget(ins)
		return
	}
	if mon.HP == 0 && e.S.IsOnPlayerSide(atk) && e.S.Results.NumRevivesUsed < 255 {
		e.S.Results.NumRevivesUsed++
	}
	battler := constants.MaxBattlersCount
	if partyIdx == e.S.BattlerPartyIndexes[atk] {
		battler = atk
	} else if e.S.IsDoubleBattle() && partyIdx == e.S.BattlerPartyIndexes[constants.BattlePartner(atk)] {
		battler = constants.BattlePartner(atk)
	}
	healAmount := e.getItemHealHPAmount(e.S.LastUsedItem, mon.MaxHP)
	if mon.HP+healAmount > mon.MaxHP {
		healAmount = mon.MaxHP - mon.HP
	}
	e.S.Scripting.Battler = battler
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffSpecies, SpeciesID: mon.Box.EffectiveSpecies()}
	if battler != constants.MaxBattlersCount && mon.HP != 0 {
		e.S.Struct.PassiveHPUpdate[battler] = -int16(healAmount)
		e.jumpToTarget2(ins)
		return
	}
	mon.HP += healAmount
	partner := constants.BattlePartner(atk)
	if e.S.IsDoubleBattle() && e.S.AbsentBattlerFlags&(1<<uint(partner)) != 0 {
		e.S.AbsentBattlerFlags &^= 1 << uint(partner)
		e.S.BattleCommunication[constants.MultiuseState] = 1
		e.S.Scripting.Battler = partner
		e.S.Struct.MonToSwitchIntoID[partner] = uint8(partyIdx)
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsItemRestorePP(nextPC uint32) {
	atk := e.S.BattlerAttacker
	party := e.S.GetBattlerParty(atk)
	if party == nil {
		e.setCursorPC(nextPC)
		return
	}
	partyIdx := uint16(e.S.Struct.ItemPartyIndex[atk])
	if int(partyIdx) >= constants.PartySize {
		e.setCursorPC(nextPC)
		return
	}
	mon := &party[partyIdx]
	battler := constants.MaxBattlersCount
	if partyIdx == e.S.BattlerPartyIndexes[atk] {
		battler = atk
	} else if e.S.IsDoubleBattle() && partyIdx == e.S.BattlerPartyIndexes[constants.BattlePartner(atk)] {
		battler = constants.BattlePartner(atk)
	}
	ppAmount := e.getItemHealPPAmount(e.S.LastUsedItem)
	start, end := 0, constants.MaxMonMoves
	if e.isSingleMovePPItem(e.S.LastUsedItem) {
		start = int(e.S.Struct.ItemMoveIndex[atk])
		if start >= constants.MaxMonMoves {
			start = 0
		}
		end = start + 1
	}
	for i := start; i < end; i++ {
		mv := mon.Box.Moves[i]
		if mv == constants.MoveNone {
			continue
		}
		maxPP := entity.CalculatePPWithBonus(e.S.Snap, mv, mon.Box.PPBonuses, uint8(i))
		if mon.Box.PP[i] < maxPP {
			newPP := uint16(mon.Box.PP[i]) + uint16(ppAmount)
			if newPP > uint16(maxPP) {
				newPP = uint16(maxPP)
			}
			mon.Box.PP[i] = uint8(newPP)
			if battler != constants.MaxBattlersCount && partyIdx == e.S.BattlerPartyIndexes[battler] {
				e.S.BattleMons[battler].PP[i] = uint8(newPP)
			}
		}
	}
	e.S.Scripting.Battler = battler
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffSpecies, SpeciesID: mon.Box.EffectiveSpecies()}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsJumpIfAbilityCantBeReactivated(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	ab := e.S.BattleMons[b].Ability
	if e.GetBattlerHoldEffectIgnoreAbility(b) == constants.HoldEffectAbilityShield {
		e.jumpToTarget(ins)
		return
	}
	switch ab {
	case constants.AbilityImposter, constants.AbilityNeutralizingGas, constants.AbilityAirLock, constants.AbilityCloudNine:
		e.jumpToTarget(ins)
	default:
		if e.S.Snap != nil && e.S.Snap.Abilities[ab].CantBeSuppressed {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	}
}

func (e *Engine) bsJumpIfAbilityPreventsRest(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	ab := e.GetBattlerAbility(b)
	if (e.S.BattleCfg.LeafGuardPreventsRest >= constants.Gen5 && ab == constants.AbilityLeafGuard && e.IsBattlerWeatherAffected(b, constants.BWeatherSun)) ||
		(ab == constants.AbilityShieldsDown && e.S.BattleMons[b].Species == constants.SpeciesMiniorMeteor) {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsJumpIfBlockedBySoundproof(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if e.S.Snap.IsSoundMove(e.S.CurrentMove) && e.GetBattlerAbility(b) == constants.AbilitySoundproof {
		e.S.LastUsedAbility = constants.AbilitySoundproof
		e.S.BattlerAbility = b
		e.S.RecordAbilityBattle(b, constants.AbilitySoundproof)
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsJumpIfCanGigantamax(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	mon := e.S.GetBattlerMon(b)
	if mon != nil && mon.Box.GigantamaxFactor && e.getGMaxTargetSpecies(e.S.BattleMons[b].Species) != constants.SpeciesNone {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsJumpIfCantLoseItem(ins state.ScriptInstr, nextPC uint32) {
	item := e.S.BattleMons[e.S.BattlerTarget].Item
	if item == constants.ItemNone || !e.CanBattlerGetOrLoseItem(e.S.BattlerTarget, e.S.BattlerAttacker, item) {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsJumpIfCommanderActive(ins state.ScriptInstr, nextPC uint32) {
	t := e.S.BattlerTarget
	if e.S.Struct.BattlerState[t].CommanderSpecies != constants.SpeciesNone ||
		e.S.BattleMons[t].Volatiles.SemiInvulnerable == constants.StateCommander {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsJumpIfHoldEffect(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	he := constants.HoldEffect(ins.Args[1])
	eq := ins.Args[2] != 0
	matches := e.GetBattlerHoldEffect(b) == he
	if matches == eq {
		if eq {
			e.S.LastUsedItem = e.S.BattleMons[b].Item
		}
		e.jumpToTarget(ins)
	} else {
		if !eq {
			e.S.LastUsedItem = e.S.BattleMons[b].Item
		}
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsJumpIfIntimidateAbilityPrevented(nextPC uint32) {
	t := e.S.BattlerTarget
	ab := e.GetBattlerAbility(t)
	hasAb := false
	switch ab {
	case constants.AbilityInnerFocus, constants.AbilityScrappy, constants.AbilityOwnTempo, constants.AbilityOblivious:
		if e.S.BattleCfg.UpdatedIntimidate >= constants.Gen8 {
			hasAb = true
			e.setCursorScript(state.Script_BattleScript_IntimidatePrevented)
		} else {
			e.setCursorPC(nextPC)
		}
	case constants.AbilityGuardDog:
		hasAb = true
		e.setCursorScript(state.Script_BattleScript_IntimidateInReverse)
	default:
		e.setCursorPC(nextPC)
	}
	if hasAb {
		e.S.LastUsedAbility = ab
		e.S.BattlerAbility = t
		e.S.RecordAbilityBattle(t, ab)
	}
}

func (e *Engine) bsJumpIfRoarFails(ins state.ScriptInstr, nextPC uint32) {
	wildDouble := e.S.BattleTypeFlags&constants.BattleTypeTrainer == 0 && e.S.IsDoubleBattle()
	if wildDouble && e.S.IsOnPlayerSide(e.S.BattlerAttacker) && !e.S.IsOnPlayerSide(e.S.BattlerTarget) &&
		e.S.IsBattlerAlive(e.S.BattlerTarget) && e.S.IsBattlerAlive(constants.BattlePartner(e.S.BattlerTarget)) {
		e.jumpToTarget(ins)
	} else if wildDouble && !e.S.IsOnPlayerSide(e.S.BattlerAttacker) && !e.S.IsOnPlayerSide(e.S.BattlerTarget) {
		e.jumpToTarget(ins)
	} else if e.worldFlagGet(e.S.BattleCfg.FlagNoRunning) {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsJumpIfTeamHealthy(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	healthy := func(b constants.BattlerID) bool {
		return e.S.BattleMons[b].HP >= e.S.BattleMons[b].MaxHP && e.S.BattleMons[b].Status1&constants.Status1Any == 0
	}
	if e.S.IsDoubleBattle() && e.S.IsBattlerAlive(constants.BattlePartner(atk)) {
		if healthy(atk) && healthy(constants.BattlePartner(atk)) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	} else {
		if healthy(atk) {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	}
}

func (e *Engine) bsJumpIfTerrainAffected(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	flags := constants.FieldStatus(ins.Args[1])
	if e.IsBattlerTerrainAffected(b, e.GetBattlerAbility(b), e.GetBattlerHoldEffect(b), e.S.FieldStatuses, flags) {
		e.jumpToTarget(ins)
	} else {
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) bsPalaceFlavorText(nextPC uint32) {
	e.S.BattleCommunication[0] = 0
	b := constants.BattlerID(e.S.BattleCommunication[1])
	e.S.Scripting.Battler = b
	if b < constants.MaxBattlersCount &&
		e.S.Struct.PalaceFlags&(1<<uint(b)) == 0 &&
		e.S.BattleMons[b].MaxHP/2 >= e.S.BattleMons[b].HP &&
		e.S.IsBattlerAlive(b) &&
		e.S.BattleMons[b].Status1&constants.Status1Sleep == 0 {
		e.S.Struct.PalaceFlags |= 1 << uint(b)
		e.S.BattleCommunication[0] = 1
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) bsRestoreMovePp(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	bm := &e.S.BattleMons[b]
	mon := e.S.GetBattlerMon(b)
	for i := 0; i < constants.MaxMonMoves; i++ {
		if bm.Moves[i] == constants.MoveNone {
			continue
		}
		maxPP := entity.CalculatePPWithBonus(e.S.Snap, bm.Moves[i], bm.PPBonuses, uint8(i))
		bm.PP[i] = maxPP
		if mon != nil {
			mon.Box.PP[i] = maxPP
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) getItemPocket(item constants.Item) constants.Pocket {
	if e.S.Snap == nil {
		return 0
	}
	return e.S.Snap.Items[item].Pocket
}

func (e *Engine) getGMaxTargetSpecies(species constants.SpeciesID) constants.SpeciesID {
	if e.S.Snap == nil {
		return constants.SpeciesNone
	}
	for _, fc := range e.S.Snap.Species[species].FormChangeTable {
		if fc.Method == constants.FormChangeBattleGigantamax {
			return fc.TargetSpecies
		}
	}
	return constants.SpeciesNone
}
