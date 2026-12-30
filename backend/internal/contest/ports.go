// PBH Ref: include/contest.h, include/contest_util.h, include/pokeblock.h, data/specials.inc
// Adaptadores de los contratos *Port hacia P08 (world/state.ContestWorldPort) y P09
// (player.ContestPlayerPort), y registro de specials de Concursos y Pokécubos en scriptvm.
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Verificaciones en tiempo de compilación de todos los puertos hacia P08 y P09.
var (
	_ wstate.ContestWorldPort  = (*ContestManager)(nil)
	_ player.ContestPlayerPort = (*ContestManager)(nil)
)

// --- Implementación de world/state.ContestWorldPort ---

// InContestHall devuelve true si el jugador se encuentra en una Sala de Concursos o con concurso activo.
func (m *ContestManager) InContestHall() bool {
	if m == nil {
		return false
	}
	if m.State != nil && m.State.Run.Active {
		return true
	}
	if m.Session != nil && m.Session.Movement != nil {
		loc := m.Session.Movement.Location
		mapID := constants.MapID(uint16(loc.MapNum) | (uint16(loc.MapGroup) << 8))
		switch mapID {
		case constants.MapLilycoveCityContestHall,
			constants.MapContestHall,
			constants.MapContestHallBeauty,
			constants.MapContestHallTough,
			constants.MapContestHallCool,
			constants.MapContestHallSmart,
			constants.MapContestHallCute:
			return true
		}
	}
	if ws := m.ws(); ws != nil && ws.VarGet(constants.VarContestHallState) != 0 {
		return true
	}
	return false
}

// GetContestLinkWins devuelve el total acumulado de victorias (1º puesto) en concursos por enlace.
func (m *ContestManager) GetContestLinkWins() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	var total uint32
	for cat := constants.ContestCategory(0); cat < constants.ContestCategoriesCount; cat++ {
		total += uint32(m.State.ContestLinkResults[cat][0])
	}
	if total > 0xFFFF {
		return 0xFFFF
	}
	return uint16(total)
}

// --- Registro de Specials de P11 en scriptvm ---

// RegisterContestSpecials registra en scriptvm.HandlerRegistry los specials de Concursos y Pokécubos.
func RegisterContestSpecials(reg *scriptvm.HandlerRegistry, m *ContestManager) {
	if reg == nil || m == nil {
		return
	}

	reg.RegisterSpecial(scriptvm.SpecialGetContestWinnerId, func(ctx *scriptvm.ScriptContext) uint16 {
		id := uint16(m.GetContestWinnerID())
		if ws := m.ws(); ws != nil {
			ws.SpecialVar0x8005 = id
		}
		return id
	})

	reg.RegisterSpecial(scriptvm.SpecialGetContestPlayerId, func(ctx *scriptvm.ScriptContext) uint16 {
		id := uint16(m.GetContestPlayerID())
		if ws := m.ws(); ws != nil {
			ws.SpecialVar0x8004 = id
		}
		return id
	})

	reg.RegisterSpecial(scriptvm.SpecialGetNpcContestantLocalId, func(ctx *scriptvm.ScriptContext) uint16 {
		var contestant uint8
		if ws := m.ws(); ws != nil {
			contestant = uint8(ws.SpecialVar0x8005)
		}
		localID := GetNpcContestantLocalID(contestant)
		if ws := m.ws(); ws != nil {
			ws.SpecialVar0x8004 = localID
		}
		return localID
	})

	reg.RegisterSpecial(scriptvm.SpecialBufferContestWinnerTrainerName, func(ctx *scriptvm.ScriptContext) uint16 {
		winner := m.GetContestWinnerID()
		if int(winner) < constants.ContestantCount {
			m.State.LastBufferedTrainerName = m.State.Run.Contestants[winner].TrainerName
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialBufferContestWinnerMonName, func(ctx *scriptvm.ScriptContext) uint16 {
		winner := m.GetContestWinnerID()
		if int(winner) < constants.ContestantCount {
			m.State.LastBufferedMonName = m.State.Run.Contestants[winner].Nickname
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialBufferContestTrainerAndMonNames, func(ctx *scriptvm.ScriptContext) uint16 {
		var idx uint8
		if ws := m.ws(); ws != nil {
			idx = uint8(ws.SpecialVar0x8006)
		}
		if int(idx) < constants.ContestantCount {
			c := m.State.Run.Contestants[idx]
			m.State.LastBufferedTrainerName = c.TrainerName
			m.State.LastBufferedMonName = c.Nickname
			if ws := m.ws(); ws != nil {
				ws.SpecialVar0x8004 = uint16(c.Species)
			}
			return uint16(c.Species)
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialGetContestMonConditionRanking, func(ctx *scriptvm.ScriptContext) uint16 {
		var idx uint8
		if ws := m.ws(); ws != nil {
			idx = uint8(ws.SpecialVar0x8006)
		}
		rank := uint16(m.GetContestMonConditionRanking(idx))
		if ws := m.ws(); ws != nil {
			ws.SpecialVar0x8004 = rank
		}
		return rank
	})

	reg.RegisterSpecial(scriptvm.SpecialSetContestTrainerGfxIds, func(ctx *scriptvm.ScriptContext) uint16 {
		m.SetContestTrainerGfxIds()
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialTryEnterContestMon, func(ctx *scriptvm.ScriptContext) uint16 {
		ws := m.ws()
		if ws == nil {
			return uint16(constants.CantEnterContest)
		}
		cat := constants.ContestCategory(ws.SpecialVarContestCategory)
		rank := constants.ContestRank(ws.SpecialVarContestRank)
		res := uint16(m.TryEnterContestMon(m.State.Run.PartyIndex, cat, rank))
		ws.SpecialVarResult = res
		return res
	})

	reg.RegisterSpecial(scriptvm.SpecialGetContestantNamesAtRank, func(ctx *scriptvm.ScriptContext) uint16 {
		ws := m.ws()
		if ws == nil {
			return 0
		}
		nick, trainer, adj := m.GetContestantNamesAtRank(uint8(ws.SpecialVar0x8006))
		m.State.LastBufferedMonName = nick
		m.State.LastBufferedTrainerName = trainer
		ws.SpecialVar0x8006 = uint16(adj)
		return uint16(adj)
	})

	reg.RegisterSpecial(scriptvm.SpecialGetContestMonCondition, func(ctx *scriptvm.ScriptContext) uint16 {
		var idx uint8
		if ws := m.ws(); ws != nil {
			idx = uint8(ws.SpecialVar0x8006)
		}
		cond := uint16(m.GetContestMonCondition(idx))
		if ws := m.ws(); ws != nil {
			ws.SpecialVar0x8004 = cond
		}
		return cond
	})

	reg.RegisterSpecial(scriptvm.SpecialHasMonWonThisContestBefore, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.HasMonWonThisContestBefore() {
			return 1
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialGiveMonContestRibbon, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.GiveMonContestRibbon() {
			return 1
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialIsContestDebugActive, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.IsContestDebugActive() {
			return 1
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialShouldReadyContestArtist, func(ctx *scriptvm.ScriptContext) uint16 {
		var val uint16
		if m.ShouldReadyContestArtist() {
			val = 1
		}
		if ws := m.ws(); ws != nil {
			ws.SpecialVar0x8004 = val
		}
		return val
	})

	reg.RegisterSpecial(scriptvm.SpecialSaveMuseumContestPainting, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.SaveMuseumContestPainting() {
			return 1
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialDoesContestCategoryHaveMuseumPainting, func(ctx *scriptvm.ScriptContext) uint16 {
		ws := m.ws()
		if ws == nil {
			return 0
		}
		var val uint16
		if m.DoesContestCategoryHaveMuseumPainting(constants.ContestCategory(ws.SpecialVarContestCategory)) {
			val = 1
		}
		ws.SpecialVar0x8004 = val
		return val
	})

	reg.RegisterSpecial(scriptvm.SpecialCountPlayerMuseumPaintings, func(ctx *scriptvm.ScriptContext) uint16 {
		return uint16(m.CountPlayerMuseumPaintings())
	})

	reg.RegisterSpecial(scriptvm.SpecialGetFirstFreePokeblockSlot, func(ctx *scriptvm.ScriptContext) uint16 {
		return uint16(m.GetFirstFreePokeblockSlot())
	})

	reg.RegisterSpecial(scriptvm.SpecialGetPokeblockNameByMonNature, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.Session != nil && m.Session.Party != nil && m.Session.Party.Count > 0 {
			if name, ok := MonFavoritePokeblockName(entity.GetNature(&m.Session.Party.Mons[0])); ok {
				m.State.LastBufferedMonName = name
			} else {
				m.State.LastBufferedMonName = ""
			}
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialGenerateContestRand, func(ctx *scriptvm.ScriptContext) uint16 {
		ws := m.ws()
		if ws == nil {
			return 0
		}
		res := m.GenerateContestRand(ws.SpecialVarResult)
		ws.SpecialVarResult = res
		return res
	})

	reg.RegisterSpecial(scriptvm.SpecialClearLinkContestFlags, func(ctx *scriptvm.ScriptContext) uint16 {
		m.ClearLinkContestFlags()
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialIsWirelessContest, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.IsWirelessContest() {
			return 1
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialIsContestWithRSPlayer, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.IsContestWithRSPlayer() {
			return 1
		}
		return 0
	})
}
