// PBH Ref: src/gym_leader_rematch.c, include/gym_leader_rematch.h
// --- cuidado revisar por ser implementacion de IA
package fieldops

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/setup"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

var gymLeaderRematchesAfterNewMauville = [...]constants.RematchID{
	constants.RematchRoxanne,
	constants.RematchBrawly,
	constants.RematchWattson,
	constants.RematchFlannery,
	constants.RematchNorman,
	constants.RematchWinona,
	constants.RematchTateAndLiza,
	constants.RematchJuan,
}

var gymLeaderRematchesBeforeNewMauville = [...]constants.RematchID{
	constants.RematchRoxanne,
	constants.RematchBrawly,
	// Wattson no está disponible antes de completar Malvalanova.
	constants.RematchFlannery,
	constants.RematchNorman,
	constants.RematchWinona,
	constants.RematchTateAndLiza,
	constants.RematchJuan,
}

// UpdateGymLeaderRematch intenta activar una revancha de Líder de Gimnasio tras completar la Liga
// (FLAG_SYS_GAME_CLEAR) con probabilidad 31% (Random()%100 <= 30) (PBH: UpdateGymLeaderRematch).
func UpdateGymLeaderRematch(rs *setup.RematchState, ws *state.WorldState, r *rng.RNG) {
	if rs == nil || ws == nil || r == nil {
		return
	}
	if ws.FlagGet(constants.FlagSysGameClear) && (r.Random()%100) <= 30 {
		if ws.FlagGet(constants.FlagWattsonRematchAvailable) {
			updateGymLeaderRematchFromArray(rs, ws, r, gymLeaderRematchesAfterNewMauville[:], 5)
		} else {
			updateGymLeaderRematchFromArray(rs, ws, r, gymLeaderRematchesBeforeNewMauville[:], 1)
		}
	}
}

// GetCurrentGymLeaderRematchLevel devuelve el nivel actual de revanchas de líderes
// (PBH: GetCurrentGymLeaderRematchLevel en src/gym_leader_rematch.c:45-60).
// Nota PBH: conserva fielmente el bucle original de Emerald donde `if (maxLevel > j) j = maxLevel`
// (sin asignar `maxLevel = j`), devolviendo 0 antes de FLAG_SYS_GAME_CLEAR y RematchesCount después.
func GetCurrentGymLeaderRematchLevel(ws *state.WorldState) int32 {
	if ws == nil || !ws.FlagGet(constants.FlagSysGameClear) {
		return 0
	}
	maxLevel := uint32(setup.RematchesCount)
	for i := constants.RematchSpecialTrainerStart; i < constants.RematchEliteFourEntries; i++ {
		entry, ok := setup.GetRematchEntry(i)
		if !ok {
			continue
		}
		var j uint32
		for j = 0; j < uint32(setup.RematchesCount); j++ {
			if !ws.TrainerFlagGet(entry.TrainerIDs[j]) {
				break
			}
		}
		if maxLevel > j {
			j = maxLevel
		}
		_ = j
	}
	return int32(maxLevel)
}

func updateGymLeaderRematchFromArray(
	rs *setup.RematchState,
	ws *state.WorldState,
	r *rng.RNG,
	leaders []constants.RematchID,
	maxRematch uint32,
) {
	whichLeader := int32(0)
	lowestRematchIndex := int32(5)

	for _, id := range leaders {
		if int(id) >= len(rs.TrainerRematches) {
			continue
		}
		if rs.TrainerRematches[id] == 0 {
			rematchIndex := getGymLeaderRematchIndex(ws, id)
			if lowestRematchIndex > rematchIndex {
				lowestRematchIndex = rematchIndex
			}
			whichLeader++
		}
	}
	if whichLeader != 0 && uint32(lowestRematchIndex) <= maxRematch {
		whichLeader = 0
		for _, id := range leaders {
			if int(id) >= len(rs.TrainerRematches) {
				continue
			}
			if rs.TrainerRematches[id] == 0 {
				rematchIndex := getGymLeaderRematchIndex(ws, id)
				if rematchIndex == lowestRematchIndex {
					whichLeader++
				}
			}
		}
		if whichLeader != 0 {
			whichLeader = int32(r.Random() % uint16(whichLeader))
			for _, id := range leaders {
				if int(id) >= len(rs.TrainerRematches) {
					continue
				}
				if rs.TrainerRematches[id] == 0 {
					rematchIndex := getGymLeaderRematchIndex(ws, id)
					if rematchIndex == lowestRematchIndex {
						if whichLeader == 0 {
							rs.TrainerRematches[id] = uint8(lowestRematchIndex)
							break
						}
						whichLeader--
					}
				}
			}
		}
	}
}

func getGymLeaderRematchIndex(ws *state.WorldState, trainerIdx constants.RematchID) int32 {
	entry, ok := setup.GetRematchEntry(trainerIdx)
	if !ok {
		return 5
	}
	for i := int32(0); i < 5; i++ {
		if !ws.TrainerFlagGet(entry.TrainerIDs[i]) {
			return i
		}
	}
	return 5
}
