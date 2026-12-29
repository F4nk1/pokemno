// PBH Ref: src/battle_script_commands.c (gBattleScriptingCommandsTable, intérprete VM),
// src/battle_util.c (GetBattlerForBattleScript), src/data/battle_move_effects.h (GetMoveBattleScript)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// --- Helpers de cursor de la VM ---

func (e *Engine) resolveCursorPC() (uint32, bool) {
	c := &e.S.ScriptCursor
	if c.AbsPC != 0 && c.AbsPC != state.InvalidPC {
		return c.AbsPC, true
	}
	if c.Script != state.ScriptNone {
		base, ok := GetBattleScriptEntryPC(c.Script)
		if !ok {
			return state.InvalidPC, false
		}
		abs := base + c.PC
		c.AbsPC = abs
		return abs, true
	}
	return state.InvalidPC, false
}

func (e *Engine) setCursorPC(absPC uint32) {
	e.S.ScriptCursor = state.ScriptCursor{
		Script: e.S.ScriptCursor.Script,
		PC:     0,
		AbsPC:  absPC,
	}
}

func (e *Engine) setCursorScript(id state.ScriptID) {
	base, ok := GetBattleScriptEntryPC(id)
	if !ok {
		e.S.ScriptCursor = state.ScriptCursor{Script: id, AbsPC: state.InvalidPC}
		return
	}
	e.S.ScriptCursor = state.ScriptCursor{Script: id, PC: 0, AbsPC: base}
}

func (e *Engine) jumpToTarget(ins state.ScriptInstr) {
	if ins.TargetPC != state.InvalidPC {
		e.S.ScriptCursor = state.ScriptCursor{Script: ins.Target, PC: 0, AbsPC: ins.TargetPC}
		return
	}
	if ins.Target != state.ScriptNone {
		e.setCursorScript(ins.Target)
	}
}

func (e *Engine) jumpToTarget2(ins state.ScriptInstr) {
	if ins.Target2PC != state.InvalidPC {
		e.S.ScriptCursor = state.ScriptCursor{Script: ins.Target2, PC: 0, AbsPC: ins.Target2PC}
		return
	}
	if ins.Target2 != state.ScriptNone {
		e.setCursorScript(ins.Target2)
	}
}

func (e *Engine) pushPC(absPC uint32) {
	e.BattleScriptPush(state.ScriptCursor{AbsPC: absPC})
}

func (e *Engine) pushScript(id state.ScriptID) {
	base, ok := GetBattleScriptEntryPC(id)
	if !ok {
		return
	}
	e.BattleScriptPush(state.ScriptCursor{Script: id, AbsPC: base})
}

// GetMoveBattleScript resuelve el ScriptID correspondiente a move respetando posibles overrides en CatalogSnapshot.MoveEffects
// y usando como fuente canónica la tabla compilada de src/data/battle_move_effects.h.
func (e *Engine) GetMoveBattleScript(move constants.Move) state.ScriptID {
	eff := e.S.Snap.GetMoveEffect(move)
	if e.S.Snap != nil {
		if info, ok := e.S.Snap.MoveEffects[eff]; ok && info.BattleScript != "" {
			if id := state.ScriptIDByName(info.BattleScript); id != state.ScriptNone {
				return id
			}
		}
	}
	return GetMoveEffectDefaultScriptID(eff)
}

// GetBattlerForBattleScript traduce los 17 selectores BS_* a un BattlerID concreto
// (PBH: GetBattlerForBattleScript en src/battle_util.c:985-1036).
func (e *Engine) GetBattlerForBattleScript(caseID uint8) constants.BattlerID {
	switch constants.BattleScriptBattler(caseID) {
	case constants.BSTarget:
		return e.S.BattlerTarget
	case constants.BSAttacker:
		return e.S.BattlerAttacker
	case constants.BSAttackerPartner:
		return constants.BattlePartner(e.S.BattlerAttacker)
	case constants.BSEffectBattler:
		return e.S.EffectBattler
	case constants.BSBattler0:
		return 0
	case constants.BSScripting:
		return e.S.Scripting.Battler
	case constants.BSFainted, constants.BSFaintedMultiple1:
		return e.S.BattlerFainted
	case constants.BSFaintedMultiple2:
		return constants.BattlePartner(e.S.BattlerFainted)
	case constants.BSAttackerWithPartner, constants.BSAttackerSide, constants.BSTargetSide, constants.BSPlayer1:
		return e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)
	case constants.BSOpponent1:
		return e.S.GetBattlerAtPosition(constants.BPositionOpponentLeft)
	case constants.BSPlayer2:
		return e.S.GetBattlerAtPosition(constants.BPositionPlayerRight)
	case constants.BSOpponent2:
		return e.S.GetBattlerAtPosition(constants.BPositionOpponentRight)
	case constants.BSAbilityBattler:
		return e.S.BattlerAbility
	default:
		return 0
	}
}

// MoveValuesCleanUp reinicia variables temporales al finalizar un movimiento (PBH: MoveValuesCleanUp en src/battle_script_commands.c).
func (e *Engine) MoveValuesCleanUp() {
	e.S.Struct.DynamicMoveType = 0
	e.S.Struct.SwapDamageCategory = false
	e.S.Struct.CategoryOverride = 0
	e.S.Scripting.MoveEffect = constants.MoveEffectNone
	e.S.BattleCommunication[constants.MultistringChooser] = 0
	e.S.BattleCommunication[constants.MissType] = 0
	e.S.HitMarker &^= constants.HitMarkerDisableAnimation
	e.S.Struct.EffectsBeforeUsingMoveDone = false
	e.S.Struct.EventState.AtkCanceler = 0
	e.S.Struct.EventState.AtkCancelerBattler = 0
}

// NoAliveMonsForPlayer verifica si el equipo del jugador no tiene Pokémon vivos (PBH: NoAliveMonsForPlayer).
func (e *Engine) NoAliveMonsForPlayer() bool {
	if e.S.PlayerParty == nil {
		return true
	}
	var hpCount uint32
	for i := 0; i < constants.PartySize; i++ {
		mon := &e.S.PlayerParty[i]
		if mon.Box.EffectiveSpecies() != constants.SpeciesNone && !mon.Box.IsEgg &&
			(e.S.BattleTypeFlags&constants.BattleTypeArena == 0 || e.S.Struct.ArenaLostPlayerMons&(1<<uint(i)) == 0) {
			hpCount += uint32(mon.HP)
		}
	}
	return hpCount == 0
}

// NoAliveMonsForOpponent verifica si el equipo enemigo no tiene Pokémon vivos (PBH: NoAliveMonsForOpponent).
func (e *Engine) NoAliveMonsForOpponent() bool {
	if e.S.EnemyParty == nil {
		return true
	}
	var hpCount uint32
	for i := 0; i < constants.PartySize; i++ {
		mon := &e.S.EnemyParty[i]
		if mon.Box.EffectiveSpecies() != constants.SpeciesNone && !mon.Box.IsEgg &&
			(e.S.BattleTypeFlags&constants.BattleTypeArena == 0 || e.S.Struct.ArenaLostOpponentMons&(1<<uint(i)) == 0) {
			hpCount += uint32(mon.HP)
		}
	}
	return hpCount == 0
}

// NoAliveMonsForEitherParty devuelve true si algún bando perdió todos sus Pokémon (PBH: NoAliveMonsForEitherParty).
func (e *Engine) NoAliveMonsForEitherParty() bool {
	return e.NoAliveMonsForPlayer() || e.NoAliveMonsForOpponent()
}

// CountAliveMonsForBattlerSide cuenta los Pokémon vivos del equipo del bando de battler.
func (e *Engine) CountAliveMonsForBattlerSide(battler constants.BattlerID) uint32 {
	party := e.S.GetBattlerParty(battler)
	if party == nil {
		return 0
	}
	first, last := e.S.GetSidePartyIndexes(battler)
	var cnt uint32
	for i := first; i < last; i++ {
		mon := &party[i]
		if mon.Box.EffectiveSpecies() != constants.SpeciesNone && !mon.Box.IsEgg && mon.HP > 0 {
			cnt++
		}
	}
	return cnt
}

// StepScriptInstruction ejecuta exactamente una instrucción de la VM de scripts de batalla
// (PBH: gBattleScriptingCommandsTable[*gBattlescriptCurrInstr]()).
func (e *Engine) StepScriptInstruction() {
	if e.S.PendingInput != nil || e.S.ControllerExecFlags != 0 {
		return
	}
	pc, ok := e.resolveCursorPC()
	if !ok {
		e.S.CurrentActionFuncID = state.BActionTryFinish
		return
	}
	ins, ok := GetBattleScriptInstr(pc)
	if !ok {
		e.S.CurrentActionFuncID = state.BActionTryFinish
		return
	}
	nextPC := pc + 1

	switch ins.Op {
	// --- Flujo, memoria, saltos, impresión y eventos (script_cmds_flow.go) ---
	case constants.BScrOpGoto:
		e.cmdGoto(ins)
	case constants.BScrOpCall:
		e.cmdCall(ins, nextPC)
	case constants.BScrOpReturn:
		e.cmdReturn()
	case constants.BScrOpEnd:
		e.cmdEnd()
	case constants.BScrOpEnd2:
		e.cmdEnd2()
	case constants.BScrOpEnd3:
		e.cmdEnd3()
	case constants.BScrOpEndSelectionScript:
		e.cmdEndSelectionScript()
	case constants.BScrOpPause, constants.BScrOpWaitState, constants.BScrOpWaitAnimation:
		e.setCursorPC(nextPC)
	case constants.BScrOpWaitMessage:
		e.S.BattleCommunication[constants.MsgDisplay] = 0
		e.setCursorPC(nextPC)
	case constants.BScrOpPrintString:
		e.cmdPrintString(ins, nextPC)
	case constants.BScrOpPrintSelectionString:
		e.cmdPrintSelectionString(ins, nextPC)
	case constants.BScrOpPrintFromTable:
		e.cmdPrintFromTable(ins, nextPC)
	case constants.BScrOpPrintSelectionStringFromTable:
		e.cmdPrintSelectionStringFromTable(ins, nextPC)
	case constants.BScrOpPrintAttackString:
		e.cmdPrintAttackString(nextPC)
	case constants.BScrOpCritMessage:
		e.cmdCritMessage(nextPC)
	case constants.BScrOpEffectivenessSound:
		e.setCursorPC(nextPC)
	case constants.BScrOpResultMessage:
		e.cmdResultMessage(nextPC)
	case constants.BScrOpMultiHitResultMessage:
		e.cmdMultiHitResultMessage(nextPC)
	case constants.BScrOpAttackAnimation, constants.BScrOpHitAnimation,
		constants.BScrOpPlayAnimation, constants.BScrOpPlayAnimationVar,
		constants.BScrOpStatusAnimation, constants.BScrOpPlaySE,
		constants.BScrOpFanfare, constants.BScrOpPlayFaintCry,
		constants.BScrOpTrainerSlideIn, constants.BScrOpTrainerSlideOut,
		constants.BScrOpDrawPartyStatusSummary, constants.BScrOpHidePartyStatusSummary,
		constants.BScrOpMakeVisible, constants.BScrOpAnimateWildPokemonAfterFailedPokeBall:
		e.cmdVisualEventNoop(ins, nextPC)
	case constants.BScrOpSetByte:
		e.writeScriptVarByte(ins.Var1, uint8(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpAddByte:
		e.writeScriptVarByte(ins.Var1, e.readScriptVarByte(ins.Var1)+uint8(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpSubByte:
		e.writeScriptVarByte(ins.Var1, e.readScriptVarByte(ins.Var1)-uint8(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpCopyArray:
		e.cmdCopyArray(ins, nextPC)
	case constants.BScrOpCopyArrayWithIndex:
		e.cmdCopyArrayWithIndex(ins, nextPC)
	case constants.BScrOpOrByte:
		e.writeScriptVarByte(ins.Var1, e.readScriptVarByte(ins.Var1)|uint8(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpOrHalfword:
		e.writeScriptVarHalfword(ins.Var1, e.readScriptVarHalfword(ins.Var1)|uint16(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpOrWord:
		e.writeScriptVarWord(ins.Var1, e.readScriptVarWord(ins.Var1)|uint32(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpBicByte:
		e.writeScriptVarByte(ins.Var1, e.readScriptVarByte(ins.Var1)&^uint8(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpBicHalfword:
		e.writeScriptVarHalfword(ins.Var1, e.readScriptVarHalfword(ins.Var1)&^uint16(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpBicWord:
		e.writeScriptVarWord(ins.Var1, e.readScriptVarWord(ins.Var1)&^uint32(ins.Args[0]))
		e.setCursorPC(nextPC)
	case constants.BScrOpJumpIfByte:
		e.cmdJumpIfByte(ins, nextPC)
	case constants.BScrOpJumpIfHalfword:
		e.cmdJumpIfHalfword(ins, nextPC)
	case constants.BScrOpJumpIfWord:
		e.cmdJumpIfWord(ins, nextPC)
	case constants.BScrOpJumpIfArrayEqual:
		e.cmdJumpIfArrayEqual(ins, nextPC)
	case constants.BScrOpJumpIfArrayNotEqual:
		e.cmdJumpIfArrayNotEqual(ins, nextPC)
	case constants.BScrOpJumpIfStatus:
		e.cmdJumpIfStatus(ins, nextPC)
	case constants.BScrOpJumpIfVolatile:
		e.cmdJumpIfVolatile(ins, nextPC)
	case constants.BScrOpJumpIfAbility:
		e.cmdJumpIfAbility(ins, nextPC)
	case constants.BScrOpJumpIfAbilityPresent:
		e.cmdJumpIfAbilityPresent(ins, nextPC)
	case constants.BScrOpJumpIfSideAffecting:
		e.cmdJumpIfSideAffecting(ins, nextPC)
	case constants.BScrOpJumpIfStat:
		e.cmdJumpIfStat(ins, nextPC, false)
	case constants.BScrOpJumpIfStatIgnoreContrary:
		e.cmdJumpIfStat(ins, nextPC, true)
	case constants.BScrOpJumpBasedOnType:
		e.cmdJumpBasedOnType(ins, nextPC)
	case constants.BScrOpJumpIfSemiInvulnerable:
		e.cmdJumpIfSemiInvulnerable(ins, nextPC)
	case constants.BScrOpJumpIfCantSwitch:
		e.cmdJumpIfCantSwitch(ins, nextPC)
	case constants.BScrOpJumpIfPlayerRan:
		e.cmdJumpIfPlayerRan(ins, nextPC)
	case constants.BScrOpJumpIfNextTargetValid:
		e.cmdJumpIfNextTargetValid(ins, nextPC)
	case constants.BScrOpJumpIfUproarWakes:
		e.cmdJumpIfUproarWakes(ins, nextPC)
	case constants.BScrOpJumpIfConfusedAndStatMaxed:
		e.cmdJumpIfConfusedAndStatMaxed(ins, nextPC)
	case constants.BScrOpJumpIfNoPursuitSwitchDmg:
		e.cmdJumpIfNoPursuitSwitchDmg(ins, nextPC)
	case constants.BScrOpJumpIfHasNoHP:
		e.cmdJumpIfHasNoHP(ins, nextPC)
	case constants.BScrOpJumpIfSubstituteBlocks:
		e.cmdJumpIfSubstituteBlocks(ins, nextPC)
	case constants.BScrOpJumpIfCaptivateAffected:
		e.cmdJumpIfCaptivateAffected(ins, nextPC)
	case constants.BScrOpJumpToCalledMove:
		e.cmdJumpToCalledMove(ins, nextPC)
	case constants.BScrOpSwapAttackerWithTarget:
		e.S.BattlerAttacker, e.S.BattlerTarget = e.S.BattlerTarget, e.S.BattlerAttacker
		e.setCursorPC(nextPC)
	case constants.BScrOpIncrementGameStat:
		if e.S.World != nil {
			e.S.World.IncrementGameStat(constants.GameStat(ins.Args[0]))
		}
		e.setCursorPC(nextPC)
	case constants.BScrOpCancelAllActions:
		e.S.CurrentTurnActionNum = e.S.BattlersCount
		e.setCursorPC(nextPC)
	case constants.BScrOpAtkNameInBuff1:
		e.S.TextBuffs[0] = state.TextBuffValue{
			Kind:      state.TextBuffMonNickWithPrefix,
			BattlerID: e.S.BattlerAttacker,
			PartyIdx:  uint8(e.S.BattlerPartyIndexes[e.S.BattlerAttacker]),
		}
		e.setCursorPC(nextPC)
	case constants.BScrOpResetSentMonsValue:
		e.S.ResetSentPokesToOpponentValue()
		e.setCursorPC(nextPC)
	case constants.BScrOpSetAtkToPlayer0:
		e.S.BattlerAttacker = e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)
		e.setCursorPC(nextPC)
	case constants.BScrOpRecordAbility:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		e.S.RecordAbilityBattle(b, e.S.BattleMons[b].Ability)
		e.setCursorPC(nextPC)
	case constants.BScrOpBufferMoveToLearn:
		e.S.TextBuffs[1] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: e.S.MoveToLearn}
		e.setCursorPC(nextPC)
	case constants.BScrOpFinishAction:
		e.S.CurrentActionFuncID = state.BActionFinished
	case constants.BScrOpFinishTurn:
		e.S.CurrentTurnActionNum = e.S.BattlersCount
		e.S.CurrentActionFuncID = state.BActionFinished
	case constants.BScrOpEndLinkBattle:
		e.S.BattleOutcome |= constants.BOutcomeLinkBattleRan
		e.setCursorPC(nextPC)

	// --- Combate central, daño, precisión, debilitamiento, EXP, cambios y captura (script_cmds_combat.go) ---
	case constants.BScrOpAttackCanceler:
		e.cmdAttackCanceler(nextPC)
	case constants.BScrOpAccuracyCheck:
		e.cmdAccuracyCheck(ins, nextPC)
	case constants.BScrOpCritCalc:
		e.setCursorPC(nextPC) // deprecated en PBH (calculado dentro de damagecalc)
	case constants.BScrOpDamageCalc:
		e.cmdDamageCalc(nextPC)
	case constants.BScrOpTypeCalc:
		e.cmdTypeCalc(nextPC)
	case constants.BScrOpHealthBarUpdate:
		e.cmdHealthBarUpdate(ins, nextPC)
	case constants.BScrOpDataHPUpdate:
		e.cmdDataHPUpdate(ins, nextPC)
	case constants.BScrOpTryFaintMon:
		e.cmdTryFaintMon(ins, nextPC)
	case constants.BScrOpDoFaintAnimation:
		e.cmdDoFaintAnimation(ins, nextPC)
	case constants.BScrOpClearEffectsOnFaint:
		e.cmdClearEffectsOnFaint(ins, nextPC)
	case constants.BScrOpGetExp:
		e.cmdGetExp(ins, nextPC)
	case constants.BScrOpCheckTeamsLost:
		e.cmdCheckTeamsLost(ins, nextPC)
	case constants.BScrOpMoveValuesCleanup:
		e.MoveValuesCleanUp()
		e.setCursorPC(nextPC)
	case constants.BScrOpSetMultiHit:
		e.S.MultiHitCounter = uint8(ins.Args[0])
		e.setCursorPC(nextPC)
	case constants.BScrOpDecrementMultiHit:
		e.cmdDecrementMultiHit(ins, nextPC)
	case constants.BScrOpInitMultiHitString:
		e.S.Scripting.MultihitCount = 0
		e.setCursorPC(nextPC)
	case constants.BScrOpMoveEnd:
		e.cmdMoveEnd(ins, nextPC)
	case constants.BScrOpReturnAtkToBall, constants.BScrOpReturnToBall:
		e.cmdReturnToBall(ins, nextPC)
	case constants.BScrOpGetSwitchedMonData:
		e.cmdGetSwitchedMonData(ins, nextPC)
	case constants.BScrOpSwitchInDataUpdate:
		e.cmdSwitchInDataUpdate(ins, nextPC)
	case constants.BScrOpSwitchInAnim:
		e.cmdSwitchInAnim(ins, nextPC)
	case constants.BScrOpOpenPartyScreen:
		e.cmdOpenPartyScreen(ins, nextPC)
	case constants.BScrOpSwitchHandleOrder:
		e.cmdSwitchHandleOrder(ins, nextPC)
	case constants.BScrOpSwitchInEffects:
		e.cmdSwitchInEffects(ins, nextPC)
	case constants.BScrOpSwitchInEvents:
		e.cmdSwitchInEvents(nextPC)
	case constants.BScrOpSwitchOutAbilities:
		e.cmdSwitchOutAbilities(ins, nextPC)
	case constants.BScrOpForceRandomSwitch:
		e.cmdForceRandomSwitch(ins, nextPC)
	case constants.BScrOpHandleLearnNewMove:
		e.cmdHandleLearnNewMove(ins, nextPC)
	case constants.BScrOpYesNoBoxLearnMove, constants.BScrOpYesNoBoxStopLearningMove, constants.BScrOpYesNoBox:
		e.cmdYesNoBox(ins, nextPC)
	case constants.BScrOpDrawLvlUpBox:
		e.setCursorPC(nextPC)
	case constants.BScrOpGetMoneyReward:
		e.cmdGetMoneyReward(nextPC)
	case constants.BScrOpGivePayDayMoney:
		e.cmdGivePayDayMoney(nextPC)
	case constants.BScrOpUpdateBattlerMoves:
		e.cmdUpdateBattlerMoves(ins, nextPC)
	case constants.BScrOpGetPossibleNextTarget:
		e.cmdGetPossibleNextTarget(ins, nextPC)
	case constants.BScrOpSelectFirstValidTarget:
		e.cmdSelectFirstValidTarget(nextPC)
	case constants.BScrOpSortBattlers:
		e.cmdSortBattlers(ins, nextPC)
	case constants.BScrOpHandleBallThrow:
		e.cmdHandleBallThrow(nextPC)
	case constants.BScrOpGiveCaughtMon:
		e.cmdGiveCaughtMon(nextPC)
	case constants.BScrOpTrySetCaughtMonDexFlags:
		e.cmdTrySetCaughtMonDexFlags(ins, nextPC)
	case constants.BScrOpDisplayDexInfo, constants.BScrOpTryGiveCaughtMonNick:
		e.setCursorPC(nextPC)
	case constants.BScrOpHPThresholds, constants.BScrOpHPThresholds2:
		e.setCursorPC(nextPC)
	case constants.BScrOpUseItemOnOpponent:
		e.setCursorPC(nextPC)

	// --- Efectos de movimiento, estados, stats, campo, objetos y habilidades (script_cmds_effects.go) ---
	case constants.BScrOpSetPreAttackAdditionalEffect:
		e.cmdSetPreAttackAdditionalEffect(nextPC)
	case constants.BScrOpSetAdditionalEffects:
		e.cmdSetAdditionalEffects(nextPC)
	case constants.BScrOpSetEffectPrimary:
		e.cmdSetEffectPrimary(ins, nextPC)
	case constants.BScrOpSetEffectSecondary:
		e.cmdSetEffectSecondary(ins, nextPC)
	case constants.BScrOpClearVolatile:
		e.cmdClearVolatile(ins, nextPC)
	case constants.BScrOpTrySelfConfusionDmgFormChange:
		e.cmdTrySelfConfusionDmgFormChange(nextPC)
	case constants.BScrOpSetChargingTurn:
		e.S.ProtectStructs[e.S.BattlerAttacker].ChargingTurn = true
		e.setCursorPC(nextPC)
	case constants.BScrOpSetRoost:
		e.S.BattleMons[e.S.BattlerAttacker].Volatiles.RoostActive = true
		e.setCursorPC(nextPC)
	case constants.BScrOpSetHealBlock:
		e.cmdSetHealBlock(ins, nextPC)
	case constants.BScrOpFutureSightTargetFailure:
		e.cmdFutureSightTargetFailure(ins, nextPC)
	case constants.BScrOpSetGravity:
		e.cmdSetGravity(ins, nextPC)
	case constants.BScrOpRemoveItem:
		e.cmdRemoveItem(ins, nextPC)
	case constants.BScrOpSetProtectLike:
		e.cmdSetProtectLike(nextPC)
	case constants.BScrOpTryExplosion:
		e.cmdTryExplosion(nextPC)
	case constants.BScrOpSetAtkHPToZero:
		e.cmdSetAtkHPToZero(nextPC)
	case constants.BScrOpTryHealHalfHealth:
		e.cmdTryHealHalfHealth(ins, nextPC)
	case constants.BScrOpSetFieldWeather:
		e.cmdSetFieldWeather(nextPC)
	case constants.BScrOpSetReflect:
		e.cmdSetReflect(nextPC)
	case constants.BScrOpSetLightScreen:
		e.cmdSetLightScreen(nextPC)
	case constants.BScrOpSetSeeded:
		e.cmdSetSeeded(nextPC)
	case constants.BScrOpManipulateDamage:
		e.cmdManipulateDamage(ins, nextPC)
	case constants.BScrOpTrySetRest:
		e.cmdTrySetRest(ins, nextPC)
	case constants.BScrOpStockpile:
		e.cmdStockpile(nextPC)
	case constants.BScrOpStockpileToBaseDamage:
		e.cmdStockpileToBaseDamage(ins, nextPC)
	case constants.BScrOpStockpileToHPHeal:
		e.cmdStockpileToHPHeal(ins, nextPC)
	case constants.BScrOpStatBuffChange:
		e.cmdStatBuffChange(ins, nextPC)
	case constants.BScrOpNormaliseBuffs:
		e.cmdNormaliseBuffs(nextPC)
	case constants.BScrOpSetBide:
		e.cmdSetBide(nextPC)
	case constants.BScrOpTwoTurnMovesChargeStringAndAnimation:
		e.cmdTwoTurnMovesChargeStringAndAnim(nextPC)
	case constants.BScrOpTryNonVolatileStatus:
		e.cmdTryNonVolatileStatus(nextPC)
	case constants.BScrOpTryConversionTypeChange:
		e.cmdTryConversionTypeChange(ins, nextPC)
	case constants.BScrOpTryKO:
		e.cmdTryKO(ins, nextPC)
	case constants.BScrOpCheckNonVolatileTrigger:
		e.cmdCheckNonVolatileTrigger(ins, nextPC)
	case constants.BScrOpCopyBideDmg:
		e.cmdCopyBideDmg(ins, nextPC)
	case constants.BScrOpTryInfatuating:
		e.cmdTryInfatuating(ins, nextPC)
	case constants.BScrOpUpdateStatusIcon:
		e.cmdUpdateStatusIcon(ins, nextPC)
	case constants.BScrOpSetMist:
		e.cmdSetMist(nextPC)
	case constants.BScrOpSetFocusEnergy:
		e.cmdSetFocusEnergy(nextPC)
	case constants.BScrOpTransformDataExecution:
		e.cmdTransformDataExecution(nextPC)
	case constants.BScrOpSetSubstitute:
		e.cmdSetSubstitute(nextPC)
	case constants.BScrOpMimicAttackCopy:
		e.cmdMimicAttackCopy(ins, nextPC)
	case constants.BScrOpSetCalledMove:
		e.cmdSetCalledMove(ins, nextPC)
	case constants.BScrOpDisableLastUsedAttack:
		e.cmdDisableLastUsedAttack(ins, nextPC)
	case constants.BScrOpTrySetEncore:
		e.cmdTrySetEncore(ins, nextPC)
	case constants.BScrOpPainSplitDmgCalc:
		e.cmdPainSplitDmgCalc(ins, nextPC)
	case constants.BScrOpSetTypeToRandomResistance:
		e.cmdSetTypeToRandomResistance(ins, nextPC)
	case constants.BScrOpSetAlwaysHitFlag:
		e.cmdSetAlwaysHitFlag(nextPC)
	case constants.BScrOpCopyMovePermanently:
		e.cmdCopyMovePermanently(ins, nextPC)
	case constants.BScrOpSetTailwind:
		e.cmdSetTailwind(ins, nextPC)
	case constants.BScrOpTrySpitePPReduce:
		e.cmdTrySpitePPReduce(ins, nextPC)
	case constants.BScrOpHealPartyStatus:
		e.cmdHealPartyStatus(nextPC)
	case constants.BScrOpCurseTarget:
		e.cmdCurseTarget(ins, nextPC)
	case constants.BScrOpTrySetSpikes:
		e.cmdTrySetSpikes(ins, nextPC)
	case constants.BScrOpSetVolatile:
		e.cmdSetVolatile(ins, nextPC)
	case constants.BScrOpTrySetPerishSong:
		e.cmdTrySetPerishSong(ins, nextPC)
	case constants.BScrOpSetEmbargo:
		e.cmdSetEmbargo(ins, nextPC)
	case constants.BScrOpPresentDamageCalculation:
		e.cmdPresentDamageCalculation(nextPC)
	case constants.BScrOpSetSafeguard:
		e.cmdSetSafeguard(nextPC)
	case constants.BScrOpTryActivateItem:
		e.cmdTryActivateItem(ins, nextPC)
	case constants.BScrOpHalveHP:
		e.cmdHalveHP(ins, nextPC)
	case constants.BScrOpCopyFoeStats:
		e.cmdCopyFoeStats(nextPC)
	case constants.BScrOpRapidSpinFree:
		e.cmdRapidSpinFree(nextPC)
	case constants.BScrOpRecoverBasedOnSunlight:
		e.cmdRecoverBasedOnSunlight(ins, nextPC)
	case constants.BScrOpSetStickyWeb:
		e.cmdSetStickyWeb(ins, nextPC)
	case constants.BScrOpSetFutureAttack:
		e.cmdSetFutureAttack(ins, nextPC)
	case constants.BScrOpTryDoBeatUp:
		e.cmdTryDoBeatUp(ins, nextPC)
	case constants.BScrOpSetSemiInvulnerableBit:
		e.cmdSetSemiInvulnerableBit(ins, nextPC)
	case constants.BScrOpTryMemento:
		e.cmdTryMemento(ins, nextPC)
	case constants.BScrOpSetForcedTarget:
		e.cmdSetForcedTarget(nextPC)
	case constants.BScrOpCureStatusWithMove:
		e.cmdCureStatusWithMove(ins, nextPC)
	case constants.BScrOpSetTorment:
		e.cmdSetTorment(ins, nextPC)
	case constants.BScrOpSetTaunt:
		e.cmdSetTaunt(ins, nextPC)
	case constants.BScrOpTrySetHelpingHand:
		e.cmdTrySetHelpingHand(ins, nextPC)
	case constants.BScrOpTrySwapItems:
		e.cmdTrySwapItems(ins, nextPC)
	case constants.BScrOpTryCopyAbility:
		e.cmdTryCopyAbility(ins, nextPC)
	case constants.BScrOpTryWish:
		e.cmdTryWish(ins, nextPC)
	case constants.BScrOpSetToxicSpikes:
		e.cmdSetToxicSpikes(ins, nextPC)
	case constants.BScrOpSetGastroAcid:
		e.cmdSetGastroAcid(ins, nextPC)
	case constants.BScrOpSetYawn:
		e.cmdSetYawn(ins, nextPC)
	case constants.BScrOpSetRoom:
		e.cmdSetRoom(ins, nextPC)
	case constants.BScrOpTrySwapAbilities:
		e.cmdTrySwapAbilities(ins, nextPC)
	case constants.BScrOpTryImprison:
		e.cmdTryImprison(ins, nextPC)
	case constants.BScrOpSetStealthRock:
		e.cmdSetStealthRock(ins, nextPC)
	case constants.BScrOpTrySetVolatile:
		e.cmdTrySetVolatile(ins, nextPC)
	case constants.BScrOpTrySetMagicCoat:
		e.cmdTrySetMagicCoat(ins, nextPC)
	case constants.BScrOpTrySetSnatch:
		e.cmdTrySetSnatch(ins, nextPC)
	case constants.BScrOpPickup:
		e.cmdPickup(nextPC)
	case constants.BScrOpSetTypeBasedHalvers:
		e.cmdSetTypeBasedHalvers(ins, nextPC)
	case constants.BScrOpTryRecycleItem:
		e.cmdTryRecycleItem(ins, nextPC)
	case constants.BScrOpSetTypeToEnvironment:
		e.cmdSetTypeToEnvironment(ins, nextPC)
	case constants.BScrOpPursuitDoubles:
		e.cmdPursuitDoubles(ins, nextPC)
	case constants.BScrOpSnatchSetBattlers:
		e.cmdSnatchSetBattlers(nextPC)
	case constants.BScrOpRemoveAttackerStatus1:
		e.cmdRemoveAttackerStatus1(ins, nextPC)
	case constants.BScrOpSetTelekinesis:
		e.cmdSetTelekinesis(ins, nextPC)
	case constants.BScrOpSwapStatStages:
		e.cmdSwapStatStages(ins, nextPC)
	case constants.BScrOpAverageStats:
		e.cmdAverageStats(ins, nextPC)
	case constants.BScrOpSetNonVolatileStatus:
		e.cmdSetNonVolatileStatus(ins, nextPC)
	case constants.BScrOpTryOverwriteAbility:
		e.cmdTryOverwriteAbility(ins, nextPC)

	// --- Funciones nativas callnative BS_* (script_cmds_natives_{a,b}.go) ---
	case constants.BScrOpCallNative:
		e.execNativeCommand(ins, nextPC)

	default:
		// Opcodes reservados BScrOpUnused1..30 -> dummy
		e.setCursorPC(nextPC)
	}
}
