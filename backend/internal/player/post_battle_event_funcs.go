// PBH Ref: src/post_battle_event_funcs.c (GameClear y SetCB2WhiteOut; EnterHallOfFame excluida como [frlg-pendiente])
// Secuencia autoritativa de victoria en la Liga Pokémon (curación, bandera GAME_CLEAR,
// tiempo récord de primer Hall of Fame, warp de continuación a Villa Raíz, Cinta de Campeón
// y emisión del programa de TV Spot the Cuties) y señalización lógica de derrota (White Out).
// --- cuidado revisar por ser implementacion de IA
package player

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// GameClearResult resume los efectos ejecutados por GameClear para la sesión/cliente.
type GameClearResult struct {
	HadPreviousHoFRecords bool
	FirstHOFPlayTime      uint32
	ContinueHealLocation  constants.HealLocationID
	AwardedChampionRibbon bool
	CutiesTVPartyIndex    int // -1 si no se emitió Spot the Cuties
	CutiesTVTriggered     bool
}

// GameClear ejecuta la secuencia completa de victoria tras derrotar al Campeón en Emerald
// (PBH: GameClear en src/post_battle_event_funcs.c:13-87).
//
// Parámetros:
//   - healParty: callback opcional para curar el equipo (si es nil, cura party.Mons directamente).
//   - tvState: estado de TV opcional para emitir Spot the Cuties si el mejor mon supera 4 cintas.
//
// Nota de alcance FRLG: EnterHallOfFame (src/post_battle_event_funcs.c:95-137) es exclusivo de FRLG
// (HEAL_LOCATION_PALLET_TOWN + CB2_DoHallOfFameScreenFrlg) y se excluye por regla [frlg-pendiente].
func GameClear(
	profile *Profile,
	ws *wstate.WorldState,
	wm *movement.WorldMovement,
	party *storage.Party,
	snap *catalog.CatalogSnapshot,
	tvState *tv.TVState,
	gameLang constants.Language,
	healParty func(),
) GameClearResult {
	res := GameClearResult{
		CutiesTVPartyIndex: -1,
	}

	// 1. HealPlayerParty()
	if healParty != nil {
		healParty()
	} else if party != nil {
		for i := 0; i < constants.PartySize; i++ {
			if party.Mons[i].Box.HasSpecies {
				entity.HealPokemon(&party.Mons[i], snap)
			}
		}
	}

	// 2. Bandera FLAG_SYS_GAME_CLEAR y gHasHallOfFameRecords
	if ws != nil {
		if ws.FlagGet(constants.FlagSysGameClear) {
			res.HadPreviousHoFRecords = true
			if profile != nil {
				profile.HasHallOfFameRecords = true
			}
		} else {
			res.HadPreviousHoFRecords = false
			if profile != nil {
				profile.HasHallOfFameRecords = false
			}
			ws.FlagSet(constants.FlagSysGameClear)
		}

		// 3. GAME_STAT_FIRST_HOF_PLAY_TIME si todavía es 0
		if ws.GetGameStat(constants.GameStatFirstHOFPlayTime) == 0 && profile != nil {
			packed := profile.PlayTime.PackFirstHOFPlayTime()
			ws.SetGameStat(constants.GameStatFirstHOFPlayTime, packed)
			res.FirstHOFPlayTime = packed
		} else {
			res.FirstHOFPlayTime = ws.GetGameStat(constants.GameStatFirstHOFPlayTime)
		}
	}

	// 4. SetContinueGameWarpStatus + HealLocation según género del jugador
	if profile != nil {
		profile.SetContinueGameWarpStatus()
		if profile.Gender == constants.TrainerGenderMale {
			res.ContinueHealLocation = constants.HealLocationLittlerootTownBrendansHouse2F
		} else {
			res.ContinueHealLocation = constants.HealLocationLittlerootTownMaysHouse2F
		}
		if wm != nil {
			wm.SetContinueGameWarpToHealLocation(snap, res.ContinueHealLocation)
		}
	}

	// 5. Otorgar MON_DATA_CHAMPION_RIBBON a todos los Pokémon válidos no-Huevo que aún no la tengan
	type ribbonCounter struct {
		partyIndex int
		count      uint32
	}
	var ribbonCounts [constants.PartySize]ribbonCounter
	ribbonGet := false

	for i := 0; i < constants.PartySize; i++ {
		ribbonCounts[i] = ribbonCounter{partyIndex: i, count: 0}
		if party == nil {
			continue
		}
		mon := &party.Mons[i]
		if mon.Box.HasSpecies && !mon.Box.IsEgg && !mon.Box.ChampionRibbon {
			mon.Box.ChampionRibbon = true
			ribbonCounts[i].count = mon.Box.RibbonCount()
			ribbonGet = true
		}
	}

	res.AwardedChampionRibbon = ribbonGet

	// 6. Estadística de cintas, FLAG_SYS_RIBBON_GET y programa Spot the Cuties
	if ribbonGet {
		if ws != nil {
			ws.IncrementGameStat(constants.GameStatReceivedRibbons)
			ws.FlagSet(constants.FlagSysRibbonGet)
		}

		// Selección exacta de PBH (src/post_battle_event_funcs.c:69-77)
		for i := 1; i < constants.PartySize; i++ {
			if ribbonCounts[i].count > ribbonCounts[0].count {
				ribbonCounts[0], ribbonCounts[i] = ribbonCounts[i], ribbonCounts[0]
			}
		}

		if ribbonCounts[0].count > uint32(constants.NumCutiesRibbons) {
			bestIdx := ribbonCounts[0].partyIndex
			res.CutiesTVPartyIndex = bestIdx
			if tvState != nil && party != nil {
				var name string
				var tid uint32
				if profile != nil {
					name = profile.Name
					tid = profile.TrainerID()
				}
				if gameLang == 0 {
					gameLang = constants.LanguageSpanish
				}
				res.CutiesTVTriggered = tvState.TryPutSpotTheCutiesOnAir(
					&party.Mons[bestIdx],
					uint8(constants.ChampionRibbon),
					name,
					tid,
					gameLang,
				)
			}
		}
	}

	// 7. Señalizar entrada a pantalla Hall of Fame (sustituye SetMainCallback2(CB2_DoHallOfFameScreen))
	if profile != nil {
		profile.HallOfFamePending = true
	}

	return res
}

// SetWhiteOut marca la transición lógica de derrota total del equipo (PBH: SetCB2WhiteOut en src/post_battle_event_funcs.c:89-93).
func SetWhiteOut(profile *Profile) bool {
	if profile != nil {
		profile.WhiteOutPending = true
	}
	return false
}
