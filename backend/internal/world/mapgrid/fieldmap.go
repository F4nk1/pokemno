// PBH Ref: src/fieldmap.c, include/fieldmap.h, include/global.fieldmap.h (parte mapa)
package mapgrid

import (
	"fmt"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// Constantes de dimensiones, máscaras y desplazamientos de la rejilla de mapas Emerald (PBH: fieldmap.h / global.fieldmap.h).
const (
	NumTilesInPrimary     = 512
	NumMetatilesInPrimary = 512
	NumPalsInPrimary      = 6
	NumMetatilesTotal     = 1024
	MaxMapDataSize        = 10240

	MapOffset  = 7
	MapOffsetW = MapOffset*2 + 1 // 15
	MapOffsetH = MapOffset * 2   // 14

	MapGridMetatileIDMask  uint16 = 0x03FF // Bits 0-9
	MapGridCollisionMask   uint16 = 0x0C00 // Bits 10-11
	MapGridElevationMask   uint16 = 0xF000 // Bits 12-15
	MapGridMetatileIDShift        = 0
	MapGridCollisionShift         = 10
	MapGridElevationShift         = 12

	MapGridUndefined  uint16 = MapGridMetatileIDMask
	MapGridImpassable uint16 = MapGridCollisionMask

	MetatileAttrBehaviorMask  uint32 = 0x00FF // Bits 0-7
	MetatileAttrLayerMask     uint32 = 0xF000 // Bits 12-15
	MetatileAttrBehaviorShift        = 0
	MetatileAttrLayerShift           = 12

	MetatileRowWidth = 8
)

// Elevaciones estándar de la rejilla (PBH: ELEVATION_* en include/global.fieldmap.h).
const (
	ElevationTransition uint8  = 0
	ElevationSurf       uint8  = 1
	ElevationDefault    uint8  = 3
	ElevationMultiLevel uint8  = 15
	ElevationInvalid    uint16 = 0xFFFF
)

// MetatileLayerType identifica la composición de capas de un metatile (PBH: METATILE_LAYER_TYPE_*).
type MetatileLayerType uint8

const (
	MetatileLayerTypeNormal  MetatileLayerType = iota // middle + top
	MetatileLayerTypeCovered                          // bottom + middle
	MetatileLayerTypeSplit                            // bottom + top
)

// MetatileAttribute identifica el atributo a extraer de metatile_attributes (PBH: METATILE_ATTRIBUTE_*).
type MetatileAttribute uint8

const (
	MetatileAttributeBehavior MetatileAttribute = iota
	MetatileAttributeTerrain
	MetatileAttribute2
	MetatileAttribute3
	MetatileAttributeEncounterType
	MetatileAttribute5
	MetatileAttributeLayerType
	MetatileAttribute7
	MetatileAttributeCount
	MetatileAttributesAll MetatileAttribute = 255
)

// TileEncounterType clasifica el tipo de encuentro de un metatile (PBH: TILE_ENCOUNTER_*).
type TileEncounterType uint8

const (
	TileEncounterNone TileEncounterType = iota
	TileEncounterLand
	TileEncounterWater
)

// TileTerrain clasifica el terreno de un metatile (PBH: TILE_TERRAIN_*).
type TileTerrain uint8

const (
	TileTerrainNormal TileTerrain = iota
	TileTerrainGrass
	TileTerrainWater
	TileTerrainWaterfall
)

var metatileAttrMasksEmerald = [MetatileAttributeCount]uint32{
	MetatileAttributeBehavior:      MetatileAttrBehaviorMask,
	MetatileAttributeTerrain:       0xFFFFFFFF,
	MetatileAttribute2:             0xFFFFFFFF,
	MetatileAttribute3:             0xFFFFFFFF,
	MetatileAttributeEncounterType: 0xFFFFFFFF,
	MetatileAttribute5:             0xFFFFFFFF,
	MetatileAttributeLayerType:     MetatileAttrLayerMask,
	MetatileAttribute7:             0xFFFFFFFF,
}

var metatileAttrShiftsEmerald = [MetatileAttributeCount]uint8{
	MetatileAttributeBehavior:      MetatileAttrBehaviorShift,
	MetatileAttributeTerrain:       0,
	MetatileAttribute2:             0,
	MetatileAttribute3:             0,
	MetatileAttributeEncounterType: 0,
	MetatileAttribute5:             0,
	MetatileAttributeLayerType:     MetatileAttrLayerShift,
	MetatileAttribute7:             0,
}

// Helpers de empaquetado/desempaquetado de entradas de la rejilla (PBH: PACK_*/UNPACK_*).
func PackMetatile(metatileID uint16) uint16 { return metatileID & MapGridMetatileIDMask }
func PackCollision(collision uint8) uint16 {
	return (uint16(collision) << MapGridCollisionShift) & MapGridCollisionMask
}
func PackElevation(elevation uint8) uint16 {
	return (uint16(elevation) << MapGridElevationShift) & MapGridElevationMask
}
func UnpackMetatile(block uint16) uint16 {
	return (block & MapGridMetatileIDMask) >> MapGridMetatileIDShift
}
func UnpackCollision(block uint16) uint8 {
	return uint8((block & MapGridCollisionMask) >> MapGridCollisionShift)
}
func UnpackElevation(block uint16) uint8 {
	return uint8((block & MapGridElevationMask) >> MapGridElevationShift)
}
func UnpackBehavior(attr uint32) constants.MetatileBehavior {
	return constants.MetatileBehavior((attr & MetatileAttrBehaviorMask) >> MetatileAttrBehaviorShift)
}
func UnpackLayerType(attr uint32) MetatileLayerType {
	return MetatileLayerType((attr & MetatileAttrLayerMask) >> MetatileAttrLayerShift)
}

// DirectionVector devuelve el desplazamiento (dx, dy) de una dirección cardinal/diagonal (PBH: gDirectionToVectors).
func DirectionVector(dir constants.Direction) (int, int) {
	switch dir {
	case constants.DirSouth:
		return 0, 1
	case constants.DirNorth:
		return 0, -1
	case constants.DirWest:
		return -1, 0
	case constants.DirEast:
		return 1, 0
	case constants.DirSouthwest:
		return -1, 1
	case constants.DirSoutheast:
		return 1, 1
	case constants.DirNorthwest:
		return -1, -1
	case constants.DirNortheast:
		return 1, -1
	default:
		return 0, 0
	}
}

// ParseConnectionDirection convierte la cadena JSON de dirección de conexión PBH a constants.Connection.
func ParseConnectionDirection(dir string) constants.Connection {
	switch strings.ToLower(strings.TrimSpace(dir)) {
	case "down", "south", "connection_south":
		return constants.ConnectionSouth
	case "up", "north", "connection_north":
		return constants.ConnectionNorth
	case "left", "west", "connection_west":
		return constants.ConnectionWest
	case "right", "east", "connection_east":
		return constants.ConnectionEast
	case "dive", "connection_dive":
		return constants.ConnectionDive
	case "emerge", "connection_emerge":
		return constants.ConnectionEmerge
	default:
		return constants.ConnectionNone
	}
}

// ParseMapType convierte la cadena JSON MAP_TYPE_* de un MapHeader a constants.MapType.
func ParseMapType(mapType string) constants.MapType {
	switch strings.TrimSpace(mapType) {
	case "MAP_TYPE_TOWN":
		return constants.MapTypeTown
	case "MAP_TYPE_CITY":
		return constants.MapTypeCity
	case "MAP_TYPE_ROUTE":
		return constants.MapTypeRoute
	case "MAP_TYPE_UNDERGROUND":
		return constants.MapTypeUnderground
	case "MAP_TYPE_UNDERWATER":
		return constants.MapTypeUnderwater
	case "MAP_TYPE_OCEAN_ROUTE":
		return constants.MapTypeOceanRoute
	case "MAP_TYPE_UNKNOWN":
		return constants.MapTypeUnknown
	case "MAP_TYPE_INDOOR":
		return constants.MapTypeIndoor
	case "MAP_TYPE_SECRET_BASE":
		return constants.MapTypeSecretBase
	default:
		return constants.MapTypeNone
	}
}

// ParseWeather convierte la cadena JSON WEATHER_* de un MapHeader a constants.Weather.
func ParseWeather(weather string) constants.Weather {
	switch strings.TrimSpace(weather) {
	case "WEATHER_SUNNY_CLOUDS":
		return constants.WeatherSunnyClouds
	case "WEATHER_SUNNY":
		return constants.WeatherSunny
	case "WEATHER_RAIN":
		return constants.WeatherRain
	case "WEATHER_SNOW":
		return constants.WeatherSnow
	case "WEATHER_RAIN_THUNDERSTORM":
		return constants.WeatherRainThunderstorm
	case "WEATHER_FOG_HORIZONTAL":
		return constants.WeatherFogHorizontal
	case "WEATHER_VOLCANIC_ASH":
		return constants.WeatherVolcanicAsh
	case "WEATHER_SANDSTORM":
		return constants.WeatherSandstorm
	case "WEATHER_FOG_DIAGONAL":
		return constants.WeatherFogDiagonal
	case "WEATHER_UNDERWATER":
		return constants.WeatherUnderwater
	case "WEATHER_SHADE":
		return constants.WeatherShade
	case "WEATHER_DROUGHT":
		return constants.WeatherDrought
	case "WEATHER_DOWNPOUR":
		return constants.WeatherDownpour
	case "WEATHER_UNDERWATER_BUBBLES":
		return constants.WeatherUnderwaterBubbles
	case "WEATHER_ABNORMAL":
		return constants.WeatherAbnormal
	case "WEATHER_ROUTE119_CYCLE":
		return constants.WeatherRoute119Cycle
	case "WEATHER_ROUTE123_CYCLE":
		return constants.WeatherRoute123Cycle
	case "WEATHER_FOG":
		return constants.WeatherFog
	default:
		return constants.WeatherNone
	}
}

// ParseMapBattleScene convierte MAP_BATTLE_SCENE_* de un MapHeader a constants.MapBattleScene.
func ParseMapBattleScene(scene string) constants.MapBattleScene {
	switch strings.TrimSpace(scene) {
	case "MAP_BATTLE_SCENE_GYM":
		return constants.MapBattleSceneGym
	case "MAP_BATTLE_SCENE_MAGMA":
		return constants.MapBattleSceneMagma
	case "MAP_BATTLE_SCENE_AQUA":
		return constants.MapBattleSceneAqua
	case "MAP_BATTLE_SCENE_SIDNEY":
		return constants.MapBattleSceneSidney
	case "MAP_BATTLE_SCENE_PHOEBE":
		return constants.MapBattleScenePhoebe
	case "MAP_BATTLE_SCENE_GLACIA":
		return constants.MapBattleSceneGlacia
	case "MAP_BATTLE_SCENE_DRAKE":
		return constants.MapBattleSceneDrake
	case "MAP_BATTLE_SCENE_FRONTIER":
		return constants.MapBattleSceneFrontier
	default:
		return constants.MapBattleSceneNormal
	}
}

// ConnectionFlags indica qué bordes cardinales del mapa cargado tienen conexiones activas (PBH: struct ConnectionFlags).
type ConnectionFlags struct {
	South bool
	North bool
	West  bool
	East  bool
}

// MapView mantiene la rejilla activa en memoria con padding MAP_OFFSET=7, costura de conexiones N/S/E/W,
// vista guardada y estado de cámara/coordenadas (PBH: gMapHeader, gBackupMapLayout, sBackupMapData, gCamera).
type MapView struct {
	Header           model.MapHeader
	Layout           model.MapLayout
	PrimaryTileset   model.Tileset
	SecondaryTileset model.Tileset

	Width       int
	Height      int
	Grid        []uint16
	Connections ConnectionFlags

	SavedMapView [MapOffsetW * MapOffsetH]uint16

	CameraX      int
	CameraY      int
	CameraActive bool
	CameraDeltaX int
	CameraDeltaY int
}

// NewMapView crea una vista de mapa vacía.
func NewMapView() *MapView {
	return &MapView{}
}

// GetMapHeader devuelve el MapHeader asociado a mapID en snap.
func GetMapHeader(snap *catalog.CatalogSnapshot, mapID constants.MapID) (model.MapHeader, bool) {
	if snap == nil {
		return model.MapHeader{}, false
	}
	h, ok := snap.Maps[mapID]
	return h, ok
}

// GetMapHeaderByGroupAndNum devuelve el MapHeader por (group, num) (PBH: Overworld_GetMapHeaderByGroupAndId).
func GetMapHeaderByGroupAndNum(snap *catalog.CatalogSnapshot, group, num uint8) (model.MapHeader, bool) {
	mapID := constants.MapID((uint16(group) << 8) | uint16(num))
	return GetMapHeader(snap, mapID)
}

// GetMapHeaderByName devuelve el MapHeader a partir de su identificador string (p. ej. "MAP_PETALBURG_CITY").
func GetMapHeaderByName(snap *catalog.CatalogSnapshot, mapConst string) (model.MapHeader, bool) {
	if snap == nil {
		return model.MapHeader{}, false
	}
	mapID, ok := snap.MapsByID[mapConst]
	if !ok {
		return model.MapHeader{}, false
	}
	return GetMapHeader(snap, mapID)
}

// GetMapHeaderFromConnection resuelve el MapHeader destino de una MapConnection (PBH: GetMapHeaderFromConnection).
func GetMapHeaderFromConnection(snap *catalog.CatalogSnapshot, conn model.MapConnection) (model.MapHeader, bool) {
	return GetMapHeaderByName(snap, conn.Map)
}

// GetMapTypeByID devuelve el MapType de mapID (PBH: GetMapTypeByGroupAndId).
func GetMapTypeByID(snap *catalog.CatalogSnapshot, mapID constants.MapID) constants.MapType {
	h, ok := GetMapHeader(snap, mapID)
	if !ok {
		return constants.MapTypeNone
	}
	return ParseMapType(h.MapType)
}

// GetMapLayout devuelve el MapLayout asociado a layoutID en snap.
func GetMapLayout(snap *catalog.CatalogSnapshot, layoutID constants.LayoutID) (model.MapLayout, bool) {
	if snap == nil {
		return model.MapLayout{}, false
	}
	l, ok := snap.MapLayouts[layoutID]
	return l, ok
}

// LoadMap carga el encabezado, diseño, tilesets y conexiones cardinales de mapID en la rejilla (PBH: InitMapLayoutData).
func (m *MapView) LoadMap(snap *catalog.CatalogSnapshot, mapID constants.MapID) error {
	if snap == nil {
		return fmt.Errorf("mapgrid: nil catalog snapshot")
	}
	header, ok := snap.Maps[mapID]
	if !ok {
		return fmt.Errorf("mapgrid: map 0x%04X not found", uint16(mapID))
	}
	layout, ok := snap.MapLayouts[header.LayoutID]
	if !ok {
		return fmt.Errorf("mapgrid: layout %d (%s) not found for map %s", header.LayoutID, header.Layout, header.ID)
	}

	m.Header = header
	m.Layout = layout
	m.PrimaryTileset = snap.Tilesets[layout.PrimaryTileset]
	m.SecondaryTileset = snap.Tilesets[layout.SecondaryTileset]
	m.initMapLayoutData(snap)
	return nil
}

// LoadMapByGroupAndNum carga el mapa especificado por grupo y número.
func (m *MapView) LoadMapByGroupAndNum(snap *catalog.CatalogSnapshot, group, num uint8) error {
	return m.LoadMap(snap, constants.MapID((uint16(group)<<8)|uint16(num)))
}

func (m *MapView) initMapLayoutData(snap *catalog.CatalogSnapshot) {
	m.Width = int(m.Layout.Width) + MapOffsetW
	m.Height = int(m.Layout.Height) + MapOffsetH
	total := m.Width * m.Height
	if cap(m.Grid) < total {
		m.Grid = make([]uint16, total)
	} else {
		m.Grid = m.Grid[:total]
	}
	for i := range m.Grid {
		m.Grid[i] = MapGridUndefined
	}
	m.Connections = ConnectionFlags{}

	if total <= MaxMapDataSize {
		m.initBackupMapLayoutData()
		m.initBackupMapLayoutConnections(snap)
	}
}

func (m *MapView) initBackupMapLayoutData() {
	lw := int(m.Layout.Width)
	lh := int(m.Layout.Height)
	for y := 0; y < lh; y++ {
		srcStart := y * lw
		dstStart := (y+MapOffset)*m.Width + MapOffset
		if srcStart+lw <= len(m.Layout.Blockdata) && dstStart+lw <= len(m.Grid) {
			copy(m.Grid[dstStart:dstStart+lw], m.Layout.Blockdata[srcStart:srcStart+lw])
		}
	}
}

func (m *MapView) initBackupMapLayoutConnections(snap *catalog.CatalogSnapshot) {
	m.Connections = ConnectionFlags{}
	for _, conn := range m.Header.Connections {
		cHeader, ok := GetMapHeaderFromConnection(snap, conn)
		if !ok {
			continue
		}
		cLayout, ok := snap.MapLayouts[cHeader.LayoutID]
		if !ok {
			continue
		}
		offset := int(conn.Offset)
		switch ParseConnectionDirection(conn.Direction) {
		case constants.ConnectionSouth:
			m.fillSouthConnection(cLayout, offset)
			m.Connections.South = true
		case constants.ConnectionNorth:
			m.fillNorthConnection(cLayout, offset)
			m.Connections.North = true
		case constants.ConnectionWest:
			m.fillWestConnection(cLayout, offset)
			m.Connections.West = true
		case constants.ConnectionEast:
			m.fillEastConnection(cLayout, offset)
			m.Connections.East = true
		}
	}
}

func (m *MapView) fillConnection(x, y int, cLayout model.MapLayout, x2, y2, width, height int) {
	if width <= 0 || height <= 0 {
		return
	}
	cWidth := int(cLayout.Width)
	cHeight := int(cLayout.Height)
	for row := 0; row < height; row++ {
		sy := y2 + row
		dy := y + row
		if sy < 0 || sy >= cHeight || dy < 0 || dy >= m.Height {
			continue
		}
		for col := 0; col < width; col++ {
			sx := x2 + col
			dx := x + col
			if sx < 0 || sx >= cWidth || dx < 0 || dx >= m.Width {
				continue
			}
			srcIdx := cWidth*sy + sx
			dstIdx := m.Width*dy + dx
			if srcIdx < len(cLayout.Blockdata) && dstIdx < len(m.Grid) {
				m.Grid[dstIdx] = cLayout.Blockdata[srcIdx]
			}
		}
	}
}

func (m *MapView) fillSouthConnection(cLayout model.MapLayout, offset int) {
	cWidth := int(cLayout.Width)
	x := offset + MapOffset
	y := int(m.Layout.Height) + MapOffset
	var x2, width int
	if x < 0 {
		x2 = -x
		x += cWidth
		if x < m.Width {
			width = x
		} else {
			width = m.Width
		}
		x = 0
	} else {
		x2 = 0
		if x+cWidth < m.Width {
			width = cWidth
		} else {
			width = m.Width - x
		}
	}
	m.fillConnection(x, y, cLayout, x2, 0, width, MapOffset)
}

func (m *MapView) fillNorthConnection(cLayout model.MapLayout, offset int) {
	cWidth := int(cLayout.Width)
	cHeight := int(cLayout.Height)
	x := offset + MapOffset
	y2 := cHeight - MapOffset
	var x2, width int
	if x < 0 {
		x2 = -x
		x += cWidth
		if x < m.Width {
			width = x
		} else {
			width = m.Width
		}
		x = 0
	} else {
		x2 = 0
		if x+cWidth < m.Width {
			width = cWidth
		} else {
			width = m.Width - x
		}
	}
	m.fillConnection(x, 0, cLayout, x2, y2, width, MapOffset)
}

func (m *MapView) fillWestConnection(cLayout model.MapLayout, offset int) {
	cWidth := int(cLayout.Width)
	cHeight := int(cLayout.Height)
	y := offset + MapOffset
	x2 := cWidth - MapOffset
	var y2, height int
	if y < 0 {
		y2 = -y
		if y+cHeight < m.Height {
			height = y + cHeight
		} else {
			height = m.Height
		}
		y = 0
	} else {
		y2 = 0
		if y+cHeight < m.Height {
			height = cHeight
		} else {
			height = m.Height - y
		}
	}
	m.fillConnection(0, y, cLayout, x2, y2, MapOffset, height)
}

func (m *MapView) fillEastConnection(cLayout model.MapLayout, offset int) {
	cHeight := int(cLayout.Height)
	x := int(m.Layout.Width) + MapOffset
	y := offset + MapOffset
	var y2, height int
	if y < 0 {
		y2 = -y
		if y+cHeight < m.Height {
			height = y + cHeight
		} else {
			height = m.Height
		}
		y = 0
	} else {
		y2 = 0
		if y+cHeight < m.Height {
			height = cHeight
		} else {
			height = m.Height - y
		}
	}
	m.fillConnection(x, y, cLayout, 0, y2, MapOffset+1, height)
}

// GetBorderBlockAt devuelve el bloque de borde 2x2 Emerald para (x, y) (PBH: GetBorderBlockAt).
func (m *MapView) GetBorderBlockAt(x, y int) uint16 {
	if len(m.Layout.Border) == 0 {
		return MapGridImpassable
	}
	idx := ((x + 1) & 1) + (((y + 1) & 1) * 2)
	if idx >= len(m.Layout.Border) {
		idx %= len(m.Layout.Border)
	}
	return m.Layout.Border[idx] | MapGridImpassable
}

// AreCoordsWithinBounds verifica si (x, y) cae dentro de la rejilla con padding (PBH: AreCoordsWithinMapGridBounds).
func (m *MapView) AreCoordsWithinBounds(x, y int) bool {
	return x >= 0 && x < m.Width && y >= 0 && y < m.Height
}

// GetBlockAt devuelve la entrada completa de la rejilla en (x, y) o el bloque de borde si está fuera de límites.
func (m *MapView) GetBlockAt(x, y int) uint16 {
	if m.AreCoordsWithinBounds(x, y) {
		return m.Grid[x+m.Width*y]
	}
	return m.GetBorderBlockAt(x, y)
}

// GetElevationAt devuelve la elevación (0..15) en (x, y) (PBH: MapGridGetElevationAt).
func (m *MapView) GetElevationAt(x, y int) uint8 {
	block := m.GetBlockAt(x, y)
	if block == MapGridUndefined {
		return 0
	}
	return UnpackElevation(block)
}

// GetCollisionAt devuelve la colisión (0 = transitable, >0 = bloqueado) en (x, y) (PBH: MapGridGetCollisionAt).
func (m *MapView) GetCollisionAt(x, y int) uint8 {
	block := m.GetBlockAt(x, y)
	if block == MapGridUndefined {
		return 1
	}
	return UnpackCollision(block)
}

// GetMetatileIDAt devuelve el MetatileID (0..1023) en (x, y) (PBH: MapGridGetMetatileIdAt).
func (m *MapView) GetMetatileIDAt(x, y int) uint16 {
	block := m.GetBlockAt(x, y)
	if block == MapGridUndefined {
		return m.GetBorderBlockAt(x, y) & MapGridMetatileIDMask
	}
	return UnpackMetatile(block)
}

// ExtractMetatileAttribute extrae un campo específico de metatile_attributes Emerald (PBH: ExtractMetatileAttribute).
func ExtractMetatileAttribute(attributes uint32, attr MetatileAttribute) uint32 {
	if attr >= MetatileAttributeCount {
		return attributes
	}
	return (attributes & metatileAttrMasksEmerald[attr]) >> metatileAttrShiftsEmerald[attr]
}

// GetAttributeByMetatileID busca el atributo del metatile en tileset primario/secundario (PBH: GetAttributeByMetatileIdAndMapLayout).
func (m *MapView) GetAttributeByMetatileID(metatile uint16, attr MetatileAttribute) uint32 {
	var raw uint32
	if int(metatile) < NumMetatilesInPrimary {
		if int(metatile) >= len(m.PrimaryTileset.MetatileAttributes) {
			return uint32(constants.MBInvalid)
		}
		raw = uint32(m.PrimaryTileset.MetatileAttributes[metatile])
	} else if int(metatile) < NumMetatilesTotal {
		secIdx := int(metatile) - NumMetatilesInPrimary
		if secIdx >= len(m.SecondaryTileset.MetatileAttributes) {
			return uint32(constants.MBInvalid)
		}
		raw = uint32(m.SecondaryTileset.MetatileAttributes[secIdx])
	} else {
		return uint32(constants.MBInvalid)
	}
	return ExtractMetatileAttribute(raw, attr)
}

// GetMetatileAttributeAt devuelve el atributo attr del metatile en (x, y) (PBH: MapGridGetMetatileAttributeAt).
func (m *MapView) GetMetatileAttributeAt(x, y int, attr MetatileAttribute) uint32 {
	return m.GetAttributeByMetatileID(m.GetMetatileIDAt(x, y), attr)
}

// GetMetatileBehaviorAt devuelve el comportamiento MB_* del metatile en (x, y) (PBH: MapGridGetMetatileBehaviorAt).
func (m *MapView) GetMetatileBehaviorAt(x, y int) constants.MetatileBehavior {
	return constants.MetatileBehavior(m.GetMetatileAttributeAt(x, y, MetatileAttributeBehavior))
}

// GetMetatileLayerTypeAt devuelve el tipo de capa del metatile en (x, y) (PBH: MapGridGetMetatileLayerTypeAt).
func (m *MapView) GetMetatileLayerTypeAt(x, y int) MetatileLayerType {
	return MetatileLayerType(m.GetMetatileAttributeAt(x, y, MetatileAttributeLayerType))
}

// SetMetatileIDAt actualiza el MetatileID y colisión en (x, y) preservando los bits de elevación existentes (PBH: MapGridSetMetatileIdAt).
func (m *MapView) SetMetatileIDAt(x, y int, metatile uint16) {
	if m.AreCoordsWithinBounds(x, y) {
		idx := x + y*m.Width
		m.Grid[idx] = (m.Grid[idx] & MapGridElevationMask) | (metatile &^ MapGridElevationMask)
	}
}

// SetMetatileEntryAt sobreescribe la entrada completa (metatile + colisión + elevación) en (x, y) (PBH: MapGridSetMetatileEntryAt).
func (m *MapView) SetMetatileEntryAt(x, y int, metatile uint16) {
	if m.AreCoordsWithinBounds(x, y) {
		m.Grid[x+m.Width*y] = metatile
	}
}

// SetMetatileImpassabilityAt activa o limpia los bits de colisión en (x, y) (PBH: MapGridSetMetatileImpassabilityAt).
func (m *MapView) SetMetatileImpassabilityAt(x, y int, impassable bool) {
	if m.AreCoordsWithinBounds(x, y) {
		idx := x + m.Width*y
		if impassable {
			m.Grid[idx] |= MapGridCollisionMask
		} else {
			m.Grid[idx] &^= MapGridCollisionMask
		}
	}
}

// SaveMapView guarda la ventana MAP_OFFSET_W x MAP_OFFSET_H alrededor de CameraX/CameraY (PBH: SaveMapView).
func (m *MapView) SaveMapView() {
	outIdx := 0
	for y := m.CameraY; y < m.CameraY+MapOffsetH; y++ {
		for x := m.CameraX; x < m.CameraX+MapOffsetW; x++ {
			if m.AreCoordsWithinBounds(x, y) {
				m.SavedMapView[outIdx] = m.Grid[m.Width*y+x]
			} else {
				m.SavedMapView[outIdx] = 0
			}
			outIdx++
		}
	}
}

// SavedMapViewIsEmpty devuelve true si todos los bloques guardados son 0 (PBH: SavedMapViewIsEmpty con UBFIX).
func (m *MapView) SavedMapViewIsEmpty() bool {
	var marker uint16
	for _, v := range m.SavedMapView {
		marker |= v
	}
	return marker == 0
}

// ClearSavedMapView limpia la vista de mapa guardada (PBH: ClearSavedMapView).
func (m *MapView) ClearSavedMapView() {
	m.SavedMapView = [MapOffsetW * MapOffsetH]uint16{}
}

// LoadSavedMapView restaura la ventana guardada en la rejilla (PBH: LoadSavedMapView).
// skipFn opcional reproduce SkipCopyingMetatileFromSavedMap (decoraciones rompibles grandes).
func (m *MapView) LoadSavedMapView(skipFn func(metatile uint16, yMode uint8) bool) {
	if m.SavedMapViewIsEmpty() {
		return
	}
	idx := 0
	layoutH := int(m.Layout.Height)
	for y := m.CameraY; y < m.CameraY+MapOffsetH; y++ {
		var yMode uint8 = 0xFF
		if y == m.CameraY && y != 0 {
			yMode = 0
		} else if y == m.CameraY+MapOffsetH-1 && y != layoutH-1 {
			yMode = 1
		}
		for x := m.CameraX; x < m.CameraX+MapOffsetW; x++ {
			if m.AreCoordsWithinBounds(x, y) {
				skip := false
				if skipFn != nil && yMode != 0xFF {
					adjY := y - 1
					if yMode == 1 {
						adjY = y + 1
					}
					if m.AreCoordsWithinBounds(x, adjY) {
						skip = skipFn(UnpackMetatile(m.Grid[x+m.Width*adjY]), yMode)
					}
				}
				if !skip {
					m.Grid[x+m.Width*y] = m.SavedMapView[idx]
				}
			}
			idx++
		}
	}
	m.ClearSavedMapView()
}

// MoveMapViewToBackup desplaza la ventana guardada al cruzar una conexión cardinal (PBH: MoveMapViewToBackup).
func (m *MapView) MoveMapViewToBackup(dir constants.Connection) {
	x0 := m.CameraX
	y0 := m.CameraY
	x2 := MapOffsetW
	y2 := MapOffsetH
	r9 := 0
	r8 := 0

	switch dir {
	case constants.ConnectionNorth:
		y0++
		y2 = MapOffsetH - 1
	case constants.ConnectionSouth:
		r8 = 1
		y2 = MapOffsetH - 1
	case constants.ConnectionWest:
		x0++
		x2 = MapOffsetW - 1
	case constants.ConnectionEast:
		r9 = 1
		x2 = MapOffsetW - 1
	}

	for y := 0; y < y2; y++ {
		for x := 0; x < x2; x++ {
			dstX := x0 + x
			dstY := y0 + y
			srcIdx := (y+r8)*MapOffsetW + r9 + x
			if m.AreCoordsWithinBounds(dstX, dstY) && srcIdx >= 0 && srcIdx < len(m.SavedMapView) {
				m.Grid[dstX+m.Width*dstY] = m.SavedMapView[srcIdx]
			}
		}
	}
	m.ClearSavedMapView()
}

// GetMapBorderIDAt determina si (x, y) está en el mapa actual o en una conexión de borde (PBH: GetMapBorderIdAt).
func (m *MapView) GetMapBorderIDAt(x, y int) constants.Connection {
	if m.GetBlockAt(x, y) == MapGridUndefined {
		return constants.ConnectionInvalid
	}
	if x >= m.Width-(MapOffset+1) {
		if !m.Connections.East {
			return constants.ConnectionInvalid
		}
		return constants.ConnectionEast
	}
	if x < MapOffset {
		if !m.Connections.West {
			return constants.ConnectionInvalid
		}
		return constants.ConnectionWest
	}
	if y >= m.Height-MapOffset {
		if !m.Connections.South {
			return constants.ConnectionInvalid
		}
		return constants.ConnectionSouth
	}
	if y < MapOffset {
		if !m.Connections.North {
			return constants.ConnectionInvalid
		}
		return constants.ConnectionNorth
	}
	return constants.ConnectionNone
}

// GetPostCameraMoveMapBorderID consulta el borde resultante tras desplazar la cámara (dx, dy) (PBH: GetPostCameraMoveMapBorderId).
func (m *MapView) GetPostCameraMoveMapBorderID(dx, dy int) constants.Connection {
	return m.GetMapBorderIDAt(m.CameraX+MapOffset+dx, m.CameraY+MapOffset+dy)
}

// CanCameraMoveInDirection devuelve true si la cámara puede avanzar un tile en dir (PBH: CanCameraMoveInDirection).
func (m *MapView) CanCameraMoveInDirection(dir constants.Direction) bool {
	dx, dy := DirectionVector(dir)
	x := m.CameraX + MapOffset + dx
	y := m.CameraY + MapOffset + dy
	return m.GetMapBorderIDAt(x, y) != constants.ConnectionInvalid
}

func isCoordInIncomingConnectingMap(coord, srcMax, destMax, offset int) bool {
	offset2 := offset
	if offset2 < 0 {
		offset2 = 0
	}
	if destMax+offset < srcMax {
		srcMax = destMax + offset
	}
	return offset2 <= coord && coord <= srcMax
}

func isPosInIncomingConnectingMap(snap *catalog.CatalogSnapshot, dir constants.Connection, x, y int, conn model.MapConnection, srcLayout model.MapLayout) bool {
	cHeader, ok := GetMapHeaderFromConnection(snap, conn)
	if !ok {
		return false
	}
	cLayout, ok := snap.MapLayouts[cHeader.LayoutID]
	if !ok {
		return false
	}
	switch dir {
	case constants.ConnectionSouth, constants.ConnectionNorth:
		return isCoordInIncomingConnectingMap(x, int(srcLayout.Width), int(cLayout.Width), int(conn.Offset))
	case constants.ConnectionWest, constants.ConnectionEast:
		return isCoordInIncomingConnectingMap(y, int(srcLayout.Height), int(cLayout.Height), int(conn.Offset))
	default:
		return false
	}
}

// GetIncomingConnection busca la conexión cardinal que coincide con la posición de cámara (x, y) (PBH: GetIncomingConnection).
func (m *MapView) GetIncomingConnection(snap *catalog.CatalogSnapshot, dir constants.Connection, x, y int) *model.MapConnection {
	for i := range m.Header.Connections {
		conn := &m.Header.Connections[i]
		if ParseConnectionDirection(conn.Direction) == dir &&
			isPosInIncomingConnectingMap(snap, dir, x, y, *conn, m.Layout) {
			return conn
		}
	}
	return nil
}

func isPosInConnectingMap(snap *catalog.CatalogSnapshot, conn model.MapConnection, x, y int) bool {
	cHeader, ok := GetMapHeaderFromConnection(snap, conn)
	if !ok {
		return false
	}
	cLayout, ok := snap.MapLayouts[cHeader.LayoutID]
	if !ok {
		return false
	}
	switch ParseConnectionDirection(conn.Direction) {
	case constants.ConnectionSouth, constants.ConnectionNorth:
		c := x - int(conn.Offset)
		return c >= 0 && c < int(cLayout.Width)
	case constants.ConnectionWest, constants.ConnectionEast:
		c := y - int(conn.Offset)
		return c >= 0 && c < int(cLayout.Height)
	default:
		return false
	}
}

// GetMapConnectionAtPos devuelve la conexión en las coordenadas con padding (x, y) o nil (PBH: GetMapConnectionAtPos).
func (m *MapView) GetMapConnectionAtPos(snap *catalog.CatalogSnapshot, x, y int16) *model.MapConnection {
	xi := int(x)
	yi := int(y)
	for i := range m.Header.Connections {
		conn := &m.Header.Connections[i]
		dir := ParseConnectionDirection(conn.Direction)
		if dir == constants.ConnectionDive || dir == constants.ConnectionEmerge ||
			(dir == constants.ConnectionNorth && yi > MapOffset-1) ||
			(dir == constants.ConnectionSouth && yi < int(m.Layout.Height)+MapOffset) ||
			(dir == constants.ConnectionWest && xi > MapOffset-1) ||
			(dir == constants.ConnectionEast && xi < int(m.Layout.Width)+MapOffset) {
			continue
		}
		if isPosInConnectingMap(snap, *conn, xi-MapOffset, yi-MapOffset) {
			return conn
		}
	}
	return nil
}

// SetCameraFocusCoords ajusta CameraX/CameraY a partir de coordenadas de rejilla con padding (PBH: SetCameraFocusCoords).
func (m *MapView) SetCameraFocusCoords(x, y int) {
	m.CameraX = x - MapOffset
	m.CameraY = y - MapOffset
}

// GetCameraFocusCoords devuelve las coordenadas de foco con padding (PBH: GetCameraFocusCoords).
func (m *MapView) GetCameraFocusCoords() (int, int) {
	return m.CameraX + MapOffset, m.CameraY + MapOffset
}

// GetCameraCoords devuelve las coordenadas locales de cámara sin padding (PBH: GetCameraCoords).
func (m *MapView) GetCameraCoords() (int, int) {
	return m.CameraX, m.CameraY
}

// CameraMove desplaza la cámara (dx, dy) y ejecuta la transición al mapa conectado si cruza un borde (PBH: CameraMove).
func (m *MapView) CameraMove(snap *catalog.CatalogSnapshot, dx, dy int) (bool, constants.MapID) {
	m.CameraActive = false
	dir := m.GetPostCameraMoveMapBorderID(dx, dy)
	if dir == constants.ConnectionNone || dir == constants.ConnectionInvalid {
		m.CameraX += dx
		m.CameraY += dy
		return false, m.Header.MapID
	}

	m.SaveMapView()
	oldX := m.CameraX
	oldY := m.CameraY
	conn := m.GetIncomingConnection(snap, dir, m.CameraX, m.CameraY)
	if conn == nil {
		return false, m.Header.MapID
	}
	destHeader, ok := GetMapHeaderFromConnection(snap, *conn)
	if !ok {
		return false, m.Header.MapID
	}
	destLayout, ok := snap.MapLayouts[destHeader.LayoutID]
	if !ok {
		return false, m.Header.MapID
	}

	switch dir {
	case constants.ConnectionEast:
		m.CameraX = -dx
		m.CameraY -= int(conn.Offset)
	case constants.ConnectionWest:
		m.CameraX = int(destLayout.Width)
		m.CameraY -= int(conn.Offset)
	case constants.ConnectionSouth:
		m.CameraX -= int(conn.Offset)
		m.CameraY = -dy
	case constants.ConnectionNorth:
		m.CameraX -= int(conn.Offset)
		m.CameraY = int(destLayout.Height)
	}

	if err := m.LoadMap(snap, destHeader.MapID); err != nil {
		return false, m.Header.MapID
	}
	m.CameraActive = true
	m.CameraDeltaX = oldX - m.CameraX
	m.CameraDeltaY = oldY - m.CameraY
	m.CameraX += dx
	m.CameraY += dy
	m.MoveMapViewToBackup(dir)
	return true, destHeader.MapID
}
