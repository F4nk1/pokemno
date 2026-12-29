// PBH Ref: src/battle_switch_in.c, include/battle_switch_in.h, src/battle_util.c (Hazards, Primal, EjectPack, EmergencyExit, Weather)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// EjectPackTiming diferencia cuándo se dispara Mochila Escape (PBH: enum EjectPackTiming en include/battle_util.h).
type EjectPackTiming uint8

const (
	EjectPackStartOfTurn EjectPackTiming = iota
	EjectPackMoveEnd
	EjectPackEndTurn
)

// DoSwitchInEvents ejecuta paso a paso las 13 etapas de eventos de entrada al campo en orden estricto PBH
// (PBH: DoSwitchInEvents en src/battle_switch_in.c:16-190).
func (e *Engine) DoSwitchInEvents() bool {
	var cv state.BattleCalcValues
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if !e.S.IsBattlerAlive(b) {
			continue
		}
		cv.Abilities[b] = e.GetBattlerAbility(b)
		cv.HoldEffects[b] = e.GetBattlerHoldEffect(b)
	}

	switch e.S.Struct.EventState.SwitchIn {
	case constants.SwitchInEventsOrderBySpeed:
		for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
			e.S.BattlersBySpeed[i] = i
		}
		e.SortBattlersBySpeed(e.S.BattlersBySpeed[:e.S.BattlersCount], false)
		e.S.Struct.BattlersSorted = true
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.BattlerSwitchIn = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsTeraShift:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			e.S.Struct.SwitchInBattlerCounter++
			if e.AbilityBattleEffects(state.AbilityEffectTeraShift, b, cv.Abilities[b], constants.MoveNone, e.S.Struct.BattlerState[b].SwitchIn) {
				return true
			}
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsNeutralizingGas:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			e.S.Struct.SwitchInBattlerCounter++
			if e.AbilityBattleEffects(state.AbilityEffectNeutralizingGas, b, cv.Abilities[b], constants.MoveNone, e.S.Struct.BattlerState[b].SwitchIn) {
				return true
			}
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsUnnerve:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			e.S.Struct.SwitchInBattlerCounter++
			if e.AbilityBattleEffects(state.AbilityEffectUnnerve, b, cv.Abilities[b], constants.MoveNone, e.S.Struct.BattlerState[b].SwitchIn) {
				return true
			}
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsFirstBlock:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			if !e.S.IsBattlerAlive(b) && constants.SwitchInFirstEventBlock(e.S.Struct.EventState.BattlerSwitchIn) != constants.SwitchInFirstEventBlockHazards {
				e.S.Struct.SwitchInBattlerCounter++
				e.S.Struct.EventState.BattlerSwitchIn = 0
				continue
			}
			cv.BattlerAtk = b
			for constants.SwitchInFirstEventBlock(e.S.Struct.EventState.BattlerSwitchIn) < constants.SwitchInFirstEventBlockCount {
				if e.switchInFirstEventBlock(&cv) {
					return true
				}
			}
			e.S.Struct.SwitchInBattlerCounter++
			e.S.Struct.EventState.BattlerSwitchIn = 0
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsFormChange:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			e.S.Struct.SwitchInBattlerCounter++
			if e.AbilityBattleEffects(state.AbilityEffectSwitchInFormChange, b, cv.Abilities[b], constants.MoveNone, e.S.Struct.BattlerState[b].SwitchIn) {
				return true
			}
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsSecondBlock:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			if !e.S.IsBattlerAlive(b) {
				e.S.Struct.SwitchInBattlerCounter++
				e.S.Struct.EventState.BattlerSwitchIn = 0
				continue
			}
			cv.BattlerAtk = b
			for constants.SwitchInSecondEventBlock(e.S.Struct.EventState.BattlerSwitchIn) < constants.SwitchInSecondEventBlockCount {
				if e.switchInSecondEventBlock(&cv) {
					return true
				}
			}
			e.S.Struct.SwitchInBattlerCounter++
			e.S.Struct.EventState.BattlerSwitchIn = 0
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsWhiteHerb:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			e.S.Struct.SwitchInBattlerCounter++
			if e.ItemBattleEffects(b, 0, cv.HoldEffects[b], TimingWhiteHerb) != state.ItemNoEffect {
				return true
			}
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsOpportunist:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			e.S.Struct.SwitchInBattlerCounter++
			if e.AbilityBattleEffects(state.AbilityEffectOpportunist, b, cv.Abilities[b], constants.MoveNone, true) {
				return true
			}
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsMirrorHerb:
		for e.S.Struct.SwitchInBattlerCounter < e.S.BattlersCount {
			b := e.S.BattlersBySpeed[e.S.Struct.SwitchInBattlerCounter]
			e.S.Struct.SwitchInBattlerCounter++
			if e.ItemBattleEffects(b, 0, e.GetBattlerHoldEffect(b), TimingMirrorHerb) != state.ItemNoEffect {
				return true
			}
		}
		e.S.Struct.SwitchInBattlerCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsClearSetValues:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.S.Struct.BattlerState[b].SwitchIn {
				e.S.Struct.BattlerState[b].HPOnSwitchout = e.S.BattleMons[b].HP
				e.S.Struct.BattlerState[b].SwitchIn = false
			}
		}
		e.S.Struct.BattlersSorted = false
		e.S.Struct.HazardsCounter = 0
		e.S.Struct.EventState.SwitchIn++

	case constants.SwitchInEventsEjectPack:
		e.S.Struct.EventState.SwitchIn++
		if e.TrySwitchInEjectPack(EjectPackStartOfTurn) {
			return true
		}

	case constants.SwitchInEventsCount:
		// Fin de eventos de entrada
	}

	return false
}

func (e *Engine) canBattlerBeHealedOnSwitchIn(battler constants.BattlerID) bool {
	if e.S.BattleCfg.HealingWishSwitch < constants.Gen8 {
		return true
	}
	bm := &e.S.BattleMons[battler]
	if bm.HP != bm.MaxHP || bm.Status1 != 0 {
		return true
	}
	if e.S.Struct.BattlerState[battler].StoredLunarDance {
		for i := 0; i < constants.MaxMonMoves; i++ {
			if bm.Moves[i] != constants.MoveNone &&
				bm.PP[i] < entity.CalculatePPWithBonus(e.S.Snap, bm.Moves[i], bm.PPBonuses, uint8(i)) {
				return true
			}
		}
	}
	return false
}

func (e *Engine) switchInFirstEventBlock(cv *state.BattleCalcValues) bool {
	effect := false
	b := cv.BattlerAtk

	switch constants.SwitchInFirstEventBlock(e.S.Struct.EventState.BattlerSwitchIn) {
	case constants.SwitchInFirstEventBlockHealingWish:
		if e.S.Struct.BattlerState[b].SwitchIn && e.canBattlerBeHealedOnSwitchIn(b) {
			if e.S.Struct.BattlerState[b].StoredHealingWish {
				e.S.Struct.BattlerState[b].StoredHealingWish = false
				e.S.SetHealAmount(b, int32(e.GetNonDynamaxMaxHP(b)))
				e.S.Scripting.Battler = b
				e.BattleScriptCall(state.Script_BattleScript_HealingWishActivates)
				effect = true
			} else if e.S.Struct.BattlerState[b].StoredLunarDance {
				e.S.Struct.BattlerState[b].StoredLunarDance = false
				e.S.SetHealAmount(b, int32(e.GetNonDynamaxMaxHP(b)))
				e.S.Scripting.Battler = b
				e.BattleScriptCall(state.Script_BattleScript_LunarDanceActivates)
				effect = true
			} else if e.S.Struct.ZMove.HealReplacement&(1<<uint(b)) != 0 {
				e.S.Struct.ZMove.HealReplacement &^= 1 << uint(b)
				e.S.SetHealAmount(b, int32(e.GetNonDynamaxMaxHP(b)))
				e.S.Scripting.Battler = b
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZHPTrap)
				e.BattleScriptCall(state.Script_BattleScript_HealReplacementZMove)
				effect = true
			}
		}
		e.S.Struct.EventState.BattlerSwitchIn++

	case constants.SwitchInFirstEventBlockHazards:
		if !e.S.Struct.BattlerState[b].SwitchIn {
			e.S.Struct.EventState.BattlerSwitchIn++
		} else if e.EmergencyExitCanBeTriggered(b) {
			e.S.Scripting.Battler = b
			e.S.BattlerAbility = b
			e.S.Struct.BattlerState[b].ForcedSwitch = false
			e.S.Struct.EventState.SwitchIn = 0
			e.BattleScriptCall(state.Script_BattleScript_EmergencyExit)
			effect = true
		} else {
			side := e.S.GetBattlerSide(b)
			if e.S.Struct.HazardsCounter >= uint8(constants.HazardsMaxCount) ||
				e.S.Struct.HazardsQueue[side][e.S.Struct.HazardsCounter] == constants.HazardsNone {
				e.S.Struct.HazardsCounter = 0
				e.S.Struct.EventState.BattlerSwitchIn++
			} else {
				hazard := e.S.Struct.HazardsQueue[side][e.S.Struct.HazardsCounter]
				effect = e.tryHazardsOnSwitchIn(b, cv.Abilities[b], cv.HoldEffects[b], hazard)
			}
		}

	case constants.SwitchInFirstEventBlockGeneralAbilities:
		if e.TryPrimalReversion(b) ||
			e.AbilityBattleEffects(state.AbilityEffectOnSwitchIn, b, cv.Abilities[b], constants.MoveNone, e.S.Struct.BattlerState[b].SwitchIn) ||
			e.tryClearIllusion(b) {
			effect = true
		}
		e.S.Struct.EventState.BattlerSwitchIn++

	case constants.SwitchInFirstEventBlockImmunityAbilities:
		if e.AbilityBattleEffects(state.AbilityEffectImmunity, b, cv.Abilities[b], constants.MoveNone, true) {
			effect = true
		}
		e.S.Struct.EventState.BattlerSwitchIn++

	case constants.SwitchInFirstEventBlockItems:
		if e.ItemBattleEffects(b, 0, cv.HoldEffects[b], TimingOnSwitchIn) != state.ItemNoEffect {
			effect = true
		}
		e.S.Struct.EventState.BattlerSwitchIn++

	case constants.SwitchInFirstEventBlockCount:
		e.S.Struct.EventState.BattlerSwitchIn++
	}

	return effect
}

func (e *Engine) setDmgHazardsBattleScript(battler constants.BattlerID, msgID constants.DmgHazardStringID) {
	e.S.Scripting.Battler = battler
	e.S.BattleCommunication[constants.MultistringChooser] = uint8(msgID)
	e.BattleScriptCall(state.Script_BattleScript_DmgHazardsOnBattler)
}

func (e *Engine) tryHazardsOnSwitchIn(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect, hazard constants.Hazards) bool {
	effect := false
	side := e.S.GetBattlerSide(battler)
	clearedToxicSpikes := false

	switch hazard {
	case constants.HazardsSpikes:
		if !e.IsAbilityAndRecord(battler, ability, constants.AbilityMagicGuard) &&
			e.IsBattlerAffectedByHazards(battler, holdEffect, false) &&
			e.IsBattlerGrounded(battler, ability, holdEffect) {
			div := uint32((5 - e.S.SideTimers[side].SpikesAmount) * 2)
			if div == 0 {
				div = 8
			}
			dmg := int32(e.GetNonDynamaxMaxHP(battler) / div)
			e.S.SetPassiveDamageAmount(battler, dmg)
			e.setDmgHazardsBattleScript(battler, constants.BMsgPkmnhurtbyspikes)
			effect = true
		}

	case constants.HazardsStickyWeb:
		if e.IsBattlerAffectedByHazards(battler, holdEffect, false) &&
			e.IsBattlerGrounded(battler, ability, holdEffect) {
			e.S.Scripting.Battler = battler
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 1, true)
			e.BattleScriptCall(state.Script_BattleScript_StickyWebOnSwitchIn)
			effect = true
		}

	case constants.HazardsToxicSpikes:
		if !e.IsBattlerGrounded(battler, ability, holdEffect) {
			effect = false
		} else if e.HasAnyType(battler, false, constants.TypePoison) {
			e.S.SideTimers[side].ToxicSpikesAmount = 0
			e.RemoveHazardFromField(side, constants.HazardsToxicSpikes)
			e.S.EffectBattler = battler
			e.BattleScriptCall(state.Script_BattleScript_ToxicSpikesAbsorbed)
			clearedToxicSpikes = true
			effect = true
		} else if e.IsBattlerAffectedByHazards(battler, holdEffect, true) &&
			e.CanBePoisoned(battler, battler, ability, ability) {
			e.S.Scripting.Battler = battler
			e.BattleScriptPushCursor()
			if e.S.SideTimers[side].ToxicSpikesAmount >= 2 {
				e.setCursorScript(state.Script_BattleScript_ToxicSpikesBadlyPoisoned)
				e.S.BattleMons[battler].Status1 |= constants.Status1ToxicPoison
			} else {
				e.setCursorScript(state.Script_BattleScript_ToxicSpikesPoisoned)
				e.S.BattleMons[battler].Status1 |= constants.Status1Poison
			}
			if mon := e.S.GetBattlerMon(battler); mon != nil {
				mon.Status = e.S.BattleMons[battler].Status1
			}
			e.S.EmitEvent(state.BattleEvent{Kind: state.EventStatusUpdate, Battler: battler, Status: e.S.BattleMons[battler].Status1})
			effect = true
		}

	case constants.HazardsStealthRock:
		if e.IsBattlerAffectedByHazards(battler, holdEffect, false) && ability != constants.AbilityMagicGuard {
			dmg := e.GetStealthHazardDamage(constants.TypeSideHazardPointedStones, battler)
			if dmg != 0 {
				e.S.SetPassiveDamageAmount(battler, dmg)
				e.setDmgHazardsBattleScript(battler, constants.BMsgStealthrockdmg)
				effect = true
			}
		}

	case constants.HazardsSteelsurge:
		if e.IsBattlerAffectedByHazards(battler, holdEffect, false) && ability != constants.AbilityMagicGuard {
			dmg := e.GetStealthHazardDamage(constants.TypeSideHazardSharpSteel, battler)
			if dmg != 0 {
				e.S.SetPassiveDamageAmount(battler, dmg)
				e.setDmgHazardsBattleScript(battler, constants.BMsgSharpsteeldmg)
				effect = true
			}
		}
	}

	if !clearedToxicSpikes {
		e.S.Struct.HazardsCounter++
	}
	return effect
}

func (e *Engine) switchInSecondEventBlock(cv *state.BattleCalcValues) bool {
	effect := false
	b := cv.BattlerAtk

	switch constants.SwitchInSecondEventBlock(e.S.Struct.EventState.BattlerSwitchIn) {
	case constants.SwitchInSecondEventBlockAbilities:
		if e.AbilityBattleEffects(state.AbilityEffectOnWeather, b, cv.Abilities[b], constants.MoveNone, true) ||
			e.AbilityBattleEffects(state.AbilityEffectOnTerrain, b, cv.Abilities[b], constants.MoveNone, true) ||
			e.AbilityBattleEffects(state.AbilityEffectCommander, b, cv.Abilities[b], constants.MoveNone, e.S.Struct.BattlerState[b].SwitchIn) {
			effect = true
		}
		e.S.Struct.EventState.BattlerSwitchIn++

	case constants.SwitchInSecondEventBlockBoosterEnergy:
		if e.ItemBattleEffects(b, 0, cv.HoldEffects[b], TimingBoosterEnergy) != state.ItemNoEffect {
			effect = true
		}
		e.S.Struct.EventState.BattlerSwitchIn++

	case constants.SwitchInSecondEventBlockCount:
		e.S.Struct.EventState.BattlerSwitchIn++
	}

	return effect
}

// --- Helpers compartidos de entrada, hazards, clima, Eject Pack y Emergency Exit (PBH: src/battle_util.c) ---

// IsBattlerAffectedByHazards evalúa si battler sufre trampas al entrar considerando Botas Gruesas
// (PBH: IsBattlerAffectedByHazards en src/battle_util.c:9322-9339).
func (e *Engine) IsBattlerAffectedByHazards(battler constants.BattlerID, holdEffect constants.HoldEffect, toxicSpikes bool) bool {
	if !e.S.IsBattlerAlive(battler) {
		return false
	}
	if toxicSpikes && holdEffect == constants.HoldEffectHeavyDutyBoots && !e.HasAnyType(battler, false, constants.TypePoison) {
		e.S.RecordItemEffectBattle(battler, holdEffect)
		return false
	}
	if holdEffect == constants.HoldEffectHeavyDutyBoots {
		e.S.RecordItemEffectBattle(battler, holdEffect)
		return false
	}
	return true
}

// RemoveHazardFromField elimina hazardType de HazardsQueue del bando manteniendo el orden FIFO
// (PBH: RemoveHazardFromField en src/battle_util.c:10252-10278).
func (e *Engine) RemoveHazardFromField(side constants.BattleSide, hazardType constants.Hazards) {
	q := &e.S.Struct.HazardsQueue[side]
	idx := -1
	for i := 0; i < int(constants.HazardsMaxCount); i++ {
		if q[i] == hazardType {
			q[i] = constants.HazardsNone
			if e.S.Struct.NumHazards[side] > 0 {
				e.S.Struct.NumHazards[side]--
			}
			if hazardType == constants.HazardsSpikes {
				e.S.SideTimers[side].SpikesAmount = 0
			} else if hazardType == constants.HazardsToxicSpikes {
				e.S.SideTimers[side].ToxicSpikesAmount = 0
			}
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	for i := idx; i < int(constants.HazardsMaxCount); i++ {
		if i+1 == int(constants.HazardsMaxCount) {
			q[i] = constants.HazardsNone
			break
		}
		q[i] = q[i+1]
	}
}

// TryPrimalReversion dispara Regresión Primigenia al entrar si aplica (PBH: TryPrimalReversion en src/battle_util.c:4874-4883).
func (e *Engine) TryPrimalReversion(battler constants.BattlerID) bool {
	if e.TryBattleFormChange(battler, constants.FormChangeBattlePrimalReversion, e.GetBattlerAbility(battler)) {
		e.S.Scripting.Battler = battler
		e.BattleScriptCall(state.Script_BattleScript_PrimalReversion)
		return true
	}
	return false
}

// CanBattlerSwitch indica si el bando de battler dispone de al menos un Pokémon vivo en reserva para entrar
// (PBH: CanBattlerSwitch en src/battle_util.c).
func (e *Engine) CanBattlerSwitch(battler constants.BattlerID) bool {
	party := e.S.GetBattlerParty(battler)
	if party == nil {
		return false
	}
	first, last := e.S.GetSidePartyIndexes(battler)
	partner := constants.BattlePartner(battler)
	for i := first; i < last; i++ {
		mon := &party[i]
		if mon.Box.EffectiveSpecies() == constants.SpeciesNone || mon.Box.IsEgg || mon.HP == 0 {
			continue
		}
		if uint16(i) == e.S.BattlerPartyIndexes[battler] {
			continue
		}
		if e.S.IsDoubleBattle() && e.S.IsBattlerAlive(partner) && uint16(i) == e.S.BattlerPartyIndexes[partner] {
			continue
		}
		return true
	}
	return false
}

// HadMoreThanHalfHPNowDoesnt verifica la transición >50% -> <=50% HP para Retirada / Huida / Cólera / Caparazón Furia.
func (e *Engine) HadMoreThanHalfHPNowDoesnt(battler constants.BattlerID) bool {
	return e.S.Struct.BattlerState[battler].WasAboveHalfHP &&
		e.S.BattleMons[battler].HP <= e.S.BattleMons[battler].MaxHP/2
}

// EmergencyExitCanBeTriggered verifica si Retirada / Huida debe activarse (PBH: EmergencyExitCanBeTriggered en src/battle_util.c:10071-10087).
func (e *Engine) EmergencyExitCanBeTriggered(battler constants.BattlerID) bool {
	ab := e.GetBattlerAbility(battler)
	if ab != constants.AbilityEmergencyExit && ab != constants.AbilityWimpOut {
		return false
	}
	return e.S.IsBattlerAlive(battler) &&
		e.HadMoreThanHalfHPNowDoesnt(battler) &&
		(e.CanBattlerSwitch(battler) || e.S.BattleTypeFlags&constants.BattleTypeTrainer == 0) &&
		e.S.BattleTypeFlags&constants.BattleTypeArena == 0 &&
		e.S.BattleMons[battler].Volatiles.SemiInvulnerable != constants.StateSkyDrop
}

// TrySwitchInEjectPack procesa activaciones pendientes de Mochila Escape por orden de velocidad
// (PBH: TrySwitchInEjectPack en src/battle_util.c:10023-10069).
func (e *Engine) TrySwitchInEjectPack(timing EjectPackTiming) bool {
	var mask uint8
	var count uint8
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if e.S.BattleMons[i].Volatiles.TryEjectPack &&
			e.GetBattlerHoldEffect(i) == constants.HoldEffectEjectPack &&
			e.S.IsBattlerAlive(i) &&
			e.CanBattlerSwitch(i) {
			mask |= 1 << uint(i)
			count++
		}
	}
	if count == 0 {
		return false
	}
	battlers := [constants.MaxBattlersCount]constants.BattlerID{0, 1, 2, 3}
	if count > 1 {
		e.SortBattlersBySpeed(battlers[:e.S.BattlersCount], false)
	}
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		e.S.BattleMons[i].Volatiles.TryEjectPack = false
	}
	for i := uint8(0); i < e.S.BattlersCount; i++ {
		b := battlers[i]
		if mask&(1<<uint(b)) == 0 {
			continue
		}
		e.S.Scripting.Battler = b
		e.S.LastUsedItem = e.S.BattleMons[b].Item
		if timing == EjectPackEndTurn {
			e.BattleScriptExecute(state.Script_BattleScript_EjectPackActivate_End2)
		} else {
			e.BattleScriptCall(state.Script_BattleScript_EjectPackActivate_Ret)
		}
		e.S.AILogic.EjectPackSwitch = true
		return true
	}
	return false
}

// GetDrainedBigRootHP aplica el multiplicador x1.3 de Raíz Grande sobre drenajes/curaciones residuales
// (PBH: GetDrainedBigRootHp en src/battle_util.c:1808-1816).
func (e *Engine) GetDrainedBigRootHP(battler constants.BattlerID, hp int32) int32 {
	if e.GetBattlerHoldEffect(battler) == constants.HoldEffectBigRoot {
		hp = (hp * 1300) / 1000
	}
	if hp == 0 {
		hp = 1
	}
	return hp
}

// EndOrContinueWeather decrementa el contador de clima y dispara WeatherFaded o WeatherContinues
// (PBH: EndOrContinueWeather en src/battle_util.c:242-274).
func (e *Engine) EndOrContinueWeather() bool {
	curr := e.GetCurrentBattleWeather()
	if curr == 0xFF {
		return false
	}
	endMsg, contMsg := weatherMessagesFor(constants.BattleWeather(curr))
	if e.S.Struct.WeatherDuration > 0 {
		e.S.Struct.WeatherDuration--
		if e.S.Struct.WeatherDuration == 0 {
			e.S.BattleWeather = constants.BWeatherNone
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				e.S.BattleMons[b].Volatiles.WeatherAbilityDone = false
				if e.GetBattlerAbility(b) == constants.AbilityProtosynthesis && !e.S.BattleMons[b].Volatiles.BoosterEnergyActivated {
					e.S.BattleMons[b].Volatiles.ParadoxBoostedStat = 0
				}
			}
			e.S.BattleCommunication[constants.MultistringChooser] = endMsg
			e.BattleScriptExecute(state.Script_BattleScript_WeatherFaded)
			return true
		}
	}
	e.S.BattleCommunication[constants.MultistringChooser] = contMsg
	e.BattleScriptExecute(state.Script_BattleScript_WeatherContinues)
	return true
}

func weatherMessagesFor(w constants.BattleWeather) (endMsg, contMsg uint8) {
	switch w {
	case constants.BattleWeatherRain:
		return uint8(constants.BMsgWeatherEndRain), uint8(constants.BMsgWeatherTurnRain)
	case constants.BattleWeatherRainPrimal, constants.BattleWeatherRainDownpour:
		return uint8(constants.BMsgWeatherEndRain), uint8(constants.BMsgWeatherTurnDownpour)
	case constants.BattleWeatherSun, constants.BattleWeatherSunPrimal:
		return uint8(constants.BMsgWeatherEndSun), uint8(constants.BMsgWeatherTurnSun)
	case constants.BattleWeatherSandstorm:
		return uint8(constants.BMsgWeatherEndSandstorm), uint8(constants.BMsgWeatherTurnSandstorm)
	case constants.BattleWeatherHail:
		return uint8(constants.BMsgWeatherEndHail), uint8(constants.BMsgWeatherTurnHail)
	case constants.BattleWeatherSnow:
		return uint8(constants.BMsgWeatherEndSnow), uint8(constants.BMsgWeatherTurnSnow)
	case constants.BattleWeatherFog:
		return uint8(constants.BMsgWeatherEndFog), uint8(constants.BMsgWeatherTurnFog)
	case constants.BattleWeatherStrongWinds:
		return uint8(constants.BMsgWeatherEndStrongWinds), uint8(constants.BMsgWeatherTurnStrongWinds)
	default:
		return 0, 0
	}
}
