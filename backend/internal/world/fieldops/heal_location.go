// PBH Ref: src/heal_location.c, include/heal_location.h, src/data/heal_locations.json.txt
// --- cuidado revisar por ser implementacion de IA
package fieldops

import (
	"strconv"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	// DefaultPokemonCenterX y DefaultPokemonCenterY son las coordenadas por defecto
	// generadas por PBH cuando respawn_x/respawn_y no están explícitos en heal_locations.json.
	DefaultPokemonCenterX uint16 = 7
	DefaultPokemonCenterY uint16 = 4
)

func resolveHealLocationCoords(snap *catalog.CatalogSnapshot, hl model.HealLocation) model.HealLocation {
	if hl.MapGroup == 0 && hl.MapNum == 0 && hl.Map != "" && snap != nil {
		if hdr, ok := mapgrid.GetMapHeaderByName(snap, hl.Map); ok {
			hl.MapGroup = int8(hdr.Group)
			hl.MapNum = int8(hdr.Num)
		}
	}
	return hl
}

// GetHealLocationIndexByMap devuelve el HealLocationID (base 1) asociado a (mapGroup, mapNum),
// o HealLocationNone si no existe (PBH: GetHealLocationIndexByMap).
func GetHealLocationIndexByMap(snap *catalog.CatalogSnapshot, mapGroup, mapNum uint16) constants.HealLocationID {
	if snap == nil {
		return constants.HealLocationNone
	}
	for i := range snap.HealLocations {
		hl := resolveHealLocationCoords(snap, snap.HealLocations[i])
		if uint16(uint8(hl.MapGroup)) == mapGroup && uint16(uint8(hl.MapNum)) == mapNum {
			return constants.HealLocationID(i + 1)
		}
	}
	return constants.HealLocationNone
}

// GetHealLocationByMap devuelve la entrada de punto de curación para (mapGroup, mapNum)
// (PBH: GetHealLocationByMap).
func GetHealLocationByMap(snap *catalog.CatalogSnapshot, mapGroup, mapNum uint16) (model.HealLocation, bool) {
	idx := GetHealLocationIndexByMap(snap, mapGroup, mapNum)
	if idx == constants.HealLocationNone {
		return model.HealLocation{}, false
	}
	return GetHealLocation(snap, idx)
}

// GetHealLocationIndexByWarpData busca el HealLocationID que coincide exactamente con (mapGroup, mapNum, x, y)
// de warp (PBH: GetHealLocationIndexByWarpData).
func GetHealLocationIndexByWarpData(snap *catalog.CatalogSnapshot, warp movement.WarpData) constants.HealLocationID {
	if snap == nil {
		return constants.HealLocationNone
	}
	for i := range snap.HealLocations {
		hl := resolveHealLocationCoords(snap, snap.HealLocations[i])
		if hl.MapGroup == warp.MapGroup &&
			hl.MapNum == warp.MapNum &&
			int16(hl.X) == warp.X &&
			int16(hl.Y) == warp.Y {
			return constants.HealLocationID(i + 1)
		}
	}
	return constants.HealLocationNone
}

// GetHealLocation devuelve la definición del punto de curación por índice base 1
// (PBH: GetHealLocation).
func GetHealLocation(snap *catalog.CatalogSnapshot, index constants.HealLocationID) (model.HealLocation, bool) {
	if snap == nil || index == constants.HealLocationNone {
		return model.HealLocation{}, false
	}
	i := int(index) - 1
	if i < 0 || i >= len(snap.HealLocations) {
		return model.HealLocation{}, false
	}
	return resolveHealLocationCoords(snap, snap.HealLocations[i]), true
}

func isLastHealLocation(snap *catalog.CatalogSnapshot, lastHeal movement.WarpData, id constants.HealLocationID) bool {
	loc, ok := GetHealLocation(snap, id)
	if !ok {
		return false
	}
	return lastHeal.MapGroup == loc.MapGroup &&
		lastHeal.MapNum == loc.MapNum &&
		lastHeal.WarpID == constants.WarpIDNone &&
		lastHeal.X == int16(loc.X) &&
		lastHeal.Y == int16(loc.Y)
}

// IsLastHealLocationPlayerHouse indica si el último punto de curación registrado corresponde
// a la casa del jugador en Villa Raíz (1F/2F de Bruno o Aura) o Pueblo Paleta
// (PBH: IsLastHealLocationPlayerHouse).
func IsLastHealLocationPlayerHouse(snap *catalog.CatalogSnapshot, lastHeal movement.WarpData) bool {
	return isLastHealLocation(snap, lastHeal, constants.HealLocationLittlerootTownMaysHouse) ||
		isLastHealLocation(snap, lastHeal, constants.HealLocationLittlerootTownMaysHouse2F) ||
		isLastHealLocation(snap, lastHeal, constants.HealLocationLittlerootTownBrendansHouse) ||
		isLastHealLocation(snap, lastHeal, constants.HealLocationLittlerootTownBrendansHouse2F) ||
		isLastHealLocation(snap, lastHeal, constants.HealLocationPalletTown)
}

// GetHealNpcLocalID resuelve el LocalID numérico (base 1) del NPC curandero para healLocationID
// a partir de respawn_npc en el mapa de respawn (PBH: GetHealNpcLocalId).
func GetHealNpcLocalID(snap *catalog.CatalogSnapshot, healLocationID constants.HealLocationID) constants.LocalID {
	hl, ok := GetHealLocation(snap, healLocationID)
	if !ok || hl.RespawnNPC == "" {
		return constants.LocalIDNone
	}
	if n, err := strconv.Atoi(hl.RespawnNPC); err == nil && n > 0 && n <= 0xFF {
		return constants.LocalID(n)
	}
	respawnMapName := hl.RespawnMap
	if respawnMapName == "" {
		respawnMapName = hl.Map
	}
	if respawnMapName != "" {
		if hdr, ok := mapgrid.GetMapHeaderByName(snap, respawnMapName); ok {
			for i, obj := range hdr.ObjectEvents {
				if obj.LocalID == hl.RespawnNPC {
					return constants.LocalID(i + 1)
				}
			}
		}
	}
	return constants.LocalIDNone
}

// SetWhiteoutRespawnWarpAndHealerNPC calcula el warp de reaparición tras derrota total
// y asigna ws.SpecialVarLastTalked al NPC enfermera/madre correspondiente
// (PBH: SetWhiteoutRespawnWarpAndHealerNPC).
func SetWhiteoutRespawnWarpAndHealerNPC(
	snap *catalog.CatalogSnapshot,
	ws *state.WorldState,
	lastHeal movement.WarpData,
) (movement.WarpData, constants.LocalID) {
	healLocationID := GetHealLocationIndexByWarpData(snap, lastHeal)
	healNpcLocalID := GetHealNpcLocalID(snap, healLocationID)
	if healNpcLocalID == constants.LocalIDNone {
		return lastHeal, constants.LocalIDNone
	}

	hl, ok := GetHealLocation(snap, healLocationID)
	if !ok || hl.RespawnMap == "" {
		return lastHeal, constants.LocalIDNone
	}

	respawnHdr, ok := mapgrid.GetMapHeaderByName(snap, hl.RespawnMap)
	if !ok {
		return lastHeal, constants.LocalIDNone
	}

	rx := hl.RespawnX
	ry := hl.RespawnY
	if rx == 0 && ry == 0 {
		rx = DefaultPokemonCenterX
		ry = DefaultPokemonCenterY
	}

	warp := movement.WarpData{
		MapGroup: int8(respawnHdr.Group),
		MapNum:   int8(respawnHdr.Num),
		WarpID:   constants.WarpIDNone,
		X:        int16(rx),
		Y:        int16(ry),
	}
	if ws != nil {
		ws.SpecialVarLastTalked = uint16(healNpcLocalID)
	}
	return warp, healNpcLocalID
}
