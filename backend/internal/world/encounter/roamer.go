// PBH Ref: src/roamer.c, include/roamer.h
package encounter

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const (
	roamerMapGroup       uint8 = 0
	roamerLocationSets         = 20
	roamerLocationsPerSt       = 6
	roamerMapUndefined         = uint8(constants.MapUndefined & 0xFF)
)

// Grafo oficial de adyacencia de rutas de Hoenn para errantes (PBH: sRoamerLocations en src/roamer.c).
var roamerLocations = [roamerLocationSets][roamerLocationsPerSt]uint8{
	{constants.MapNum(constants.MapRoute110), constants.MapNum(constants.MapRoute111), constants.MapNum(constants.MapRoute117), constants.MapNum(constants.MapRoute118), constants.MapNum(constants.MapRoute134), roamerMapUndefined},
	{constants.MapNum(constants.MapRoute111), constants.MapNum(constants.MapRoute110), constants.MapNum(constants.MapRoute117), constants.MapNum(constants.MapRoute118), roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute117), constants.MapNum(constants.MapRoute111), constants.MapNum(constants.MapRoute110), constants.MapNum(constants.MapRoute118), roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute118), constants.MapNum(constants.MapRoute117), constants.MapNum(constants.MapRoute110), constants.MapNum(constants.MapRoute111), constants.MapNum(constants.MapRoute119), constants.MapNum(constants.MapRoute123)},
	{constants.MapNum(constants.MapRoute119), constants.MapNum(constants.MapRoute118), constants.MapNum(constants.MapRoute120), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute120), constants.MapNum(constants.MapRoute119), constants.MapNum(constants.MapRoute121), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute121), constants.MapNum(constants.MapRoute120), constants.MapNum(constants.MapRoute122), constants.MapNum(constants.MapRoute123), roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute122), constants.MapNum(constants.MapRoute121), constants.MapNum(constants.MapRoute123), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute123), constants.MapNum(constants.MapRoute122), constants.MapNum(constants.MapRoute118), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute124), constants.MapNum(constants.MapRoute121), constants.MapNum(constants.MapRoute125), constants.MapNum(constants.MapRoute126), roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute125), constants.MapNum(constants.MapRoute124), constants.MapNum(constants.MapRoute127), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute126), constants.MapNum(constants.MapRoute124), constants.MapNum(constants.MapRoute127), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute127), constants.MapNum(constants.MapRoute125), constants.MapNum(constants.MapRoute126), constants.MapNum(constants.MapRoute128), roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute128), constants.MapNum(constants.MapRoute127), constants.MapNum(constants.MapRoute129), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute129), constants.MapNum(constants.MapRoute128), constants.MapNum(constants.MapRoute130), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute130), constants.MapNum(constants.MapRoute129), constants.MapNum(constants.MapRoute131), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute131), constants.MapNum(constants.MapRoute130), constants.MapNum(constants.MapRoute132), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute132), constants.MapNum(constants.MapRoute131), constants.MapNum(constants.MapRoute133), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute133), constants.MapNum(constants.MapRoute132), constants.MapNum(constants.MapRoute134), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
	{constants.MapNum(constants.MapRoute134), constants.MapNum(constants.MapRoute133), constants.MapNum(constants.MapRoute110), roamerMapUndefined, roamerMapUndefined, roamerMapUndefined},
}

// Roamer almacena el estado persistente de un Pokémon errante (PBH: struct Roamer).
type Roamer struct {
	IVs         uint32
	Personality uint32
	Species     constants.SpeciesID
	HP          uint16
	Level       uint8
	StatusA     uint8
	Cool        uint8
	Beauty      uint8
	Cute        uint8
	Smart       uint8
	Tough       uint8
	Active      bool
	StatusB     uint8
	Shiny       bool
}

// RoamerManager gestiona uno o más errantes sin globales mutables
// (PBH: gSaveBlock1Ptr->roamer + sLocationHistory + sRoamerLocation + gEncounteredRoamerIndex).
type RoamerManager struct {
	Roamers          []Roamer
	LocationHistory  [][3][2]uint8
	RoamerLocation   [][2]uint8
	EncounteredIndex int
}

// NewRoamerManager crea un gestor de errantes con capacity ranuras (si <= 0 usa constants.RoamerCount).
func NewRoamerManager(capacity int) *RoamerManager {
	if capacity <= 0 {
		capacity = constants.RoamerCount
	}
	return &RoamerManager{
		Roamers:         make([]Roamer, capacity),
		LocationHistory: make([][3][2]uint8, capacity),
		RoamerLocation:  make([][2]uint8, capacity),
	}
}

// DeactivateAllRoamers desactiva todos los errantes (PBH: DeactivateAllRoamers).
func (rm *RoamerManager) DeactivateAllRoamers() {
	for i := range rm.Roamers {
		rm.SetRoamerInactive(i)
	}
}

// SetRoamerInactive desactiva el errante en index (PBH: SetRoamerInactive).
func (rm *RoamerManager) SetRoamerInactive(index int) {
	if index >= 0 && index < len(rm.Roamers) {
		rm.Roamers[index].Active = false
	}
}

func (rm *RoamerManager) clearLocationHistory(index int) {
	if index >= 0 && index < len(rm.LocationHistory) {
		rm.LocationHistory[index] = [3][2]uint8{}
	}
}

func packRoamerIVs(box *entity.BoxPokemon) uint32 {
	var packed uint32
	for i := 0; i < int(constants.NumStats); i++ {
		packed |= (uint32(box.IVs[i]) & 0x1F) << uint(i*5)
	}
	return packed
}

// TryAddRoamer genera e inicializa un nuevo errante en la primera ranura inactiva (PBH: TryAddRoamer).
func (rm *RoamerManager) TryAddRoamer(
	species constants.SpeciesID,
	level uint8,
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	owCfg config.OverworldConfig,
	battleCfg config.BattleConfig,
	r *rng.RNG,
) bool {
	idx := -1
	for i := range rm.Roamers {
		if !rm.Roamers[i].Active {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}

	rm.clearLocationHistory(idx)
	gender := GetSynchronizedGender(RoamerOrigin, party, snap, r)
	nature := GetSynchronizedNature(RoamerOrigin, species, party, snap, owCfg, r)
	pid := entity.GetMonPersonality(r, snap, species, gender, nature, entity.RandomUnownLetter)

	var mon entity.Pokemon
	createCtx := entity.CreateContext{BattleCfg: battleCfg}
	entity.CreateMonWithIVs(r, snap, createCtx, &mon, species, level, pid, entity.OTIDPlayerID(), constants.UseRandomIVs)

	rm.Roamers[idx] = Roamer{
		IVs:         packRoamerIVs(&mon.Box),
		Personality: mon.Box.Personality,
		Species:     species,
		Level:       level,
		HP:          mon.MaxHP,
		Cool:        mon.Box.Cool,
		Beauty:      mon.Box.Beauty,
		Cute:        mon.Box.Cute,
		Smart:       mon.Box.Smart,
		Tough:       mon.Box.Tough,
		Shiny:       entity.IsMonShiny(&mon),
		Active:      true,
	}
	rm.RoamerLocation[idx][0] = roamerMapGroup
	startSet := 0
	if r != nil {
		startSet = int(r.Random() % roamerLocationSets)
	}
	rm.RoamerLocation[idx][1] = roamerLocations[startSet][0]
	return true
}

// InitRoamer agrega Latias (choice=0 Rojo) o Latios (choice!=0 Azul) al nivel 40 (PBH: InitRoamer).
func (rm *RoamerManager) InitRoamer(
	choice uint16,
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	owCfg config.OverworldConfig,
	battleCfg config.BattleConfig,
	r *rng.RNG,
) bool {
	if choice == 0 {
		return rm.TryAddRoamer(constants.SpeciesLatias, 40, party, snap, owCfg, battleCfg, r)
	}
	return rm.TryAddRoamer(constants.SpeciesLatios, 40, party, snap, owCfg, battleCfg, r)
}

// UpdateLocationHistoryForRoamer desplaza el historial de mapas visitados por el jugador (PBH: UpdateLocationHistoryForRoamer).
func (rm *RoamerManager) UpdateLocationHistoryForRoamer(mapGroup, mapNum uint8) {
	for i := range rm.LocationHistory {
		rm.LocationHistory[i][2] = rm.LocationHistory[i][1]
		rm.LocationHistory[i][1] = rm.LocationHistory[i][0]
		rm.LocationHistory[i][0] = [2]uint8{mapGroup, mapNum}
	}
}

// MoveAllRoamersToOtherLocationSets teletransporta todos los errantes a otro conjunto de ruta (PBH: MoveAllRoamersToOtherLocationSets).
func (rm *RoamerManager) MoveAllRoamersToOtherLocationSets(r *rng.RNG) {
	for i := range rm.Roamers {
		rm.RoamerMoveToOtherLocationSet(i, r)
	}
}

// MoveAllRoamers avanza un paso a todos los errantes activos (PBH: MoveAllRoamers).
func (rm *RoamerManager) MoveAllRoamers(r *rng.RNG) {
	for i := range rm.Roamers {
		rm.RoamerMove(i, r)
	}
}

// RoamerMoveToOtherLocationSet elige una ruta distinta de la actual (PBH: RoamerMoveToOtherLocationSet).
func (rm *RoamerManager) RoamerMoveToOtherLocationSet(index int, r *rng.RNG) {
	if index < 0 || index >= len(rm.Roamers) || !rm.Roamers[index].Active {
		return
	}
	rm.RoamerLocation[index][0] = roamerMapGroup
	cur := rm.RoamerLocation[index][1]
	for tries := 0; tries < 64; tries++ {
		setIdx := tries % roamerLocationSets
		if r != nil {
			setIdx = int(r.Random() % roamerLocationSets)
		}
		candidate := roamerLocations[setIdx][0]
		if candidate != cur {
			rm.RoamerLocation[index][1] = candidate
			return
		}
	}
}

// RoamerMove mueve el errante a una ruta adyacente (con 1/16 de salto aleatorio) evitando la ruta visitada hace 2 pasos
// (PBH: RoamerMove).
func (rm *RoamerManager) RoamerMove(index int, r *rng.RNG) {
	if index < 0 || index >= len(rm.Roamers) {
		return
	}
	if r != nil && (r.Random()%16) == 0 {
		rm.RoamerMoveToOtherLocationSet(index, r)
		return
	}
	if !rm.Roamers[index].Active {
		return
	}
	curMap := rm.RoamerLocation[index][1]
	for locSet := 0; locSet < roamerLocationSets; locSet++ {
		if roamerLocations[locSet][0] != curMap {
			continue
		}
		for tries := 0; tries < 64; tries++ {
			col := (tries % (roamerLocationsPerSt - 1)) + 1
			if r != nil {
				col = int(r.Random()%(roamerLocationsPerSt-1)) + 1
			}
			candidate := roamerLocations[locSet][col]
			if candidate == roamerMapUndefined {
				continue
			}
			if rm.LocationHistory[index][2][0] == roamerMapGroup && rm.LocationHistory[index][2][1] == candidate {
				continue
			}
			rm.RoamerLocation[index][1] = candidate
			return
		}
		return
	}
}

// IsRoamerAt comprueba si el errante en index está activo en (mapGroup, mapNum) (PBH: IsRoamerAt).
func (rm *RoamerManager) IsRoamerAt(index int, mapGroup, mapNum uint8) bool {
	if index < 0 || index >= len(rm.Roamers) || !rm.Roamers[index].Active {
		return false
	}
	return rm.RoamerLocation[index][0] == mapGroup && rm.RoamerLocation[index][1] == mapNum
}

// GetRoamerLocation devuelve (mapGroup, mapNum) actual del errante en index (PBH: GetRoamerLocation).
func (rm *RoamerManager) GetRoamerLocation(index int) (uint8, uint8) {
	if index < 0 || index >= len(rm.RoamerLocation) {
		return 0, 0
	}
	return rm.RoamerLocation[index][0], rm.RoamerLocation[index][1]
}

// CreateRoamerMonInstance reconstruye la instancia de combate del errante preservando IVs, PID, PS, estado y brillo
// (PBH: CreateRoamerMonInstance).
func (rm *RoamerManager) CreateRoamerMonInstance(
	index int,
	snap *catalog.CatalogSnapshot,
	battleCfg config.BattleConfig,
	r *rng.RNG,
) entity.Pokemon {
	var mon entity.Pokemon
	if index < 0 || index >= len(rm.Roamers) {
		return mon
	}
	roam := &rm.Roamers[index]
	createCtx := entity.CreateContext{BattleCfg: battleCfg}
	entity.CreateMonWithIVsPersonality(r, snap, createCtx, &mon, roam.Species, roam.Level, roam.IVs, roam.Personality)
	mon.Status = constants.Status1(uint32(roam.StatusA) | (uint32(roam.StatusB) << 8))
	mon.HP = roam.HP
	mon.Box.Cool = roam.Cool
	mon.Box.Beauty = roam.Beauty
	mon.Box.Cute = roam.Cute
	mon.Box.Smart = roam.Smart
	mon.Box.Tough = roam.Tough
	if entity.IsMonShiny(&mon) != roam.Shiny {
		mon.Box.ShinyModifier = !mon.Box.ShinyModifier
	}
	return mon
}

// TryStartRoamerEncounter evalúa el 25% de aparición de un errante presente en el mapa actual
// (PBH: TryStartRoamerEncounter).
func (rm *RoamerManager) TryStartRoamerEncounter(
	mapGroup, mapNum uint8,
	snap *catalog.CatalogSnapshot,
	battleCfg config.BattleConfig,
	r *rng.RNG,
) (entity.Pokemon, int, bool) {
	for i := range rm.Roamers {
		if rm.IsRoamerAt(i, mapGroup, mapNum) && (r == nil || (r.Random()%4) == 0) {
			rm.EncounteredIndex = i
			mon := rm.CreateRoamerMonInstance(i, snap, battleCfg, r)
			return mon, i, true
		}
	}
	return entity.Pokemon{}, -1, false
}

// UpdateRoamerHPStatus persiste PS y estado tras huir del errante y lo desplaza a otra ruta (PBH: UpdateRoamerHPStatus).
func (rm *RoamerManager) UpdateRoamerHPStatus(mon *entity.Pokemon, r *rng.RNG) {
	idx := rm.EncounteredIndex
	if mon == nil || idx < 0 || idx >= len(rm.Roamers) {
		return
	}
	rm.Roamers[idx].HP = mon.HP
	rm.Roamers[idx].StatusA = uint8(mon.Status & 0xFF)
	rm.Roamers[idx].StatusB = uint8((mon.Status >> 8) & 0xFF)
	rm.RoamerMoveToOtherLocationSet(idx, r)
}
