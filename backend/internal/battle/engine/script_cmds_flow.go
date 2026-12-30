// PBH Ref: src/battle_script_commands.c (comandos de control de flujo, saltos, memoria, impresión y eventos)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// --- Control de flujo (goto, call, return, end, end2, end3, endselectionscript) ---

func (e *Engine) cmdGoto(ins state.ScriptInstr) {
	e.jumpToTarget(ins)
}

func (e *Engine) cmdCall(ins state.ScriptInstr, nextPC uint32) {
	e.pushPC(nextPC)
	e.jumpToTarget(ins)
}

func (e *Engine) cmdReturn() {
	e.BattleScriptPop()
}

func (e *Engine) cmdEnd() {
	e.S.CurrentActionFuncID = state.BActionTryFinish
}

func (e *Engine) cmdEnd2() {
	// Si fue invocado vía BattleScriptExecute (RunBattleScriptCommandsPopCallbacksStack), restaurar callback previo;
	// si fue invocado durante una acción de turno, concluir acción (BActionTryFinish).
	if e.S.CallbackStack.Size > 0 {
		e.PopCallback()
		return
	}
	e.S.CurrentActionFuncID = state.BActionTryFinish
}

func (e *Engine) cmdEnd3() {
	e.BattleScriptPop()
	e.PopCallback()
}

func (e *Engine) cmdEndSelectionScript() {
	e.S.Struct.BattlerState[e.S.BattlerAttacker].SelectionScriptFinished = true
}

// --- Mensajes, impresión y eventos visuales (sin render GBA) ---

func (e *Engine) cmdPrintString(ins state.ScriptInstr, nextPC uint32) {
	id := constants.StringID(ins.Args[0])
	if id == 0 {
		id = e.S.Scripting.SavedStringID
	}
	e.setCursorPC(nextPC)
	e.PrepareStringBattle(id, e.S.BattlerAttacker)
	e.S.BattleCommunication[constants.MsgDisplay] = 1
}

func (e *Engine) cmdPrintSelectionString(ins state.ScriptInstr, nextPC uint32) {
	id := constants.StringID(ins.Args[0])
	e.S.EmitEvent(state.BattleEvent{
		Kind:     state.EventString,
		Battler:  e.S.BattlerAttacker,
		StringID: id,
		Buffs:    e.S.TextBuffs,
	})
	e.setCursorPC(nextPC)
	e.S.BattleCommunication[constants.MsgDisplay] = 1
}

func (e *Engine) cmdPrintFromTable(ins state.ScriptInstr, nextPC uint32) {
	idx := e.S.BattleCommunication[constants.MultistringChooser]
	id := state.LookupStringID(ins.TableID, idx, e.S.BattleCfg)
	e.setCursorPC(nextPC)
	e.PrepareStringBattle(id, e.S.BattlerAttacker)
	e.S.BattleCommunication[constants.MsgDisplay] = 1
}

func (e *Engine) cmdPrintSelectionStringFromTable(ins state.ScriptInstr, nextPC uint32) {
	idx := e.S.BattleCommunication[constants.MultistringChooser]
	id := state.LookupStringID(ins.TableID, idx, e.S.BattleCfg)
	e.S.EmitEvent(state.BattleEvent{
		Kind:     state.EventString,
		Battler:  e.S.BattlerAttacker,
		StringID: id,
		Buffs:    e.S.TextBuffs,
	})
	e.setCursorPC(nextPC)
	e.S.BattleCommunication[constants.MsgDisplay] = 1
}

func (e *Engine) cmdPrintAttackString(nextPC uint32) {
	e.PrepareStringBattle(constants.StringIDUsedmove, e.S.BattlerAttacker)
	e.S.BattleCommunication[constants.MsgDisplay] = 1
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCritMessage(nextPC uint32) {
	if e.S.SpecialStatuses[e.S.BattlerTarget].CriticalHit {
		e.PrepareStringBattle(constants.StringIDCriticalhit, e.S.BattlerAttacker)
		e.S.BattleCommunication[constants.MsgDisplay] = 1
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdMultiHitResultMessage(nextPC uint32) {
	if e.S.Scripting.MultihitCount > 0 {
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffNumber, IntValue: int32(e.S.Scripting.MultihitCount)}
		e.PrepareStringBattle(constants.StringIDHitxtimes, e.S.BattlerAttacker)
		e.S.BattleCommunication[constants.MsgDisplay] = 1
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdResultMessage(nextPC uint32) {
	flags := &e.S.Struct.MoveResultFlags[e.S.BattlerTarget]
	var stringID constants.StringID

	if *flags&constants.MoveResultMissed != 0 && *flags&constants.MoveResultDoesntAffectFoe == 0 {
		if e.S.MultiHitCounter > 0 && e.S.MultiHitCounter < e.S.Snap.GetMoveStrikeCount(e.S.CurrentMove) {
			e.S.MultiHitCounter = 0
			*flags &^= constants.MoveResultMissed
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_MultiHitPrintStrings)
			return
		}
		e.S.BattleCommunication[constants.MsgDisplay] = 1
		stringID = constants.StringIDAttackmissed
	} else {
		e.S.BattleCommunication[constants.MsgDisplay] = 1
		switch *flags &^ constants.MoveResultMissed {
		case constants.MoveResultSuperEffective:
			if e.S.MultiHitCounter == 0 {
				stringID = constants.StringIDSupereffective
			}
		case constants.MoveResultNotVeryEffective:
			if e.S.MultiHitCounter == 0 {
				stringID = constants.StringIDNotveryeffective
			}
		case constants.MoveResultOneHitKO:
			stringID = constants.StringIDOnehitko
		case constants.MoveResultFoeEndured:
			stringID = constants.StringIDPkmnenduredhit
		case constants.MoveResultFailed:
			stringID = constants.StringIDButitfailed
		case constants.MoveResultDoesntAffectFoe:
			stringID = constants.StringIDItdoesntaffect
		case constants.MoveResultFoeHungOn:
			e.S.LastUsedItem = e.S.BattleMons[e.S.BattlerTarget].Item
			e.S.PotentialItemEffectTarget = e.S.BattlerTarget
			*flags &^= constants.MoveResultFoeEndured | constants.MoveResultFoeHungOn
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_HangedOnMsg)
			return
		default:
			switch {
			case *flags&constants.MoveResultOneHitKO != 0:
				*flags &^= constants.MoveResultOneHitKO | constants.MoveResultSuperEffective | constants.MoveResultNotVeryEffective
				e.pushPC(nextPC)
				e.setCursorScript(state.Script_BattleScript_OneHitKOMsg)
				return
			case *flags&constants.MoveResultSturdied != 0:
				*flags &^= constants.MoveResultSturdied | constants.MoveResultFoeEndured | constants.MoveResultFoeHungOn
				e.pushPC(nextPC)
				e.setCursorScript(state.Script_BattleScript_SturdiedMsg)
				return
			case *flags&constants.MoveResultFoeEndured != 0:
				*flags &^= constants.MoveResultFoeEndured | constants.MoveResultFoeHungOn
				e.pushPC(nextPC)
				e.setCursorScript(state.Script_BattleScript_EnduredMsg)
				return
			case *flags&constants.MoveResultFoeHungOn != 0:
				e.S.LastUsedItem = e.S.BattleMons[e.S.BattlerTarget].Item
				e.S.PotentialItemEffectTarget = e.S.BattlerTarget
				*flags &^= constants.MoveResultFoeEndured | constants.MoveResultFoeHungOn
				e.pushPC(nextPC)
				e.setCursorScript(state.Script_BattleScript_HangedOnMsg)
				return
			case *flags&constants.MoveResultFailed != 0:
				stringID = constants.StringIDButitfailed
			}
		}
	}

	if stringID != 0 {
		e.PrepareStringBattle(stringID, e.S.BattlerAttacker)
	} else {
		e.S.BattleCommunication[constants.MsgDisplay] = 0
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdVisualEventNoop(ins state.ScriptInstr, nextPC uint32) {
	switch ins.Op {
	case constants.BScrOpAttackAnimation:
		if e.S.HitMarker&(constants.HitMarkerNoAnimations|constants.HitMarkerDisableAnimation) == 0 {
			e.S.EmitEvent(state.BattleEvent{
				Kind:    state.EventMoveAnimation,
				Battler: e.S.BattlerAttacker,
				Target:  e.S.BattlerTarget,
				Move:    e.S.CurrentMove,
			})
			if e.S.World != nil {
				e.S.World.OnBattleMoveTV(e.S.CurrentMove, e.S.BattlerAttacker)
			}
		}
	case constants.BScrOpPlayAnimation:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		e.S.EmitEvent(state.BattleEvent{
			Kind:    state.EventBattleAnimation,
			Battler: b,
			Value:   int32(ins.Args[1]),
		})
		if e.S.World != nil {
			e.S.World.OnBattleAnimTV(uint8(ins.Args[1]), b)
		}
	case constants.BScrOpPlayAnimationVar:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		animID := e.readScriptVarByte(ins.Var1)
		e.S.EmitEvent(state.BattleEvent{
			Kind:    state.EventBattleAnimation,
			Battler: b,
			Value:   int32(animID),
		})
		if e.S.World != nil {
			e.S.World.OnBattleAnimTV(animID, b)
		}
	case constants.BScrOpTrainerSlideIn, constants.BScrOpTrainerSlideOut:
		b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
		e.S.EmitEvent(state.BattleEvent{
			Kind:    state.EventTrainerSlide,
			Battler: b,
		})
	}
	e.setCursorPC(nextPC)
}

// --- Operaciones de arreglos simbólicos ---

func (e *Engine) cmdCopyArray(ins state.ScriptInstr, nextPC uint32) {
	size := uint8(ins.Args[0])
	switch size {
	case 2:
		e.writeScriptVarHalfword(ins.Var1, e.readScriptVarHalfword(ins.Var2))
	case 4:
		e.writeScriptVarWord(ins.Var1, e.readScriptVarWord(ins.Var2))
	default:
		e.writeScriptVarByte(ins.Var1, e.readScriptVarByte(ins.Var2))
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCopyArrayWithIndex(ins state.ScriptInstr, nextPC uint32) {
	idx := e.readScriptVarByte(ins.Var3)
	val := e.readScriptVarIndexedByte(ins.Var2, idx)
	e.writeScriptVarByte(ins.Var1, val)
	e.setCursorPC(nextPC)
}

// --- Saltos condicionales ---

func (e *Engine) cmdJumpIfByte(ins state.ScriptInstr, nextPC uint32) {
	cmp := constants.CompareOp(ins.Args[0])
	val := uint32(uint8(ins.Args[1]))
	cur := uint32(e.readScriptVarByte(ins.Var1))
	if compareScriptValues(cmp, cur, val) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfHalfword(ins state.ScriptInstr, nextPC uint32) {
	cmp := constants.CompareOp(ins.Args[0])
	val := uint32(uint16(ins.Args[1]))
	cur := uint32(e.readScriptVarHalfword(ins.Var1))
	if compareScriptValues(cmp, cur, val) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfWord(ins state.ScriptInstr, nextPC uint32) {
	cmp := constants.CompareOp(ins.Args[0])
	val := uint32(ins.Args[1])
	cur := e.readScriptVarWord(ins.Var1)
	if compareScriptValues(cmp, cur, val) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) compareVarArrays(v1, v2 state.ScriptVarID, size uint8) bool {
	switch size {
	case 2:
		return e.readScriptVarHalfword(v1) == e.readScriptVarHalfword(v2)
	case 4:
		return e.readScriptVarWord(v1) == e.readScriptVarWord(v2)
	default:
		return e.readScriptVarByte(v1) == e.readScriptVarByte(v2)
	}
}

func (e *Engine) cmdJumpIfArrayEqual(ins state.ScriptInstr, nextPC uint32) {
	if e.compareVarArrays(ins.Var1, ins.Var2, uint8(ins.Args[0])) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfArrayNotEqual(ins state.ScriptInstr, nextPC uint32) {
	if !e.compareVarArrays(ins.Var1, ins.Var2, uint8(ins.Args[0])) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfStatus(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	flags := constants.Status1(ins.Args[1])
	if e.S.BattleMons[b].Status1&flags != 0 && e.S.IsBattlerAlive(b) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfVolatile(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	vol := constants.Volatile(ins.Args[1])
	if e.GetBattlerVolatile(b, vol) != 0 && e.S.IsBattlerAlive(b) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfAbility(ins state.ScriptInstr, nextPC uint32) {
	selector := constants.BattleScriptBattler(ins.Args[0])
	ability := constants.Ability(ins.Args[1])
	var b constants.BattlerID
	hasAbility := false

	switch selector {
	case constants.BSAttackerSide:
		if found := e.IsAbilityOnSide(e.S.BattlerAttacker, ability); found != 0 {
			b = constants.BattlerID(found - 1)
			hasAbility = true
		}
	case constants.BSTargetSide:
		if found := e.IsAbilityOnSide(e.S.BattlerTarget, ability); found != 0 {
			b = constants.BattlerID(found - 1)
			hasAbility = true
		}
	default:
		b = e.GetBattlerForBattleScript(uint8(selector))
		if e.GetBattlerAbility(b) == ability {
			hasAbility = true
		}
	}

	if hasAbility {
		e.S.LastUsedAbility = ability
		e.S.RecordAbilityBattle(b, ability)
		e.S.BattlerAbility = b
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfAbilityPresent(ins state.ScriptInstr, nextPC uint32) {
	ability := constants.Ability(ins.Args[0])
	if found := e.IsAbilityOnField(ability); found != 0 {
		e.S.BattlerAbility = constants.BattlerID(found - 1)
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfSideAffecting(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	flags := constants.SideStatus(ins.Args[1])
	if e.S.SideStatuses[e.S.GetBattlerSide(b)]&flags != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfStat(ins state.ScriptInstr, nextPC uint32, ignoreContrary bool) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	cmp := constants.CompareOp(ins.Args[1])
	statID := constants.Stat(ins.Args[2])
	val := uint8(ins.Args[3])
	ab := constants.AbilityNone
	if !ignoreContrary {
		ab = e.GetBattlerAbility(b)
	}
	if e.CompareStat(b, statID, val, cmp, ab) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpBasedOnType(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	t := constants.Type(ins.Args[1])
	jumpIfType := ins.Args[2] != 0
	hasType := e.HasAnyType(b, false, t)
	if (jumpIfType && hasType) || (!jumpIfType && !hasType) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfSemiInvulnerable(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	st := constants.SemiInvulnerableState(ins.Args[1])
	if e.S.BattleMons[b].Volatiles.SemiInvulnerable == st {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfCantSwitch(ins state.ScriptInstr, nextPC uint32) {
	raw := uint8(ins.Args[0])
	ignoreEscape := raw&constants.SwitchIgnoreEscapePrevention != 0
	b := e.GetBattlerForBattleScript(raw &^ constants.SwitchIgnoreEscapePrevention)

	if !ignoreEscape {
		if !e.CanBattlerEscape(b) && e.GetBattlerHoldEffect(b) != constants.HoldEffectShedShell {
			e.jumpToTarget(ins)
			return
		}
		if e.GetBattlerHoldEffect(b) != constants.HoldEffectShedShell && e.IsAbilityPreventingEscape(b) != 0 {
			e.jumpToTarget(ins)
			return
		}
	}

	// Verificar si existe al menos un Pokémon vivo en reserva para cambiar
	party := e.S.GetBattlerParty(b)
	if party == nil {
		e.jumpToTarget(ins)
		return
	}
	first, last := e.S.GetSidePartyIndexes(b)
	active1 := e.S.BattlerPartyIndexes[b]
	active2 := uint16(constants.PartySize)
	if e.S.IsDoubleBattle() && e.S.IsBattlerAlive(constants.BattlePartner(b)) {
		active2 = e.S.BattlerPartyIndexes[constants.BattlePartner(b)]
	}
	canSwitch := false
	for i := first; i < last; i++ {
		if uint16(i) == active1 || uint16(i) == active2 {
			continue
		}
		mon := &party[i]
		if mon.Box.EffectiveSpecies() != constants.SpeciesNone && !mon.Box.IsEgg && mon.HP > 0 {
			canSwitch = true
			break
		}
	}
	if !canSwitch {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfPlayerRan(ins state.ScriptInstr, nextPC uint32) {
	if e.S.BattleOutcome == constants.BOutcomeRan {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfNextTargetValid(ins state.ScriptInstr, nextPC uint32) {
	moveTarget := e.GetBattlerMoveTargetType(e.S.BattlerAttacker, e.S.CurrentMove)
	if e.S.IsSpreadMove(moveTarget) {
		e.S.Struct.BattlerState[e.S.BattlerAttacker].TargetsDone[e.S.BattlerTarget] = 1
		next := e.GetNextTarget(moveTarget, true)
		if uint8(next) < e.S.BattlersCount {
			e.S.BattlerTarget = next
			e.jumpToTarget(ins)
			return
		}
	}
	e.setCursorPC(nextPC)
}

// GetNextTarget busca el siguiente objetivo válido no procesado en un ataque multiobjetivo (PBH: GetNextTarget en src/battle_util.c:9484-9498).
func (e *Engine) GetNextTarget(moveTarget constants.MoveTarget, excludeCurrent bool) constants.BattlerID {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if b == e.S.BattlerAttacker || !e.S.IsBattlerAlive(b) {
			continue
		}
		if !(excludeCurrent && b == e.S.BattlerTarget) &&
			e.S.Struct.BattlerState[e.S.BattlerAttacker].TargetsDone[b] == 0 &&
			(!e.S.IsBattlerAlly(b, e.S.BattlerAttacker) || moveTarget == constants.TargetFoesAndAlly) {
			return b
		}
	}
	return constants.MaxBattlersCount
}

func (e *Engine) cmdJumpIfUproarWakes(ins state.ScriptInstr, nextPC uint32) {
	if e.UproarWakeUpCheck(e.S.BattlerTarget) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfConfusedAndStatMaxed(ins state.ScriptInstr, nextPC uint32) {
	statID := constants.Stat(ins.Args[0])
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.ConfusionTurns > 0 &&
		!e.CompareStat(def, statID, constants.MaxStatStage, constants.CmpLessThan, e.GetBattlerAbility(def)) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfNoPursuitSwitchDmg(ins state.ScriptInstr, nextPC uint32) {
	if !e.IsPursuitTargetSet() {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfHasNoHP(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if !e.S.IsBattlerAlive(b) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfSubstituteBlocks(ins state.ScriptInstr, nextPC uint32) {
	if e.DoesSubstituteBlockMove(e.S.BattlerAttacker, e.S.BattlerTarget, e.S.CurrentMove) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpIfCaptivateAffected(ins state.ScriptInstr, nextPC uint32) {
	if !e.AreBattlersOfOppositeGender(e.S.BattlerAttacker, e.S.BattlerTarget) ||
		e.GetBattlerAbility(e.S.BattlerTarget) == constants.AbilityOblivious {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdJumpToCalledMove(ins state.ScriptInstr, nextPC uint32) {
	shouldSetTarget := ins.Args[0] != 0
	e.S.CurrentMove = e.S.CalledMove
	e.SetTypeBeforeUsingMove(e.S.CurrentMove, e.S.BattlerAttacker)
	if shouldSetTarget {
		e.S.BattlerTarget = e.GetBattleMoveTarget(e.S.CurrentMove, constants.TargetNone)
	}
	e.S.Struct.EventState.AtkCanceler = 0
	e.setCursorScript(e.GetMoveBattleScript(e.S.CurrentMove))
}
