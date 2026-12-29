// PBH Ref: src/battle_move_resolution.c, include/battle_move_resolution.h
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// IsDazzlingAbility indica si la habilidad bloquea movimientos con prioridad positiva (PBH: IsDazzlingAbility).
func IsDazzlingAbility(ab constants.Ability) bool {
	return ab == constants.AbilityDazzling || ab == constants.AbilityQueenlyMajesty || ab == constants.AbilityArmorTail
}

// DoAttackCanceler ejecuta las 45 etapas exactas de validación previa al ataque en orden estricto PBH
// (PBH: DoAttackCanceler y sMoveSuccessOrderCancelers en src/battle_move_resolution.c:1974-2046).
func (e *Engine) DoAttackCanceler() constants.CancelerResult {
	result := constants.CancelerResultSuccess
	ctx := state.BattleContext{
		BattlerAtk:    e.S.BattlerAttacker,
		BattlerDef:    e.S.BattlerTarget,
		Move:          e.S.CurrentMove,
		ChosenMove:    e.S.ChosenMove,
		AbilityAtk:    e.GetBattlerAbility(e.S.BattlerAttacker),
		HoldEffectAtk: e.GetBattlerHoldEffect(e.S.BattlerAttacker),
	}

	for e.S.Struct.EventState.AtkCanceler < constants.CancelerEnd && result == constants.CancelerResultSuccess {
		result = e.dispatchAttackCanceler(e.S.Struct.EventState.AtkCanceler, &ctx)
		if result != constants.CancelerResultPause {
			e.S.Struct.EventState.AtkCanceler++
		}
	}

	if result == constants.CancelerResultFailure {
		e.S.Struct.UnableToUseMove = true
	}
	return result
}

func (e *Engine) dispatchAttackCanceler(st constants.CancelerState, ctx *state.BattleContext) constants.CancelerResult {
	switch st {
	case constants.CancelerStanceChange1:
		return e.cancelerStanceChange(ctx)
	case constants.CancelerClearFlags:
		return e.cancelerClearFlags(ctx)
	case constants.CancelerSkyDrop:
		return e.cancelerSkyDrop(ctx)
	case constants.CancelerRecharge:
		return e.cancelerRecharge(ctx)
	case constants.CancelerChillyReception:
		return e.cancelerChillyReception(ctx)
	case constants.CancelerAsleepOrFrozen:
		return e.cancelerAsleepOrFrozen(ctx)
	case constants.CancelerPowerPoints:
		return e.cancelerPowerPoints(ctx)
	case constants.CancelerObedience:
		return constants.CancelerResultSuccess
	case constants.CancelerTruant:
		return e.cancelerTruant(ctx)
	case constants.CancelerFocusGen5:
		if e.S.BattleCfg.FocusPunchFailure >= constants.Gen5 {
			return e.cancelerFocus(ctx)
		}
		return constants.CancelerResultSuccess
	case constants.CancelerFlinch:
		return e.cancelerFlinch(ctx)
	case constants.CancelerDisabled:
		return e.cancelerDisabled(ctx)
	case constants.CancelerVolatileBlocked:
		return e.cancelerVolatileBlocked(ctx)
	case constants.CancelerTaunted:
		return e.cancelerTaunted(ctx)
	case constants.CancelerImprisoned:
		return e.cancelerImprisoned(ctx)
	case constants.CancelerConfused:
		return e.cancelerConfused(ctx)
	case constants.CancelerGhost:
		return e.cancelerGhost(ctx)
	case constants.CancelerParalyzed:
		return e.cancelerParalyzed(ctx)
	case constants.CancelerInfatuation:
		return e.cancelerInfatuation(ctx)
	case constants.CancelerZMoves:
		return e.cancelerZMoves(ctx)
	case constants.CancelerChoiceLock:
		return e.cancelerChoiceLock(ctx)
	case constants.CancelerCallSubmove:
		return constants.CancelerResultSuccess
	case constants.CancelerThaw:
		return e.cancelerThaw(ctx)
	case constants.CancelerStanceChange2:
		return e.cancelerStanceChange(ctx)
	case constants.CancelerAttackString:
		return e.cancelerAttackString(ctx)
	case constants.CancelerSetTargets:
		return e.cancelerSetTargets(ctx)
	case constants.CancelerPPDeduction:
		return e.cancelerPPDeduction(ctx)
	case constants.CancelerMoveSpecificMessage:
		return constants.CancelerResultSuccess
	case constants.CancelerSkyBattle:
		return e.cancelerSkyBattle(ctx)
	case constants.CancelerWeatherPrimal:
		return e.cancelerWeatherPrimal(ctx)
	case constants.CancelerFocusPreGen5:
		if e.S.BattleCfg.FocusPunchFailure < constants.Gen5 {
			return e.cancelerFocus(ctx)
		}
		return constants.CancelerResultSuccess
	case constants.CancelerBide:
		return e.cancelerBide(ctx)
	case constants.CancelerMoveFailure:
		return e.cancelerMoveFailure(ctx)
	case constants.CancelerMoveEffectFailureTarget:
		return e.cancelerMoveEffectFailureTarget(ctx)
	case constants.CancelerPowderStatus:
		return e.cancelerPowderStatus(ctx)
	case constants.CancelerPriorityBlock:
		return e.cancelerPriorityBlock(ctx)
	case constants.CancelerProtean:
		return e.cancelerProtean(ctx)
	case constants.CancelerExplodingDamp:
		return e.cancelerExplodingDamp(ctx)
	case constants.CancelerExplosion:
		return constants.CancelerResultSuccess
	case constants.CancelerCharging:
		return constants.CancelerResultSuccess
	case constants.CancelerNoTarget:
		return e.cancelerNoTarget(ctx)
	case constants.CancelerTookAttack:
		return constants.CancelerResultSuccess
	case constants.CancelerTargetFailure:
		return e.cancelerTargetFailure(ctx)
	case constants.CancelerNotFullyProtected:
		return e.cancelerNotFullyProtected(ctx)
	case constants.CancelerMultihitMoves:
		return e.cancelerMultihitMoves(ctx)
	default:
		return constants.CancelerResultSuccess
	}
}

func (e *Engine) cancelerClearFlags(ctx *state.BattleContext) constants.CancelerResult {
	e.S.Struct.UnableToUseMove = false
	e.S.Struct.DoneDoublesSpreadHit = false
	e.S.Struct.CalculatedDamageDone = false
	e.S.Struct.CalculatedSpreadMoveAccuracy = false
	e.S.Struct.EventState.AtkCancelerBattler = 0
	e.S.Struct.MoldBreakerActive = e.IsMoldBreakerTypeAbility(ctx.BattlerAtk, ctx.AbilityAtk)
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerStanceChange(ctx *state.BattleContext) constants.CancelerResult {
	if ctx.AbilityAtk == constants.AbilityStanceChange && e.TryBattleFormChange(ctx.BattlerAtk, constants.FormChangeBattleBeforeMove, ctx.AbilityAtk) {
		e.S.Scripting.Battler = ctx.BattlerAtk
		e.S.BattlerAbility = ctx.BattlerAtk
		e.S.LastUsedAbility = ctx.AbilityAtk
		e.BattleScriptCall(state.Script_BattleScript_BattlerFormChange)
		return constants.CancelerResultBreak
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerSkyDrop(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Volatiles.SemiInvulnerable == constants.StateSkyDrop {
		e.setCursorScript(state.Script_BattleScript_MoveEnd)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerRecharge(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Volatiles.RechargeTimer > 0 {
		e.S.BattleMons[ctx.BattlerAtk].Volatiles.RechargeTimer = 0
		e.S.LockedMoves[ctx.BattlerAtk] = constants.MoveNone
		e.setCursorScript(state.Script_BattleScript_MoveUsedMustRecharge)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerChillyReception(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.Snap.GetMoveEffect(ctx.Move) == constants.EffectWeatherAndSwitch {
		e.BattleScriptCall(state.Script_BattleScript_ChillyReceptionMessage)
		return constants.CancelerResultBreak
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerAsleepOrFrozen(ctx *state.BattleContext) constants.CancelerResult {
	atk := ctx.BattlerAtk
	bm := &e.S.BattleMons[atk]
	if bm.Status1&constants.Status1Sleep != 0 {
		if e.UproarWakeUpCheck(atk) {
			bm.Status1 &^= constants.Status1Sleep
			bm.Volatiles.Nightmare = false
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgWokeUpUproar)
			e.BattleScriptCall(state.Script_BattleScript_MoveUsedWokeUp)
			return constants.CancelerResultBreak
		}
		var dec constants.Status1 = 1
		if ctx.AbilityAtk == constants.AbilityEarlyBird {
			dec = 2
		}
		if (bm.Status1 & constants.Status1Sleep) <= dec {
			bm.Status1 &^= constants.Status1Sleep
			bm.Volatiles.Nightmare = false
			e.tryDeactivateSleepClause(e.S.GetBattlerSide(atk), e.S.BattlerPartyIndexes[atk])
			e.S.BattleCommunication[constants.MultistringChooser] = 0
			e.BattleScriptCall(state.Script_BattleScript_MoveUsedWokeUp)
			return constants.CancelerResultBreak
		}
		bm.Status1 -= dec
		if mon := e.S.GetBattlerMon(atk); mon != nil {
			mon.Status = bm.Status1
		}
		eff := e.S.Snap.GetMoveEffect(ctx.Move)
		if eff == constants.EffectSnore || eff == constants.EffectSleepTalk {
			e.BattleScriptCall(state.Script_BattleScript_BeforeSnoreMessage)
			return constants.CancelerResultBreak
		}
		e.setCursorScript(state.Script_BattleScript_MoveUsedIsAsleep)
		return constants.CancelerResultFailure
	}
	if bm.Status1&constants.Status1Freeze != 0 {
		if e.S.Snap.MoveThawsUser(ctx.Move) {
			return constants.CancelerResultSuccess
		}
		if e.S.RNG.RandomUniform(rng.RNGFrozen, 0, 4) != 0 {
			e.setCursorScript(state.Script_BattleScript_MoveUsedIsFrozen)
			return constants.CancelerResultFailure
		}
		bm.Status1 &^= constants.Status1Freeze
		if mon := e.S.GetBattlerMon(atk); mon != nil {
			mon.Status = bm.Status1
		}
		e.BattleScriptCall(state.Script_BattleScript_BattlerDefrosted)
		return constants.CancelerResultBreak
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerPowerPoints(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.CurrMovePos < constants.MaxMonMoves && ctx.Move != constants.MoveStruggle &&
		e.S.BattleMons[ctx.BattlerAtk].Moves[e.S.CurrMovePos] == ctx.Move &&
		e.S.BattleMons[ctx.BattlerAtk].PP[e.S.CurrMovePos] == 0 {
		e.setCursorScript(state.Script_BattleScript_NoPPForMove)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerTruant(ctx *state.BattleContext) constants.CancelerResult {
	if ctx.AbilityAtk == constants.AbilityTruant && e.S.BattleMons[ctx.BattlerAtk].Volatiles.TruantCounter {
		e.S.BattlerAbility = ctx.BattlerAtk
		e.S.LastUsedAbility = constants.AbilityTruant
		e.S.RecordAbilityBattle(ctx.BattlerAtk, constants.AbilityTruant)
		e.setCursorScript(state.Script_BattleScript_TruantLoafingAround)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerFocus(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.Snap.GetMoveEffect(ctx.Move) == constants.EffectFocusPunch && e.S.IsBattlerTurnDamaged(ctx.BattlerAtk) {
		e.setCursorScript(state.Script_BattleScript_FocusPunchLostFocus)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerFlinch(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Volatiles.Flinched {
		e.S.BattleMons[ctx.BattlerAtk].Volatiles.Flinched = false
		e.setCursorScript(state.Script_BattleScript_MoveUsedFlinched)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerDisabled(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Volatiles.DisabledMove != constants.MoveNone &&
		e.S.BattleMons[ctx.BattlerAtk].Volatiles.DisabledMove == ctx.Move {
		e.setCursorScript(state.Script_BattleScript_MoveUsedIsDisabled)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerVolatileBlocked(ctx *state.BattleContext) constants.CancelerResult {
	vol := &e.S.BattleMons[ctx.BattlerAtk].Volatiles
	if vol.HealBlock && e.S.Snap != nil && e.S.Snap.Moves[ctx.Move].HealingMove {
		e.setCursorScript(state.Script_BattleScript_MoveUsedHealBlockPrevents)
		return constants.CancelerResultFailure
	}
	if e.S.FieldStatuses&constants.StatusFieldGravity != 0 && e.S.Snap != nil && e.S.Snap.Moves[ctx.Move].GravityBanned {
		e.setCursorScript(state.Script_BattleScript_MoveUsedGravityPrevents)
		return constants.CancelerResultFailure
	}
	if vol.ThroatChopTimer > 0 && e.S.Snap.IsSoundMove(ctx.Move) {
		e.setCursorScript(state.Script_BattleScript_MoveUsedIsThroatChopPrevented)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerTaunted(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Volatiles.TauntTimer > 0 && e.IsBattleMoveStatus(ctx.Move) {
		e.setCursorScript(state.Script_BattleScript_MoveUsedIsTaunted)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerImprisoned(ctx *state.BattleContext) constants.CancelerResult {
	if e.GetImprisonedMovesCount(ctx.BattlerAtk, ctx.Move) != 0 {
		e.setCursorScript(state.Script_BattleScript_MoveUsedIsImprisoned)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerConfused(ctx *state.BattleContext) constants.CancelerResult {
	atk := ctx.BattlerAtk
	vol := &e.S.BattleMons[atk].Volatiles
	if vol.ConfusionTurns == 0 && !vol.InfiniteConfusion {
		return constants.CancelerResultSuccess
	}
	if !vol.InfiniteConfusion {
		vol.ConfusionTurns--
		if vol.ConfusionTurns == 0 {
			e.BattleScriptCall(state.Script_BattleScript_MoveUsedIsConfusedNoMore)
			return constants.CancelerResultBreak
		}
	}
	chance := 50
	if e.S.BattleCfg.ConfusionSelfDmgChance >= constants.Gen7 {
		chance = 33
	}
	if e.S.RNG.RandomPercentage(rng.RNGConfusion, chance) {
		e.S.BattleCommunication[constants.MultistringChooser] = 1
		e.setCursorScript(state.Script_BattleScript_MoveUsedIsConfused)
		return constants.CancelerResultFailure
	}
	e.S.BattleCommunication[constants.MultistringChooser] = 0
	e.BattleScriptCall(state.Script_BattleScript_MoveUsedIsConfused)
	return constants.CancelerResultBreak
}

func (e *Engine) cancelerGhost(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.IsGhostBattleWithoutScope() {
		if e.S.IsOnPlayerSide(ctx.BattlerAtk) {
			e.setCursorScript(state.Script_BattleScript_TooScaredToMove)
		} else {
			e.setCursorScript(state.Script_BattleScript_GhostGetOutGetOut)
		}
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerParalyzed(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Status1&constants.Status1Paralysis != 0 &&
		!(e.S.BattleCfg.MagicGuard >= constants.Gen4 && ctx.AbilityAtk == constants.AbilityMagicGuard) &&
		e.S.RNG.RandomUniform(rng.RNGParalysis, 0, 3) == 0 {
		e.setCursorScript(state.Script_BattleScript_MoveUsedIsParalyzed)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerInfatuation(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Volatiles.Infatuation != 0 {
		if e.S.RNG.RandomUniform(rng.RNGInfatuation, 0, 1) == 0 {
			e.setCursorScript(state.Script_BattleScript_MoveUsedIsInLove)
			return constants.CancelerResultFailure
		}
		e.BattleScriptCall(state.Script_BattleScript_MoveUsedIsInLove)
		return constants.CancelerResultBreak
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerZMoves(ctx *state.BattleContext) constants.CancelerResult {
	if e.GetActiveGimmick(ctx.BattlerAtk) == state.GimmickZMove && !e.HasTrainerUsedGimmick(ctx.BattlerAtk, state.GimmickZMove) {
		e.SetGimmickAsActivated(ctx.BattlerAtk, state.GimmickZMove)
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerChoiceLock(ctx *state.BattleContext) constants.CancelerResult {
	atk := ctx.BattlerAtk
	if (ctx.HoldEffectAtk == constants.HoldEffectChoiceBand || ctx.HoldEffectAtk == constants.HoldEffectChoiceScarf ||
		ctx.HoldEffectAtk == constants.HoldEffectChoiceSpecs || ctx.AbilityAtk == constants.AbilityGorillaTactics) &&
		e.GetActiveGimmick(atk) != state.GimmickDynamax {
		if e.S.Struct.ChoicedMove[atk] == constants.MoveNone {
			e.S.Struct.ChoicedMove[atk] = ctx.Move
		}
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerThaw(ctx *state.BattleContext) constants.CancelerResult {
	atk := ctx.BattlerAtk
	if e.S.BattleMons[atk].Status1&constants.Status1Freeze != 0 && e.S.Snap.MoveThawsUser(ctx.Move) {
		e.S.BattleMons[atk].Status1 &^= constants.Status1Freeze
		if mon := e.S.GetBattlerMon(atk); mon != nil {
			mon.Status = e.S.BattleMons[atk].Status1
		}
		e.BattleScriptCall(state.Script_BattleScript_BattlerDefrosted)
		return constants.CancelerResultBreak
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerAttackString(ctx *state.BattleContext) constants.CancelerResult {
	e.PrepareStringBattle(constants.StringIDUsedmove, ctx.BattlerAtk)
	e.S.BattleCommunication[constants.MsgDisplay] = 1
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerSetTargets(ctx *state.BattleContext) constants.CancelerResult {
	mt := e.GetBattlerMoveTargetType(ctx.BattlerAtk, ctx.Move)
	if mt == constants.TargetUser {
		e.S.BattlerTarget = ctx.BattlerAtk
		ctx.BattlerDef = ctx.BattlerAtk
	} else if !e.S.IsBattlerAlive(e.S.BattlerTarget) && mt != constants.TargetOpponentsField && mt != constants.TargetField {
		e.S.BattlerTarget = e.GetBattleMoveTarget(ctx.Move, mt)
		ctx.BattlerDef = e.S.BattlerTarget
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerPPDeduction(ctx *state.BattleContext) constants.CancelerResult {
	atk := ctx.BattlerAtk
	if !e.S.Struct.EffectsBeforeUsingMoveDone && e.S.CurrMovePos < constants.MaxMonMoves &&
		ctx.Move != constants.MoveStruggle && e.S.BattleMons[atk].PP[e.S.CurrMovePos] > 0 {
		deduct := uint8(1)
		if !e.S.IsBattlerAlly(atk, e.S.BattlerTarget) && e.GetBattlerAbility(e.S.BattlerTarget) == constants.AbilityPressure {
			deduct = 2
		}
		if e.S.BattleMons[atk].PP[e.S.CurrMovePos] < deduct {
			e.S.BattleMons[atk].PP[e.S.CurrMovePos] = 0
		} else {
			e.S.BattleMons[atk].PP[e.S.CurrMovePos] -= deduct
		}
		if mon := e.S.GetBattlerMon(atk); mon != nil && e.S.MoveIsPermanent(atk, e.S.CurrMovePos) {
			mon.Box.PP[e.S.CurrMovePos] = e.S.BattleMons[atk].PP[e.S.CurrMovePos]
		}
		e.S.Struct.EffectsBeforeUsingMoveDone = true
	}
	e.S.LastMoves[atk] = ctx.Move
	e.S.LastUsedMove = ctx.Move
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerSkyBattle(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.Struct.IsSkyBattle && e.S.Snap != nil && e.S.Snap.Moves[ctx.Move].SkyBattleBanned {
		e.setCursorScript(state.Script_BattleScript_ButItFailed)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerWeatherPrimal(ctx *state.BattleContext) constants.CancelerResult {
	if !e.HasWeatherEffect() || e.IsBattleMoveStatus(ctx.Move) {
		return constants.CancelerResultSuccess
	}
	mt := e.GetBattleMoveType(ctx.Move)
	if e.S.BattleWeather&constants.BWeatherRainPrimal != 0 && mt == constants.TypeFire {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgPrimalWeatherFizzledByRain)
		e.setCursorScript(state.Script_BattleScript_BlockedByPrimalWeather)
		return constants.CancelerResultFailure
	}
	if e.S.BattleWeather&constants.BWeatherSunPrimal != 0 && mt == constants.TypeWater {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgPrimalWeatherEvaporatedInSun)
		e.setCursorScript(state.Script_BattleScript_BlockedByPrimalWeather)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerBide(ctx *state.BattleContext) constants.CancelerResult {
	atk := ctx.BattlerAtk
	if e.S.BattleMons[atk].Volatiles.BideTurns > 0 {
		e.S.BattleMons[atk].Volatiles.BideTurns--
		if e.S.BattleMons[atk].Volatiles.BideTurns == 0 {
			e.S.BattleMons[atk].Volatiles.MultipleTurns = false
			e.setCursorScript(state.Script_BattleScript_BideAttack)
			return constants.CancelerResultBreak
		}
		e.setCursorScript(state.Script_BattleScript_BideStoringEnergy)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerMoveFailure(ctx *state.BattleContext) constants.CancelerResult {
	eff := e.S.Snap.GetMoveEffect(ctx.Move)
	if eff == constants.EffectFirstTurnOnly && e.S.Struct.BattlerState[ctx.BattlerAtk].IsFirstTurn == 0 {
		e.setCursorScript(state.Script_BattleScript_ButItFailed)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerMoveEffectFailureTarget(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.Snap.GetMoveEffect(ctx.Move) == constants.EffectSuckerPunch {
		def := ctx.BattlerDef
		if e.HasBattlerActedThisTurn(def) || e.S.ChosenActionByBattler[def] != state.BActionUseMove ||
			e.IsBattleMoveStatus(e.S.ChosenMoveByBattler[def]) {
			e.setCursorScript(state.Script_BattleScript_ButItFailed)
			return constants.CancelerResultFailure
		}
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerPowderStatus(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.BattleMons[ctx.BattlerAtk].Volatiles.Powder && e.GetBattleMoveType(ctx.Move) == constants.TypeFire {
		if !(e.S.BattleCfg.PowderStatusHeavyRain >= constants.Gen7 && e.S.BattleWeather&constants.BWeatherRainPrimal != 0) {
			if !e.IsAbilityAndRecord(ctx.BattlerAtk, ctx.AbilityAtk, constants.AbilityMagicGuard) {
				e.S.SetPassiveDamageAmount(ctx.BattlerAtk, int32(e.GetNonDynamaxMaxHP(ctx.BattlerAtk)/4))
			}
			e.setCursorScript(state.Script_BattleScript_MoveUsedPowder)
			return constants.CancelerResultFailure
		}
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerPriorityBlock(ctx *state.BattleContext) constants.CancelerResult {
	prio := e.GetChosenMovePriority(ctx.BattlerAtk, ctx.AbilityAtk)
	mt := e.GetBattlerMoveTargetType(ctx.BattlerAtk, ctx.Move)
	if prio <= 0 || mt == constants.TargetField || mt == constants.TargetOpponentsField || mt == constants.TargetUser {
		return constants.CancelerResultSuccess
	}
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if !e.S.IsBattlerAlive(b) || e.S.IsBattlerAlly(ctx.BattlerAtk, b) {
			continue
		}
		ab := e.GetBattlerAbility(b)
		if IsDazzlingAbility(ab) {
			e.S.LastUsedAbility = ab
			e.S.RecordAbilityBattle(b, ab)
			e.S.Scripting.Battler = b
			e.S.BattlerAbility = b
			e.setCursorScript(state.Script_BattleScript_DazzlingProtected)
			return constants.CancelerResultFailure
		}
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerProtean(ctx *state.BattleContext) constants.CancelerResult {
	if (ctx.AbilityAtk == constants.AbilityProtean || ctx.AbilityAtk == constants.AbilityLibero) &&
		!(e.S.BattleCfg.ProteanLibero >= constants.Gen9 && e.S.BattleMons[ctx.BattlerAtk].Volatiles.UsedProteanLibero) &&
		e.GetActiveGimmick(ctx.BattlerAtk) != state.GimmickTera {
		mt := e.GetBattleMoveType(ctx.Move)
		types := e.GetBattlerTypes(ctx.BattlerAtk, false)
		if mt != constants.TypeMystery && mt != constants.TypeNone && !(types[0] == mt && types[1] == mt) {
			if e.S.BattleCfg.ProteanLibero >= constants.Gen9 {
				e.S.BattleMons[ctx.BattlerAtk].Volatiles.UsedProteanLibero = true
			}
			e.S.BattleMons[ctx.BattlerAtk].SetType(mt)
			e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffType, TypeID: mt}
			e.S.BattlerAbility = ctx.BattlerAtk
			e.S.LastUsedAbility = ctx.AbilityAtk
			e.S.RecordAbilityBattle(ctx.BattlerAtk, ctx.AbilityAtk)
			e.BattleScriptCall(state.Script_BattleScript_ProteanActivates)
			return constants.CancelerResultBreak
		}
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerExplodingDamp(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.Snap.IsMoveDampBanned(ctx.Move) {
		if damp := e.IsAbilityOnField(constants.AbilityDamp); damp != 0 {
			e.S.BattlerAbility = constants.BattlerID(damp - 1)
			e.S.LastUsedAbility = constants.AbilityDamp
			e.S.RecordAbilityBattle(e.S.BattlerAbility, constants.AbilityDamp)
			e.setCursorScript(state.Script_BattleScript_DampStopsExplosion)
			return constants.CancelerResultFailure
		}
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerNoTarget(ctx *state.BattleContext) constants.CancelerResult {
	mt := e.GetBattlerMoveTargetType(ctx.BattlerAtk, ctx.Move)
	if mt != constants.TargetUser && mt != constants.TargetField && mt != constants.TargetOpponentsField &&
		mt != constants.TargetUserOrAlly && mt != constants.TargetUserAndAlly &&
		!e.S.IsBattlerAlive(e.S.BattlerTarget) {
		e.setCursorScript(state.Script_BattleScript_ButItFailed)
		return constants.CancelerResultFailure
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) isBattlerProtected(ctx *state.BattleContext) bool {
	if e.S.Snap != nil && e.S.Snap.MoveIgnoresProtect(ctx.Move) {
		return false
	}
	pm := model.ProtectMethod(e.S.ProtectStructs[ctx.BattlerDef].Protected)
	if pm == model.ProtectNone {
		return false
	}
	if pm == model.ProtectNormal || pm == model.ProtectSpikyShield || pm == model.ProtectBanefulBunker ||
		pm == model.ProtectMaxGuard || pm == model.ProtectBurningBulwark {
		return true
	}
	if (pm == model.ProtectKingsShield || pm == model.ProtectObstruct || pm == model.ProtectSilkTrap) &&
		!e.IsBattleMoveStatus(ctx.Move) {
		return true
	}
	return false
}

func (e *Engine) canMoveBeBlockedByTarget(ctx *state.BattleContext, movePriority int32) bool {
	// Psychic Terrain blocks priority moves against grounded targets
	if movePriority > 0 &&
		e.IsPsychicTerrainAffected(ctx.BattlerDef, ctx.AbilityDef, ctx.HoldEffectDef, e.S.FieldStatuses) &&
		!e.S.IsBattlerAlly(ctx.BattlerAtk, ctx.BattlerDef) &&
		e.S.Snap.GetMoveTarget(ctx.Move) != constants.TargetAllBattlers &&
		e.S.Snap.GetMoveTarget(ctx.Move) != constants.TargetOpponentsField {
		if ctx.RunScript {
			e.BattleScriptCall(state.Script_BattleScript_MoveUsedPsychicTerrainPrevents)
		}
		return true
	}
	// Prankster vs Dark (Gen 7+)
	if movePriority > 0 && e.IsBattleMoveStatus(ctx.Move) &&
		e.BlocksPrankster(ctx.Move, ctx.BattlerAtk, ctx.BattlerDef, true) &&
		!(ctx.AbilityDef == constants.AbilityMagicBounce || e.S.ProtectStructs[ctx.BattlerDef].BounceMove) {
		if ctx.RunScript {
			e.BattleScriptCall(state.Script_BattleScript_DoesntAffectScripting)
		}
		return true
	}
	// Powder moves blocked by Grass / Overcoat / Safety Goggles
	if e.S.Snap != nil && e.S.Snap.Moves[ctx.Move].PowderMove &&
		!e.IsAffectedByPowderMove(ctx.BattlerDef, ctx.AbilityDef, ctx.HoldEffectDef) {
		if ctx.RunScript {
			e.BattleScriptCall(state.Script_BattleScript_DoesntAffectScripting)
		}
		return true
	}
	// Soundproof / Bulletproof / Wind Rider / Good as Gold / Type Absorb abilities
	if e.CanAbilityAbsorbMove(ctx) {
		return true
	}
	return false
}

func (e *Engine) cancelerTargetFailure(ctx *state.BattleContext) constants.CancelerResult {
	mt := e.GetBattlerMoveTargetType(ctx.BattlerAtk, ctx.Move)
	if mt == constants.TargetUser || mt == constants.TargetField || mt == constants.TargetOpponentsField {
		return constants.CancelerResultSuccess
	}
	movePriority := e.GetChosenMovePriority(ctx.BattlerAtk, ctx.AbilityAtk)
	ctx.MoveType = e.GetBattleMoveType(ctx.Move)
	ctx.UpdateFlags = true
	ctx.RunScript = true

	for uint8(e.S.Struct.EventState.AtkCancelerBattler) < e.S.BattlersCount {
		def := e.S.Struct.EventState.AtkCancelerBattler
		e.S.Struct.EventState.AtkCancelerBattler++
		if !e.S.IsSpreadMove(mt) && def != e.S.BattlerTarget {
			continue
		}
		if def == ctx.BattlerAtk && mt != constants.TargetUser {
			continue
		}
		if !e.S.IsBattlerAlive(def) {
			e.S.Struct.MoveResultFlags[def] |= constants.MoveResultFailed
			continue
		}
		ctx.BattlerDef = def
		ctx.AbilityDef = e.GetBattlerAbility(def)
		ctx.HoldEffectDef = e.GetBattlerHoldEffect(def)

		avoided := false
		if !e.BreaksThroughSemiInvulnerability(ctx.BattlerAtk, def, ctx.AbilityAtk, ctx.AbilityDef, ctx.Move) {
			e.S.Struct.MoveResultFlags[def] |= constants.MoveResultFailed
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgAvoidedAtk)
			e.BattleScriptCall(state.Script_BattleScript_TargetAvoidsAttack)
			avoided = true
		} else if e.isBattlerProtected(ctx) {
			e.S.Struct.MoveResultFlags[def] |= constants.MoveResultMissed
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgProtected)
			e.BattleScriptCall(state.Script_BattleScript_TargetAvoidsAttack)
			avoided = true
		} else if e.canMoveBeBlockedByTarget(ctx, movePriority) {
			e.S.Struct.MoveResultFlags[def] |= constants.MoveResultMissed
			avoided = true
		}

		if avoided {
			e.S.Scripting.Battler = def
			e.S.Struct.PledgeMove = false
			if !e.S.IsSpreadMove(mt) {
				e.S.Struct.EventState.AtkCancelerBattler = 0
				return constants.CancelerResultFailure
			}
			return constants.CancelerResultPause
		}
	}

	e.S.Struct.EventState.AtkCancelerBattler = 0
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerNotFullyProtected(ctx *state.BattleContext) constants.CancelerResult {
	if !IsMaxMove(ctx.Move) {
		return constants.CancelerResultSuccess
	}
	if pm := model.ProtectMethod(e.S.ProtectStructs[ctx.BattlerDef].Protected); pm != model.ProtectNone && pm != model.ProtectMaxGuard {
		e.S.Scripting.Battler = ctx.BattlerDef
		e.BattleScriptCall(state.Script_BattleScript_CouldntFullyProtect)
		return constants.CancelerResultBreak
	}
	return constants.CancelerResultSuccess
}

func (e *Engine) cancelerMultihitMoves(ctx *state.BattleContext) constants.CancelerResult {
	if e.S.Snap == nil {
		return constants.CancelerResultSuccess
	}
	sc := e.S.Snap.GetMoveStrikeCount(ctx.Move)
	if sc > 1 {
		e.S.MultiHitCounter = sc
	} else if e.S.Snap.IsMultiHitMove(ctx.Move) {
		if ctx.AbilityAtk == constants.AbilitySkillLink {
			e.S.MultiHitCounter = 5
		} else if ctx.HoldEffectAtk == constants.HoldEffectLoadedDice {
			e.S.MultiHitCounter = uint8(e.S.RNG.RandomUniform(rng.RNGHits, 4, 5))
		} else {
			r := e.S.RNG.RandomUniform(rng.RNGHits, 0, 19)
			switch {
			case r < 7:
				e.S.MultiHitCounter = 2
			case r < 14:
				e.S.MultiHitCounter = 3
			case r < 17:
				e.S.MultiHitCounter = 4
			default:
				e.S.MultiHitCounter = 5
			}
		}
	} else {
		e.S.MultiHitCounter = 0
	}
	return constants.CancelerResultSuccess
}

// =========================================================================
// Move End — 48 etapas exactas de PBH (src/battle_move_resolution.c:2051-3903)
// =========================================================================

// DoMoveEnd ejecuta paso a paso las 48 etapas de fin de movimiento en orden estricto PBH
// (PBH: DoMoveEnd y sMoveEndHandlers en src/battle_move_resolution.c:3820-3887).
func (e *Engine) DoMoveEnd(endMode, endState constants.MoveEndState) constants.MoveEndResult {
	if constants.MoveEndState(e.S.Scripting.MoveEndState) >= constants.MoveEndCount {
		return constants.MoveEndResultContinue
	}
	result := constants.MoveEndResultContinue
	for {
		result = e.dispatchMoveEnd(constants.MoveEndState(e.S.Scripting.MoveEndState))
		if endMode == 1 && result == constants.MoveEndResultContinue {
			e.S.Scripting.MoveEndState = uint8(constants.MoveEndCount)
		}
		if endMode == 2 && endState == constants.MoveEndState(e.S.Scripting.MoveEndState) {
			e.S.Scripting.MoveEndState = uint8(constants.MoveEndCount)
		}
		if constants.MoveEndState(e.S.Scripting.MoveEndState) >= constants.MoveEndCount || result != constants.MoveEndResultContinue {
			break
		}
	}
	return result
}

func (e *Engine) dispatchMoveEnd(st constants.MoveEndState) constants.MoveEndResult {
	switch st {
	case constants.MoveEndSetValues:
		e.S.Scripting.SavedDmg += int32(e.S.Struct.MoveDamage[e.S.BattlerTarget])
		e.S.Struct.EventState.MoveEndBattler = 0
		e.S.Struct.EventState.MoveEndBlock = 0
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndProtectLikeEffect:
		return e.moveEndProtectLikeEffect()

	case constants.MoveEndAbsorb:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndRage:
		def := e.S.BattlerTarget
		if e.S.BattleMons[def].Volatiles.Rage && e.S.IsBattlerAlive(def) && e.S.IsBattlerTurnDamaged(def) &&
			e.CompareStat(def, constants.StatAtk, constants.MaxStatStage, constants.CmpLessThan, e.GetBattlerAbility(def)) {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatAtk), 1, false)
			e.BattleScriptCall(state.Script_BattleScript_RageIsBuilding)
			e.S.Scripting.MoveEndState++
			return constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndSynchronizeTarget:
		res := constants.MoveEndResultContinue
		if e.AbilityBattleEffects(state.AbilityEffectSynchronize, e.S.BattlerTarget, e.GetBattlerAbility(e.S.BattlerTarget), e.S.CurrentMove, true) {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndAbilities:
		res := constants.MoveEndResultContinue
		if e.AbilityBattleEffects(state.AbilityEffectMoveEnd, e.S.BattlerTarget, e.GetBattlerAbility(e.S.BattlerTarget), e.S.CurrentMove, true) {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndFormChangeOnHit:
		res := constants.MoveEndResultContinue
		if e.AbilityBattleEffects(state.AbilityEffectFormChangeOnHit, e.S.BattlerTarget, e.GetBattlerAbility(e.S.BattlerTarget), e.S.CurrentMove, true) {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndAbilitiesAttacker:
		res := constants.MoveEndResultContinue
		if e.AbilityBattleEffects(state.AbilityEffectMoveEndAttacker, e.S.BattlerAttacker, e.GetBattlerAbility(e.S.BattlerAttacker), e.S.CurrentMove, true) {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndQueueDancer:
		if e.S.Snap != nil && e.S.Snap.Moves[e.S.CurrentMove].DanceMove && !e.S.Struct.UnableToUseMove {
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				if b != e.S.BattlerAttacker && e.S.IsBattlerAlive(b) && e.GetBattlerAbility(b) == constants.AbilityDancer {
					e.S.BattleMons[b].Volatiles.ActivateDancer = true
				}
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndStatusImmunityAbilities:
		res := constants.MoveEndResultContinue
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.AbilityBattleEffects(state.AbilityEffectImmunity, b, e.GetBattlerAbility(b), constants.MoveNone, true) {
				res = constants.MoveEndResultRunScript
				break
			}
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndSynchronizeAttacker:
		res := constants.MoveEndResultContinue
		if e.AbilityBattleEffects(state.AbilityEffectAtkSynchronize, e.S.BattlerAttacker, e.GetBattlerAbility(e.S.BattlerAttacker), e.S.CurrentMove, true) {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndAttackerInvisible, constants.MoveEndAttackerVisible, constants.MoveEndTargetVisible:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndItemEffectsTarget:
		res := constants.MoveEndResultContinue
		if e.ItemBattleEffects(e.S.BattlerTarget, e.S.BattlerAttacker, e.GetBattlerHoldEffect(e.S.BattlerTarget), TimingOnTargetHit) != state.ItemNoEffect {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndItemEffectsAttacker1:
		res := constants.MoveEndResultContinue
		if e.ItemBattleEffects(e.S.BattlerAttacker, e.S.BattlerTarget, e.GetBattlerHoldEffect(e.S.BattlerAttacker), TimingOnAttackerAfterHit) != state.ItemNoEffect {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndSymbiosis:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndSubstitute:
		def := e.S.BattlerTarget
		if e.S.BattleMons[def].Volatiles.Substitute && e.S.BattleMons[def].Volatiles.SubstituteHP == 0 {
			e.S.BattleMons[def].Volatiles.Substitute = false
			e.S.Scripting.Battler = def
			e.BattleScriptCall(state.Script_BattleScript_SubstituteFade)
			e.S.Scripting.MoveEndState++
			return constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndFaintBlock:
		return e.moveEndFaintBlock()

	case constants.MoveEndSkyDropConfuse:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndUpdateLastMoves:
		atk := e.S.BattlerAttacker
		def := e.S.BattlerTarget
		if !e.S.Struct.UnableToUseMove {
			e.S.LastPrintedMoves[atk] = e.S.CurrentMove
			e.S.LastResultingMoves[atk] = e.S.CurrentMove
			if e.S.IsBattlerTurnDamaged(def) {
				e.S.LastLandedMoves[def] = e.S.CurrentMove
				e.S.LastHitByType[def] = e.GetBattleMoveType(e.S.CurrentMove)
				e.S.LastHitBy[def] = atk
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndMirrorMove:
		if !e.S.Struct.UnableToUseMove && e.S.BattlerAttacker != e.S.BattlerTarget {
			e.S.Struct.LastTakenMove[e.S.BattlerTarget] = e.S.CurrentMove
			e.S.Struct.LastTakenMoveFrom[e.S.BattlerTarget][e.S.BattlerAttacker] = e.S.CurrentMove
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndNextTarget:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndHPThresholdItemsTarget:
		res := constants.MoveEndResultContinue
		if e.S.MultiHitCounter > 1 && e.ItemBattleEffects(e.S.BattlerTarget, 0, e.GetBattlerHoldEffect(e.S.BattlerTarget), TimingOnHPThreshold) != state.ItemNoEffect {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndMultihitMove:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndDefrost:
		def := e.S.BattlerTarget
		if e.S.IsBattlerAlive(def) && e.S.IsBattlerTurnDamaged(def) && e.S.BattleMons[def].Status1&constants.Status1Freeze != 0 {
			if e.GetBattleMoveType(e.S.CurrentMove) == constants.TypeFire && e.S.CurrentMove != constants.MoveHiddenPower {
				e.S.BattleMons[def].Status1 &^= constants.Status1Freeze
				if mon := e.S.GetBattlerMon(def); mon != nil {
					mon.Status = e.S.BattleMons[def].Status1
				}
				e.S.Scripting.Battler = def
				e.BattleScriptCall(state.Script_BattleScript_BattlerDefrosted)
				e.S.Scripting.MoveEndState++
				return constants.MoveEndResultRunScript
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndSheerForce:
		if e.IsSheerForceAffected(e.S.CurrentMove, e.GetBattlerAbility(e.S.BattlerAttacker)) {
			e.S.Scripting.MoveEndState = uint8(constants.MoveEndJumpToHitEscapePlusOne)
			return constants.MoveEndResultContinue
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndMoveBlock:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndItemEffectsAttacker2:
		res := constants.MoveEndResultContinue
		if e.ItemBattleEffects(e.S.BattlerAttacker, e.S.BattlerTarget, e.GetBattlerHoldEffect(e.S.BattlerAttacker), TimingOnAttackerAfterHit) != state.ItemNoEffect {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndAbilityEffectFoesFainted:
		res := constants.MoveEndResultContinue
		if e.AbilityBattleEffects(state.AbilityEffectMoveEndFoesFainted, e.S.BattlerAttacker, e.GetBattlerAbility(e.S.BattlerAttacker), e.S.CurrentMove, true) {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndShellTrap:
		def := e.S.BattlerTarget
		if e.S.ProtectStructs[def].ShellTrap && e.S.IsBattlerTurnDamaged(def) && e.IsBattleMovePhysical(e.S.CurrentMove) {
			e.S.ProtectStructs[def].ShellTrap = true
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndColorChange:
		res := constants.MoveEndResultContinue
		if e.AbilityBattleEffects(state.AbilityEffectColorChange, e.S.BattlerTarget, e.GetBattlerAbility(e.S.BattlerTarget), e.S.CurrentMove, true) {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndKeeMarangaHPThresholdItemTarget:
		res := constants.MoveEndResultContinue
		def := e.S.BattlerTarget
		he := e.GetBattlerHoldEffect(def)
		if e.ItemBattleEffects(def, e.S.BattlerAttacker, he, TimingKeeMarangaBerry) != state.ItemNoEffect ||
			e.ItemBattleEffects(def, 0, he, TimingOnHPThreshold) != state.ItemNoEffect {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndCardButton:
		return e.moveEndCardButton()

	case constants.MoveEndLifeOrbShellBell:
		res := constants.MoveEndResultContinue
		if e.ItemBattleEffects(e.S.BattlerAttacker, 0, e.GetBattlerHoldEffect(e.S.BattlerAttacker), TimingLifeOrbShellBell) != state.ItemNoEffect {
			res = constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return res

	case constants.MoveEndFormChange:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndEmergencyExit:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.EmergencyExitCanBeTriggered(b) {
				e.S.Scripting.Battler = b
				e.S.BattlerAbility = b
				e.S.LastUsedAbility = e.GetBattlerAbility(b)
				e.BattleScriptCall(state.Script_BattleScript_EmergencyExit)
				e.S.Scripting.MoveEndState++
				return constants.MoveEndResultRunScript
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndHitEscape:
		eff := e.S.Snap.GetMoveEffect(e.S.CurrentMove)
		if (eff == constants.EffectHitEscape || eff == constants.EffectWeatherAndSwitch) &&
			!e.S.Struct.UnableToUseMove && e.S.IsBattlerAlive(e.S.BattlerAttacker) && e.CanBattlerSwitch(e.S.BattlerAttacker) {
			e.S.Scripting.Battler = e.S.BattlerAttacker
			e.BattleScriptCall(state.Script_BattleScript_HitEscapeSwitch)
			e.S.Scripting.MoveEndState++
			return constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndPickpocket:
		def := e.S.BattlerTarget
		atk := e.S.BattlerAttacker
		if e.GetBattlerAbility(def) == constants.AbilityPickpocket && e.S.IsBattlerAlive(def) &&
			e.S.IsBattlerTurnDamaged(def) &&
			e.IsMoveMakingContact(atk, def, e.GetBattlerAbility(atk), e.GetBattlerHoldEffect(atk), e.S.CurrentMove) &&
			e.S.BattleMons[def].Item == constants.ItemNone && e.S.BattleMons[atk].Item != constants.ItemNone &&
			e.CanBattlerGetOrLoseItem(atk, def, e.S.BattleMons[atk].Item) &&
			e.CanBattlerGetOrLoseItem(def, atk, e.S.BattleMons[atk].Item) {
			e.bestowItem(atk, def)
			e.S.BattlerAbility = def
			e.S.LastUsedAbility = constants.AbilityPickpocket
			e.S.RecordAbilityBattle(def, constants.AbilityPickpocket)
			e.BattleScriptCall(state.Script_BattleScript_Pickpocket)
			e.S.Scripting.MoveEndState++
			return constants.MoveEndResultRunScript
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndItemsEffectsAll:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			he := e.GetBattlerHoldEffect(b)
			if e.ItemBattleEffects(b, 0, he, TimingOnStatusChange) != state.ItemNoEffect ||
				e.ItemBattleEffects(b, 0, he, TimingOnHPThreshold) != state.ItemNoEffect {
				e.S.Scripting.MoveEndState++
				return constants.MoveEndResultRunScript
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndWhiteHerb:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.ItemBattleEffects(b, 0, e.GetBattlerHoldEffect(b), TimingWhiteHerb) != state.ItemNoEffect {
				e.S.Scripting.MoveEndState++
				return constants.MoveEndResultRunScript
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndOpportunist:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.AbilityBattleEffects(state.AbilityEffectOpportunist, b, e.GetBattlerAbility(b), constants.MoveNone, true) {
				e.S.Scripting.MoveEndState++
				return constants.MoveEndResultRunScript
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndMirrorHerb:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.ItemBattleEffects(b, 0, e.GetBattlerHoldEffect(b), TimingMirrorHerb) != state.ItemNoEffect {
				e.S.Scripting.MoveEndState++
				return constants.MoveEndResultRunScript
			}
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndThirdMoveBlock:
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	case constants.MoveEndEjectPack:
		e.S.Scripting.MoveEndState++
		if e.TrySwitchInEjectPack(EjectPackMoveEnd) {
			return constants.MoveEndResultRunScript
		}
		return constants.MoveEndResultContinue

	case constants.MoveEndClearBits:
		return e.moveEndClearBits()

	case constants.MoveEndDancer:
		return e.moveEndDancer()

	case constants.MoveEndPursuitNextAction:
		if e.S.Struct.BattlerState[e.S.BattlerTarget].PursuitTarget {
			e.S.Struct.BattlerState[e.S.BattlerTarget].PursuitTarget = false
		}
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue

	default:
		e.S.Scripting.MoveEndState = uint8(constants.MoveEndCount)
		return constants.MoveEndResultContinue
	}
}

func (e *Engine) moveEndProtectLikeEffect() constants.MoveEndResult {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	res := constants.MoveEndResultContinue

	if !e.S.ProtectStructs[atk].ChargingTurn &&
		!e.canBattlerAvoidContactEffects(atk, def, e.GetBattlerAbility(atk), e.GetBattlerHoldEffect(atk), e.S.CurrentMove) {
		switch model.ProtectMethod(e.S.ProtectStructs[def].Protected) {
		case model.ProtectSpikyShield:
			if !e.IsAbilityAndRecord(atk, e.GetBattlerAbility(atk), constants.AbilityMagicGuard) {
				e.S.SetPassiveDamageAmount(atk, int32(e.GetNonDynamaxMaxHP(atk)/8))
				e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: constants.MoveSpikyShield}
				e.BattleScriptCall(state.Script_BattleScript_SpikyShieldEffect)
				res = constants.MoveEndResultRunScript
			}
		case model.ProtectKingsShield:
			e.S.BattlerAttacker, e.S.BattlerTarget = e.S.BattlerTarget, e.S.BattlerAttacker
			if e.S.BattleCfg.KingsShieldLowerAtk >= constants.Gen8 {
				e.S.Scripting.MoveEffect = constants.MoveEffectAtkMinus1
			} else {
				e.S.Scripting.MoveEffect = constants.MoveEffectAtkMinus2
			}
			e.BattleScriptCall(state.Script_BattleScript_KingsShieldEffect)
			res = constants.MoveEndResultRunScript
		case model.ProtectBanefulBunker:
			if e.CanBePoisoned(def, atk, e.GetBattlerAbility(def), e.GetBattlerAbility(atk)) {
				e.S.Scripting.MoveEffect = constants.MoveEffectPoison
				e.BattleScriptCall(state.Script_BattleScript_BanefulBunkerEffect)
				res = constants.MoveEndResultRunScript
			}
		case model.ProtectBurningBulwark:
			if e.CanBeBurned(def, atk, e.GetBattlerAbility(atk)) {
				e.S.Scripting.MoveEffect = constants.MoveEffectBurn
				e.BattleScriptCall(state.Script_BattleScript_BanefulBunkerEffect)
				res = constants.MoveEndResultRunScript
			}
		case model.ProtectObstruct:
			e.S.BattlerAttacker, e.S.BattlerTarget = e.S.BattlerTarget, e.S.BattlerAttacker
			e.S.Scripting.MoveEffect = constants.MoveEffectDefMinus2
			e.BattleScriptCall(state.Script_BattleScript_KingsShieldEffect)
			res = constants.MoveEndResultRunScript
		case model.ProtectSilkTrap:
			e.S.BattlerAttacker, e.S.BattlerTarget = e.S.BattlerTarget, e.S.BattlerAttacker
			e.S.Scripting.MoveEffect = constants.MoveEffectSpdMinus1
			e.BattleScriptCall(state.Script_BattleScript_KingsShieldEffect)
			res = constants.MoveEndResultRunScript
		}
	}

	e.S.Scripting.MoveEndState++
	return res
}

func (e *Engine) moveEndFaintBlock() constants.MoveEndResult {
	// Procesar debilitamiento de objetivo (y atacante si se debilitó por retroceso/explosión)
	for _, b := range []constants.BattlerID{e.S.BattlerTarget, e.S.BattlerAttacker} {
		if uint8(b) >= e.S.BattlersCount {
			continue
		}
		if !e.S.IsBattlerAlive(b) && e.S.AbsentBattlerFlags&(1<<uint(b)) == 0 &&
			!e.S.Struct.BattlerState[b].Fainted && e.S.HitMarker&constants.HitMarkerFainted(b) == 0 {
			if e.S.BattleMons[b].Volatiles.NeutralizingGas {
				e.S.BattleMons[b].Volatiles.NeutralizingGas = false
				if !e.IsNeutralizingGasOnField() {
					e.BattleScriptCall(state.Script_BattleScript_NeutralizingGasExits)
					return constants.MoveEndResultRunScript
				}
			}
			e.S.BattlerFainted = b
			e.tryDeactivateSleepClause(e.S.GetBattlerSide(b), e.S.BattlerPartyIndexes[b])
			e.S.HitMarker |= constants.HitMarkerFainted(b)
			e.S.Struct.EventState.FaintedAction = 0
			if e.S.IsOnPlayerSide(b) {
				e.S.HitMarker |= constants.HitMarkerPlayerFainted
				if e.S.Results.PlayerFaintCounter < 255 {
					e.S.Results.PlayerFaintCounter++
				}
				e.AdjustFriendshipOnBattleFaint(b)
				e.S.SideTimers[constants.BSidePlayer].RetaliateTimer = 2
			} else {
				if e.S.Results.OpponentFaintCounter < 255 {
					e.S.Results.OpponentFaintCounter++
				}
				if mon := e.S.GetBattlerMon(b); mon != nil {
					e.S.Results.LastOpponentSpecies = mon.Box.EffectiveSpecies()
				}
				e.S.SideTimers[constants.BSideOpponent].RetaliateTimer = 2
			}
			e.BattleScriptCall(state.Script_BattleScript_FaintBattler)
			return constants.MoveEndResultRunScript
		}
	}
	e.S.Scripting.MoveEndState++
	return constants.MoveEndResultContinue
}

func (e *Engine) moveEndCardButton() constants.MoveEndResult {
	var redMask, ejectMask uint8
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if b == e.S.BattlerAttacker {
			continue
		}
		he := e.GetBattlerHoldEffect(b)
		if he == constants.HoldEffectEjectButton && e.S.IsBattlerTurnDamaged(b) && e.S.IsBattlerAlive(b) && e.CanBattlerSwitch(b) {
			ejectMask |= 1 << uint(b)
		}
		if he == constants.HoldEffectRedCard && e.S.IsBattlerTurnDamaged(b) && e.S.IsBattlerAlive(b) && e.CanBattlerSwitch(e.S.BattlerAttacker) {
			redMask |= 1 << uint(b)
		}
	}
	if redMask == 0 && ejectMask == 0 {
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue
	}
	battlers := [constants.MaxBattlersCount]constants.BattlerID{0, 1, 2, 3}
	e.SortBattlersBySpeed(battlers[:e.S.BattlersCount], false)
	for i := uint8(0); i < e.S.BattlersCount; i++ {
		b := battlers[i]
		if redMask&(1<<uint(b)) != 0 {
			e.S.Scripting.Battler = b
			e.S.LastUsedItem = e.S.BattleMons[b].Item
			e.S.Struct.BattlerState[b].UsedEjectItem = true
			e.BattleScriptCall(state.Script_BattleScript_RedCardActivates)
			e.S.Scripting.MoveEndState = uint8(constants.MoveEndJumpToHitEscapePlusOne)
			return constants.MoveEndResultRunScript
		}
		if ejectMask&(1<<uint(b)) != 0 {
			e.S.Scripting.Battler = b
			e.S.LastUsedItem = e.S.BattleMons[b].Item
			e.S.Struct.BattlerState[b].UsedEjectItem = true
			e.S.AILogic.EjectButtonSwitch = true
			e.BattleScriptCall(state.Script_BattleScript_EjectButtonActivates)
			e.S.Scripting.MoveEndState = uint8(constants.MoveEndJumpToHitEscapePlusOne)
			return constants.MoveEndResultRunScript
		}
	}
	e.S.Scripting.MoveEndState++
	return constants.MoveEndResultContinue
}

func (e *Engine) moveEndClearBits() constants.MoveEndResult {
	atk := e.S.BattlerAttacker
	mt := e.GetBattleMoveType(e.S.CurrentMove)

	e.S.ProtectStructs[atk].ShellTrap = false
	e.S.Struct.BattlerState[atk].AteBoost = false
	e.S.Scripting.MoveEffect = constants.MoveEffectNone
	e.S.Struct.SwapDamageCategory = false
	e.S.Struct.CategoryOverride = 0
	e.S.Struct.AdditionalEffectsCounter = 0
	e.S.Struct.TriAttackBurn = false
	e.S.Struct.PoisonPuppeteerConfusion = false
	e.S.Struct.FickleBeamBoosted = false
	e.S.Struct.BattlerState[atk].UsedMicleBerry = false
	e.S.Struct.ToxicChainPriority = false
	e.S.Struct.FlingItem = constants.ItemNone
	if e.S.Struct.UnableToUseMove {
		e.S.Struct.PledgeMove = false
	}
	if e.GetActiveGimmick(atk) == state.GimmickZMove {
		e.SetActiveGimmick(atk, state.GimmickNone)
	}
	if e.S.BattleMons[atk].Volatiles.DestinyBond > 0 {
		e.S.BattleMons[atk].Volatiles.DestinyBond--
	}
	if e.GetActiveGimmick(atk) == state.GimmickTera && e.GetBattlerTeraType(atk) == constants.TypeStellar &&
		!e.IsBattleMoveStatus(e.S.CurrentMove) && e.IsTypeStellarBoosted(atk, mt) {
		e.ExpendTypeStellarBoost(atk, mt)
	}
	e.S.QueuedStatBoosts = [constants.MaxBattlersCount]state.QueuedStatBoost{}
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		e.S.Struct.BattlerState[atk].TargetsDone[i] = 0
		e.S.BattleMons[i].Volatiles.TryEjectPack = false
	}
	e.S.BattleMons[atk].Volatiles.UnableToUseMove = e.S.Struct.UnableToUseMove
	e.ClearDamageCalcResults()
	e.MoveValuesCleanUp()
	e.S.Scripting.MoveEndState++
	return constants.MoveEndResultContinue
}

func (e *Engine) moveEndDancer() constants.MoveEndResult {
	anyQueued := false
	var nextDancer constants.BattlerID
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.BattleMons[b].Volatiles.ActivateDancer && !e.S.SpecialStatuses[b].DancerUsedMove {
			if !anyQueued || e.S.BattleMons[b].Speed < e.S.BattleMons[nextDancer].Speed {
				nextDancer = b
			}
			anyQueued = true
		}
	}
	if !anyQueued {
		e.S.Scripting.MoveEndState++
		return constants.MoveEndResultContinue
	}
	if !e.S.SpecialStatuses[e.S.BattlerAttacker].DancerUsedMove {
		e.S.Scripting.SavedBattler = constants.BattlerID(uint8(e.S.BattlerTarget) | 0x4 | (uint8(e.S.BattlerAttacker) << 4))
		e.S.SpecialStatuses[e.S.BattlerAttacker].DancerUsedMove = true
	}
	res := constants.MoveEndResultContinue
	if e.AbilityBattleEffects(state.AbilityEffectMoveEndOther, nextDancer, constants.AbilityDancer, e.S.CurrentMove, true) {
		res = constants.MoveEndResultRunScript
	}
	e.S.Scripting.MoveEndState++
	return res
}

// BlocksPrankster indica si el objetivo tipo Siniestro es inmune a un movimiento potenciado por Bromista en Gen 7+
// (PBH: BlocksPrankster en src/battle_util.c:9399-9417).
func (e *Engine) BlocksPrankster(move constants.Move, battlerPrankster, battlerDef constants.BattlerID, checkTarget bool) bool {
	if e.S.BattleCfg.PranksterDarkTypes < constants.Gen7 {
		return false
	}
	if !e.S.ProtectStructs[battlerPrankster].PranksterElevated {
		return false
	}
	if e.S.IsBattlerAlly(battlerPrankster, battlerDef) {
		return false
	}
	if checkTarget {
		mt := e.GetBattlerMoveTargetType(battlerPrankster, move)
		if mt == constants.TargetDepends || mt == constants.TargetOpponentsField {
			return false
		}
	}
	if !e.HasAnyType(battlerDef, false, constants.TypeDark) {
		return false
	}
	if e.IsSemiInvulnerable(battlerDef, constants.CheckAll) {
		return false
	}
	return true
}
