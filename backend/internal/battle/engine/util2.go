// PBH Ref: include/battle_util2.h, src/battle_util2.c
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// InitBattleResources reinicia las estructuras de combate y evalúa B_FLAG_SKY_BATTLE
// (PBH: AllocateBattleResources en src/battle_util2.c:16-51, omitiendo alloc/VRAM GBA).
func (e *Engine) InitBattleResources() {
	s := e.S
	s.Struct = state.BattleStruct{}
	s.AIBattle = state.AiBattleData{}
	s.AIThinking = state.AiThinkingStruct{}
	s.AILogic = state.AiLogicData{}
	s.AIParty = state.AiPartyData{}
	s.History = state.BattleHistory{}
	s.ScriptsStack = state.BattleScriptsStack{}
	s.CallbackStack = state.BattleCallbacksStack{}
	s.BeforeLvlUp = state.StatsArray{}

	for i := range s.Struct.MonToSwitchIntoID {
		s.Struct.MonToSwitchIntoID[i] = constants.PartySize
		s.Struct.AIMonToSwitchIntoID[i] = constants.PartySize
		s.Struct.SkyDropTargets[i] = state.SkyDropNoTarget
	}

	if s.BattleCfg.FlagSkyBattle != 0 {
		s.Struct.IsSkyBattle = e.worldFlagGet(s.BattleCfg.FlagSkyBattle)
	}
}

// ResetBattleResources limpia FieldStatuses y estructuras temporales al cerrar un combate
// (PBH: FreeBattleResources en src/battle_util2.c:53-85).
func (e *Engine) ResetBattleResources() {
	e.S.FieldStatuses = 0
	e.S.ScriptsStack = state.BattleScriptsStack{}
	e.S.CallbackStack = state.BattleCallbacksStack{}
}

// AdjustFriendshipOnBattleFaint reduce la amistad del Pokémon debilitado según la diferencia de nivel
// con el oponente de mayor nivel en campo (>29 niveles -> FaintLarge, si no -> FaintSmall)
// (PBH: AdjustFriendshipOnBattleFaint en src/battle_util2.c:87-109).
func (e *Engine) AdjustFriendshipOnBattleFaint(battler constants.BattlerID) {
	s := e.S
	opposing := s.GetBattlerAtPosition(constants.BPositionOpponentLeft)
	if s.IsDoubleBattle() {
		opposing2 := s.GetBattlerAtPosition(constants.BPositionOpponentRight)
		if s.BattleMons[opposing2].Level > s.BattleMons[opposing].Level {
			opposing = opposing2
		}
	}

	mon := s.GetBattlerMon(battler)
	if mon == nil {
		return
	}
	fCtx := entity.FriendshipContext{
		SkipFriendshipChange: (s.BattleTypeFlags & constants.BattleTypeFrontier) != 0,
		BattleTypeFlags:      s.BattleTypeFlags,
	}
	if int(s.BattleMons[opposing].Level)-int(s.BattleMons[battler].Level) > 29 {
		entity.AdjustFriendship(s.RNG, mon, constants.FriendshipEventFaintLarge, s.Snap, fCtx)
	} else {
		entity.AdjustFriendship(s.RNG, mon, constants.FriendshipEventFaintSmall, s.Snap, fCtx)
	}
}

// SwitchPartyOrderInGameMulti intercambia las posiciones del orden visual del equipo en combates multi con aliado
// (PBH: SwitchPartyOrderInGameMulti en src/battle_util2.c:111-123).
func (e *Engine) SwitchPartyOrderInGameMulti(battler constants.BattlerID, partySlot uint8) {
	s := e.S
	if !s.IsOnPlayerSide(battler) {
		return
	}
	order := &s.Struct.BattlerPartyOrders[0]
	slotA := getBattleOrderSlot(order, uint8(s.BattlerPartyIndexes[battler]))
	slotB := getBattleOrderSlot(order, partySlot)
	swapBattleOrderSlots(order, slotA, slotB)
}

func getBattleOrderSlot(order *[constants.PartySize / 2]uint8, partyID uint8) uint8 {
	for i := uint8(0); i < constants.PartySize; i++ {
		val := readNibbleOrder(order, i)
		if val == partyID {
			return i
		}
	}
	return partyID
}

func readNibbleOrder(order *[constants.PartySize / 2]uint8, idx uint8) uint8 {
	b := order[idx/2]
	if idx%2 == 0 {
		return b >> 4
	}
	return b & 0x0F
}

func writeNibbleOrder(order *[constants.PartySize / 2]uint8, idx uint8, val uint8) {
	if idx%2 == 0 {
		order[idx/2] = (order[idx/2] & 0x0F) | ((val & 0x0F) << 4)
	} else {
		order[idx/2] = (order[idx/2] & 0xF0) | (val & 0x0F)
	}
}

func swapBattleOrderSlots(order *[constants.PartySize / 2]uint8, a, b uint8) {
	if a >= constants.PartySize || b >= constants.PartySize {
		return
	}
	va := readNibbleOrder(order, a)
	vb := readNibbleOrder(order, b)
	writeNibbleOrder(order, a, vb)
	writeNibbleOrder(order, b, va)
}

// BattlePalaceTryEscapeStatus evalúa si un Pokémon que no pudo atacar en Battle Palace puede despertarse o descongelarse
// (PBH: BattlePalace_TryEscapeStatus en src/battle_util2.c:127-213).
func (e *Engine) BattlePalaceTryEscapeStatus(battler constants.BattlerID) uint32 {
	s := e.S
	var effect uint32

	for {
		switch s.BattleCommunication[constants.MultiuseState] {
		case 0:
			if (s.BattleMons[battler].Status1 & constants.Status1Sleep) != 0 {
				if e.UproarWakeUpCheck(battler) {
					s.EffectBattler = battler
					s.BattleMons[battler].Status1 &^= constants.Status1Sleep
					s.BattleMons[battler].Volatiles.Nightmare = false
					s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgWokeUpUproar)
					e.BattleScriptCall(state.ScriptMoveUsedWokeUp)
					effect = 2
				} else {
					var toSub constants.Status1 = 1
					if e.GetBattlerAbility(battler) == constants.AbilityEarlyBird {
						toSub = 2
					}
					if (s.BattleMons[battler].Status1 & constants.Status1Sleep) < toSub {
						s.BattleMons[battler].Status1 &^= constants.Status1Sleep
					} else {
						s.BattleMons[battler].Status1 -= toSub
					}

					if (s.BattleMons[battler].Status1 & constants.Status1Sleep) != 0 {
						s.ScriptCursor = state.ScriptCursor{Script: state.ScriptMoveUsedIsAsleep, PC: 0}
						effect = 2
					} else {
						s.BattleMons[battler].Volatiles.Nightmare = false
						s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgWokeUp)
						e.BattleScriptCall(state.ScriptMoveUsedWokeUp)
						effect = 2
					}
				}
			}
			s.BattleCommunication[constants.MultiuseState]++
		case 1:
			if (s.BattleMons[battler].Status1 & constants.Status1Freeze) != 0 {
				if s.RNG.Random()%5 != 0 {
					s.ScriptCursor = state.ScriptCursor{Script: state.ScriptMoveUsedIsFrozen, PC: 0}
				} else {
					s.BattleMons[battler].Status1 &^= constants.Status1Freeze
					s.Scripting.Battler = battler
					e.BattleScriptCall(state.ScriptBattlerDefrosted)
					s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgDefrosted)
				}
				effect = 2
			}
			s.BattleCommunication[constants.MultiuseState]++
		case 2:
		}
		if s.BattleCommunication[constants.MultiuseState] == 2 || effect != 0 {
			break
		}
	}

	if effect == 2 {
		if mon := s.GetBattlerMon(battler); mon != nil {
			mon.Status = s.BattleMons[battler].Status1
		}
		s.EmitEvent(state.BattleEvent{
			Kind:    state.EventStatusUpdate,
			Battler: battler,
			Status:  s.BattleMons[battler].Status1,
		})
	}
	return effect
}
