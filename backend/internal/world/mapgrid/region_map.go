// PBH Ref: src/region_map.c, include/region_map.h (lógica de servidor sin UI BG2/zoom/sprites GBA)
package mapgrid

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Dimensiones y límites de cursor de la cuadrícula del mapa regional (PBH: src/region_map.c:41-46).
const (
	RegionMapWidth  uint16 = 28
	RegionMapHeight uint16 = 15
	MapCursorXMin   uint16 = 1
	MapCursorYMin   uint16 = 2
	MapCursorXMax   uint16 = MapCursorXMin + RegionMapWidth - 1
	MapCursorYMax   uint16 = MapCursorYMin + RegionMapHeight - 1
)

// RegionMapType identifica qué mapa regional está activo (PBH: enum RegionMapType).
type RegionMapType uint8

const (
	RegionMapHoenn RegionMapType = iota
	RegionMapKanto
	RegionMapSevii123
	RegionMapSevii45
	RegionMapSevii67
)

// MapSecType clasifica el tipo de sección del mapa regional para navegación/Vuelo (PBH: MAPSECTYPE_*).
type MapSecType uint8

const (
	MapSecTypeNone MapSecType = iota
	MapSecTypeRoute
	MapSecTypeCityCanFly
	MapSecTypeCityCantFly
	MapSecTypeBattleFrontier
	NumMapSecTypes
)

// FlyDestination representa el destino resuelto de Vuelo (PBH: FilterFlyDestination / SetFlyDestination).
type FlyDestination struct {
	HealLocation constants.HealLocationID
	MapID        constants.MapID
	WarpID       constants.WarpID
}

// RegionMapCursorState resume la posición del jugador en el mapa regional (PBH: campos lógicos de struct RegionMap).
type RegionMapCursorState struct {
	MapSecID        constants.MapSection
	MapSecType      MapSecType
	PosWithinMapSec uint8
	CursorPosX      uint16
	CursorPosY      uint16
	PlayerIsInCave  bool
}

type specialPlaceMapping struct {
	from constants.MapSection
	to   constants.MapSection
}

// Tabla sRegionMap_SpecialPlaceLocations de src/region_map.c:143-173 (con BUGFIX en Underwater125 -> Route125).
var specialPlaceLocations = []specialPlaceMapping{
	{constants.MapSecUnderwater105, constants.MapSecRoute105},
	{constants.MapSecUnderwater124, constants.MapSecRoute124},
	{constants.MapSecUnderwater125, constants.MapSecRoute125},
	{constants.MapSecUnderwater126, constants.MapSecRoute126},
	{constants.MapSecUnderwater127, constants.MapSecRoute127},
	{constants.MapSecUnderwater128, constants.MapSecRoute128},
	{constants.MapSecUnderwater129, constants.MapSecRoute129},
	{constants.MapSecUnderwaterSootopolis, constants.MapSecSootopolisCity},
	{constants.MapSecUnderwaterSeafloorCavern, constants.MapSecRoute128},
	{constants.MapSecAquaHideout, constants.MapSecLilycoveCity},
	{constants.MapSecAquaHideoutOld, constants.MapSecLilycoveCity},
	{constants.MapSecMagmaHideout, constants.MapSecRoute112},
	{constants.MapSecUnderwaterSealedChamber, constants.MapSecRoute134},
	{constants.MapSecPetalburgWoods, constants.MapSecRoute104},
	{constants.MapSecJaggedPass, constants.MapSecRoute112},
	{constants.MapSecMtPyre, constants.MapSecRoute122},
	{constants.MapSecSkyPillar, constants.MapSecRoute131},
	{constants.MapSecMirageTower, constants.MapSecRoute111},
	{constants.MapSecTrainerHill, constants.MapSecRoute111},
	{constants.MapSecDesertUnderpass, constants.MapSecRoute114},
	{constants.MapSecAlteringCave, constants.MapSecRoute103},
	{constants.MapSecArtisanCave, constants.MapSecRoute103},
	{constants.MapSecAbandonedShip, constants.MapSecRoute108},
}

var marineCaveMapSecIDs = [2]constants.MapSection{
	constants.MapSecMarineCave,
	constants.MapSecUnderwaterMarineCave,
}

var terraOrMarineCaveMapSecIDs = [constants.AbnormalWeatherLocations]constants.MapSection{
	constants.AbnormalWeatherRoute114North - 1: constants.MapSecRoute114,
	constants.AbnormalWeatherRoute114South - 1: constants.MapSecRoute114,
	constants.AbnormalWeatherRoute115West - 1:  constants.MapSecRoute115,
	constants.AbnormalWeatherRoute115East - 1:  constants.MapSecRoute115,
	constants.AbnormalWeatherRoute116North - 1: constants.MapSecRoute116,
	constants.AbnormalWeatherRoute116South - 1: constants.MapSecRoute116,
	constants.AbnormalWeatherRoute118East - 1:  constants.MapSecRoute118,
	constants.AbnormalWeatherRoute118West - 1:  constants.MapSecRoute118,
	constants.AbnormalWeatherRoute105North - 1: constants.MapSecRoute105,
	constants.AbnormalWeatherRoute105South - 1: constants.MapSecRoute105,
	constants.AbnormalWeatherRoute125West - 1:  constants.MapSecRoute125,
	constants.AbnormalWeatherRoute125East - 1:  constants.MapSecRoute125,
	constants.AbnormalWeatherRoute127North - 1: constants.MapSecRoute127,
	constants.AbnormalWeatherRoute127South - 1: constants.MapSecRoute127,
	constants.AbnormalWeatherRoute129West - 1:  constants.MapSecRoute129,
	constants.AbnormalWeatherRoute129East - 1:  constants.MapSecRoute129,
}

type uCoords16 struct {
	x uint16
	y uint16
}

var marineCaveLocationCoords = [constants.MarineCaveLocations]uCoords16{
	constants.AbnormalWeatherRoute105North - constants.MarineCaveLocationsStart: {0, 10},
	constants.AbnormalWeatherRoute105South - constants.MarineCaveLocationsStart: {0, 12},
	constants.AbnormalWeatherRoute125West - constants.MarineCaveLocationsStart:  {24, 3},
	constants.AbnormalWeatherRoute125East - constants.MarineCaveLocationsStart:  {25, 4},
	constants.AbnormalWeatherRoute127North - constants.MarineCaveLocationsStart: {25, 6},
	constants.AbnormalWeatherRoute127South - constants.MarineCaveLocationsStart: {25, 7},
	constants.AbnormalWeatherRoute129West - constants.MarineCaveLocationsStart:  {24, 10},
	constants.AbnormalWeatherRoute129East - constants.MarineCaveLocationsStart:  {24, 10},
}

var offMapEventIslandSecIDs = [3]constants.MapSection{
	constants.MapSecBirthIsland,
	constants.MapSecFarawayIsland,
	constants.MapSecNavelRock,
}

type mapHealLocEntry struct {
	mapID        constants.MapID
	healLocation constants.HealLocationID
}

// Tabla sMapHealLocations de src/region_map.c:377-532 para las secciones de Hoenn.
var mapHealLocations = map[constants.MapSection]mapHealLocEntry{
	constants.MapSecLittlerootTown: {constants.MapLittlerootTown, constants.HealLocationLittlerootTownBrendansHouse2F},
	constants.MapSecOldaleTown:     {constants.MapOldaleTown, constants.HealLocationOldaleTown},
	constants.MapSecDewfordTown:    {constants.MapDewfordTown, constants.HealLocationDewfordTown},
	constants.MapSecLavaridgeTown:  {constants.MapLavaridgeTown, constants.HealLocationLavaridgeTown},
	constants.MapSecFallarborTown:  {constants.MapFallarborTown, constants.HealLocationFallarborTown},
	constants.MapSecVerdanturfTown: {constants.MapVerdanturfTown, constants.HealLocationVerdanturfTown},
	constants.MapSecPacifidlogTown: {constants.MapPacifidlogTown, constants.HealLocationPacifidlogTown},
	constants.MapSecPetalburgCity:  {constants.MapPetalburgCity, constants.HealLocationPetalburgCity},
	constants.MapSecSlateportCity:  {constants.MapSlateportCity, constants.HealLocationSlateportCity},
	constants.MapSecMauvilleCity:   {constants.MapMauvilleCity, constants.HealLocationMauvilleCity},
	constants.MapSecRustboroCity:   {constants.MapRustboroCity, constants.HealLocationRustboroCity},
	constants.MapSecFortreeCity:    {constants.MapFortreeCity, constants.HealLocationFortreeCity},
	constants.MapSecLilycoveCity:   {constants.MapLilycoveCity, constants.HealLocationLilycoveCity},
	constants.MapSecMossdeepCity:   {constants.MapMossdeepCity, constants.HealLocationMossdeepCity},
	constants.MapSecSootopolisCity: {constants.MapSootopolisCity, constants.HealLocationSootopolisCity},
	constants.MapSecEverGrandeCity: {constants.MapEverGrandeCity, constants.HealLocationEverGrandeCity},
	constants.MapSecRoute101:       {constants.MapRoute101, constants.HealLocationNone},
	constants.MapSecRoute102:       {constants.MapRoute102, constants.HealLocationNone},
	constants.MapSecRoute103:       {constants.MapRoute103, constants.HealLocationNone},
	constants.MapSecRoute104:       {constants.MapRoute104, constants.HealLocationNone},
	constants.MapSecRoute105:       {constants.MapRoute105, constants.HealLocationNone},
	constants.MapSecRoute106:       {constants.MapRoute106, constants.HealLocationNone},
	constants.MapSecRoute107:       {constants.MapRoute107, constants.HealLocationNone},
	constants.MapSecRoute108:       {constants.MapRoute108, constants.HealLocationNone},
	constants.MapSecRoute109:       {constants.MapRoute109, constants.HealLocationNone},
	constants.MapSecRoute110:       {constants.MapRoute110, constants.HealLocationNone},
	constants.MapSecRoute111:       {constants.MapRoute111, constants.HealLocationNone},
	constants.MapSecRoute112:       {constants.MapRoute112, constants.HealLocationNone},
	constants.MapSecRoute113:       {constants.MapRoute113, constants.HealLocationNone},
	constants.MapSecRoute114:       {constants.MapRoute114, constants.HealLocationNone},
	constants.MapSecRoute115:       {constants.MapRoute115, constants.HealLocationNone},
	constants.MapSecRoute116:       {constants.MapRoute116, constants.HealLocationNone},
	constants.MapSecRoute117:       {constants.MapRoute117, constants.HealLocationNone},
	constants.MapSecRoute118:       {constants.MapRoute118, constants.HealLocationNone},
	constants.MapSecRoute119:       {constants.MapRoute119, constants.HealLocationNone},
	constants.MapSecRoute120:       {constants.MapRoute120, constants.HealLocationNone},
	constants.MapSecRoute121:       {constants.MapRoute121, constants.HealLocationNone},
	constants.MapSecRoute122:       {constants.MapRoute122, constants.HealLocationNone},
	constants.MapSecRoute123:       {constants.MapRoute123, constants.HealLocationNone},
	constants.MapSecRoute124:       {constants.MapRoute124, constants.HealLocationNone},
	constants.MapSecRoute125:       {constants.MapRoute125, constants.HealLocationNone},
	constants.MapSecRoute126:       {constants.MapRoute126, constants.HealLocationNone},
	constants.MapSecRoute127:       {constants.MapRoute127, constants.HealLocationNone},
	constants.MapSecRoute128:       {constants.MapRoute128, constants.HealLocationNone},
	constants.MapSecRoute129:       {constants.MapRoute129, constants.HealLocationNone},
	constants.MapSecRoute130:       {constants.MapRoute130, constants.HealLocationNone},
	constants.MapSecRoute131:       {constants.MapRoute131, constants.HealLocationNone},
	constants.MapSecRoute132:       {constants.MapRoute132, constants.HealLocationNone},
	constants.MapSecRoute133:       {constants.MapRoute133, constants.HealLocationNone},
	constants.MapSecRoute134:       {constants.MapRoute134, constants.HealLocationNone},
}

// GetRegionMapType determina qué tipo de mapa regional corresponde a mapSecID (PBH: GetRegionMapType).
func GetRegionMapType(mapSecID constants.MapSection) RegionMapType {
	if GetRegionForSectionID(mapSecID) == constants.RegionKanto {
		switch GetKantoSubregion(mapSecID) {
		case constants.KantoSubRegionSevii123:
			return RegionMapSevii123
		case constants.KantoSubRegionSevii45:
			return RegionMapSevii45
		case constants.KantoSubRegionSevii67:
			return RegionMapSevii67
		default:
			return RegionMapKanto
		}
	}
	return RegionMapHoenn
}

// GetRegionMapSecIDAt consulta la sección de mapa de Hoenn en coordenadas de cursor (x, y) (PBH: GetRegionMapSecIdAt).
func GetRegionMapSecIDAt(snap *catalog.CatalogSnapshot, x, y uint16) constants.MapSection {
	if snap == nil || y < MapCursorYMin || y > MapCursorYMax || x < MapCursorXMin || x > MapCursorXMax {
		return constants.MapSecNone
	}
	gy := int(y - MapCursorYMin)
	gx := int(x - MapCursorXMin)
	if gy < 0 || gy >= len(snap.RegionMap.HoennGrid) {
		return constants.MapSecNone
	}
	row := snap.RegionMap.HoennGrid[gy]
	if gx < 0 || gx >= len(row) {
		return constants.MapSecNone
	}
	return row[gx]
}

// GetMapsecType devuelve el tipo de sección (ruta, ciudad visitada/no visitada, Frente Batalla) (PBH: GetMapsecType).
func GetMapsecType(ws *state.WorldState, mapSecID constants.MapSection) MapSecType {
	visited := func(f constants.FlagID) MapSecType {
		if ws != nil && ws.FlagGet(f) {
			return MapSecTypeCityCanFly
		}
		return MapSecTypeCityCantFly
	}
	switch mapSecID {
	case constants.MapSecNone:
		return MapSecTypeNone
	case constants.MapSecLittlerootTown:
		return visited(constants.FlagVisitedLittlerootTown)
	case constants.MapSecOldaleTown:
		return visited(constants.FlagVisitedOldaleTown)
	case constants.MapSecDewfordTown:
		return visited(constants.FlagVisitedDewfordTown)
	case constants.MapSecLavaridgeTown:
		return visited(constants.FlagVisitedLavaridgeTown)
	case constants.MapSecFallarborTown:
		return visited(constants.FlagVisitedFallarborTown)
	case constants.MapSecVerdanturfTown:
		return visited(constants.FlagVisitedVerdanturfTown)
	case constants.MapSecPacifidlogTown:
		return visited(constants.FlagVisitedPacifidlogTown)
	case constants.MapSecPetalburgCity:
		return visited(constants.FlagVisitedPetalburgCity)
	case constants.MapSecSlateportCity:
		return visited(constants.FlagVisitedSlateportCity)
	case constants.MapSecMauvilleCity:
		return visited(constants.FlagVisitedMauvilleCity)
	case constants.MapSecRustboroCity:
		return visited(constants.FlagVisitedRustboroCity)
	case constants.MapSecFortreeCity:
		return visited(constants.FlagVisitedFortreeCity)
	case constants.MapSecLilycoveCity:
		return visited(constants.FlagVisitedLilycoveCity)
	case constants.MapSecMossdeepCity:
		return visited(constants.FlagVisitedMossdeepCity)
	case constants.MapSecSootopolisCity:
		return visited(constants.FlagVisitedSootopolisCity)
	case constants.MapSecEverGrandeCity:
		return visited(constants.FlagVisitedEverGrandeCity)
	case constants.MapSecBattleFrontier:
		if ws != nil && ws.FlagGet(constants.FlagLandmarkBattleFrontier) {
			return MapSecTypeBattleFrontier
		}
		return MapSecTypeNone
	case constants.MapSecSouthernIsland:
		if ws != nil && ws.FlagGet(constants.FlagLandmarkSouthernIsland) {
			return MapSecTypeRoute
		}
		return MapSecTypeNone
	case constants.MapSecPalletTown:
		return visited(constants.FlagWorldMapPalletTown)
	case constants.MapSecViridianCity:
		return visited(constants.FlagWorldMapViridianCity)
	case constants.MapSecPewterCity:
		return visited(constants.FlagWorldMapPewterCity)
	case constants.MapSecCeruleanCity:
		return visited(constants.FlagWorldMapCeruleanCity)
	case constants.MapSecLavenderTown:
		return visited(constants.FlagWorldMapLavenderTown)
	case constants.MapSecVermilionCity:
		return visited(constants.FlagWorldMapVermilionCity)
	case constants.MapSecCeladonCity:
		return visited(constants.FlagWorldMapCeladonCity)
	case constants.MapSecFuchsiaCity:
		return visited(constants.FlagWorldMapFuchsiaCity)
	case constants.MapSecCinnabarIsland:
		return visited(constants.FlagWorldMapCinnabarIsland)
	case constants.MapSecIndigoPlateau:
		return visited(constants.FlagWorldMapIndigoPlateauExterior)
	case constants.MapSecSaffronCity:
		return visited(constants.FlagWorldMapSaffronCity)
	case constants.MapSecOneIsland:
		return visited(constants.FlagWorldMapOneIsland)
	case constants.MapSecTwoIsland:
		return visited(constants.FlagWorldMapTwoIsland)
	case constants.MapSecThreeIsland:
		return visited(constants.FlagWorldMapThreeIsland)
	case constants.MapSecFourIsland:
		return visited(constants.FlagWorldMapFourIsland)
	case constants.MapSecFiveIsland:
		return visited(constants.FlagWorldMapFiveIsland)
	case constants.MapSecSevenIsland:
		return visited(constants.FlagWorldMapSevenIsland)
	case constants.MapSecSixIsland:
		return visited(constants.FlagWorldMapSixIsland)
	case constants.MapSecRoute4Pokecenter:
		return visited(constants.FlagWorldMapRoute4PokemonCenter1F)
	case constants.MapSecRoute10Pokecenter:
		return visited(constants.FlagWorldMapRoute10PokemonCenter1F)
	default:
		return MapSecTypeRoute
	}
}

func getTerraOrMarineCaveMapSecID(ws *state.WorldState) constants.MapSection {
	var idx int16
	if ws != nil {
		idx = int16(ws.VarGet(constants.VarAbnormalWeatherLocation)) - 1
	} else {
		idx = -1
	}
	if idx < 0 || int(idx) >= len(terraOrMarineCaveMapSecIDs) {
		idx = 0
	}
	return terraOrMarineCaveMapSecIDs[idx]
}

// CorrectSpecialMapSecID traduce secciones especiales (Cueva Marina/Terrena, subacuáticas, Guarida Aqua/Magma, etc.)
// a su sección padre en el mapa regional (PBH: CorrectSpecialMapSecId).
func CorrectSpecialMapSecID(ws *state.WorldState, mapSecID constants.MapSection) constants.MapSection {
	for _, id := range marineCaveMapSecIDs {
		if id == mapSecID {
			return getTerraOrMarineCaveMapSecID(ws)
		}
	}
	for _, m := range specialPlaceLocations {
		if m.from == mapSecID {
			return m.to
		}
	}
	return mapSecID
}

// GetMarineCaveCoords devuelve las coordenadas (cursorPosX, cursorPosY) de Cueva Marina según VAR_ABNORMAL_WEATHER_LOCATION
// (PBH: GetMarineCaveCoords).
func GetMarineCaveCoords(ws *state.WorldState) (uint16, uint16) {
	loc := constants.MarineCaveLocationsStart
	if ws != nil {
		raw := constants.AbnormalWeatherLocation(ws.VarGet(constants.VarAbnormalWeatherLocation))
		if raw >= constants.MarineCaveLocationsStart && raw <= constants.AbnormalWeatherLocations {
			loc = raw
		}
	}
	idx := int(loc - constants.MarineCaveLocationsStart)
	c := marineCaveLocationCoords[idx]
	return c.x + MapCursorXMin, c.y + MapCursorYMin
}

// IsPlayerInAquaHideout reproduce la comprobación de Guarida Aqua antigua (PBH: IsPlayerInAquaHideout).
func IsPlayerInAquaHideout(mapSecID constants.MapSection) bool {
	return mapSecID == constants.MapSecAquaHideoutOld
}

// IsEventIslandMapSecID devuelve true si mapSecID es una isla de evento fuera del mapa (PBH: IsEventIslandMapSecId).
func IsEventIslandMapSecID(mapSecID constants.MapSection) bool {
	for _, id := range offMapEventIslandSecIDs {
		if id == mapSecID {
			return true
		}
	}
	return false
}

// GetMapSecEntry busca la entrada RegionMapSection de mapSecID en el catálogo.
func GetMapSecEntry(snap *catalog.CatalogSnapshot, mapSecID constants.MapSection) (model.RegionMapSection, bool) {
	if snap == nil {
		return model.RegionMapSection{}, false
	}
	if int(mapSecID) < len(snap.RegionMap.Sections) && snap.RegionMap.Sections[mapSecID].MapSec == mapSecID {
		return snap.RegionMap.Sections[mapSecID], true
	}
	for _, sec := range snap.RegionMap.Sections {
		if sec.MapSec == mapSecID {
			return sec, true
		}
	}
	return model.RegionMapSection{}, false
}

// GetMapName devuelve el nombre de la sección del mapa regional (PBH: GetMapName).
func GetMapName(snap *catalog.CatalogSnapshot, mapSecID constants.MapSection, secretBaseName string) string {
	if mapSecID == constants.MapSecSecretBase {
		return secretBaseName
	}
	if mapSecID < constants.MapSecNone {
		if sec, ok := GetMapSecEntry(snap, mapSecID); ok {
			return sec.Name
		}
	}
	return ""
}

// GetMapNameGeneric devuelve el nombre genérico manejando MAPSEC_DYNAMIC y MAPSEC_SECRET_BASE (PBH: GetMapNameGeneric).
func GetMapNameGeneric(snap *catalog.CatalogSnapshot, mapSecID constants.MapSection, secretBaseName string) string {
	switch mapSecID {
	case constants.MapSecDynamic:
		return "FERRY"
	case constants.MapSecSecretBase:
		if secretBaseName != "" {
			return secretBaseName
		}
		return "BASE SECRETA"
	default:
		return GetMapName(snap, mapSecID, secretBaseName)
	}
}

// GetMapNameHandleAquaHideout maneja además MAPSEC_AQUA_HIDEOUT_OLD (PBH: GetMapNameHandleAquaHideout).
func GetMapNameHandleAquaHideout(snap *catalog.CatalogSnapshot, mapSecID constants.MapSection, secretBaseName string) string {
	if mapSecID == constants.MapSecAquaHideoutOld {
		return "GUARIDA"
	}
	return GetMapNameGeneric(snap, mapSecID, secretBaseName)
}

func isMapSecIDInPrevRow(snap *catalog.CatalogSnapshot, mapSecID constants.MapSection, y uint16) bool {
	if y == 0 {
		return false
	}
	prevY := y - 1
	for x := MapCursorXMin; x <= MapCursorXMax; x++ {
		if GetRegionMapSecIDAt(snap, x, prevY) == mapSecID {
			return true
		}
	}
	return false
}

// GetPositionOfCursorWithinMapSec calcula el índice 0-based de la celda (cursorX, cursorY) dentro de una sección
// multi-celda (p. ej. Ciudad Colosalia: 0 = Liga Pokémon, 1 = Centro Pokémon) (PBH: GetPositionOfCursorWithinMapSec).
func GetPositionOfCursorWithinMapSec(snap *catalog.CatalogSnapshot, mapSecID constants.MapSection, cursorX, cursorY uint16) uint8 {
	if mapSecID == constants.MapSecNone || snap == nil {
		return 0
	}
	x := cursorX
	y := cursorY
	var pos uint8
	for {
		if x <= MapCursorXMin {
			if isMapSecIDInPrevRow(snap, mapSecID, y) {
				y--
				x = MapCursorXMax + 1
			} else {
				break
			}
		} else {
			x--
			if GetRegionMapSecIDAt(snap, x, y) == mapSecID {
				pos++
			}
		}
	}
	return pos
}

// ComputePlayerRegionMapPos calcula la sección y posición del cursor en el mapa regional para la ubicación del jugador
// (PBH: InitMapBasedOnPlayerLocation en src/region_map.c:1164-1305).
func ComputePlayerRegionMapPos(
	snap *catalog.CatalogSnapshot,
	ws *state.WorldState,
	currentHeader model.MapHeader,
	playerX, playerY int,
	escapeMapID constants.MapID, escapeX, escapeY int,
	dynamicMapID constants.MapID, dynamicX, dynamicY int,
) RegionMapCursorState {
	var res RegionMapCursorState
	var mapWidth, mapHeight, x, y uint16

	curLayout, _ := GetMapLayout(snap, currentHeader.LayoutID)
	mapType := ParseMapType(currentHeader.MapType)

	switch mapType {
	case constants.MapTypeUnderground, constants.MapTypeUnknown:
		res.PlayerIsInCave = true
		if currentHeader.AllowEscaping {
			escHeader, _ := GetMapHeader(snap, escapeMapID)
			escLayout, _ := GetMapLayout(snap, escHeader.LayoutID)
			res.MapSecID = escHeader.MapSecID
			mapWidth = escLayout.Width
			mapHeight = escLayout.Height
			x = uint16(max(escapeX, 0))
			y = uint16(max(escapeY, 0))
		} else {
			res.MapSecID = currentHeader.MapSecID
			mapWidth = 1
			mapHeight = 1
			x = 1
			y = 1
		}
	case constants.MapTypeSecretBase:
		dynHeader, _ := GetMapHeader(snap, dynamicMapID)
		dynLayout, _ := GetMapLayout(snap, dynHeader.LayoutID)
		res.MapSecID = dynHeader.MapSecID
		res.PlayerIsInCave = true
		mapWidth = dynLayout.Width
		mapHeight = dynLayout.Height
		x = uint16(max(dynamicX, 0))
		y = uint16(max(dynamicY, 0))
	case constants.MapTypeIndoor:
		res.MapSecID = currentHeader.MapSecID
		var refMapID constants.MapID
		if res.MapSecID != constants.MapSecDynamic {
			refMapID = escapeMapID
			x = uint16(max(escapeX, 0))
			y = uint16(max(escapeY, 0))
		} else {
			refMapID = dynamicMapID
			x = uint16(max(dynamicX, 0))
			y = uint16(max(dynamicY, 0))
		}
		refHeader, _ := GetMapHeader(snap, refMapID)
		refLayout, _ := GetMapLayout(snap, refHeader.LayoutID)
		if res.MapSecID == constants.MapSecDynamic {
			res.MapSecID = refHeader.MapSecID
		}
		res.PlayerIsInCave = IsPlayerInAquaHideout(res.MapSecID)
		mapWidth = refLayout.Width
		mapHeight = refLayout.Height
	default:
		res.MapSecID = currentHeader.MapSecID
		res.PlayerIsInCave = res.MapSecID == constants.MapSecUnderwaterSeafloorCavern ||
			res.MapSecID == constants.MapSecUnderwaterMarineCave
		mapWidth = curLayout.Width
		mapHeight = curLayout.Height
		x = uint16(max(playerX, 0))
		y = uint16(max(playerY, 0))
	}

	xOnMap := x
	sec, ok := GetMapSecEntry(snap, res.MapSecID)
	secW := uint16(sec.Width)
	secH := uint16(sec.Height)
	if !ok || secW == 0 {
		secW = 1
	}
	if !ok || secH == 0 {
		secH = 1
	}

	dimScale := mapWidth / secW
	if dimScale == 0 {
		dimScale = 1
	}
	x /= dimScale
	if x >= secW {
		x = secW - 1
	}

	dimScale = mapHeight / secH
	if dimScale == 0 {
		dimScale = 1
	}
	y /= dimScale
	if y >= secH {
		y = secH - 1
	}

	switch res.MapSecID {
	case constants.MapSecRoute114:
		if y != 0 {
			x = 0
		}
	case constants.MapSecRoute126, constants.MapSecUnderwater126:
		x = 0
		if playerX > 32 {
			x++
		}
		if playerX > 51 {
			x++
		}
		y = 0
		if playerY > 37 {
			y++
		}
		if playerY > 56 {
			y++
		}
	case constants.MapSecRoute121:
		x = 0
		if xOnMap > 14 {
			x++
		}
		if xOnMap > 28 {
			x++
		}
		if xOnMap > 54 {
			x++
		}
	case constants.MapSecUnderwaterMarineCave:
		res.CursorPosX, res.CursorPosY = GetMarineCaveCoords(ws)
		res.MapSecType = GetMapsecType(ws, res.MapSecID)
		res.PosWithinMapSec = GetPositionOfCursorWithinMapSec(snap, res.MapSecID, res.CursorPosX, res.CursorPosY)
		return res
	}

	res.CursorPosX = uint16(sec.X) + x + MapCursorXMin
	res.CursorPosY = uint16(sec.Y) + y + MapCursorYMin
	res.MapSecType = GetMapsecType(ws, res.MapSecID)
	res.PosWithinMapSec = GetPositionOfCursorWithinMapSec(snap, res.MapSecID, res.CursorPosX, res.CursorPosY)
	return res
}

// FilterFlyDestination determina el HealLocationID destino para Vuelo según mapSecID, género y posición en sección
// (PBH: FilterFlyDestination en src/region_map.c:2487-2505). Devuelve (HealLocationNone, false) si requiere fallback de mapa.
func FilterFlyDestination(ws *state.WorldState, playerGender constants.TrainerGender, mapSecID constants.MapSection, posWithinMapSec uint8) (constants.HealLocationID, bool) {
	switch mapSecID {
	case constants.MapSecSouthernIsland:
		return constants.HealLocationSouthernIslandExterior, true
	case constants.MapSecBattleFrontier:
		return constants.HealLocationBattleFrontierOutsideEast, true
	case constants.MapSecLittlerootTown:
		if playerGender == constants.TrainerGenderMale {
			return constants.HealLocationLittlerootTownBrendansHouse, true
		}
		return constants.HealLocationLittlerootTownMaysHouse, true
	case constants.MapSecEverGrandeCity:
		if ws != nil && ws.FlagGet(constants.FlagLandmarkPokemonLeague) && posWithinMapSec == 0 {
			return constants.HealLocationEverGrandeCityPokemonLeague, true
		}
		return constants.HealLocationEverGrandeCity, true
	default:
		if entry, ok := mapHealLocations[mapSecID]; ok && entry.healLocation != constants.HealLocationNone {
			return entry.healLocation, true
		}
		return constants.HealLocationNone, false
	}
}

// ResolveFlyDestination resuelve el destino de Vuelo completo (HealLocation o fallback a MapID+WarpIDNone)
// (PBH: SetFlyDestination en src/region_map.c:2507-2514).
func ResolveFlyDestination(ws *state.WorldState, playerGender constants.TrainerGender, mapSecID constants.MapSection, posWithinMapSec uint8) (FlyDestination, bool) {
	if healLoc, ok := FilterFlyDestination(ws, playerGender, mapSecID, posWithinMapSec); ok {
		return FlyDestination{
			HealLocation: healLoc,
			WarpID:       constants.WarpIDNone,
		}, true
	}
	if entry, ok := mapHealLocations[mapSecID]; ok {
		return FlyDestination{
			HealLocation: constants.HealLocationNone,
			MapID:        entry.mapID,
			WarpID:       constants.WarpIDNone,
		}, true
	}
	return FlyDestination{WarpID: constants.WarpIDNone}, false
}
