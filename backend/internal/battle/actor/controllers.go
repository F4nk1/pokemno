// PBH Ref: src/battle_controllers.c, include/battle_controllers.h, src/battle_controller_player.c (ExpUpdate, StatusXor, SwitchIn, CancelPartnerRefund, MoveSwap)
package actor

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/ai"
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// Constantes de acción de menú de equipo usadas en ChoosePokemon (PBH: PARTY_ACTION_*).
const (
	PartyActionChooseMon        uint8 = 0
	PartyActionCantSwitch       uint8 = 1
	PartyActionChooseFaintedMon uint8 = 2 // Revival Blessing
)

// IsAIVsAIBattle devuelve true si la flag global de combate IA vs IA está activa (PBH: IsAiVsAiBattle).
func IsAIVsAIBattle(s *state.BattleState) bool {
	return ai.IsAIVsAIBattle(s)
}

// BattlerHasAI devuelve true si battler es controlado por IA (PBH: BattlerHasAi).
func BattlerHasAI(s *state.BattleState, battler constants.BattlerID) bool {
	return ai.BattlerHasAI(s, battler)
}

// IsValidForBattle comprueba si el Pokémon del equipo está vivo y no es un Huevo (PBH: IsValidForBattle).
func IsValidForBattle(mon *entity.Pokemon) bool {
	return ai.IsValidForBattle(mon)
}

// IsValidForBattleButDead comprueba si el slot contiene un Pokémon válido aunque esté debilitado (PBH: IsValidForBattleButDead).
func IsValidForBattleButDead(mon *entity.Pokemon) bool {
	if mon == nil {
		return false
	}
	sp := mon.Box.EffectiveSpecies()
	return sp != constants.SpeciesNone && sp != constants.SpeciesEgg && !mon.Box.IsEgg
}

// HandleSwitchInState aplica los efectos de estado de CONTROLLER_SWITCHINANIM en el servidor:
// actualiza BattlerPartyIndexes y limpia MonToSwitchIntoID (PBH: BtlController_HandleSwitchInAnim).
func HandleSwitchInState(s *state.BattleState, battler constants.BattlerID, partyIndex uint16) {
	if int(battler) >= len(s.BattlerPartyIndexes) {
		return
	}
	s.BattlerPartyIndexes[battler] = partyIndex
	s.Struct.MonToSwitchIntoID[battler] = constants.PartySize
	s.Struct.AIMonToSwitchIntoID[battler] = constants.PartySize
}

// HandleStatusXor aplica XOR sobre la máscara de estado del Pokémon (PBH: PlayerHandleStatusXor).
func HandleStatusXor(s *state.BattleState, battler constants.BattlerID, mask constants.Status1) {
	if int(battler) >= len(s.BattleMons) {
		return
	}
	s.BattleMons[battler].Status1 ^= mask
	if mon := s.GetBattlerMon(battler); mon != nil {
		mon.Status ^= mask
	}
}

// HandleExpUpdate aplica expDelta al Pokémon en partyIndex, detecta subida de nivel, recalcula stats
// y reaplica el multiplicador de PS Dynamax si el combatiente activo está Dynamaxizado
// (PBH: PlayerHandleExpUpdate / Task_GiveExpToMon en src/battle_controller_player.c:2218-2240).
func HandleExpUpdate(s *state.BattleState, battler constants.BattlerID, partyIndex uint8, expDelta uint32) state.ExpUpdateResult {
	var res state.ExpUpdateResult
	if s.PlayerParty == nil || int(partyIndex) >= constants.PartySize || expDelta == 0 {
		return res
	}
	mon := &s.PlayerParty[partyIndex]
	sp := mon.Box.EffectiveSpecies()
	if sp == constants.SpeciesNone || mon.Box.IsEgg || mon.Level >= constants.MaxLevel {
		return res
	}

	nextExp := expForLevel(s, sp, mon.Level+1)
	maxExp := expForLevel(s, sp, constants.MaxLevel)
	curExp := mon.Box.Experience

	if curExp >= maxExp {
		return res
	}
	if curExp+expDelta >= nextExp && nextExp > curExp {
		consumed := nextExp - curExp
		mon.Box.Experience = nextExp
		res.LeveledUp = true
		if expDelta > consumed {
			res.RemainingExp = expDelta - consumed
		}

		prevMaxHP := mon.MaxHP
		entity.CalculateMonStats(mon, s.Snap, s.BattleCfg)
		hpGain := int32(mon.MaxHP) - int32(prevMaxHP)
		if hpGain > 0 {
			s.Scripting.LevelUpHP = uint8(hpGain)
		}

		// Sincronizar con BattlePokemon activo si está en campo, reaplicando el multiplicador de PS Dynamax
		if int(battler) < len(s.BattleMons) && s.BattlerPartyIndexes[battler] == uint16(partyIndex) {
			bm := &s.BattleMons[battler]
			bm.Level = mon.Level
			bm.Experience = mon.Box.Experience
			bm.Attack = mon.Attack
			bm.Defense = mon.Defense
			bm.Speed = mon.Speed
			bm.SpAttack = mon.SpAttack
			bm.SpDefense = mon.SpDefense

			eng := engine.NewEngine(s)
			if eng.GetActiveGimmick(battler) == state.GimmickDynamax {
				engine.ApplyDynamaxHPMultiplier(mon)
			}
			bm.MaxHP = mon.MaxHP
			bm.HP = mon.HP
		}
		return res
	}

	newExp := curExp + expDelta
	if newExp > maxExp {
		newExp = maxExp
	}
	mon.Box.Experience = newExp
	if int(battler) < len(s.BattleMons) && s.BattlerPartyIndexes[battler] == uint16(partyIndex) {
		s.BattleMons[battler].Experience = newExp
	}
	return res
}

func expForLevel(s *state.BattleState, species constants.SpeciesID, level uint8) uint32 {
	if level > constants.MaxLevel {
		level = constants.MaxLevel
	}
	if s.Snap != nil {
		if spInfo, ok := s.Snap.Species[species]; ok {
			if tbl, ok2 := s.Snap.ExperienceTables[spInfo.GrowthRate]; ok2 {
				return tbl[level]
			}
		}
	}
	// Curva Medium Fast por defecto (n^3) si el snapshot no cargó la tabla.
	n := uint32(level)
	return n * n * n
}

// HandleCancelPartnerRefund reembolsa a la mochila el objeto consumible elegido por el primer combatiente
// del jugador cuando cancela la acción del compañero en combates dobles (PBH: CONTROLLER_CHOOSEACTION).
func HandleCancelPartnerRefund(s *state.BattleState, partnerBattler constants.BattlerID) bool {
	if s.PlayerBag == nil || int(partnerBattler) >= len(s.Struct.ChosenItem) {
		return false
	}
	item := s.Struct.ChosenItem[partnerBattler]
	if item == constants.ItemNone {
		return false
	}
	if s.ChosenActionByBattler[partnerBattler] != state.BActionUseItem &&
		s.ChosenActionByBattler[partnerBattler] != state.BActionThrowBall {
		return false
	}
	ctx := bag.BagContext{
		Snap:    s.Snap,
		ItemCfg: s.ItemCfg,
	}
	if !s.PlayerBag.AddItem(item, 1, ctx) {
		return false
	}
	s.Struct.ChosenItem[partnerBattler] = constants.ItemNone
	s.ChosenActionByBattler[partnerBattler] = state.BActionNone
	return true
}

// HandleMoveSwapGen3 intercambia dos slots de movimientos en combate y en el Pokémon permanente del equipo
// (PBH: CONTROLLER_CHOOSEMOVE reordenamiento en Gen <4).
func HandleMoveSwapGen3(s *state.BattleState, battler constants.BattlerID, slotA, slotB uint8) bool {
	if int(battler) >= len(s.BattleMons) || slotA >= constants.MaxMonMoves || slotB >= constants.MaxMonMoves || slotA == slotB {
		return false
	}
	bm := &s.BattleMons[battler]
	bm.Moves[slotA], bm.Moves[slotB] = bm.Moves[slotB], bm.Moves[slotA]
	bm.PP[slotA], bm.PP[slotB] = bm.PP[slotB], bm.PP[slotA]
	bm.PPBonuses = swapPPBonusPair(bm.PPBonuses, slotA, slotB)

	if mon := s.GetBattlerMon(battler); mon != nil && !bm.Volatiles.Transformed {
		mon.Box.Moves[slotA], mon.Box.Moves[slotB] = mon.Box.Moves[slotB], mon.Box.Moves[slotA]
		mon.Box.PP[slotA], mon.Box.PP[slotB] = mon.Box.PP[slotB], mon.Box.PP[slotA]
		mon.Box.PPBonuses = swapPPBonusPair(mon.Box.PPBonuses, slotA, slotB)
	}
	return true
}

func swapPPBonusPair(bonuses uint8, a, b uint8) uint8 {
	shiftA := a * 2
	shiftB := b * 2
	valA := (bonuses >> shiftA) & 0x3
	valB := (bonuses >> shiftB) & 0x3
	bonuses &^= (0x3 << shiftA) | (0x3 << shiftB)
	bonuses |= (valB << shiftA) | (valA << shiftB)
	return bonuses
}

// GetMonDataSnapshot devuelve una copia segura de los datos actuales del Pokémon del equipo del combatiente.
func GetMonDataSnapshot(s *state.BattleState, battler constants.BattlerID) (entity.Pokemon, bool) {
	mon := s.GetBattlerMon(battler)
	if mon == nil {
		return entity.Pokemon{}, false
	}
	return *mon, true
}

// SetMonDataHPStatus sincroniza HP y estado no volátil hacia el equipo permanente del combatiente (PBH: BtlController_HandleSetMonData).
func SetMonDataHPStatus(s *state.BattleState, battler constants.BattlerID, hp uint16, status constants.Status1) bool {
	mon := s.GetBattlerMon(battler)
	if mon == nil {
		return false
	}
	mon.HP = hp
	mon.Status = status
	return true
}
