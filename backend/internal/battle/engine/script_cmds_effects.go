// PBH Ref: src/battle_script_commands.c (ChangeStatBuffs, SetMoveEffect, SetNonVolatileStatus y comandos de efectos de movimiento)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// --- ChangeStatBuffs y Cmd_statbuffchange (PBH: src/battle_script_commands.c:7600-8055) ---

const (
	statChangeWorked    = 0
	statChangeDidntWork = 1
)

// ChangeStatBuffs aplica una modificación de etapa de estadística respetando Contrary, Simple,
// Mist, Clear Body/White Smoke/Full Metal Body/Clear Amulet, Flower Veil, Keen Eye/Hyper Cutter/Big Pecks,
// Mirror Armor, Opportunist y Mirror Herb (PBH: ChangeStatBuffs).
func (e *Engine) ChangeStatBuffs(
	battler constants.BattlerID,
	statValueWithSign uint8,
	statID constants.Stat,
	rawFlags uint16,
	_ uint8,
	failPC uint32,
) int {
	flags := constants.StatChangeFlag(rawFlags)
	allowPtr := flags&constants.StatChangeAllowPtr != 0
	mirrorArmored := flags&constants.StatChangeMirrorArmor != 0
	onlyChecking := flags&constants.StatChangeOnlyChecking != 0
	notProtectAffected := flags&constants.StatChangeNotProtectAffected != 0
	certain := flags&constants.StatChangeCertain != 0

	if statID == constants.StatHP || statID >= constants.NumBattleStats {
		return statChangeDidntWork
	}
	if !e.S.IsBattlerAlive(battler) {
		return statChangeDidntWork
	}

	battlerAbility := e.GetBattlerAbility(battler)
	isDecrease := state.StatBuffIsNegative(statValueWithSign)
	magnitude := int8(state.StatBuffValue(statValueWithSign))

	if battlerAbility == constants.AbilityContrary {
		isDecrease = !isDecrease
	}
	if battlerAbility == constants.AbilitySimple {
		magnitude *= 2
		if magnitude > 12 {
			magnitude = 12
		}
	}

	// Guardar texto del stat
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffStat, StatID: uint8(statID)}

	if isDecrease {
		// Inmunidad de bajadas por Sustituto, Mist, Clear Body / White Smoke / Full Metal Body / Clear Amulet, Flower Veil, Mirror Armor
		if !certain && !notProtectAffected && battler != e.S.BattlerAttacker && e.DoesSubstituteBlockMove(e.S.BattlerAttacker, battler, e.S.CurrentMove) {
			return statChangeDidntWork
		}
		side := e.S.GetBattlerSide(battler)
		if !certain && battler != e.S.BattlerAttacker && e.S.SideStatuses[side]&constants.SideStatusMist != 0 &&
			e.GetBattlerAbility(e.S.BattlerAttacker) != constants.AbilityInfiltrator {
			if allowPtr && failPC != state.InvalidPC {
				e.pushPC(failPC)
				e.S.Scripting.Battler = battler
				e.setCursorScript(state.Script_BattleScript_MistProtected)
			}
			return statChangeDidntWork
		}
		if !certain && battler != e.S.BattlerAttacker &&
			(battlerAbility == constants.AbilityClearBody || battlerAbility == constants.AbilityWhiteSmoke || battlerAbility == constants.AbilityFullMetalBody) {
			if allowPtr && failPC != state.InvalidPC {
				e.pushPC(failPC)
				e.S.Scripting.Battler = battler
				e.S.BattlerAbility = battler
				e.S.LastUsedAbility = battlerAbility
				e.S.RecordAbilityBattle(battler, battlerAbility)
				e.setCursorScript(state.Script_BattleScript_AbilityNoStatLoss)
			}
			return statChangeDidntWork
		}
		if !certain && battler != e.S.BattlerAttacker && e.GetBattlerHoldEffect(battler) == constants.HoldEffectClearAmulet {
			if allowPtr && failPC != state.InvalidPC {
				e.pushPC(failPC)
				e.S.Scripting.Battler = battler
				e.S.LastUsedItem = e.S.BattleMons[battler].Item
				e.S.RecordItemEffectBattle(battler, constants.HoldEffectClearAmulet)
				e.setCursorScript(state.Script_BattleScript_ItemNoStatLoss)
			}
			return statChangeDidntWork
		}
		if !certain && battler != e.S.BattlerAttacker {
			if fv := e.IsFlowerVeilProtected(battler); fv != 0 {
				if allowPtr && failPC != state.InvalidPC {
					e.pushPC(failPC)
					e.S.Scripting.Battler = battler
					e.S.BattlerAbility = constants.BattlerID(fv - 1)
					e.S.LastUsedAbility = constants.AbilityFlowerVeil
					e.setCursorScript(state.Script_BattleScript_FlowerVeilProtectsRet)
				}
				return statChangeDidntWork
			}
		}
		if !certain && (((battlerAbility == constants.AbilityKeenEye || battlerAbility == constants.AbilityMindsEye) && statID == constants.StatAcc) ||
			(e.S.BattleCfg.IlluminateEffect >= constants.Gen9 && battlerAbility == constants.AbilityIlluminate && statID == constants.StatAcc) ||
			(battlerAbility == constants.AbilityHyperCutter && statID == constants.StatAtk) ||
			(battlerAbility == constants.AbilityBigPecks && statID == constants.StatDef)) {
			if allowPtr && failPC != state.InvalidPC {
				e.pushPC(failPC)
				e.S.Scripting.Battler = battler
				e.S.BattlerAbility = battler
				e.S.LastUsedAbility = battlerAbility
				e.S.RecordAbilityBattle(battler, battlerAbility)
				e.setCursorScript(state.Script_BattleScript_AbilityNoSpecificStatLoss)
			}
			return statChangeDidntWork
		}
		if battlerAbility == constants.AbilityMirrorArmor && !mirrorArmored && e.S.BattlerAttacker != e.S.BattlerTarget && battler == e.S.BattlerTarget {
			if e.S.Snap.GetMoveEffect(e.S.CurrentMove) == constants.EffectPartingShot {
				e.S.Scripting.AnimTargetsHit = 1
			}
			if allowPtr && failPC != state.InvalidPC {
				e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), uint8(magnitude), true)
				e.pushPC(failPC)
				e.S.Scripting.Battler = battler
				e.S.BattlerAbility = battler
				e.S.RecordAbilityBattle(battler, battlerAbility)
				e.setCursorScript(state.Script_BattleScript_MirrorArmorReflect)
			}
			return statChangeDidntWork
		}

		// Aplicar disminución
		delta := -magnitude
		cur := e.S.BattleMons[battler].StatStages[statID]
		if cur == constants.MinStatStage+1 {
			delta = -1
		} else if cur == constants.MinStatStage+2 && delta < -2 {
			delta = -2
		}

		if delta == -2 {
			e.S.TextBuffs[1] = state.TextBuffValue{Kind: state.TextBuffString, StringID: constants.StringIDStatharshly}
		} else if delta <= -3 {
			e.S.TextBuffs[1] = state.TextBuffValue{Kind: state.TextBuffString, StringID: constants.StringIDSeverely}
		} else {
			e.S.TextBuffs[1] = state.TextBuffValue{Kind: state.TextBuffString, StringID: constants.StringIDEmptystring3}
		}

		if e.S.BattlerTarget == battler {
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgDefenderStatChanged)
		} else {
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgAttackerStatChanged)
		}

		if cur == constants.MinStatStage {
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStatWontChange)
			e.S.Scripting.StatChanger |= state.StatBuffNegative
			if !allowPtr {
				return statChangeDidntWork
			}
			return statChangeWorked
		}
		if onlyChecking {
			return statChangeWorked
		}

		e.S.BattleMons[battler].Volatiles.TryEjectPack = true
		e.S.ProtectStructs[battler].LashOutAffected = true
		e.S.Scripting.StatChanger |= state.StatBuffNegative
		e.S.SpecialStatuses[battler].ChangedStatsBattlerID = e.S.BattlerAttacker

		next := cur + delta
		if next < constants.MinStatStage {
			next = constants.MinStatStage
		}
		e.S.BattleMons[battler].StatStages[statID] = next
		e.S.EmitEvent(state.BattleEvent{
			Kind:    state.EventStatChange,
			Battler: battler,
			Value:   int32(delta),
		})
		return statChangeWorked
	}

	// Aumento de estadística
	delta := magnitude
	cur := e.S.BattleMons[battler].StatStages[statID]
	if cur == constants.MaxStatStage-1 {
		delta = 1
	} else if cur == constants.MaxStatStage-2 && delta > 2 {
		delta = 2
	}

	if delta == 2 {
		e.S.TextBuffs[1] = state.TextBuffValue{Kind: state.TextBuffString, StringID: constants.StringIDStatsharply}
	} else if delta >= 3 {
		e.S.TextBuffs[1] = state.TextBuffValue{Kind: state.TextBuffString, StringID: constants.StringIDDrastically}
	} else {
		e.S.TextBuffs[1] = state.TextBuffValue{Kind: state.TextBuffString, StringID: constants.StringIDEmptystring3}
	}

	if e.S.BattlerTarget == battler {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgDefenderStatChanged)
	} else {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgAttackerStatChanged)
	}

	if cur == constants.MaxStatStage {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStatWontChange)
		e.S.Scripting.StatChanger &^= state.StatBuffNegative
		if !allowPtr {
			return statChangeDidntWork
		}
		return statChangeWorked
	}
	if onlyChecking {
		return statChangeWorked
	}

	statInc := delta
	if cur+statInc > constants.MaxStatStage {
		statInc = constants.MaxStatStage - cur
	}
	e.S.ProtectStructs[battler].StatRaised = true
	e.S.Scripting.StatChanger &^= state.StatBuffNegative

	if statInc > 0 && statID >= constants.StatAtk {
		for idx := constants.BattlerID(0); uint8(idx) < e.S.BattlersCount; idx++ {
			if e.S.IsBattlerAlly(idx, battler) || !e.S.IsBattlerAlive(idx) {
				continue
			}
			if e.GetBattlerAbility(idx) == constants.AbilityOpportunist && e.S.ProtectStructs[battler].ActivateOpportunist == 0 {
				e.S.ProtectStructs[idx].ActivateOpportunist = 2
			}
			if e.GetBattlerHoldEffect(idx) == constants.HoldEffectMirrorHerb {
				e.S.ProtectStructs[idx].EatMirrorHerb = true
			}
			if e.S.ProtectStructs[idx].ActivateOpportunist == 2 || e.S.ProtectStructs[idx].EatMirrorHerb {
				e.S.QueuedStatBoosts[idx].Stats |= 1 << uint(statID-1)
				e.S.QueuedStatBoosts[idx].StatChanges[statID-1] += statInc
			}
		}
	}

	next := cur + delta
	if next > constants.MaxStatStage {
		next = constants.MaxStatStage
	}
	e.S.BattleMons[battler].StatStages[statID] = next
	e.S.EmitEvent(state.BattleEvent{
		Kind:    state.EventStatChange,
		Battler: battler,
		Value:   int32(delta),
	})
	return statChangeWorked
}

func (e *Engine) cmdStatBuffChange(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	flags := uint16(ins.Args[1])
	stats := uint8(ins.Args[2])
	before := e.S.ScriptCursor
	res := e.ChangeStatBuffs(
		b,
		state.StatBuffValueWithSign(e.S.Scripting.StatChanger),
		constants.Stat(state.StatBuffID(e.S.Scripting.StatChanger)),
		flags,
		stats,
		ins.TargetPC,
	)
	if res == statChangeWorked {
		e.setCursorPC(nextPC)
	} else if e.S.ScriptCursor == before {
		if ins.TargetPC != state.InvalidPC {
			e.jumpToTarget(ins)
		} else {
			e.setCursorPC(nextPC)
		}
	}
}

// TryResetBattlerStatChanges restablece las etapas de estadísticas de battler a DefaultStatStage (PBH: TryResetBattlerStatChanges).
func (e *Engine) TryResetBattlerStatChanges(battler constants.BattlerID) bool {
	changed := false
	e.S.BattleMons[battler].Volatiles.StockpileDef = 0
	e.S.BattleMons[battler].Volatiles.StockpileSpDef = 0
	for i := constants.Stat(0); i < constants.NumBattleStats; i++ {
		if e.S.BattleMons[battler].StatStages[i] != constants.DefaultStatStage {
			changed = true
		}
		e.S.BattleMons[battler].StatStages[i] = constants.DefaultStatStage
	}
	return changed
}

func (e *Engine) cmdNormaliseBuffs(nextPC uint32) {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		e.TryResetBattlerStatChanges(b)
	}
	e.setCursorPC(nextPC)
}

// --- Estados no volátiles y SetMoveEffect (PBH: src/battle_script_commands.c:2300-3770) ---

// SetNonVolatileStatus aplica un estado primario (Sueño, Veneno, Quemadura, Congelación, Parálisis, Tóxico, Helada)
// y salta al script de mensaje correspondiente (PBH: SetNonVolatileStatus).
func (e *Engine) SetNonVolatileStatus(effectBattler constants.BattlerID, effect constants.MoveEffect, returnPC uint32, fromAbility bool) {
	e.pushPC(returnPC)
	bm := &e.S.BattleMons[effectBattler]
	var script state.ScriptID

	switch effect {
	case constants.MoveEffectSleep:
		var turns uint32
		switch {
		case e.S.BattleCfg.SleepTurns >= constants.Gen5:
			turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 4)
		case e.S.BattleCfg.SleepTurns >= constants.Gen3:
			turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 5)
		default:
			turns = e.S.RNG.RandomUniform(rng.RNGSleepTurns, 2, 8)
		}
		bm.Status1 |= constants.Status1SleepTurn(turns)
		e.TryActivateSleepClause(effectBattler, uint8(e.S.BattlerPartyIndexes[effectBattler]))
		script = state.Script_BattleScript_MoveEffectSleep
	case constants.MoveEffectPoison:
		bm.Status1 |= constants.Status1Poison
		script = state.Script_BattleScript_MoveEffectPoison
	case constants.MoveEffectBurn:
		bm.Status1 |= constants.Status1Burn
		script = state.Script_BattleScript_MoveEffectBurn
	case constants.MoveEffectFreeze:
		bm.Status1 |= constants.Status1Freeze
		script = state.Script_BattleScript_MoveEffectFreeze
	case constants.MoveEffectParalysis:
		bm.Status1 |= constants.Status1Paralysis
		script = state.Script_BattleScript_MoveEffectParalysis
	case constants.MoveEffectToxic:
		bm.Status1 |= constants.Status1ToxicPoison
		script = state.Script_BattleScript_MoveEffectToxic
	case constants.MoveEffectFrostbite:
		bm.Status1 |= constants.Status1Frostbite
		script = state.Script_BattleScript_MoveEffectFrostbite
	default:
		e.BattleScriptPop()
		e.setCursorPC(returnPC)
		return
	}

	if mon := e.S.GetBattlerMon(effectBattler); mon != nil {
		mon.Status = bm.Status1
	}
	e.S.EmitEvent(state.BattleEvent{
		Kind:    state.EventStatusUpdate,
		Battler: effectBattler,
		Status:  bm.Status1,
	})
	if fromAbility {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStatusedByAbility)
	} else {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStatused)
	}
	e.S.Scripting.MoveEffect = constants.MoveEffectNone
	if effect == constants.MoveEffectPoison || effect == constants.MoveEffectToxic ||
		effect == constants.MoveEffectParalysis || effect == constants.MoveEffectBurn {
		e.S.Struct.SynchronizeMoveEffect = effect
	}
	if effect == constants.MoveEffectPoison || effect == constants.MoveEffectToxic {
		e.S.Struct.PoisonPuppeteerConfusion = true
	}
	e.setCursorScript(script)
}

func (e *Engine) isMoveEffectBlockedByTarget(ability constants.Ability) bool {
	if ability == constants.AbilityShieldDust {
		e.S.RecordAbilityBattle(e.S.BattlerTarget, ability)
		return true
	}
	if e.GetBattlerHoldEffect(e.S.BattlerTarget) == constants.HoldEffectCovertCloak {
		e.S.RecordItemEffectBattle(e.S.BattlerTarget, constants.HoldEffectCovertCloak)
		return true
	}
	return false
}

// SetMoveEffect ejecuta un efecto primario o secundario de movimiento (PBH: SetMoveEffect en src/battle_script_commands.c:2440-3660).
func (e *Engine) SetMoveEffect(battlerAtk, effectBattler constants.BattlerID, moveEffect constants.MoveEffect, nextPC uint32, flags constants.SetMoveEffectFlags) {
	primary := flags&constants.EffectPrimary != 0
	certain := flags&constants.EffectCertain != 0
	affectsUser := battlerAtk == effectBattler

	abAtk := e.GetBattlerAbility(battlerAtk)
	abEff := e.GetBattlerAbility(effectBattler)

	e.S.Scripting.Battler = battlerAtk
	e.S.EffectBattler = effectBattler

	if !primary && !affectsUser && e.isMoveEffectBlockedByTarget(abEff) {
		moveEffect = constants.MoveEffectNone
	} else if !primary && e.IsSheerForceAffected(e.S.CurrentMove, abAtk) &&
		!(moveEffect == constants.MoveEffectOrderUp && e.S.Struct.BattlerState[battlerAtk].CommanderSpecies != constants.SpeciesNone) {
		moveEffect = constants.MoveEffectNone
	} else if !e.S.IsBattlerAlive(effectBattler) {
		moveEffect = constants.MoveEffectNone
	} else if !affectsUser && e.DoesSubstituteBlockMove(battlerAtk, effectBattler, e.S.CurrentMove) {
		moveEffect = constants.MoveEffectNone
	}

	e.S.Scripting.MoveEffect = moveEffect

	// Mapeo compacto para efectos de cambio de estadística (ATK/DEF/SPD/SPATK/SPDEF/ACC/EVS +/-1..2)
	if statID, stages, isDown, ok := decodeStatMoveEffect(moveEffect); ok {
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), stages, isDown)
		var scFlags uint16
		if !isDown {
			scFlags = uint16(constants.StatChangeAllowPtr)
		}
		if certain {
			scFlags |= uint16(constants.StatChangeCertain)
		}
		if e.ChangeStatBuffs(effectBattler, state.StatBuffValueWithSign(e.S.Scripting.StatChanger), statID, scFlags, 0, nextPC) == statChangeWorked {
			e.pushPC(nextPC)
			if isDown {
				e.setCursorScript(state.Script_BattleScript_StatDown)
			} else {
				e.setCursorScript(state.Script_BattleScript_StatUp)
			}
			return
		}
		e.setCursorPC(nextPC)
		return
	}

	switch moveEffect {
	case constants.MoveEffectNone:
		e.setCursorPC(nextPC)
	case constants.MoveEffectSleep, constants.MoveEffectPoison, constants.MoveEffectBurn,
		constants.MoveEffectFreeze, constants.MoveEffectParalysis, constants.MoveEffectToxic, constants.MoveEffectFrostbite:
		if e.IsSafeguardProtected(battlerAtk, effectBattler, abAtk) && !primary {
			e.setCursorPC(nextPC)
		} else if e.CanSetNonVolatileStatus(battlerAtk, effectBattler, abAtk, abEff, moveEffect, state.ResultCheckTrigger) {
			e.SetNonVolatileStatus(effectBattler, moveEffect, nextPC, false)
		} else {
			e.setCursorPC(nextPC)
		}
	case constants.MoveEffectConfusion:
		if !e.CanBeConfused(effectBattler) || e.S.BattleMons[effectBattler].Volatiles.ConfusionTurns > 0 ||
			(e.IsSafeguardProtected(battlerAtk, effectBattler, abAtk) && !primary) {
			e.setCursorPC(nextPC)
		} else {
			maxTurns := uint32(e.S.BattleCfg.ConfusionTurns)
			if maxTurns < 2 {
				maxTurns = 4
			}
			e.S.BattleMons[effectBattler].Volatiles.ConfusionTurns = uint8(e.S.RNG.RandomUniform(rng.RNGConfusionTurns, 2, maxTurns))
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_MoveEffectConfusion)
		}
	case constants.MoveEffectFlinch:
		if abEff == constants.AbilityInnerFocus {
			if primary || certain {
				e.S.LastUsedAbility = constants.AbilityInnerFocus
				e.S.BattlerAbility = effectBattler
				e.S.RecordAbilityBattle(effectBattler, constants.AbilityInnerFocus)
				e.pushPC(nextPC)
				e.setCursorScript(state.Script_BattleScript_FlinchPrevention)
				return
			}
		} else if !e.S.BattleMons[effectBattler].Volatiles.Flinched &&
			!e.HasBattlerActedThisTurn(effectBattler) &&
			e.GetActiveGimmick(effectBattler) != state.GimmickDynamax {
			e.S.BattleMons[effectBattler].Volatiles.Flinched = true
		}
		e.setCursorPC(nextPC)
	case constants.MoveEffectTriAttack:
		pick := e.S.RNG.RandomUniform(rng.RNGTriAttack, 0, 2)
		var sub constants.MoveEffect
		switch pick {
		case 0:
			sub = constants.MoveEffectParalysis
		case 1:
			sub = constants.MoveEffectBurn
		default:
			sub = constants.MoveEffectFreezeOrFrostbite(e.S.BattleCfg.UseFrostbite)
		}
		e.SetMoveEffect(battlerAtk, effectBattler, sub, nextPC, flags)
	case constants.MoveEffectUproar:
		if e.S.BattleMons[battlerAtk].Volatiles.UproarTurns == 0 {
			e.S.BattleMons[battlerAtk].Volatiles.UproarTurns = 3
			e.S.BattleMons[battlerAtk].Volatiles.MultipleTurns = true
			e.S.LockedMoves[battlerAtk] = e.S.CurrentMove
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_MoveEffectUproar)
			return
		}
		e.setCursorPC(nextPC)
	case constants.MoveEffectPayday:
		e.S.PaydayMoney += uint16(e.S.BattleMons[battlerAtk].Level) * 5
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_MoveEffectPayDay)
	case constants.MoveEffectRecharge:
		e.S.BattleMons[battlerAtk].Volatiles.RechargeTimer = 2
		e.S.LockedMoves[battlerAtk] = e.S.CurrentMove
		e.setCursorPC(nextPC)
	case constants.MoveEffectRage:
		e.S.BattleMons[battlerAtk].Volatiles.Rage = true
		e.setCursorPC(nextPC)
	case constants.MoveEffectWrap:
		if !e.S.BattleMons[effectBattler].Volatiles.Wrapped {
			turns := uint8(e.S.RNG.RandomUniform(rng.RNGWrap, 4, 5))
			if e.GetBattlerHoldEffect(battlerAtk) == constants.HoldEffectGripClaw {
				turns = 7
			}
			e.S.BattleMons[effectBattler].Volatiles.Wrapped = true
			e.S.BattleMons[effectBattler].Volatiles.WrappedBy = battlerAtk
			e.S.BattleMons[effectBattler].Volatiles.WrappedMove = e.S.CurrentMove
			e.S.BattleMons[effectBattler].Volatiles.WrapTurns = turns
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_MoveEffectWrap)
			return
		}
		e.setCursorPC(nextPC)
	case constants.MoveEffectPreventEscape:
		if !e.S.BattleMons[effectBattler].Volatiles.EscapePrevention {
			e.S.BattleMons[effectBattler].Volatiles.EscapePrevention = true
			e.S.BattleMons[effectBattler].Volatiles.BattlerPreventingEscape = battlerAtk
		}
		e.setCursorPC(nextPC)
	case constants.MoveEffectRecoilHP25:
		if abAtk != constants.AbilityRockHead && abAtk != constants.AbilityMagicGuard {
			recoil := int32(e.GetNonDynamaxMaxHP(battlerAtk) / 4)
			e.S.SetPassiveDamageAmount(battlerAtk, recoil)
			e.pushPC(nextPC)
			e.setCursorScript(state.Script_BattleScript_MoveEffectRecoil)
			return
		}
		e.setCursorPC(nextPC)
	case constants.MoveEffectAllStatsUp:
		e.pushPC(nextPC)
		e.setCursorScript(state.Script_BattleScript_AllStatsUp)
	default:
		e.setCursorPC(nextPC)
	}
}

func decodeStatMoveEffect(eff constants.MoveEffect) (constants.Stat, uint8, bool, bool) {
	switch eff {
	case constants.MoveEffectAtkPlus1:
		return constants.StatAtk, 1, false, true
	case constants.MoveEffectDefPlus1:
		return constants.StatDef, 1, false, true
	case constants.MoveEffectSpdPlus1:
		return constants.StatSpeed, 1, false, true
	case constants.MoveEffectSpAtkPlus1:
		return constants.StatSpAtk, 1, false, true
	case constants.MoveEffectSpDefPlus1:
		return constants.StatSpDef, 1, false, true
	case constants.MoveEffectAccPlus1:
		return constants.StatAcc, 1, false, true
	case constants.MoveEffectEvsPlus1:
		return constants.StatEvasion, 1, false, true
	case constants.MoveEffectAtkMinus1:
		return constants.StatAtk, 1, true, true
	case constants.MoveEffectDefMinus1:
		return constants.StatDef, 1, true, true
	case constants.MoveEffectSpdMinus1:
		return constants.StatSpeed, 1, true, true
	case constants.MoveEffectSpAtkMinus1:
		return constants.StatSpAtk, 1, true, true
	case constants.MoveEffectSpDefMinus1:
		return constants.StatSpDef, 1, true, true
	case constants.MoveEffectAccMinus1:
		return constants.StatAcc, 1, true, true
	case constants.MoveEffectEvsMinus1:
		return constants.StatEvasion, 1, true, true
	case constants.MoveEffectAtkPlus2:
		return constants.StatAtk, 2, false, true
	case constants.MoveEffectDefPlus2:
		return constants.StatDef, 2, false, true
	case constants.MoveEffectSpdPlus2:
		return constants.StatSpeed, 2, false, true
	case constants.MoveEffectSpAtkPlus2:
		return constants.StatSpAtk, 2, false, true
	case constants.MoveEffectSpDefPlus2:
		return constants.StatSpDef, 2, false, true
	case constants.MoveEffectAccPlus2:
		return constants.StatAcc, 2, false, true
	case constants.MoveEffectEvsPlus2:
		return constants.StatEvasion, 2, false, true
	case constants.MoveEffectAtkMinus2:
		return constants.StatAtk, 2, true, true
	case constants.MoveEffectDefMinus2:
		return constants.StatDef, 2, true, true
	case constants.MoveEffectSpdMinus2:
		return constants.StatSpeed, 2, true, true
	case constants.MoveEffectSpAtkMinus2:
		return constants.StatSpAtk, 2, true, true
	case constants.MoveEffectSpDefMinus2:
		return constants.StatSpDef, 2, true, true
	case constants.MoveEffectAccMinus2:
		return constants.StatAcc, 2, true, true
	case constants.MoveEffectEvsMinus2:
		return constants.StatEvasion, 2, true, true
	default:
		return 0, 0, false, false
	}
}

func (e *Engine) cmdSetPreAttackAdditionalEffect(nextPC uint32) {
	n := e.S.Snap.GetMoveAdditionalEffectCount(e.S.CurrentMove)
	for i := 0; i < n; i++ {
		if ae, ok := e.S.Snap.GetMoveAdditionalEffectByID(e.S.CurrentMove, i); ok && ae.PreAttackEffect {
			target := e.S.BattlerTarget
			if ae.Self {
				target = e.S.BattlerAttacker
			}
			e.SetMoveEffect(e.S.BattlerAttacker, target, ae.MoveEffect, nextPC, constants.EffectPrimary)
			return
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetAdditionalEffects(nextPC uint32) {
	n := e.S.Snap.GetMoveAdditionalEffectCount(e.S.CurrentMove)
	for int(e.S.Struct.AdditionalEffectsCounter) < n {
		idx := int(e.S.Struct.AdditionalEffectsCounter)
		e.S.Struct.AdditionalEffectsCounter++
		ae, ok := e.S.Snap.GetMoveAdditionalEffectByID(e.S.CurrentMove, idx)
		if !ok || ae.PreAttackEffect || ae.OnChargeTurnOnly {
			continue
		}
		if e.S.Struct.MoveResultFlags[e.S.BattlerTarget]&constants.MoveResultNoEffect != 0 && !ae.Self {
			continue
		}
		chance := uint32(ae.Chance)
		if chance > 0 {
			if e.GetBattlerAbility(e.S.BattlerAttacker) == constants.AbilitySereneGrace {
				chance *= 2
			}
			if e.S.SideStatuses[e.S.GetBattlerSide(e.S.BattlerAttacker)]&constants.SideStatusRainbow != 0 {
				chance *= 2
			}
		}
		if chance == 0 || chance >= 100 || e.S.RNG.RandomPercentage(rng.RNGSecondaryEffect+rng.RandomTag(idx), int(chance)) {
			var flags constants.SetMoveEffectFlags
			if ae.Chance == 0 {
				flags |= constants.EffectPrimary
			}
			if chance >= 100 {
				flags |= constants.EffectCertain
			}
			target := e.S.BattlerTarget
			if ae.Self {
				target = e.S.BattlerAttacker
			}
			// Re-entrar al mismo PC al volver para procesar el resto de AdditionalEffects
			pc, _ := e.resolveCursorPC()
			e.SetMoveEffect(e.S.BattlerAttacker, target, ae.MoveEffect, pc, flags)
			return
		}
	}
	e.S.Struct.AdditionalEffectsCounter = 0
	e.S.Scripting.MoveEffect = constants.MoveEffectNone
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetEffectPrimary(ins state.ScriptInstr, nextPC uint32) {
	atk := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	effB := e.GetBattlerForBattleScript(uint8(ins.Args[1]))
	e.SetMoveEffect(atk, effB, e.S.Scripting.MoveEffect, nextPC, constants.EffectPrimary)
}

func (e *Engine) cmdSetEffectSecondary(ins state.ScriptInstr, nextPC uint32) {
	atk := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	effB := e.GetBattlerForBattleScript(uint8(ins.Args[1]))
	e.SetMoveEffect(atk, effB, e.S.Scripting.MoveEffect, nextPC, constants.NoFlags)
}

func (e *Engine) cmdClearVolatile(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	vol := constants.Volatile(ins.Args[1])
	e.SetMonVolatile(b, vol, 0)
	if vol == constants.VolatileMultipleTurns {
		e.S.ProtectStructs[b].ChargingTurn = false
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySelfConfusionDmgFormChange(nextPC uint32) {
	atk := e.S.BattlerAttacker
	ab := e.GetBattlerAbility(atk)
	wasDisguised := e.IsMimikyuDisguised(atk)
	if e.TryBattleFormChange(atk, constants.FormChangeBattleHitByConfusionSelfDmg, ab) {
		e.S.Scripting.Battler = atk
		e.pushScript(state.Script_BattleScript_MoveEnd)
		if ab == constants.AbilityDisguise {
			if e.S.BattleCfg.DisguiseHPLoss >= constants.Gen8 && wasDisguised {
				e.S.SetPassiveDamageAmount(atk, int32(e.GetNonDynamaxMaxHP(atk)/8))
			}
			e.setCursorScript(state.Script_BattleScript_BattlerFormChangeDisguise)
		} else {
			e.setCursorScript(state.Script_BattleScript_TargetFormChange)
		}
		return
	}
	e.setCursorPC(nextPC)
}

// --- Estados de campo, pantallas, trampas, protección, curación y transformaciones ---

func (e *Engine) cmdSetHealBlock(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.HealBlock {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.HealBlock = true
	e.S.BattleMons[def].Volatiles.HealBlockTimer = 5
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdFutureSightTargetFailure(ins state.ScriptInstr, nextPC uint32) {
	if !e.S.IsBattlerAlive(e.S.BattlerTarget) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetGravity(ins state.ScriptInstr, nextPC uint32) {
	if e.S.FieldStatuses&constants.StatusFieldGravity != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.FieldStatuses |= constants.StatusFieldGravity
	e.S.FieldTimers.GravityTimer = 5
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		v := &e.S.BattleMons[b].Volatiles
		v.MagnetRise = false
		v.MagnetRiseTimer = 0
		v.Telekinesis = false
		v.TelekinesisTimer = 0
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdRemoveItem(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.S.BattleMons[b].Item = constants.ItemNone
	e.CheckSetUnburden(b)
	e.setCursorPC(nextPC)
}

// CheckSetUnburden activa Liviano cuando el combatiente pierde su objeto (PBH: CheckSetUnburden).
func (e *Engine) CheckSetUnburden(battler constants.BattlerID) {
	if e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityUnburden) {
		e.S.BattleMons[battler].Volatiles.UnburdenActive = true
	}
}

func (e *Engine) cmdSetProtectLike(nextPC uint32) {
	atk := e.S.BattlerAttacker
	uses := e.S.BattleMons[atk].Volatiles.ConsecutiveMoveUses
	var denom uint16 = 1
	for i := uint8(0); i < uses && denom < 256; i++ {
		if e.S.BattleCfg.ProtectFailureRate >= constants.Gen5 {
			denom *= 3
		} else {
			denom *= 2
		}
	}
	if e.IsLastMonToMove(atk) || (uses > 0 && !e.S.RNG.RandomChance(rng.RNGProtectFail, 1, denom)) {
		e.S.BattleMons[atk].Volatiles.ConsecutiveMoveUses = 0
		e.S.Struct.MoveResultFlags[atk] |= constants.MoveResultFailed
		e.setCursorPC(nextPC)
		return
	}
	e.S.BattleMons[atk].Volatiles.ConsecutiveMoveUses++
	pm := model.ProtectNormal
	if e.S.Snap != nil {
		if m, ok := e.S.Snap.Moves[e.S.CurrentMove]; ok && m.Argument.ProtectMethod != model.ProtectNone {
			pm = m.Argument.ProtectMethod
		}
	}
	if e.S.Snap.GetMoveEffect(e.S.CurrentMove) == constants.EffectEndure {
		e.S.BattleMons[atk].Volatiles.Endured = true
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgBracedItself)
	} else {
		e.S.ProtectStructs[atk].Protected = uint8(pm)
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgProtectedItself)
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryExplosion(nextPC uint32) {
	if found := e.IsAbilityOnField(constants.AbilityDamp); found != 0 {
		e.S.BattlerAbility = constants.BattlerID(found - 1)
		e.S.LastUsedAbility = constants.AbilityDamp
		e.S.RecordAbilityBattle(e.S.BattlerAbility, constants.AbilityDamp)
		e.setCursorScript(state.Script_BattleScript_DampStopsExplosion)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetAtkHPToZero(nextPC uint32) {
	atk := e.S.BattlerAttacker
	e.S.BattleMons[atk].HP = 0
	if mon := e.S.GetBattlerMon(atk); mon != nil {
		mon.HP = 0
	}
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventHPUpdate, Battler: atk, Value: 0, MaxValue: int32(e.S.BattleMons[atk].MaxHP)})
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryHealHalfHealth(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	if e.S.IsBattlerAtMaxHP(b) {
		e.jumpToTarget(ins)
		return
	}
	maxHP := e.GetNonDynamaxMaxHP(b)
	heal := int32((maxHP + 1) / 2)
	e.S.SetHealAmount(b, heal)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetFieldWeather(nextPC uint32) {
	atk := e.S.BattlerAttacker
	he := e.GetBattlerHoldEffect(atk)
	var newWeather constants.BattleWeatherFlag
	var turns uint8 = 5
	switch e.S.CurrentMove {
	case constants.MoveRainDance:
		newWeather = constants.BWeatherRainNormal
		if he == constants.HoldEffectDampRock {
			turns = 8
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedRain)
	case constants.MoveSunnyDay:
		newWeather = constants.BWeatherSunNormal
		if he == constants.HoldEffectHeatRock {
			turns = 8
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedSunlight)
	case constants.MoveSandstorm:
		newWeather = constants.BWeatherSandstorm
		if he == constants.HoldEffectSmoothRock {
			turns = 8
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedSandstorm)
	case constants.MoveHail:
		newWeather = constants.BWeatherHail
		if he == constants.HoldEffectIcyRock {
			turns = 8
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedHail)
	case constants.MoveSnowscape, constants.MoveChillyReception:
		newWeather = constants.BWeatherSnow
		if he == constants.HoldEffectIcyRock {
			turns = 8
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgStartedSnow)
	}
	if e.S.BattleWeather&constants.BWeatherPrimalAny != 0 || e.S.BattleWeather == newWeather || newWeather == 0 {
		e.setCursorScript(state.Script_BattleScript_ButItFailed)
		return
	}
	e.S.BattleWeather = newWeather
	e.S.Struct.WeatherDuration = turns
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventWeatherChange, Value: int32(newWeather)})
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetReflect(nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerAttacker)
	if e.S.SideStatuses[side]&constants.SideStatusReflect != 0 {
		e.S.Struct.MoveResultFlags[e.S.BattlerAttacker] |= constants.MoveResultFailed
		e.setCursorPC(nextPC)
		return
	}
	e.S.SideStatuses[side] |= constants.SideStatusReflect
	turns := uint16(5)
	if e.GetBattlerHoldEffect(e.S.BattlerAttacker) == constants.HoldEffectLightClay {
		turns = 8
	}
	e.S.SideTimers[side].ReflectTimer = turns
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetLightScreen(nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerAttacker)
	if e.S.SideStatuses[side]&constants.SideStatusLightScreen != 0 {
		e.S.Struct.MoveResultFlags[e.S.BattlerAttacker] |= constants.MoveResultFailed
		e.setCursorPC(nextPC)
		return
	}
	e.S.SideStatuses[side] |= constants.SideStatusLightScreen
	turns := uint16(5)
	if e.GetBattlerHoldEffect(e.S.BattlerAttacker) == constants.HoldEffectLightClay {
		turns = 8
	}
	e.S.SideTimers[side].LightScreenTimer = turns
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetSeeded(nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.Struct.MoveResultFlags[def]&constants.MoveResultNoEffect != 0 ||
		e.S.BattleMons[def].Volatiles.LeechSeed != 0 ||
		e.HasAnyType(def, false, constants.TypeGrass) {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgLeechSeedFail)
		e.setCursorPC(nextPC)
		return
	}
	e.S.BattleMons[def].Volatiles.LeechSeed = e.S.BattlerAttacker + 1
	e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgLeechSeedSet)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdManipulateDamage(ins state.ScriptInstr, nextPC uint32) {
	mode := ins.Args[0]
	if mode == constants.Dmg1EighthTargetHP {
		e.S.SetPassiveDamageAmount(e.S.BattlerTarget, int32(e.GetNonDynamaxMaxHP(e.S.BattlerTarget)/8))
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetRest(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	ab := e.GetBattlerAbility(atk)
	if e.S.IsBattlerAtMaxHP(atk) || ab == constants.AbilityInsomnia || ab == constants.AbilityVitalSpirit ||
		e.IsElectricTerrainAffected(atk, ab, e.GetBattlerHoldEffect(atk), e.S.FieldStatuses) ||
		e.IsMistyTerrainAffected(atk, ab, e.GetBattlerHoldEffect(atk), e.S.FieldStatuses) ||
		e.UproarWakeUpCheck(atk) {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Status1 = constants.Status1SleepTurn(3)
	if mon := e.S.GetBattlerMon(atk); mon != nil {
		mon.Status = e.S.BattleMons[atk].Status1
	}
	e.S.SetHealAmount(atk, int32(e.S.BattleMons[atk].MaxHP))
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdStockpile(nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.BattleMons[atk].Volatiles.StockpileCounter >= 3 {
		e.S.Struct.MoveResultFlags[atk] |= constants.MoveResultFailed
		e.setCursorPC(nextPC)
		return
	}
	e.S.BattleMons[atk].Volatiles.StockpileCounter++
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffNumber, IntValue: int32(e.S.BattleMons[atk].Volatiles.StockpileCounter)}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdStockpileToBaseDamage(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.BattleMons[atk].Volatiles.StockpileCounter == 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMovePower = uint16(e.S.BattleMons[atk].Volatiles.StockpileCounter) * 100
	e.S.BattleMons[atk].Volatiles.StockpileCounter = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdStockpileToHPHeal(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	cnt := e.S.BattleMons[atk].Volatiles.StockpileCounter
	if cnt == 0 || e.S.IsBattlerAtMaxHP(atk) {
		e.jumpToTarget(ins)
		return
	}
	var frac uint32 = 4
	if cnt == 2 {
		frac = 2
	} else if cnt >= 3 {
		frac = 1
	}
	e.S.SetHealAmount(atk, int32(e.GetNonDynamaxMaxHP(atk)/frac))
	e.S.BattleMons[atk].Volatiles.StockpileCounter = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetBide(nextPC uint32) {
	atk := e.S.BattlerAttacker
	e.S.BattleMons[atk].Volatiles.BideTurns = 2
	e.S.BattleMons[atk].Volatiles.MultipleTurns = true
	e.S.LockedMoves[atk] = e.S.CurrentMove
	e.S.BideDmg[atk] = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTwoTurnMovesChargeStringAndAnim(nextPC uint32) {
	e.S.BattleMons[e.S.BattlerAttacker].Volatiles.MultipleTurns = true
	e.S.LockedMoves[e.S.BattlerAttacker] = e.S.CurrentMove
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryNonVolatileStatus(nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	abAtk := e.GetBattlerAbility(atk)
	abDef := e.GetBattlerAbility(def)
	eff := constants.MoveEffectNone
	if e.S.Snap != nil {
		if m, ok := e.S.Snap.Moves[e.S.CurrentMove]; ok {
			eff = m.Argument.NonVolatileStatus
		}
	}
	if !e.CanSetNonVolatileStatus(atk, def, abAtk, abDef, eff, state.ResultRunScript) {
		return
	}
	if e.DoesSubstituteBlockMove(atk, def, e.S.CurrentMove) {
		e.setCursorScript(state.Script_BattleScript_ButItFailed)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryConversionTypeChange(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	t := e.S.Snap.GetMoveType(e.S.BattleMons[atk].Moves[0])
	if t == constants.TypeNone || e.HasAnyType(atk, false, t) {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].SetType(t)
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffType, TypeID: t}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryKO(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	if e.GetBattlerAbility(def) == constants.AbilitySturdy || e.S.BattleMons[atk].Level < e.S.BattleMons[def].Level {
		e.jumpToTarget(ins)
		return
	}
	e.S.Struct.MoveDamage[def] = int16(e.S.BattleMons[def].HP)
	e.S.Struct.MoveResultFlags[def] |= constants.MoveResultOneHitKO
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCheckNonVolatileTrigger(ins state.ScriptInstr, nextPC uint32) {
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCopyBideDmg(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.BideDmg[atk] == 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.Struct.MoveDamage[e.S.BattlerTarget] = int16(e.S.BideDmg[atk] * 2)
	e.S.BideDmg[atk] = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryInfatuating(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	if !e.AreBattlersOfOppositeGender(atk, def) || e.S.BattleMons[def].Volatiles.Infatuation != 0 ||
		e.GetBattlerAbility(def) == constants.AbilityOblivious {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.Infatuation = constants.BattlerID(constants.InfatuatedWith(atk))
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdUpdateStatusIcon(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventStatusUpdate, Battler: b, Status: e.S.BattleMons[b].Status1})
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetMist(nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerAttacker)
	if e.S.SideStatuses[side]&constants.SideStatusMist != 0 {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMistFailed)
	} else {
		e.S.SideStatuses[side] |= constants.SideStatusMist
		e.S.SideTimers[side].MistTimer = 5
		e.S.BattleCommunication[constants.MultistringChooser] = 0
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetFocusEnergy(nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.BattleMons[atk].Volatiles.FocusEnergy {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgFocusEnergyFailed)
	} else {
		e.S.BattleMons[atk].Volatiles.FocusEnergy = true
		e.S.BattleCommunication[constants.MultistringChooser] = 0
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTransformDataExecution(nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	if e.S.BattleMons[atk].Volatiles.Transformed || e.S.BattleMons[def].Volatiles.Transformed ||
		e.S.BattleMons[def].Volatiles.Substitute {
		e.S.Struct.MoveResultFlags[atk] |= constants.MoveResultFailed
		e.setCursorPC(nextPC)
		return
	}
	dst := &e.S.BattleMons[atk]
	src := &e.S.BattleMons[def]
	dst.Volatiles.Transformed = true
	dst.Volatiles.TransformedMonSpecies = src.Species
	dst.Volatiles.TransformedMonPID = src.Personality
	dst.Species = src.Species
	dst.Attack = src.Attack
	dst.Defense = src.Defense
	dst.SpAttack = src.SpAttack
	dst.SpDefense = src.SpDefense
	dst.Speed = src.Speed
	dst.Types = src.Types
	dst.Ability = src.Ability
	dst.StatStages = src.StatStages
	for i := 0; i < constants.MaxMonMoves; i++ {
		dst.Moves[i] = src.Moves[i]
		if src.Moves[i] != constants.MoveNone {
			dst.PP[i] = 5
		} else {
			dst.PP[i] = 0
		}
	}
	e.S.Struct.AnyMonHasTransformed = true
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetSubstitute(nextPC uint32) {
	atk := e.S.BattlerAttacker
	cost := e.GetNonDynamaxMaxHP(atk) / 4
	if e.S.BattleMons[atk].Volatiles.Substitute || uint32(e.S.BattleMons[atk].HP) <= cost || cost == 0 {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgSubstituteFailed)
		e.setCursorPC(nextPC)
		return
	}
	e.S.BattleMons[atk].Volatiles.Substitute = true
	e.S.BattleMons[atk].Volatiles.SubstituteHP = uint8(min(cost, 255))
	e.S.SetPassiveDamageAmount(atk, int32(cost))
	e.S.BattleCommunication[constants.MultistringChooser] = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdMimicAttackCopy(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	lastMove := e.S.LastMoves[def]
	if lastMove == constants.MoveNone || lastMove == constants.MoveStruggle {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Moves[e.S.CurrMovePos] = lastMove
	e.S.BattleMons[atk].PP[e.S.CurrMovePos] = 5
	e.S.BattleMons[atk].Volatiles.MimickedMoves |= 1 << e.S.CurrMovePos
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: lastMove}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetCalledMove(ins state.ScriptInstr, nextPC uint32) {
	switch e.S.Snap.GetMoveEffect(e.S.CurrentMove) {
	case constants.EffectNaturePower:
		e.S.CalledMove = e.GetNaturePowerMove()
	case constants.EffectMirrorMove:
		if e.S.Struct.LastTakenMove[e.S.BattlerAttacker] == constants.MoveNone {
			e.jumpToTarget(ins)
			return
		}
		e.S.CalledMove = e.S.Struct.LastTakenMove[e.S.BattlerAttacker]
	default:
		if e.S.LastUsedMove == constants.MoveNone {
			e.jumpToTarget(ins)
			return
		}
		e.S.CalledMove = e.S.LastUsedMove
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdDisableLastUsedAttack(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	last := e.S.LastMoves[def]
	if last == constants.MoveNone || e.S.BattleMons[def].Volatiles.DisabledMove != constants.MoveNone {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.DisabledMove = last
	e.S.BattleMons[def].Volatiles.DisableTimer = 4
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffMove, MoveID: last}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetEncore(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	last := e.S.LastMoves[def]
	if last == constants.MoveNone || e.S.BattleMons[def].Volatiles.EncoredMove != constants.MoveNone {
		e.jumpToTarget(ins)
		return
	}
	for pos := uint8(0); pos < constants.MaxMonMoves; pos++ {
		if e.S.BattleMons[def].Moves[pos] == last && e.S.BattleMons[def].PP[pos] > 0 {
			e.S.BattleMons[def].Volatiles.EncoredMove = last
			e.S.BattleMons[def].Volatiles.EncoredMovePos = pos
			e.S.BattleMons[def].Volatiles.EncoreTimer = 3
			e.setCursorPC(nextPC)
			return
		}
	}
	e.jumpToTarget(ins)
}

func (e *Engine) cmdPainSplitDmgCalc(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	avg := (uint32(e.S.BattleMons[atk].HP) + uint32(e.S.BattleMons[def].HP)) / 2
	if avg == 0 {
		avg = 1
	}
	e.S.Struct.PassiveHPUpdate[atk] = int16(int32(e.S.BattleMons[atk].HP) - int32(avg))
	e.S.Struct.PassiveHPUpdate[def] = int16(int32(e.S.BattleMons[def].HP) - int32(avg))
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetTypeToRandomResistance(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	lastType := e.S.LastHitByType[atk]
	if lastType == constants.TypeNone {
		e.jumpToTarget(ins)
		return
	}
	var candidates []constants.Type
	for t := constants.TypeNormal; t <= constants.TypeFairy; t++ {
		if t == constants.TypeMystery || e.HasAnyType(atk, false, t) {
			continue
		}
		if e.RawTypeModifier(lastType, t) < mathutil.UQ4_12One {
			candidates = append(candidates, t)
		}
	}
	if len(candidates) == 0 {
		e.jumpToTarget(ins)
		return
	}
	pick := candidates[e.S.RNG.RandomUniform(rng.RNGRandomTarget, 0, uint32(len(candidates)-1))]
	e.S.BattleMons[atk].SetType(pick)
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffType, TypeID: pick}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetAlwaysHitFlag(nextPC uint32) {
	def := e.S.BattlerTarget
	e.S.BattleMons[def].Volatiles.LockOn = 2
	e.S.BattleMons[def].Volatiles.BattlerWithSureHit = e.S.BattlerAttacker
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCopyMovePermanently(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	last := e.S.LastMoves[def]
	if last == constants.MoveNone || last == constants.MoveStruggle || last == constants.MoveSketch {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Moves[e.S.CurrMovePos] = last
	pp := e.S.Snap.GetMovePP(last)
	e.S.BattleMons[atk].PP[e.S.CurrMovePos] = pp
	if mon := e.S.GetBattlerMon(atk); mon != nil {
		mon.Box.Moves[e.S.CurrMovePos] = last
		mon.Box.PP[e.S.CurrMovePos] = pp
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetTailwind(ins state.ScriptInstr, nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerAttacker)
	if e.S.SideStatuses[side]&constants.SideStatusTailwind != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.SideStatuses[side] |= constants.SideStatusTailwind
	e.S.SideTimers[side].TailwindTimer = 4
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySpitePPReduce(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	last := e.S.LastMoves[def]
	for i := 0; i < constants.MaxMonMoves; i++ {
		if e.S.BattleMons[def].Moves[i] == last && e.S.BattleMons[def].PP[i] > 0 {
			drop := uint8(4)
			if e.S.BattleMons[def].PP[i] < drop {
				drop = e.S.BattleMons[def].PP[i]
			}
			e.S.BattleMons[def].PP[i] -= drop
			if mon := e.S.GetBattlerMon(def); mon != nil && e.S.MoveIsPermanent(def, uint8(i)) {
				mon.Box.PP[i] = e.S.BattleMons[def].PP[i]
			}
			e.setCursorPC(nextPC)
			return
		}
	}
	e.jumpToTarget(ins)
}

func (e *Engine) cmdHealPartyStatus(nextPC uint32) {
	atk := e.S.BattlerAttacker
	party := e.S.GetBattlerParty(atk)
	if party != nil {
		for i := 0; i < constants.PartySize; i++ {
			party[i].Status = constants.Status1None
		}
	}
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.IsBattlerAlly(atk, b) {
			e.S.BattleMons[b].Status1 = constants.Status1None
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCurseTarget(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.Cursed {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.Cursed = true
	e.S.SetPassiveDamageAmount(e.S.BattlerAttacker, int32(e.GetNonDynamaxMaxHP(e.S.BattlerAttacker)/2))
	e.setCursorPC(nextPC)
}

func (e *Engine) pushHazardToQueue(side constants.BattleSide, hazard constants.Hazards) {
	for i := uint8(0); i < e.S.Struct.NumHazards[side]; i++ {
		if e.S.Struct.HazardsQueue[side][i] == hazard {
			return
		}
	}
	if int(e.S.Struct.NumHazards[side]) < len(e.S.Struct.HazardsQueue[side]) {
		e.S.Struct.HazardsQueue[side][e.S.Struct.NumHazards[side]] = hazard
		e.S.Struct.NumHazards[side]++
	}
}

func (e *Engine) isHazardOnSide(side constants.BattleSide, hazard constants.Hazards) bool {
	for i := uint8(0); i < e.S.Struct.NumHazards[side]; i++ {
		if e.S.Struct.HazardsQueue[side][i] == hazard {
			return true
		}
	}
	return false
}

func (e *Engine) cmdTrySetSpikes(ins state.ScriptInstr, nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerTarget)
	if e.S.SideTimers[side].SpikesAmount >= 3 {
		e.jumpToTarget(ins)
		return
	}
	e.S.SideTimers[side].SpikesAmount++
	e.pushHazardToQueue(side, constants.HazardsSpikes)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetToxicSpikes(ins state.ScriptInstr, nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerTarget)
	if e.S.SideTimers[side].ToxicSpikesAmount >= 2 {
		e.jumpToTarget(ins)
		return
	}
	e.S.SideTimers[side].ToxicSpikesAmount++
	e.pushHazardToQueue(side, constants.HazardsToxicSpikes)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetStealthRock(ins state.ScriptInstr, nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerTarget)
	if e.isHazardOnSide(side, constants.HazardsStealthRock) {
		e.jumpToTarget(ins)
		return
	}
	e.pushHazardToQueue(side, constants.HazardsStealthRock)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetStickyWeb(ins state.ScriptInstr, nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerTarget)
	if e.isHazardOnSide(side, constants.HazardsStickyWeb) {
		e.jumpToTarget(ins)
		return
	}
	e.S.SideTimers[side].StickyWebBattlerID = e.S.BattlerAttacker
	e.S.SideTimers[side].StickyWebBattlerSide = e.S.GetBattlerSide(e.S.BattlerAttacker)
	e.pushHazardToQueue(side, constants.HazardsStickyWeb)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetVolatile(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	e.SetMonVolatile(b, constants.Volatile(ins.Args[1]), 1)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetVolatile(ins state.ScriptInstr, nextPC uint32) {
	b := e.GetBattlerForBattleScript(uint8(ins.Args[0]))
	vol := constants.Volatile(ins.Args[1])
	if e.GetBattlerVolatile(b, vol) != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.SetMonVolatile(b, vol, 1)
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetPerishSong(ins state.ScriptInstr, nextPC uint32) {
	affected := false
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if !e.S.IsBattlerAlive(b) || e.S.BattleMons[b].Volatiles.PerishSong || e.GetBattlerAbility(b) == constants.AbilitySoundproof {
			continue
		}
		e.S.BattleMons[b].Volatiles.PerishSong = true
		e.S.BattleMons[b].Volatiles.PerishSongTimer = 4
		affected = true
	}
	if !affected {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetEmbargo(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.Embargo {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.Embargo = true
	e.S.BattleMons[def].Volatiles.EmbargoTimer = 5
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdPresentDamageCalculation(nextPC uint32) {
	r := e.S.RNG.RandomUniform(rng.RNGPresent, 0, 99)
	switch {
	case r < 40:
		e.S.Struct.PresentBasePower = 40
	case r < 70:
		e.S.Struct.PresentBasePower = 80
	case r < 80:
		e.S.Struct.PresentBasePower = 120
	default:
		e.S.Struct.PresentBasePower = 0
		e.S.SetHealAmount(e.S.BattlerTarget, int32(e.GetNonDynamaxMaxHP(e.S.BattlerTarget)/4))
		e.setCursorScript(state.Script_BattleScript_PresentHealTarget)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetSafeguard(nextPC uint32) {
	side := e.S.GetBattlerSide(e.S.BattlerAttacker)
	if e.S.SideStatuses[side]&constants.SideStatusSafeguard == 0 {
		e.S.SideStatuses[side] |= constants.SideStatusSafeguard
		e.S.SideTimers[side].SafeguardTimer = 5
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryActivateItem(ins state.ScriptInstr, nextPC uint32) {
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdHalveHP(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	half := e.GetNonDynamaxMaxHP(atk) / 2
	if uint32(e.S.BattleMons[atk].HP) <= half || e.S.BattleMons[atk].StatStages[constants.StatAtk] >= constants.MaxStatStage {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].StatStages[constants.StatAtk] = constants.MaxStatStage
	e.S.SetPassiveDamageAmount(atk, int32(half))
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCopyFoeStats(nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	e.S.BattleMons[atk].StatStages = e.S.BattleMons[def].StatStages
	e.S.BattleMons[atk].Volatiles.FocusEnergy = e.S.BattleMons[def].Volatiles.FocusEnergy
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdRapidSpinFree(nextPC uint32) {
	atk := e.S.BattlerAttacker
	e.S.BattleMons[atk].Volatiles.Wrapped = false
	e.S.BattleMons[atk].Volatiles.LeechSeed = 0
	side := e.S.GetBattlerSide(atk)
	e.S.SideTimers[side].SpikesAmount = 0
	e.S.SideTimers[side].ToxicSpikesAmount = 0
	e.S.Struct.HazardsQueue[side] = [constants.HazardsMaxCount]constants.Hazards{}
	e.S.Struct.NumHazards[side] = 0
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdRecoverBasedOnSunlight(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.IsBattlerAtMaxHP(atk) {
		e.jumpToTarget(ins)
		return
	}
	maxHP := e.GetNonDynamaxMaxHP(atk)
	var heal uint32
	switch {
	case !e.HasWeatherEffect() || e.S.BattleWeather == constants.BWeatherNone:
		heal = maxHP / 2
	case e.IsBattlerWeatherAffected(atk, constants.BWeatherSun):
		heal = (maxHP * 2) / 3
	default:
		heal = maxHP / 4
	}
	e.S.SetHealAmount(atk, int32(heal))
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetFutureAttack(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.Struct.FutureSight[def].Counter != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.Struct.FutureSight[def] = state.FutureSight{
		Counter:      3,
		BattlerIndex: e.S.BattlerAttacker,
		PartyIndex:   uint8(e.S.BattlerPartyIndexes[e.S.BattlerAttacker]),
		Move:         e.S.CurrentMove,
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryDoBeatUp(ins state.ScriptInstr, nextPC uint32) {
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetSemiInvulnerableBit(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	clearBit := ins.Args[0] != 0
	if clearBit {
		e.S.BattleMons[atk].Volatiles.SemiInvulnerable = constants.StateNone
	} else {
		switch e.S.CurrentMove {
		case constants.MoveDig:
			e.S.BattleMons[atk].Volatiles.SemiInvulnerable = constants.StateUnderground
		case constants.MoveDive:
			e.S.BattleMons[atk].Volatiles.SemiInvulnerable = constants.StateUnderwater
		case constants.MovePhantomForce, constants.MoveShadowForce:
			e.S.BattleMons[atk].Volatiles.SemiInvulnerable = constants.StatePhantomForce
		default:
			e.S.BattleMons[atk].Volatiles.SemiInvulnerable = constants.StateOnAir
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryMemento(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	ab := e.GetBattlerAbility(def)
	if !e.CompareStat(def, constants.StatAtk, constants.MinStatStage, constants.CmpGreaterThan, ab) &&
		!e.CompareStat(def, constants.StatSpAtk, constants.MinStatStage, constants.CmpGreaterThan, ab) {
		e.jumpToTarget(ins)
		return
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetForcedTarget(nextPC uint32) {
	atk := e.S.BattlerAttacker
	side := e.S.GetBattlerSide(atk)
	e.S.SideTimers[side].FollowMeTimer = 1
	e.S.SideTimers[side].FollowMeTarget = atk
	e.S.SideTimers[side].FollowMePowder = e.S.CurrentMove == constants.MoveRagePowder
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdCureStatusWithMove(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.BattleMons[atk].Status1&(constants.Status1Burn|constants.Status1Paralysis|constants.Status1PsnAny) == 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Status1 = constants.Status1None
	if mon := e.S.GetBattlerMon(atk); mon != nil {
		mon.Status = constants.Status1None
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetTorment(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.Torment {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.Torment = true
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetTaunt(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.TauntTimer > 0 || e.GetBattlerAbility(def) == constants.AbilityOblivious {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.TauntTimer = 3
	if !e.HasBattlerActedThisTurn(def) {
		e.S.BattleMons[def].Volatiles.TauntTimer = 4
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetHelpingHand(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if !e.S.IsDoubleBattle() || !e.S.IsBattlerAlive(def) || e.HasBattlerActedThisTurn(def) {
		e.jumpToTarget(ins)
		return
	}
	e.S.ProtectStructs[def].HelpingHand++
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySwapItems(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	i1 := e.S.BattleMons[atk].Item
	i2 := e.S.BattleMons[def].Item
	if (i1 == constants.ItemNone && i2 == constants.ItemNone) ||
		!e.CanBattlerGetOrLoseItem(atk, def, i1) || !e.CanBattlerGetOrLoseItem(def, atk, i2) ||
		e.GetBattlerAbility(def) == constants.AbilityStickyHold {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Item, e.S.BattleMons[def].Item = i2, i1
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryCopyAbility(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	abDef := e.S.BattleMons[def].Ability
	if abDef == constants.AbilityNone || abDef == e.S.BattleMons[atk].Ability {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Ability = abDef
	e.S.LastUsedAbility = abDef
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryWish(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.Struct.Wish[atk].Counter != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.Struct.Wish[atk] = state.Wish{
		Counter: 2,
		PartyID: uint8(e.S.BattlerPartyIndexes[atk]),
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetGastroAcid(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.GastroAcid {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.GastroAcid = true
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetYawn(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.Yawn != 0 || !e.CanBeSlept(e.S.BattlerAttacker, def, e.GetBattlerAbility(def), state.BlockedBySleepClause) {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.Yawn = 2
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetRoom(ins state.ScriptInstr, nextPC uint32) {
	var flag constants.FieldStatus
	var timer *uint16
	switch e.S.Snap.GetMoveEffect(e.S.CurrentMove) {
	case constants.EffectTrickRoom:
		flag = constants.StatusFieldTrickRoom
		timer = &e.S.FieldTimers.TrickRoomTimer
	case constants.EffectMagicRoom:
		flag = constants.StatusFieldMagicRoom
		timer = &e.S.FieldTimers.MagicRoomTimer
	case constants.EffectWonderRoom:
		flag = constants.StatusFieldWonderRoom
		timer = &e.S.FieldTimers.WonderRoomTimer
	default:
		e.setCursorPC(nextPC)
		return
	}
	if e.S.FieldStatuses&flag != 0 {
		e.S.FieldStatuses &^= flag
		*timer = 0
	} else {
		e.S.FieldStatuses |= flag
		*timer = 5
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySwapAbilities(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	e.S.BattleMons[atk].Ability, e.S.BattleMons[def].Ability = e.S.BattleMons[def].Ability, e.S.BattleMons[atk].Ability
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryImprison(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	if e.S.BattleMons[atk].Volatiles.Imprison {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Volatiles.Imprison = true
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetMagicCoat(ins state.ScriptInstr, nextPC uint32) {
	e.S.ProtectStructs[e.S.BattlerAttacker].BounceMove = true
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTrySetSnatch(ins state.ScriptInstr, nextPC uint32) {
	e.S.ProtectStructs[e.S.BattlerAttacker].StealMove = true
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdPickup(nextPC uint32) {
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetTypeBasedHalvers(ins state.ScriptInstr, nextPC uint32) {
	var flag constants.FieldStatus
	var timer *uint16
	if e.S.Snap.GetMoveEffect(e.S.CurrentMove) == constants.EffectMudSport {
		flag = constants.StatusFieldMudSport
		timer = &e.S.FieldTimers.MudSportTimer
	} else {
		flag = constants.StatusFieldWaterSport
		timer = &e.S.FieldTimers.WaterSportTimer
	}
	if e.S.FieldStatuses&flag != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.FieldStatuses |= flag
	*timer = 5
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdTryRecycleItem(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	ps := e.S.GetBattlerPartyState(atk)
	if e.S.BattleMons[atk].Item != constants.ItemNone || ps == nil || ps.UsedHeldItem == constants.ItemNone {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[atk].Item = ps.UsedHeldItem
	ps.UsedHeldItem = constants.ItemNone
	e.S.LastUsedItem = e.S.BattleMons[atk].Item
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetTypeToEnvironment(ins state.ScriptInstr, nextPC uint32) {
	info := state.ResolveBattleEnvironmentInfo(e.S.Snap, e.S.BattleEnvironment, e.S.BattleCfg)
	t := info.CamouflageType
	switch {
	case e.S.FieldStatuses&constants.StatusFieldElectricTerrain != 0:
		t = constants.TypeElectric
	case e.S.FieldStatuses&constants.StatusFieldGrassyTerrain != 0:
		t = constants.TypeGrass
	case e.S.FieldStatuses&constants.StatusFieldMistyTerrain != 0:
		t = constants.TypeFairy
	case e.S.FieldStatuses&constants.StatusFieldPsychicTerrain != 0:
		t = constants.TypePsychic
	}
	if e.HasAnyType(e.S.BattlerAttacker, false, t) {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[e.S.BattlerAttacker].SetType(t)
	e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffType, TypeID: t}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdPursuitDoubles(ins state.ScriptInstr, nextPC uint32) {
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSnatchSetBattlers(nextPC uint32) {
	e.S.BattlerAttacker, e.S.BattlerTarget = e.S.BattlerTarget, e.S.BattlerAttacker
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdRemoveAttackerStatus1(ins state.ScriptInstr, nextPC uint32) {
	flags := constants.Status1(ins.Args[0])
	e.S.BattleMons[e.S.BattlerAttacker].Status1 &^= flags
	if mon := e.S.GetBattlerMon(e.S.BattlerAttacker); mon != nil {
		mon.Status = e.S.BattleMons[e.S.BattlerAttacker].Status1
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetTelekinesis(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	if e.S.BattleMons[def].Volatiles.Telekinesis || e.S.FieldStatuses&constants.StatusFieldGravity != 0 {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Volatiles.Telekinesis = true
	e.S.BattleMons[def].Volatiles.TelekinesisTimer = 3
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSwapStatStages(ins state.ScriptInstr, nextPC uint32) {
	mask := uint8(ins.Args[0])
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	for s := constants.StatAtk; s < constants.NumBattleStats; s++ {
		if mask&(1<<uint(s)) != 0 {
			e.S.BattleMons[atk].StatStages[s], e.S.BattleMons[def].StatStages[s] =
				e.S.BattleMons[def].StatStages[s], e.S.BattleMons[atk].StatStages[s]
		}
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdAverageStats(ins state.ScriptInstr, nextPC uint32) {
	atk := e.S.BattlerAttacker
	def := e.S.BattlerTarget
	switch e.S.Snap.GetMoveEffect(e.S.CurrentMove) {
	case constants.EffectPowerSplit:
		a := (uint32(e.S.BattleMons[atk].Attack) + uint32(e.S.BattleMons[def].Attack)) / 2
		sa := (uint32(e.S.BattleMons[atk].SpAttack) + uint32(e.S.BattleMons[def].SpAttack)) / 2
		e.S.BattleMons[atk].Attack, e.S.BattleMons[def].Attack = uint16(a), uint16(a)
		e.S.BattleMons[atk].SpAttack, e.S.BattleMons[def].SpAttack = uint16(sa), uint16(sa)
	case constants.EffectGuardSplit:
		d := (uint32(e.S.BattleMons[atk].Defense) + uint32(e.S.BattleMons[def].Defense)) / 2
		sd := (uint32(e.S.BattleMons[atk].SpDefense) + uint32(e.S.BattleMons[def].SpDefense)) / 2
		e.S.BattleMons[atk].Defense, e.S.BattleMons[def].Defense = uint16(d), uint16(d)
		e.S.BattleMons[atk].SpDefense, e.S.BattleMons[def].SpDefense = uint16(sd), uint16(sd)
	}
	e.setCursorPC(nextPC)
}

func (e *Engine) cmdSetNonVolatileStatus(ins state.ScriptInstr, nextPC uint32) {
	trigger := constants.StatusTrigger(ins.Args[0])
	switch trigger {
	case constants.TriggerOnAbility:
		if e.S.Scripting.MoveEffect >= constants.MoveEffectConfusion {
			e.SetMoveEffect(e.S.Scripting.Battler, e.S.EffectBattler, e.S.Scripting.MoveEffect, nextPC, constants.EffectPrimary)
		} else {
			e.SetNonVolatileStatus(e.S.EffectBattler, e.S.Scripting.MoveEffect, nextPC, true)
		}
	case constants.TriggerOnMove:
		eff := constants.MoveEffectNone
		if e.S.Snap != nil {
			if m, ok := e.S.Snap.Moves[e.S.CurrentMove]; ok {
				eff = m.Argument.NonVolatileStatus
			}
		}
		e.SetNonVolatileStatus(e.S.BattlerTarget, eff, nextPC, false)
	case constants.TriggerOnProtect:
		e.SetNonVolatileStatus(e.S.BattlerAttacker, e.S.Scripting.MoveEffect, nextPC, true)
	default:
		e.setCursorPC(nextPC)
	}
}

func (e *Engine) cmdTryOverwriteAbility(ins state.ScriptInstr, nextPC uint32) {
	def := e.S.BattlerTarget
	var newAb constants.Ability
	if e.S.Snap != nil {
		if m, ok := e.S.Snap.Moves[e.S.CurrentMove]; ok {
			newAb = m.Argument.OverwriteAbility
		}
	}
	if newAb == constants.AbilityNone || e.S.BattleMons[def].Ability == newAb {
		e.jumpToTarget(ins)
		return
	}
	e.S.BattleMons[def].Ability = newAb
	e.S.LastUsedAbility = newAb
	e.setCursorPC(nextPC)
}
