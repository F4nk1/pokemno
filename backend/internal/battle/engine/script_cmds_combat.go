// PBH Ref: src/battle_script_commands.c (attackcanceler, accuracycheck, damagecalc, typecalc,
// datahpupdate, healthbarupdate, tryfaintmon, getexp, checkteamslost, switch*, handleballthrow, givecaughtmon)
package engine

import (
	"math"

	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// --- Ataque, precisión, daño, tipos y HP ---

func (e *Engine) cmdAttackCanceler(nextPC uint32) {
	if e.AttackCancelHook != nil && e.AttackCancelHook(e) {
		return
	}
	atk := e.S.BattlerAttacker
	if e.S.Struct.BattlerState[atk].UsedEjectItem {
		e.S.Struct.BattlerState[atk].UsedEjectItem = false
		e.S.CurrentActionFuncID = state.BActionTryFinish
		return
	}
	if e.S.BattleOutcome != 0 {
		e.S.CurrentActionFuncID = state.BActionFinished
		return
	}
	if e.DoAttackCanceler() != constants.CancelerResultSuccess {
		return
	}
	if e.S.Struct.MagicBounceActive && !e.S.Struct.BouncedMoveIsUsed {
		e.S.Struct.BouncedMoveIsUsed = true
		e.S.Struct.MagicBounceActive = false
		e.S.BattlerTarget = e.S.Struct.MoveBouncer
		e.S.BattlerAbility = e.S.BattlerTarget
		e.BattleScriptCall(state.Script_BattleScript_MagicBounce)
		return
	}
	if e.S.Struct.MagicCoatActive && !e.S.Struct.BouncedMoveIsUsed {
		e.S.Struct.BouncedMoveIsUsed = true
		e.S.Struct.MagicCoatActive = false
		e.S.BattlerTarget = e.S.Struct.MoveBouncer
		e.S.EffectBattler = e.S.BattlerTarget
		e.BattleScriptCall(state.Script_BattleScript_MagicCoat)
		return
	}
	for i := uint8(0); i < e.S.CurrentTurnActionNum; i++ {
		b := e.S.BattlerByTurnOrder[i]
		if !e.S.ProtectStructs[b].StealMove || !e.S.Snap.MoveCanBeSnatched(e.S.CurrentMove) {
			continue
		}
		if e.S.BattleCfg.Snatch < constants.Gen5 || !e.S.Struct.SnatchedMoveIsUsed {
			e.S.ProtectStructs[b].StealMove = false
			e.S.Struct.SnatchedMoveIsUsed = true
			e.S.Scripting.Battler = b
			e.BattleScriptCall(state.Script_BattleScript_SnatchedMove)
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdAccuracyCheck(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	if !e.S.IsBattlerAlive(def) {
		e.S.Struct.MoveResultFlags[def] |= constants.MoveResultMissed
		e.jumpToTarget(ins)
		return
	}
	cv := state.BattleCalcValues{
		BattlerAtk: atk,
		BattlerDef: def,
		Move:       e.S.CurrentMove,
	}
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		cv.Abilities[b] = e.GetBattlerAbility(b)
		cv.HoldEffects[b] = e.GetBattlerHoldEffect(b)
	}
	var missed bool
	abAtk := cv.Abilities[atk]
	abDef := cv.Abilities[def]
	heAtk := cv.HoldEffects[atk]
	heDef := cv.HoldEffects[def]
	if e.S.Snap.GetMoveEffect(e.S.CurrentMove) == constants.EffectOHKO {
		if e.S.BattleMons[atk].Level < e.S.BattleMons[def].Level {
			missed = true
		} else if !e.CanMoveSkipAccuracyCalc(atk, def, abAtk, abDef, e.S.CurrentMove, state.ResultRunScript) {
			acc := uint32(e.S.Snap.GetMoveAccuracy(e.S.CurrentMove)) + uint32(e.S.BattleMons[atk].Level-e.S.BattleMons[def].Level)
			if e.S.BattleCfg.SheerColdAcc >= constants.Gen7 && e.S.CurrentMove == constants.MoveSheerCold && !e.HasAnyType(atk, false, constants.TypeIce) {
				acc = 20 + uint32(e.S.BattleMons[atk].Level-e.S.BattleMons[def].Level)
			}
			missed = e.S.RNG.RandomUniform(rng.RNGAccuracy, 0, 99) >= acc
		}
	} else if !e.CanMoveSkipAccuracyCalc(atk, def, abAtk, abDef, e.S.CurrentMove, state.ResultRunScript) {
		acc := e.GetTotalAccuracy(atk, def, e.S.CurrentMove, abAtk, abDef, heAtk, heDef)
		missed = e.S.RNG.RandomUniform(rng.RNGAccuracy, 0, 99) >= acc
	}
	if missed {
		e.S.Struct.MoveResultFlags[def] |= constants.MoveResultMissed
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdDamageCalc(nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	e.SetDynamicMoveCategory(atk, def, e.S.CurrentMove)
	ctx := state.BattleContext{
		BattlerAtk:    atk,
		BattlerDef:    def,
		Move:          e.S.CurrentMove,
		ChosenMove:    e.S.ChosenMove,
		MoveType:      e.GetBattleMoveType(e.S.CurrentMove),
		Weather:       e.S.BattleWeather,
		FieldStatuses: e.S.FieldStatuses,
		RandomFactor:  true,
		UpdateFlags:   true,
		RunScript:     true,
	}
	dmg := e.CalculateMoveDamage(&ctx)
	e.S.Struct.MoveDamage[def] = int16(dmg)
	e.S.Struct.CalculatedDamageDone = true
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTypeCalc(nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	ctx := state.BattleContext{
		BattlerAtk:    atk,
		BattlerDef:    def,
		Move:          e.S.CurrentMove,
		MoveType:      e.GetBattleMoveType(e.S.CurrentMove),
		AbilityAtk:    e.GetBattlerAbility(atk),
		AbilityDef:    e.GetBattlerAbility(def),
		HoldEffectAtk: e.GetBattlerHoldEffect(atk),
		HoldEffectDef: e.GetBattlerHoldEffect(def),
		Weather:       e.S.BattleWeather,
		FieldStatuses: e.S.FieldStatuses,
		UpdateFlags:   true,
	}
	mod := e.CalcTypeEffectivenessMultiplier(&ctx)
	e.UpdateMoveResultFlags(mod, &e.S.Struct.MoveResultFlags[def])
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdHealthBarUpdate(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	updateState := ins.Args[1]
	if updateState == 0 { // PASSIVE_HP_UPDATE
		e.S.EmitEvent(state.BattleEvent{
			Kind:    state.EventHPUpdate,
			Battler: b,
			Value:   int32(e.S.Struct.PassiveHPUpdate[b]),
		})
	} else { // MOVE_DAMAGE_HP_UPDATE
		if e.DoesSubstituteBlockMove(e.S.BattlerAttacker, b, e.S.CurrentMove) {
			e.PrepareStringBattle(constants.StringIDSubstitutedamaged, b)
		} else if e.S.Struct.MoveResultFlags[b]&constants.MoveResultNoEffect == 0 && !e.DoesDisguiseBlockMove(b, e.S.CurrentMove) {
			dmg := int32(e.S.Struct.MoveDamage[b])
			e.S.EmitEvent(state.BattleEvent{
				Kind:    state.EventHPUpdate,
				Battler: b,
				Value:   dmg,
			})
			if e.S.IsOnPlayerSide(b) && dmg > 0 {
				e.S.Results.PlayerMonWasDamaged = true
			}
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdDataHPUpdate(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	updateState := ins.Args[1]

	if updateState == 0 { // PASSIVE_HP_UPDATE
		delta := int32(e.S.Struct.PassiveHPUpdate[b])
		if delta < 0 {
			heal := uint32(-delta)
			newHP := uint32(e.S.BattleMons[b].HP) + heal
			if newHP > uint32(e.S.BattleMons[b].MaxHP) {
				newHP = uint32(e.S.BattleMons[b].MaxHP)
			}
			e.S.BattleMons[b].HP = uint16(newHP)
		} else {
			if uint32(e.S.BattleMons[b].HP) > uint32(delta) {
				e.S.BattleMons[b].HP -= uint16(delta)
			} else {
				e.S.BattleMons[b].HP = 0
			}
			e.S.ProtectStructs[b].AssuranceDoubled = true
		}
		if mon := e.S.GetBattlerMon(b); mon != nil {
			mon.HP = e.S.BattleMons[b].HP
		}
		e.S.Struct.PassiveHPUpdate[b] = 0
		if e.S.BattleMons[b].HP > e.S.BattleMons[b].MaxHP/2 {
			e.S.Struct.BattlerState[b].WasAboveHalfHP = true
		}
		e.setCursorPC(nextPC)
		return
	}

	// MOVE_DAMAGE_HP_UPDATE
	if e.S.Struct.MoveResultFlags[b]&constants.MoveResultNoEffect != 0 {
		e.setCursorPC(nextPC)
		return
	}
	if e.DoesSubstituteBlockMove(e.S.BattlerAttacker, b, e.S.CurrentMove) && e.S.BattleMons[b].Volatiles.SubstituteHP > 0 {
		dmg := int32(e.S.Struct.MoveDamage[b])
		if int32(e.S.BattleMons[b].Volatiles.SubstituteHP) >= dmg {
			e.S.BattleMons[b].Volatiles.SubstituteHP -= uint8(dmg)
		} else {
			e.S.Struct.MoveDamage[b] = int16(e.S.BattleMons[b].Volatiles.SubstituteHP)
			e.S.BattleMons[b].Volatiles.SubstituteHP = 0
		}
		if e.S.BattleMons[b].Volatiles.SubstituteHP == 0 {
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_SubstituteFade)
			return
		}
		e.setCursorPC(nextPC)
		return
	}
	if e.DoesDisguiseBlockMove(b, e.S.CurrentMove) || e.DoesIceFaceBlockMove(b, e.S.CurrentMove) {
		e.S.Struct.MoveResultFlags[b] &^= constants.MoveResultSuperEffective | constants.MoveResultNotVeryEffective
		e.S.Struct.MoveDamage[b] = 0
		if e.S.Snap.GetMoveEffect(e.S.CurrentMove) == constants.EffectOHKO {
			e.S.ProtectStructs[b].SurvivedOHKO = true
		}
		e.setCursorPC(nextPC)
		return
	}

	dmg := int32(e.S.Struct.MoveDamage[b])
	if dmg < 0 {
		newHP := uint32(e.S.BattleMons[b].HP) + uint32(-dmg)
		if newHP > uint32(e.S.BattleMons[b].MaxHP) {
			newHP = uint32(e.S.BattleMons[b].MaxHP)
		}
		e.S.BattleMons[b].HP = uint16(newHP)
	} else {
		e.S.BideDmg[b] += dmg
		e.S.BideTarget[b] = e.S.BattlerAttacker
		if uint32(e.S.BattleMons[b].HP) > uint32(dmg) {
			if e.S.Snap.GetMoveEffect(e.S.CurrentMove) == constants.EffectOHKO &&
				e.S.Struct.MoveResultFlags[e.S.BattlerTarget]&constants.MoveResultFoeHungOn != 0 {
				e.S.ProtectStructs[b].SurvivedOHKO = true
			}
			e.S.BattleMons[b].HP -= uint16(dmg)
		} else {
			e.S.Struct.MoveDamage[b] = int16(e.S.BattleMons[b].HP)
			e.S.BattleMons[b].HP = 0
		}
		e.S.ProtectStructs[b].AssuranceDoubled = true
		e.S.ProtectStructs[b].RevengeDoubled |= 1 << uint(e.S.BattlerAttacker)
	}
	if mon := e.S.GetBattlerMon(b); mon != nil {
		mon.HP = e.S.BattleMons[b].HP
	}

	if e.S.BattleCfg.CounterMirrorCoatAlly <= constants.Gen4 || !e.S.IsBattlerAlly(b, e.S.BattlerAttacker) {
		if e.IsBattleMovePhysical(e.S.CurrentMove) {
			e.S.ProtectStructs[b].PhysicalDmg = uint16(e.S.Struct.MoveDamage[b]) + 1
			e.S.ProtectStructs[b].PhysicalBattlerID = e.S.BattlerAttacker
			e.S.ProtectStructs[b].LastHitBySpecialMove = false
		} else {
			e.S.ProtectStructs[b].SpecialDmg = uint16(e.S.Struct.MoveDamage[b]) + 1
			e.S.ProtectStructs[b].SpecialBattlerID = e.S.BattlerAttacker
			e.S.ProtectStructs[b].LastHitBySpecialMove = true
		}
	}
	if ps := e.S.GetBattlerPartyState(b); ps != nil {
		ps.TimesGotHit++
	}
	e.S.SpecialStatuses[b].DamagedByAttack = true
	e.S.LastLandedMoves[e.S.BattlerAttacker] = e.S.CurrentMove
	e.S.LastHitBy[b] = e.S.BattlerAttacker
	e.S.LastHitByType[b] = e.GetBattleMoveType(e.S.CurrentMove)
	e.S.Struct.LastTakenMove[b] = e.S.CurrentMove
	e.S.Struct.LastTakenMoveFrom[b][e.S.BattlerAttacker] = e.S.CurrentMove

	if e.S.BattleMons[b].HP > e.S.BattleMons[b].MaxHP/2 {
		e.S.Struct.BattlerState[b].WasAboveHalfHP = true
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryFaintMon(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	isSpikes := ins.Args[1] != 0
	if isSpikes {
		if e.S.HitMarker&constants.HitMarkerFainted(b) != 0 {
			e.BattleScriptPop()
			e.jumpToTarget(ins)
			return
		}
		e.setCursorPC(nextPC)
		return
	}
	if !e.S.IsBattlerAlive(b) && !e.S.Struct.BattlerState[b].Fainted {
		if e.S.BattleMons[b].Volatiles.NeutralizingGas {
			e.S.BattleMons[b].Volatiles.NeutralizingGas = false
			if !e.IsNeutralizingGasOnField() {
				pc, _ := e.resolveCursorPC()
				e.pushPC(pc)
				e.setCursorScript(state.Script_BattleScript_NeutralizingGasExits)
				return
			}
		}
		e.S.HitMarker |= constants.HitMarkerFainted(b)
		e.S.Struct.EventState.FaintedAction = 0
		e.S.BattlerFainted = b
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_FaintBattler)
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
			e.S.Results.LastOpponentSpecies = e.S.BattleMons[b].Species
			e.S.SideTimers[constants.BSideOpponent].RetaliateTimer = 2
		}
		e.TryDeactivateSleepClause(e.S.GetBattlerSide(b), uint8(e.S.BattlerPartyIndexes[b]))
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdDoFaintAnimation(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.S.Struct.BattlerState[b].Fainted = true
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventFaint, Battler: b})
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdClearEffectsOnFaint(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if e.S.BattleTypeFlags&constants.BattleTypeArena == 0 || !e.S.IsBattlerAlive(b) {
		e.S.BattleMons[b].Status1 = constants.Status1None
		if mon := e.S.GetBattlerMon(b); mon != nil {
			mon.Status = constants.Status1None
		}
	}
	if res := e.FaintClearSetData(b); res != state.ScriptNone {
		e.setCursorScript(res)
		return
	}
	e.setCursorPC(nextPC)
}

// --- EXP, subida de nivel y aprendizaje de movimientos (PBH: Cmd_getexp) ---

func (e *Engine) battleTypeAllowsExp() bool {
	if e.S.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink|
		constants.BattleTypeTrainerHill|constants.BattleTypeFrontier|
		constants.BattleTypeSafari|constants.BattleTypeBattleTower|constants.BattleTypeEReaderTrainer) != 0 {
		return false
	}
	return true
}

func (e *Engine) cmdGetExp(ins state.ScriptInstr, nextPC uint32) {
	fainted := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.S.BattlerFainted = fainted

	if e.S.IsOnPlayerSide(fainted) || !e.battleTypeAllowsExp() || e.S.PlayerParty == nil {
		e.S.Scripting.GetExpState = 0
		e.setCursorPC(nextPC)
		return
	}

	e.S.Struct.GivenExpMons |= 1 << e.S.BattlerPartyIndexes[fainted]
	flank := (uint8(fainted) & constants.BitFlank) >> 1
	sentInBits := e.S.SentPokesToOpp[flank]

	var viaSentIn uint32
	for i := 0; i < constants.PartySize; i++ {
		mon := &e.S.PlayerParty[i]
		if mon.Box.EffectiveSpecies() == constants.SpeciesNone || mon.Box.IsEgg || mon.HP == 0 {
			continue
		}
		if sentInBits&(1<<uint(i)) != 0 {
			viaSentIn++
		}
	}
	if viaSentIn == 0 {
		viaSentIn = 1
	}

	var expYield uint32 = 64
	if e.S.Snap != nil {
		if sp, ok := e.S.Snap.Species[e.S.BattleMons[fainted].Species]; ok && sp.ExpYield > 0 {
			expYield = uint32(sp.ExpYield)
		}
	}
	calcExp := expYield * uint32(e.S.BattleMons[fainted].Level)
	if e.S.BattleCfg.ScaledExp >= constants.Gen5 && e.S.BattleCfg.ScaledExp != constants.Gen6 {
		calcExp /= 5
	} else {
		calcExp /= 7
	}
	if e.S.BattleCfg.TrainerExpMultiplier <= constants.Gen7 && e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0 {
		calcExp = (calcExp * 150) / 100
	}

	var baseExp uint32
	if e.S.BattleCfg.SplitExp < constants.Gen6 {
		baseExp = calcExp / viaSentIn
	} else {
		baseExp = calcExp
	}
	if baseExp == 0 {
		baseExp = 1
	}

	expShareOn := e.S.ItemCfg.ExpShareFlag != 0 && e.worldFlagGet(e.S.ItemCfg.ExpShareFlag)
	for i := uint8(0); i < constants.PartySize; i++ {
		mon := &e.S.PlayerParty[i]
		if mon.Box.EffectiveSpecies() == constants.SpeciesNone || mon.Box.IsEgg || mon.HP == 0 || mon.Level >= constants.MaxLevel {
			continue
		}
		wasSent := sentInBits&(1<<i) != 0
		he := constants.HoldEffectNone
		if e.S.Snap != nil {
			he = e.S.Snap.Items[mon.Box.HeldItem].HoldEffect
		}
		hasShare := he == constants.HoldEffectExpShare || expShareOn
		if !wasSent && !hasShare {
			continue
		}

		gain := baseExp
		if !wasSent {
			gain = calcExp / 2
			if gain == 0 {
				gain = 1
			}
		}
		if he == constants.HoldEffectLuckyEgg {
			gain = (gain * 150) / 100
		}

		mon.Box.Experience += gain
		e.S.EmitEvent(state.BattleEvent{
			Kind:     state.EventExpGain,
			Battler:  constants.BBattler0,
			Value:    int32(gain),
			MaxValue: int32(i),
		})

		leveled := false
		for entity.TryIncrementMonLevel(mon, e.S.Snap, constants.MaxLevel) {
			leveled = true
			e.S.LeveledUpInBattle |= 1 << i
		}
		if leveled {
			entity.CalculateMonStats(mon, e.S.Snap, e.S.BattleCfg)
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				if e.S.IsOnPlayerSide(b) && e.S.BattlerPartyIndexes[b] == uint16(i) {
					if e.GetActiveGimmick(b) == state.GimmickDynamax {
						ApplyDynamaxHPMultiplier(mon)
					}
					e.CopyMonLevelAndBaseStatsToBattleMon(b, mon)
				}
			}
			e.S.EmitEvent(state.BattleEvent{
				Kind:     state.EventLevelUp,
				Battler:  constants.BBattler0,
				Value:    int32(mon.Level),
				MaxValue: int32(i),
			})
		}
	}

	e.S.Scripting.GetExpState = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCheckTeamsLost(ins state.ScriptInstr, nextPC uint32) {
	if e.NoAliveMonsForPlayer() {
		e.S.BattleOutcome |= constants.BOutcomeLost
	}
	if e.NoAliveMonsForOpponent() {
		e.S.BattleOutcome |= constants.BOutcomeWon
	}
	if e.S.BattleOutcome == 0 && e.S.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink|constants.BattleTypeTrainer) != 0 {
		var emptyP, emptyO uint32
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b += 2 {
			if e.S.HitMarker&constants.HitMarkerFainted(b) != 0 && !e.S.SpecialStatuses[b].FaintedHasReplacement {
				emptyP++
			}
		}
		for b := constants.BattlerID(1); uint8(b) < e.S.BattlersCount; b += 2 {
			if e.S.HitMarker&constants.HitMarkerFainted(b) != 0 && !e.S.SpecialStatuses[b].FaintedHasReplacement {
				emptyO++
			}
		}
		if emptyP+emptyO >= 2 {
			e.jumpToTarget(ins)
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdDecrementMultiHit(ins state.ScriptInstr, nextPC uint32) {
	e.S.Scripting.MultihitCount++
	if e.S.MultiHitCounter > 0 {
		e.S.MultiHitCounter--
	}
	if e.S.MultiHitCounter == 0 {
		e.setCursorPC(nextPC)
		return
	}
	e.jumpToTarget(ins)
}

func (e *Engine) cmdMoveEnd(ins state.ScriptInstr, nextPC uint32) {
	if e.MoveEndHook != nil && e.MoveEndHook(e) {
		return
	}
	res := e.DoMoveEnd(constants.MoveEndState(ins.Args[0]), constants.MoveEndState(ins.Args[1]))
	if res == constants.MoveEndResultBreak {
		return
	}
	if constants.MoveEndState(e.S.Scripting.MoveEndState) >= constants.MoveEndCount && res == constants.MoveEndResultContinue {
		e.setCursorPC(nextPC)
	}
}

// --- Cambios de Pokémon ---

func (e *Engine) cmdReturnToBall(ins state.ScriptInstr, nextPC uint32) {
	b := e.S.BattlerAttacker
	if ins.Op == constants.BScrOpReturnToBall {
		b = e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	}
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventReturnToBall, Battler: b})
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdGetSwitchedMonData(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	idx := e.S.Struct.MonToSwitchIntoID[b]
	if idx < constants.PartySize {
		e.S.BattlerPartyIndexes[b] = uint16(idx)
		e.S.CopyPartyMonToBattleData(b, uint16(idx))
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSwitchInDataUpdate(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	volCopy := e.S.BattleMons[b].Volatiles
	e.SwitchInClearSetData(b, &volCopy)
	e.S.AbsentBattlerFlags &^= 1 << uint(b)
	e.S.HitMarker &^= constants.HitMarkerFainted(b)
	if ps := e.S.GetBattlerPartyState(b); ps != nil {
		ps.SentOut = true
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSwitchInAnim(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	idx := e.S.BattlerPartyIndexes[b]
	if e.S.Actors[b] != nil {
		e.S.Actors[b].OnSwitchIn(e.S, b, idx)
	}
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventSwitchIn, Battler: b, Value: int32(idx)})
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdOpenPartyScreen(ins state.ScriptInstr, nextPC uint32) {
	raw := uint8(ins.Args[0])
	optional := raw&constants.PartyScreenOptional != 0
	b := e.GetBattlerForBattleScript(raw &^ constants.PartyScreenOptional)

	if e.S.Actors[b] == nil {
		e.S.PendingInput = &state.PendingInputRequest{Battler: b, Kind: state.InputChoosePokemon}
		return
	}
	dec := e.S.Actors[b].ChoosePokemon(e.S, b, 0, 0)
	if !dec.Ready {
		e.S.PendingInput = &state.PendingInputRequest{Battler: b, Kind: state.InputChoosePokemon}
		return
	}
	if dec.Canceled && optional {
		e.jumpToTarget(ins)
		return
	}
	e.S.Struct.MonToSwitchIntoID[b] = dec.PartyIndex
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSwitchHandleOrder(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.SwitchPartyOrder(b)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSwitchInEffects(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.S.Struct.BattlerState[b].SwitchIn = true
	e.S.Struct.EventState.SwitchIn = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSwitchInEvents(nextPC uint32) {
	if e.SwitchInHook != nil && e.SwitchInHook(e) {
		return
	}
	for e.S.Struct.EventState.SwitchIn < constants.SwitchInEventsCount {
		if e.DoSwitchInEvents() {
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSwitchOutAbilities(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	ab := e.GetBattlerAbility(b)
	switch ab {
	case constants.AbilityNaturalCure:
		e.S.BattleMons[b].Status1 = constants.Status1None
		if mon := e.S.GetBattlerMon(b); mon != nil {
			mon.Status = constants.Status1None
		}
	case constants.AbilityRegenerator:
		if e.S.IsBattlerAlive(b) {
			heal := e.GetNonDynamaxMaxHP(b) / 3
			newHP := uint32(e.S.BattleMons[b].HP) + heal
			if newHP > uint32(e.S.BattleMons[b].MaxHP) {
				newHP = uint32(e.S.BattleMons[b].MaxHP)
			}
			e.S.BattleMons[b].HP = uint16(newHP)
			if mon := e.S.GetBattlerMon(b); mon != nil {
				mon.HP = e.S.BattleMons[b].HP
			}
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdForceRandomSwitch(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.GetBattlerAbility(def) == constants.AbilitySuctionCups || e.S.BattleMons[def].Volatiles.Root {
		e.jumpToTarget(ins)
		return
	}
	party := e.S.GetBattlerParty(def)
	if party == nil {
		e.jumpToTarget(ins)
		return
	}
	first, last := e.S.GetSidePartyIndexes(def)
	var valid []uint8
	for i := first; i < last; i++ {
		if uint16(i) == e.S.BattlerPartyIndexes[def] {
			continue
		}
		if e.S.IsDoubleBattle() && uint16(i) == e.S.BattlerPartyIndexes[constants.BattlePartner(def)] {
			continue
		}
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone && !party[i].Box.IsEgg && party[i].HP > 0 {
			valid = append(valid, uint8(i))
		}
	}
	if len(valid) == 0 {
		e.jumpToTarget(ins)
		return
	}
	pick := valid[e.S.RNG.RandomUniform(rng.RNGForceRandomSwitch, 0, uint32(len(valid)-1))]
	e.S.Struct.MonToSwitchIntoID[def] = pick
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdHandleLearnNewMove(ins state.ScriptInstr, nextPC uint32) {
	// Sin movimientos pendientes por aprender en el flujo headless -> jump a Target2 (nothingToLearnInstr)
	if ins.Target2PC != state.InvalidPC {
		e.jumpToTarget2(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdYesNoBox(ins state.ScriptInstr, nextPC uint32) {
	b := e.S.BattlerAttacker
	if e.S.Actors[b] != nil {
		dec := e.S.Actors[b].ChooseYesNo(e.S, b)
		if !dec.Ready {
			e.S.PendingInput = &state.PendingInputRequest{Battler: b, Kind: state.InputYesNo}
			return
		}
		if !dec.Yes && ins.TargetPC != state.InvalidPC {
			e.jumpToTarget(ins)
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdGetMoneyReward(nextPC uint32) {
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffNumber, IntValue: int32(e.S.PaydayMoney)}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdGivePayDayMoney(nextPC uint32) {
	if e.S.PaydayMoney > 0 {
		e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffNumber, IntValue: int32(e.S.PaydayMoney)}
		e.PrepareStringBattle(constants.StringIDPlayerpickedupmoney, e.S.BattlerAttacker)
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdUpdateBattlerMoves(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if mon := e.S.GetBattlerMon(b); mon != nil {
		e.S.BattleMons[b].Moves = mon.Box.Moves
		e.S.BattleMons[b].PP = mon.Box.PP
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdGetPossibleNextTarget(ins state.ScriptInstr, nextPC uint32) {
	if next := e.GetNextTarget(e.GetBattlerMoveTargetType(e.S.BattlerAttacker, e.S.CurrentMove), true); uint8(next) < e.S.BattlersCount {
		e.S.BattlerTarget = next
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSelectFirstValidTarget(nextPC uint32) {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if b != e.S.BattlerAttacker && e.S.IsBattlerAlive(b) && !e.S.IsBattlerAlly(e.S.BattlerAttacker, b) {
			e.S.BattlerTarget = b
			break
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSortBattlers(ins state.ScriptInstr, nextPC uint32) {
	slowToFast := ins.Args[0] != 0
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		e.S.BattlersBySpeed[i] = i
	}
	e.SortBattlersBySpeed(e.S.BattlersBySpeed[:e.S.BattlersCount], slowToFast)
	e.setCursorPC(nextPC)
}

// --- Captura con Poké Balls (PBH: ComputeBallData, ComputeCaptureOdds, ComputeBallShakeOdds, Cmd_handleballthrow) ---

const captureGuaranteed uint32 = 0xFFFFFFFF

func (e *Engine) itemIDToBallID(item constants.Item) constants.PokeBall {
	if e.S.Snap != nil {
		if info, ok := e.S.Snap.Items[item]; ok && info.SecondaryID != 0 {
			return constants.PokeBall(info.SecondaryID)
		}
	}
	switch item {
	case constants.ItemMasterBall:
		return constants.BallMaster
	case constants.ItemUltraBall:
		return constants.BallUltra
	case constants.ItemGreatBall:
		return constants.BallGreat
	case constants.ItemSafariBall:
		return constants.BallSafari
	case constants.ItemNetBall:
		return constants.BallNet
	case constants.ItemDiveBall:
		return constants.BallDive
	case constants.ItemNestBall:
		return constants.BallNest
	case constants.ItemRepeatBall:
		return constants.BallRepeat
	case constants.ItemTimerBall:
		return constants.BallTimer
	case constants.ItemLuxuryBall:
		return constants.BallLuxury
	case constants.ItemPremierBall:
		return constants.BallPremier
	case constants.ItemDuskBall:
		return constants.BallDusk
	case constants.ItemHealBall:
		return constants.BallHeal
	case constants.ItemQuickBall:
		return constants.BallQuick
	case constants.ItemCherishBall:
		return constants.BallCherish
	case constants.ItemFastBall:
		return constants.BallFast
	case constants.ItemLevelBall:
		return constants.BallLevel
	case constants.ItemLureBall:
		return constants.BallLure
	case constants.ItemHeavyBall:
		return constants.BallHeavy
	case constants.ItemLoveBall:
		return constants.BallLove
	case constants.ItemFriendBall:
		return constants.BallFriend
	case constants.ItemMoonBall:
		return constants.BallMoon
	case constants.ItemSportBall:
		return constants.BallSport
	case constants.ItemDreamBall:
		return constants.BallDream
	case constants.ItemBeastBall:
		return constants.BallBeast
	default:
		return constants.BallPoke
	}
}

// ComputeCaptureOdds calcula la probabilidad base de captura exactamente según PBH (src/battle_script_commands.c:10760-10825).
func (e *Engine) ComputeCaptureOdds(wildBattler, playerBattler constants.BattlerID, ballItem constants.Item) uint32 {
	ballID := e.itemIDToBallID(ballItem)
	bm := &e.S.BattleMons[wildBattler]

	var mult uint32 = 100
	var div uint32 = 100
	var flatBonus int32

	if ballID == constants.BallMaster {
		return captureGuaranteed
	}
	if e.S.Snap != nil && e.S.Snap.Species[bm.Species].IsUltraBeast {
		if ballID == constants.BallBeast {
			mult = 500
		} else {
			mult = 410
			div = 4096
		}
	} else {
		switch ballID {
		case constants.BallGreat:
			mult = 150
		case constants.BallUltra:
			mult = 200
		case constants.BallNet:
			if e.HasAnyType(wildBattler, false, constants.TypeWater, constants.TypeBug) {
				if e.S.BattleCfg.NetBallModifier >= constants.Gen7 {
					mult = 350
				} else {
					mult = 300
				}
			}
		case constants.BallNest:
			if (e.S.BattleCfg.NestBallModifier == constants.Gen5 && bm.Level < 31) ||
				(e.S.BattleCfg.NestBallModifier >= constants.Gen6 && bm.Level < 30) {
				mult = (41 - uint32(bm.Level)) * 4096 / 10
				div = 4096
			} else if bm.Level < 30 {
				mult = 400 - uint32(bm.Level)*10
			}
		case constants.BallTimer:
			if e.S.BattleCfg.TimerBallModifier >= constants.Gen5 {
				mult = 4096 + uint32(e.S.Results.BattleTurnCounter)*1229
				div = 4096
			} else {
				mult = 100 + uint32(e.S.Results.BattleTurnCounter)*10
			}
			if mult > 4*div {
				mult = 4 * div
			}
		case constants.BallQuick:
			if e.S.Results.BattleTurnCounter == 0 {
				if e.S.BattleCfg.QuickBallModifier >= constants.Gen5 {
					mult = 500
				} else {
					mult = 400
				}
			}
		case constants.BallLevel:
			pLvl := e.S.BattleMons[playerBattler].Level
			switch {
			case pLvl >= 4*bm.Level:
				mult = 800
			case pLvl > 2*bm.Level:
				mult = 400
			case pLvl > bm.Level:
				mult = 200
			}
		case constants.BallFast:
			if e.S.Snap != nil && e.S.Snap.Species[bm.Species].BaseSpeed >= 100 {
				mult = 400
			}
		case constants.BallLove:
			if bm.Species == e.S.BattleMons[playerBattler].Species && e.AreBattlersOfOppositeGender(wildBattler, playerBattler) {
				mult = 800
			}
		case constants.BallHeavy:
			w := uint32(0)
			if e.S.Snap != nil {
				w = uint32(e.S.Snap.Species[bm.Species].Weight)
			}
			if e.S.BattleCfg.HeavyBallModifier >= constants.Gen7 {
				switch {
				case w < 1000:
					flatBonus = -20
				case w < 2000:
					flatBonus = 0
				case w < 3000:
					flatBonus = 20
				default:
					flatBonus = 30
				}
			} else {
				switch {
				case w < 2048:
					flatBonus = -20
				case w < 3072:
					flatBonus = 20
				case w < 4096:
					flatBonus = 30
				default:
					flatBonus = 40
				}
			}
		case constants.BallDream:
			if e.S.BattleCfg.DreamBallModifier >= constants.Gen8 &&
				(bm.Status1&constants.Status1Sleep != 0 || e.GetBattlerAbilityIgnoreMoldBreaker(wildBattler) == constants.AbilityComatose) {
				mult = 400
			}
		case constants.BallSafari:
			if e.S.BattleCfg.SafariBallModifier == constants.Gen1 {
				mult = 200
			} else if e.S.BattleCfg.SafariBallModifier <= constants.Gen7 {
				mult = 150
			}
		case constants.BallSport:
			if e.S.BattleCfg.SportBallModifier <= constants.Gen7 {
				mult = 150
			}
		case constants.BallBeast:
			mult = 410
			div = 4096
		}
	}

	maxHP := uint32(bm.MaxHP)
	if maxHP == 0 {
		maxHP = 1
	}
	odds := maxHP*3 - uint32(bm.HP)*2
	var catchRate int32 = 45
	if e.S.BattleTypeFlags&constants.BattleTypeSafari != 0 {
		catchRate = int32(e.S.Struct.SafariCatchFactor) * 1275 / 100
	} else if e.S.Snap != nil && e.S.Snap.Species[bm.Species].CatchRate > 0 {
		catchRate = int32(e.S.Snap.Species[bm.Species].CatchRate)
	}
	catchRate += flatBonus
	if catchRate <= 0 {
		catchRate = 1
	}

	odds = (odds * uint32(catchRate)) / (maxHP * 3)
	odds = (odds * mult) / div

	if bm.Status1&constants.Status1Incapacitated != 0 {
		if e.S.BattleCfg.IncapacitatedCatchBonus >= constants.Gen5 {
			odds = (odds * 25) / 10
		} else {
			odds *= 2
		}
	} else if bm.Status1&constants.Status1CanMove != 0 {
		odds = (odds * 15) / 10
	}
	return odds
}

func computeBallShakeOdds(odds uint32) uint32 {
	if odds == 0 {
		return 0
	}
	r := uint32(math.Sqrt(math.Sqrt(float64(16711680 / odds))))
	if r == 0 {
		return 0xFFFF
	}
	return 1048560 / r
}

func (e *Engine) finalizeCapture() {
	ballID := e.itemIDToBallID(e.S.LastThrownBall)
	e.S.EmitEvent(state.BattleEvent{
		Kind:       state.EventBallThrow,
		Battler:    e.S.BattlerAttacker,
		Target:     e.S.BattlerTarget,
		Item:       e.S.LastThrownBall,
		BallResult: state.Ball3ShakesSuccess,
	})
	e.TryBattleFormChange(e.S.BattlerTarget, constants.FormChangeEndBattle, e.GetBattlerAbility(e.S.BattlerTarget))
	if caughtMon := e.S.GetBattlerMon(e.S.BattlerTarget); caughtMon != nil {
		caughtMon.Box.Pokeball = ballID
		if ballID == constants.BallHeal {
			caughtMon.Status = constants.Status1None
			caughtMon.HP = caughtMon.MaxHP
			e.S.BattleMons[e.S.BattlerTarget].HP = e.S.BattleMons[e.S.BattlerTarget].MaxHP
		} else if ballID == constants.BallFriend {
			if e.S.BattleCfg.FriendBallModifier >= constants.Gen8 {
				caughtMon.Box.Friendship = 150
			} else {
				caughtMon.Box.Friendship = 200
			}
		}
	}
	e.S.Scripting.MonCaught = true
	e.S.BattleOutcome = constants.BOutcomeCaught
	e.setCursorScript(state.Script_BattleScript_SuccessBallThrow)
}

func (e *Engine) cmdHandleBallThrow(nextPC uint32) {
	// Elegir objetivo salvaje vivo
	target := e.S.GetBattlerAtPosition(constants.BPositionOpponentLeft)
	if !e.S.IsBattlerAlive(target) && e.S.IsDoubleBattle() {
		target = e.S.GetBattlerAtPosition(constants.BPositionOpponentRight)
	}
	e.S.BattlerTarget = target

	switch {
	case e.S.BattleTypeFlags&constants.BattleTypeGhost != 0:
		e.setCursorScript(state.Script_BattleScript_GhostBallDodge)
	case e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0:
		e.setCursorScript(state.Script_BattleScript_TrainerBallBlock)
	case e.S.BattleTypeFlags&constants.BattleTypeCatchTutorial != 0:
		e.setCursorScript(state.Script_BattleScript_WallyBallThrow)
	default:
		e.S.LastThrownBall = e.S.LastUsedItem
		odds := e.ComputeCaptureOdds(e.S.BattlerTarget, e.S.BattlerAttacker, e.S.LastUsedItem)
		if odds == captureGuaranteed || odds > 254 {
			e.finalizeCapture()
			return
		}
		shakeOdds := computeBallShakeOdds(odds)
		var shakes uint8
		for shakes = 0; shakes < uint8(state.Ball3ShakesSuccess); shakes++ {
			if e.S.RNG.RandomUniform(rng.RNGBallthrowShake, 0, 0xFFFF) >= shakeOdds {
				break
			}
		}
		if shakes == uint8(state.Ball3ShakesSuccess) {
			e.finalizeCapture()
			return
		}
		if !e.S.HasFetchedBall {
			e.S.LastUsedBall = e.S.LastUsedItem
		}
		e.S.BattleCommunication[constants.MultistringChooser] = shakes
		e.S.EmitEvent(state.BattleEvent{
			Kind:       state.EventBallThrow,
			Battler:    e.S.BattlerAttacker,
			Target:     e.S.BattlerTarget,
			Item:       e.S.LastThrownBall,
			BallResult: state.BallThrowResult(shakes),
		})
		e.setCursorScript(state.Script_BattleScript_ShakeBallThrow)
	}
}

func (e *Engine) cmdGiveCaughtMon(nextPC uint32) {
	caughtMon := e.S.GetBattlerMon(e.S.BattlerTarget)
	if caughtMon != nil && e.S.PlayerParty != nil {
		for i := 0; i < constants.PartySize; i++ {
			if e.S.PlayerParty[i].Box.EffectiveSpecies() == constants.SpeciesNone {
				e.S.PlayerParty[i] = *caughtMon
				break
			}
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetCaughtMonDexFlags(ins state.ScriptInstr, nextPC uint32) {
	e.setCursorPC(nextPC)
}
