// PBH Ref: include/battle_tent.h, src/battle_tent.c
// Tiendas Batalla de Verdegal (estilo Palacio), Pardal (estilo Dojo) y Portual (estilo Fábrica).
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

var (
	verdanturfTentRewards = [...]constants.Item{constants.ItemNestBall}
	fallarborTentRewards  = [...]constants.Item{constants.ItemHyperPotion}
	slateportTentRewards  = [...]constants.Item{constants.ItemFullHeal}
)

// CallVerdanturfTentFunction despacha VERDANTURF_TENT_FUNC_* (PBH: src/battle_tent.c:105-166).
func (m *FrontierManager) CallVerdanturfTentFunction(fn constants.VerdanturfTentFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
	}
	switch fn {
	case constants.VerdanturfTentFuncInit:
		m.initTentChallenge(constants.FrontierFacilityPalace)
	case constants.VerdanturfTentFuncGetPrize:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.State.VerdanturfTentPrize)
		}
	case constants.VerdanturfTentFuncSetPrize:
		m.State.VerdanturfTentPrize = constants.Item(arg6)
	case constants.VerdanturfTentFuncSetOpponentGfx:
		var r uint16
		if m.Session != nil && m.Session.RNG != nil {
			r = m.Session.RNG.Random() % 255
		}
		m.State.OpponentA = uint16((uint32(r) * 5) / 64)
		m.SetBattleFacilityTrainerGfxID(m.State.OpponentA, 0)
	case constants.VerdanturfTentFuncGetOpponentIntro:
		if m.State.OpponentA < FrontierTrainersCount {
			m.CopyFrontierTrainerText(constants.FrontierBeforeText, m.State.OpponentA)
		}
	case constants.VerdanturfTentFuncSave:
		m.saveTentChallenge(constants.ChallengeStatus(arg5))
	case constants.VerdanturfTentFuncSetRandomPrize:
		idx := 0
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(verdanturfTentRewards)
		}
		m.State.VerdanturfTentPrize = verdanturfTentRewards[idx]
	case constants.VerdanturfTentFuncGivePrize:
		m.giveTentPrize(&m.State.VerdanturfTentPrize)
	}
}

// CallFallarborTentFunction despacha FALLARBOR_TENT_FUNC_* (PBH: src/battle_tent.c:168-226).
func (m *FrontierManager) CallFallarborTentFunction(fn constants.FallarborTentFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
	}
	switch fn {
	case constants.FallarborTentFuncInit:
		m.initTentChallenge(constants.FrontierFacilityArena)
	case constants.FallarborTentFuncGetPrize:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.State.FallarborTentPrize)
		}
	case constants.FallarborTentFuncSetPrize:
		m.State.FallarborTentPrize = constants.Item(arg6)
	case constants.FallarborTentFuncSave:
		m.saveTentChallenge(constants.ChallengeStatus(arg5))
	case constants.FallarborTentFuncSetRandomPrize:
		idx := 0
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(fallarborTentRewards)
		}
		m.State.FallarborTentPrize = fallarborTentRewards[idx]
	case constants.FallarborTentFuncGivePrize:
		m.giveTentPrize(&m.State.FallarborTentPrize)
	case constants.FallarborTentFuncGetOpponentName:
		m.State.LastBufferedName1 = m.GetFrontierTrainerName(m.State.OpponentA)
	}
}

// CallSlateportTentFunction despacha SLATEPORT_TENT_FUNC_* (PBH: src/battle_tent.c:228-429).
func (m *FrontierManager) CallSlateportTentFunction(fn constants.SlateportTentFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
	}
	switch fn {
	case constants.SlateportTentFuncInit:
		m.initTentChallenge(constants.FrontierFacilityFactory)
	case constants.SlateportTentFuncGetPrize:
		if ws != nil {
			ws.SpecialVarResult = uint16(m.State.SlateportTentPrize)
		}
	case constants.SlateportTentFuncSetPrize:
		m.State.SlateportTentPrize = constants.Item(arg6)
	case constants.SlateportTentFuncSave:
		m.saveTentChallenge(constants.ChallengeStatus(arg5))
	case constants.SlateportTentFuncSetRandomPrize:
		idx := 0
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(slateportTentRewards)
		}
		m.State.SlateportTentPrize = slateportTentRewards[idx]
	case constants.SlateportTentFuncGivePrize:
		m.giveTentPrize(&m.State.SlateportTentPrize)
	case constants.SlateportTentFuncSelectRentMons:
		if m.Session != nil && m.Session.Party != nil {
			m.Session.Party.Zero()
		}
	case constants.SlateportTentFuncSwapRentMons:
		// Intercambio coordinado desde cliente/sesión vía SwapFactoryRentalMon
	case constants.SlateportTentFuncGenerateOpponentMons:
		m.GenerateSlateportTentOpponentMons()
	case constants.SlateportTentFuncGenerateRentalMons:
		m.GenerateSlateportTentInitialRentalMons()
	}
}

// InSlateportBattleTent indica si el jugador está en el pasillo o sala de combate de Tienda Portual
// (PBH: InSlateportBattleTent en src/battle_tent.c:296-300).
func (m *FrontierManager) InSlateportBattleTent() bool {
	if m == nil || m.Session == nil || m.Session.Movement == nil || m.Session.Movement.MapView == nil {
		return false
	}
	hdr := m.Session.Movement.MapView.Header
	return hdr.MapSecID == constants.MapSecSlateportCity &&
		(hdr.LayoutID == constants.LayoutBattleTentCorridor || hdr.LayoutID == constants.LayoutBattleTentBattleRoom)
}

func (m *FrontierManager) initTentChallenge(fac constants.FrontierFacility) {
	m.State.ChallengeStatus = 0
	m.State.CurChallengeBattleNum = 0
	m.State.ChallengePaused = false
	m.State.LvlMode = constants.FrontierLvlTent
	m.State.InTentMode = true
	m.State.ActiveTentFacility = fac
	if m.Session != nil && m.Session.Movement != nil {
		loc := m.Session.Movement.Location
		m.Session.Movement.SetDynamicWarp(loc.MapGroup, loc.MapNum, constants.WarpIDNone)
	}
}

func (m *FrontierManager) saveTentChallenge(status constants.ChallengeStatus) {
	m.ClearEnemyPartyAfterChallenge()
	m.State.ChallengeStatus = status
	if ws := m.ws(); ws != nil {
		ws.VarSet(constants.VarTempChallengeStatus, 0)
	}
	m.State.ChallengePaused = true
	m.SaveGameFrontier()
}

func (m *FrontierManager) giveTentPrize(prize *constants.Item) bool {
	ok := false
	if m.Session != nil && m.Session.Bag != nil && *prize != constants.ItemNone {
		if m.Session.Bag.AddItem(*prize, 1, m.Session.BagCtx) {
			*prize = constants.ItemNone
			ok = true
		}
	}
	if ws := m.ws(); ws != nil {
		if ok {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	}
	return ok
}

// GenerateSlateportTentInitialRentalMons genera 6 Pokémon de alquiler para Tienda Portual
// (PBH: GenerateInitialRentalMons en src/battle_tent.c:302-360).
func (m *FrontierManager) GenerateSlateportTentInitialRentalMons() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Snapshot == nil {
		return
	}
	mons := m.Session.Snapshot.BattleTents.SlateportMons
	if len(mons) == 0 {
		return
	}
	m.State.LvlMode = constants.FrontierLvlTent
	m.State.InTentMode = true
	m.State.ActiveTentFacility = constants.FrontierFacilityFactory

	var species [constants.PartySize]constants.SpeciesID
	var monIDs [constants.PartySize]constants.FrontierMonID
	var heldItems [constants.PartySize]constants.Item
	currSpecies := constants.SpeciesNone

	i := 0
	for attempts := 0; i < constants.PartySize && attempts < 2048; attempts++ {
		idx := attempts % len(mons)
		if m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(mons)
		}
		monID := constants.FrontierMonID(idx)
		cand := mons[idx]

		dup := false
		for j := 0; j < i; j++ {
			if monIDs[j] == monID {
				dup = true
				break
			}
			if species[j] == cand.Species {
				if currSpecies == constants.SpeciesNone {
					currSpecies = cand.Species
				} else {
					dup = true
					break
				}
			}
		}
		if dup {
			continue
		}
		for j := 0; j < i; j++ {
			if heldItems[j] != constants.ItemNone && heldItems[j] == cand.HeldItem {
				if cand.Species == currSpecies {
					currSpecies = constants.SpeciesNone
				}
				dup = true
				break
			}
		}
		if dup {
			continue
		}

		m.State.RentalMons[i].MonID = monID
		species[i] = cand.Species
		heldItems[i] = cand.HeldItem
		monIDs[i] = monID
		i++
	}
}

// GenerateSlateportTentOpponentMons elige oponente (>8 mons en su pool) y 3 Pokémon sin repetir con los alquileres
// (PBH: GenerateOpponentMons en src/battle_tent.c:362-429).
func (m *FrontierManager) GenerateSlateportTentOpponentMons() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Snapshot == nil {
		return
	}
	trainers := m.Session.Snapshot.BattleTents.SlateportTrainers
	mons := m.Session.Snapshot.BattleTents.SlateportMons
	if len(trainers) == 0 || len(mons) == 0 {
		return
	}
	m.State.LvlMode = constants.FrontierLvlTent
	m.State.InTentMode = true
	m.State.ActiveTentFacility = constants.FrontierFacilityFactory

	battleNum := int(m.State.CurChallengeBattleNum)
	var chosenTID uint16
	for attempt := 0; attempt < 256; attempt++ {
		tid := uint16(attempt % len(trainers))
		if m.Session.RNG != nil {
			tid = m.Session.RNG.Random() % uint16(len(trainers))
		}
		dup := false
		for i := 0; i < battleNum && i < len(m.State.TrainerIDs); i++ {
			if m.State.TrainerIDs[i] == tid {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if len(trainers[tid].MonSet) > 8 {
			chosenTID = tid
			break
		}
	}
	m.State.OpponentA = chosenTID
	if battleNum < int(constants.TentStagesPerChallenge)-1 && battleNum < len(m.State.TrainerIDs) {
		m.State.TrainerIDs[battleNum] = chosenTID
	}

	monSet := trainers[chosenTID].MonSet
	if len(monSet) == 0 {
		return
	}
	var species [constants.FrontierPartySize]constants.SpeciesID
	var heldItems [constants.FrontierPartySize]constants.Item

	i := 0
	for attempts := 0; i < constants.FrontierPartySize && attempts < 1024; attempts++ {
		idx := attempts % len(monSet)
		if m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(monSet)
		}
		monID := monSet[idx]
		if int(monID) >= len(mons) {
			continue
		}
		cand := mons[monID]

		dup := false
		for j := 0; j < len(m.State.RentalMons); j++ {
			rid := m.State.RentalMons[j].MonID
			if int(rid) < len(mons) && mons[rid].Species == cand.Species {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		for k := 0; k < i; k++ {
			if species[k] == cand.Species {
				dup = true
				break
			}
			if heldItems[k] != constants.ItemNone && heldItems[k] == cand.HeldItem {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		species[i] = cand.Species
		heldItems[i] = cand.HeldItem
		m.State.TempParty[i] = monID
		i++
	}
}
