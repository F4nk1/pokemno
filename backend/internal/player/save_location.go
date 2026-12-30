// PBH Ref: include/save_location.h, src/save_location.c, src/load_save.c:143-168 (ContinueGameWarp status)
// Gestión de banderas de save-warp (Centro Pokémon, Battle Tower Lobby, Campeón, ContinueGameWarp)
// y banderas de compatibilidad postgame/Pokédex (gcnLinkFlags, rama Emerald).
// --- cuidado revisar por ser implementacion de IA
package player

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
)

// SaveWarpFlag representa la máscara de bits specialSaveWarpFlags (PBH: include/save_location.h:5-13).
type SaveWarpFlag uint8

const (
	SaveWarpContinueGame SaveWarpFlag = 1 << 0 // CONTINUE_GAME_WARP
	SaveWarpPokeCenter   SaveWarpFlag = 1 << 1 // POKECENTER_SAVEWARP
	SaveWarpLobby        SaveWarpFlag = 1 << 2 // LOBBY_SAVEWARP
	SaveWarpChampion     SaveWarpFlag = 1 << 7 // CHAMPION_SAVEWARP
)

// Lista exacta de 38 mapas de Centros Pokémon, Liga y salas Link en Emerald
// (PBH: sSaveLocationPokeCenterList en src/save_location.c:21-60).
var saveLocationPokeCenterList = [...]constants.MapID{
	constants.MapOldaleTownPokemonCenter1F,
	constants.MapOldaleTownPokemonCenter2F,
	constants.MapDewfordTownPokemonCenter1F,
	constants.MapDewfordTownPokemonCenter2F,
	constants.MapLavaridgeTownPokemonCenter1F,
	constants.MapLavaridgeTownPokemonCenter2F,
	constants.MapFallarborTownPokemonCenter1F,
	constants.MapFallarborTownPokemonCenter2F,
	constants.MapVerdanturfTownPokemonCenter1F,
	constants.MapVerdanturfTownPokemonCenter2F,
	constants.MapPacifidlogTownPokemonCenter1F,
	constants.MapPacifidlogTownPokemonCenter2F,
	constants.MapPetalburgCityPokemonCenter1F,
	constants.MapPetalburgCityPokemonCenter2F,
	constants.MapSlateportCityPokemonCenter1F,
	constants.MapSlateportCityPokemonCenter2F,
	constants.MapMauvilleCityPokemonCenter1F,
	constants.MapMauvilleCityPokemonCenter2F,
	constants.MapRustboroCityPokemonCenter1F,
	constants.MapRustboroCityPokemonCenter2F,
	constants.MapFortreeCityPokemonCenter1F,
	constants.MapFortreeCityPokemonCenter2F,
	constants.MapLilycoveCityPokemonCenter1F,
	constants.MapLilycoveCityPokemonCenter2F,
	constants.MapMossdeepCityPokemonCenter1F,
	constants.MapMossdeepCityPokemonCenter2F,
	constants.MapSootopolisCityPokemonCenter1F,
	constants.MapSootopolisCityPokemonCenter2F,
	constants.MapEverGrandeCityPokemonCenter1F,
	constants.MapEverGrandeCityPokemonCenter2F,
	constants.MapEverGrandeCityPokemonLeague1F,
	constants.MapEverGrandeCityPokemonLeague2F,
	constants.MapBattleFrontierPokemonCenter1F,
	constants.MapBattleFrontierPokemonCenter2F,
	constants.MapBattleColosseum2p,
	constants.MapTradeCenter,
	constants.MapRecordCorner,
	constants.MapBattleColosseum4p,
}

// Lista exacta de mapas de recarga especial de Battle Tower Lobby
// (PBH: sSaveLocationReloadLocList en src/save_location.c:68-72).
var saveLocationReloadLocList = [...]constants.MapID{
	constants.MapBattleFrontierBattleTowerLobby,
}

func isMapInList(mapID constants.MapID, list []constants.MapID) bool {
	for _, candidate := range list {
		if candidate == mapID {
			return true
		}
	}
	return false
}

// IsMapPokeCenter indica si mapID pertenece a la lista de Centros Pokémon / Liga / salas Link
// (PBH: IsCurMapPokeCenter en src/save_location.c:63-66).
func IsMapPokeCenter(mapID constants.MapID) bool {
	return isMapInList(mapID, saveLocationPokeCenterList[:])
}

// IsMapReloadLocation indica si mapID corresponde al vestíbulo de Battle Tower
// (PBH: IsCurMapReloadLocation en src/save_location.c:74-77).
func IsMapReloadLocation(mapID constants.MapID) bool {
	return isMapInList(mapID, saveLocationReloadLocList[:])
}

// TrySetMapSaveWarpStatus actualiza los bits POKECENTER_SAVEWARP y LOBBY_SAVEWARP
// según el mapa actual del jugador (PBH: TrySetMapSaveWarpStatus en src/save_location.c:95-99).
func (p *Profile) TrySetMapSaveWarpStatus(curMap constants.MapID) {
	if p == nil {
		return
	}
	if !IsMapPokeCenter(curMap) {
		p.SpecialSaveWarpFlags &^= SaveWarpPokeCenter
	} else {
		p.SpecialSaveWarpFlags |= SaveWarpPokeCenter
	}
	if !IsMapReloadLocation(curMap) {
		p.SpecialSaveWarpFlags &^= SaveWarpLobby
	} else {
		p.SpecialSaveWarpFlags |= SaveWarpLobby
	}
}

// SetUnlockedPokedexFlags activa los bits de gcnLinkFlags al desbloquear la Pokédex en Emerald
// (PBH: SetUnlockedPokedexFlags en src/save_location.c:104-123, rama Emerald; FRLG omitida por regla [frlg-pendiente]).
func (p *Profile) SetUnlockedPokedexFlags() {
	if p == nil {
		return
	}
	p.GCNLinkFlags |= (1 << 15) | (1 << 0) | (1 << 1) | (1 << 2) | (1 << 3) | (1 << 4) | (1 << 5)
}

// SetPostgameFlags activa CHAMPION_SAVEWARP y los bits postgame de gcnLinkFlags
// (PBH: SetPostgameFlags en src/save_location.c:125-132).
func (p *Profile) SetPostgameFlags() {
	if p == nil {
		return
	}
	p.SpecialSaveWarpFlags |= SaveWarpChampion
	p.GCNLinkFlags |= (1 << 1) | (1 << 2) | (1 << 3) | (1 << 15)
}

// SetChampionSaveWarp activa el bit CHAMPION_SAVEWARP (PBH: SetChampionSaveWarp en src/save_location.c:134-137).
func (p *Profile) SetChampionSaveWarp() {
	if p == nil {
		return
	}
	p.SpecialSaveWarpFlags |= SaveWarpChampion
}

// =========================================================================
// Helpers de estado CONTINUE_GAME_WARP (PBH: src/load_save.c:143-168)
// =========================================================================

// UseContinueGameWarp devuelve true si está activo el bit CONTINUE_GAME_WARP (PBH: UseContinueGameWarp).
func (p *Profile) UseContinueGameWarp() bool {
	if p == nil {
		return false
	}
	return (p.SpecialSaveWarpFlags & SaveWarpContinueGame) != 0
}

// ClearContinueGameWarpStatus desactiva el bit CONTINUE_GAME_WARP (PBH: ClearContinueGameWarpStatus).
func (p *Profile) ClearContinueGameWarpStatus() {
	if p == nil {
		return
	}
	p.SpecialSaveWarpFlags &^= SaveWarpContinueGame
}

// SetContinueGameWarpStatus activa el bit CONTINUE_GAME_WARP (PBH: SetContinueGameWarpStatus).
func (p *Profile) SetContinueGameWarpStatus() {
	if p == nil {
		return
	}
	p.SpecialSaveWarpFlags |= SaveWarpContinueGame
}

// SetContinueGameWarpStatusToDynamicWarp copia DynamicWarp a ContinueGameWarp y activa CONTINUE_GAME_WARP
// (PBH: SetContinueGameWarpStatusToDynamicWarp en src/load_save.c:158-162).
func (p *Profile) SetContinueGameWarpStatusToDynamicWarp(wm *movement.WorldMovement) {
	if wm != nil {
		wm.SetContinueGameWarpToDynamicWarp()
	}
	p.SetContinueGameWarpStatus()
}

// ClearContinueGameWarpStatus2 desactiva el bit CONTINUE_GAME_WARP (PBH: ClearContinueGameWarpStatus2).
func (p *Profile) ClearContinueGameWarpStatus2() {
	p.ClearContinueGameWarpStatus()
}
