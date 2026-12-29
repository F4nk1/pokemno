// PBH Ref: src/dexnav.c, include/dexnav.h (lógica pura de búsqueda, tile, proximidad, cadena y generación de Pokémon)
package encounter

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// DexNavEnvironment distingue hierba/cueva frente a agua para la búsqueda DexNav.
type DexNavEnvironment uint8

const (
	DexNavEnvGrass DexNavEnvironment = iota
	DexNavEnvWater
)

// DexNavSearchData almacena los datos de la búsqueda DexNav activa (PBH: struct DexNavSearchData).
type DexNavSearchData struct {
	Active         bool
	IsHiddenMon    bool
	Species        constants.SpeciesID
	Moves          [constants.MaxMonMoves]constants.Move
	HeldItem       constants.Item
	AbilityNum     uint8
	Potential      uint8
	MonLevel       uint8
	Environment    DexNavEnvironment
	Proximity      uint8
	TileX          int16
	TileY          int16
	TicksRemaining uint16
}

// DexNavState encapsula la cadena, niveles de búsqueda y búsqueda activa del DexNav sin globales
// (PBH: gSaveBlock3Ptr->dexNavChain / dexNavSearchLevels + sDexNavSearchDataPtr).
type DexNavState struct {
	Cfg          config.DexNavConfig
	Chain        uint8
	SearchLevels map[constants.SpeciesID]uint8
	Search       DexNavSearchData
}

// NewDexNavState crea un estado de DexNav inicializado.
func NewDexNavState(cfg config.DexNavConfig) *DexNavState {
	return &DexNavState{
		Cfg:          cfg,
		SearchLevels: make(map[constants.SpeciesID]uint8),
	}
}

// GetSearchLevel devuelve el nivel de búsqueda acumulado para species (0..255).
func (d *DexNavState) GetSearchLevel(species constants.SpeciesID) uint8 {
	if !d.Cfg.UseSearchLevels || d.SearchLevels == nil {
		return 0
	}
	return d.SearchLevels[species]
}

// TryIncrementSpeciesSearchLevel incrementa el nivel de búsqueda salvo en Frente Batalla
// (PBH: TryIncrementSpeciesSearchLevel).
func (d *DexNavState) TryIncrementSpeciesSearchLevel(species constants.SpeciesID, mapSec constants.MapSection) {
	if !d.Cfg.UseSearchLevels || mapSec == constants.MapSecBattleFrontier || species == constants.SpeciesNone {
		return
	}
	if d.SearchLevels == nil {
		d.SearchLevels = make(map[constants.SpeciesID]uint8)
	}
	if d.SearchLevels[species] < 255 {
		d.SearchLevels[species]++
	}
}

// IncrementDexNavChain incrementa la cadena DexNav hasta ChainMax (PBH: IncrementDexNavChain).
func (d *DexNavState) IncrementDexNavChain() {
	if d.Chain < d.Cfg.ChainMax {
		d.Chain++
	}
}

// EndDexNavSearch finaliza la búsqueda activa y limpia DN_FLAG_SEARCHING.
func (d *DexNavState) EndDexNavSearch(ws *state.WorldState) {
	d.Search = DexNavSearchData{}
	if ws != nil && d.Cfg.FlagSearching != 0 {
		ws.FlagClear(d.Cfg.FlagSearching)
	}
}

// ResetDexNavSearch reinicia la cadena, el contador de pasos y termina búsqueda activa al cambiar de mapa
// (PBH: ResetDexNavSearch).
func (d *DexNavState) ResetDexNavSearch(ws *state.WorldState) {
	d.Chain = 0
	if ws != nil && d.Cfg.VarStepCounter != 0 {
		ws.VarSet(d.Cfg.VarStepCounter, 0)
	}
	d.EndDexNavSearch(ws)
}

// CalculateDexNavShinyRolls devuelve las tiradas shiny extra según la cadena (>=50: +5, >=100: +10)
// más el 4% de bono de +4 tiradas (PBH: CalculateDexNavShinyRolls).
func (d *DexNavState) CalculateDexNavShinyRolls(r *rng.RNG) uint32 {
	var chainBonus uint32
	if d.Chain >= 100 {
		chainBonus = 10
	} else if d.Chain >= 50 {
		chainBonus = 5
	}
	var rndBonus uint32
	if r != nil && (r.Random()%100) < 4 {
		rndBonus = 4
	}
	return chainBonus + rndBonus
}

// DexNavGeneratePotential genera el potencial (0..3 estrellas = 0..3 IVs en 31) según searchLevel
// (PBH: DexNavGeneratePotential).
func (d *DexNavState) DexNavGeneratePotential(searchLevel uint8, r *rng.RNG) uint8 {
	tier := d.Cfg.TierForSearchLevel(searchLevel)
	total := tier.OneStar + tier.TwoStar + tier.ThreeStar
	if total == 0 || r == nil {
		return 0
	}
	roll := uint8(r.Random() % 100)
	if roll >= total {
		return 0
	}
	if roll < tier.OneStar {
		return 1
	}
	if roll < tier.OneStar+tier.TwoStar {
		return 2
	}
	return 3
}

// DexNavGenerateHeldItem determina el objeto equipado del encuentro DexNav (PBH: DexNavGenerateHeldItem).
func (d *DexNavState) DexNavGenerateHeldItem(snap *catalog.CatalogSnapshot, species constants.SpeciesID, searchLevel uint8, r *rng.RNG) constants.Item {
	if snap == nil {
		return constants.ItemNone
	}
	info := snap.Species[species]
	item1 := info.ItemCommon
	item2 := info.ItemRare
	if item1 == item2 {
		return item1
	}
	if item1 == constants.ItemNone && item2 == constants.ItemNone {
		return constants.ItemNone
	}
	var roll uint16
	if r != nil {
		roll = r.Random() % 100
	}
	if item2 == constants.ItemNone {
		if roll < 50 {
			return item1
		}
		return constants.ItemNone
	}
	slHalf := uint16(searchLevel >> 1)
	if roll < 50+slHalf+5+uint16(searchLevel) {
		if roll > 5+slHalf {
			return item1
		}
		return item2
	}
	return constants.ItemNone
}

// DexNavGetAbilityNum elige habilidad oculta (slot 2) si se cumple el % y la especie fue capturada,
// o habilidad normal (0/1) (PBH: DexNavGetAbilityNum).
func (d *DexNavState) DexNavGetAbilityNum(snap *catalog.CatalogSnapshot, species constants.SpeciesID, searchLevel uint8, speciesCaught bool, r *rng.RNG) uint8 {
	tier := d.Cfg.TierForSearchLevel(searchLevel)
	genHA := tier.AbilityChance != 0 && r != nil && uint8(r.Random()%100) < tier.AbilityChance
	if snap != nil {
		abilities := snap.Species[species].Abilities
		if genHA && abilities[2] != constants.AbilityNone && speciesCaught {
			return 2
		}
		if abilities[1] != constants.AbilityNone {
			if r != nil {
				return uint8(r.Random() & 1)
			}
			return 0
		}
	}
	return 0
}

// DexNavTryGenerateMonLevel calcula el nivel base + (chain / 5) + 4% de +10, acotado a MaxLevel
// (PBH: DexNavTryGenerateMonLevel).
func (d *DexNavState) DexNavTryGenerateMonLevel(baseLevel uint8, r *rng.RNG) uint8 {
	if baseLevel == 0 {
		return 0
	}
	bonus := d.Chain / 5
	if r != nil && (r.Random()%100) < 4 {
		bonus += 10
	}
	total := uint16(baseLevel) + uint16(bonus)
	if total > constants.MaxLevel {
		return constants.MaxLevel
	}
	return uint8(total)
}

// DexNavGenerateMoveset genera el moveset inicial y reemplaza slot 0 por un movimiento huevo si aplica
// (PBH: DexNavGenerateMoveset).
func (d *DexNavState) DexNavGenerateMoveset(
	engine *WildEncounterEngine,
	species constants.SpeciesID,
	searchLevel uint8,
	level uint8,
	eggMoves []constants.Move,
	ctx WildEncounterContext,
) [constants.MaxMonMoves]constants.Move {
	tier := d.Cfg.TierForSearchLevel(searchLevel)
	genEgg := tier.MoveChance != 0 && ctx.RNG != nil && uint8(ctx.RNG.Random()%100) < tier.MoveChance

	var base entity.Pokemon
	if engine != nil {
		base = engine.CreateWildMon(species, level, ctx)
	}
	moves := base.Box.Moves
	if genEgg && len(eggMoves) > 0 {
		idx := 0
		if ctx.RNG != nil {
			idx = int(ctx.RNG.Random()) % len(eggMoves)
		}
		moves[0] = eggMoves[idx]
	}
	return moves
}

// CreateDexNavWildMon construye el Pokémon DexNav asignando exactamente `potential` IVs únicos a 31,
// habilidad, objeto equipado y movimientos (PBH: CreateDexNavWildMon).
func (d *DexNavState) CreateDexNavWildMon(
	engine *WildEncounterEngine,
	ctx WildEncounterContext,
) entity.Pokemon {
	s := d.Search
	mon := engine.CreateWildMon(s.Species, s.MonLevel, ctx)

	var ivIdx [3]int
	if ctx.RNG != nil {
		ivIdx[0] = int(ctx.RNG.Random()) % int(constants.NumStats)
		for {
			ivIdx[1] = int(ctx.RNG.Random()) % int(constants.NumStats)
			ivIdx[2] = int(ctx.RNG.Random()) % int(constants.NumStats)
			if ivIdx[1] != ivIdx[0] && ivIdx[2] != ivIdx[0] && ivIdx[2] != ivIdx[1] {
				break
			}
		}
	} else {
		ivIdx = [3]int{0, 1, 2}
	}

	if s.Potential > 2 {
		mon.Box.IVs[ivIdx[2]] = constants.MaxPerStatIVs
	}
	if s.Potential > 1 {
		mon.Box.IVs[ivIdx[1]] = constants.MaxPerStatIVs
	}
	if s.Potential > 0 {
		mon.Box.IVs[ivIdx[0]] = constants.MaxPerStatIVs
	}

	mon.Box.AbilityNum = s.AbilityNum
	if s.HeldItem != constants.ItemNone {
		mon.Box.HeldItem = s.HeldItem
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		mon.Box.Moves[i] = s.Moves[i]
	}
	entity.CalculateMonStats(&mon, ctx.Snap, engine.BattleCfg)
	return mon
}

// DexNavPickTile selecciona un tile válido (hierba o agua sin colisión ni NPC) alrededor del jugador
// (PBH: DexNavPickTile).
func DexNavPickTile(env DexNavEnvironment, areaX, areaY int16, wm *movement.WorldMovement, r *rng.RNG) (int16, int16, bool) {
	if wm == nil || wm.MapView == nil || areaX <= 0 || areaY <= 0 {
		return 0, 0, false
	}
	px, py := wm.PlayerGetDestCoords()
	for tries := 0; tries < 64; tries++ {
		var dx, dy int16
		if r != nil {
			dx = int16(r.Random()%uint16(2*areaX+1)) - areaX
			dy = int16(r.Random()%uint16(2*areaY+1)) - areaY
		} else {
			dx = int16(tries%int(2*areaX+1)) - areaX
			dy = int16((tries/int(2*areaX+1))%int(2*areaY+1)) - areaY
		}
		if dx == 0 && dy == 0 {
			continue
		}
		tx, ty := px+dx, py+dy
		if wm.GetObjectEventIDByXY(tx, ty) != movement.ObjectEventsCount {
			continue
		}
		mb := wm.MapView.GetMetatileBehaviorAt(int(tx), int(ty))
		if env == DexNavEnvWater {
			if mapgrid.MetatileBehaviorIsWaterWildEncounter(mb) {
				return tx, ty, true
			}
		} else {
			if mapgrid.MetatileBehaviorIsLandWildEncounter(mb) && wm.MapView.GetCollisionAt(int(tx), int(ty)) == 0 {
				return tx, ty, true
			}
		}
	}
	return 0, 0, false
}

// GetPlayerDistance devuelve la distancia Manhattan entre el jugador y (x, y) (PBH: GetPlayerDistance).
func GetPlayerDistance(wm *movement.WorldMovement, x, y int16) uint8 {
	if wm == nil {
		return 0xFF
	}
	px, py := wm.PlayerGetDestCoords()
	dx := px - x
	if dx < 0 {
		dx = -dx
	}
	dy := py - y
	if dy < 0 {
		dy = -dy
	}
	dist := dx + dy
	if dist > 255 {
		return 255
	}
	return uint8(dist)
}

// UpdateSearchStep evalúa proximidad, sigilo y captura de encuentro al moverse durante una búsqueda DexNav.
// Devuelve (scaredAway, triggeredEncounter).
func (d *DexNavState) UpdateSearchStep(wm *movement.WorldMovement, ws *state.WorldState) (scaredAway bool, triggered bool) {
	if !d.Search.Active || wm == nil {
		return false, false
	}
	dist := GetPlayerDistance(wm, d.Search.TileX, d.Search.TileY)
	d.Search.Proximity = dist
	if dist == 0 {
		return false, true
	}
	if dist > d.Cfg.MaxProximity {
		d.EndDexNavSearch(ws)
		return true, false
	}
	// Si el jugador corre o no va sigiloso dentro de SneakingProximity, el Pokémon se asusta.
	if dist <= d.Cfg.SneakingProximity && !wm.PlayerAvatar.Creeping &&
		(wm.TestPlayerAvatarFlags(movement.PlayerAvatarFlagDash) || wm.TestPlayerAvatarFlags(movement.PlayerAvatarFlagBike)) {
		d.EndDexNavSearch(ws)
		return true, false
	}
	return false, false
}

// GetEncounterLevelFromMapData obtiene un nivel base de species en el área de encuentros actual
// (PBH: GetEncounterLevelFromMapData).
func GetEncounterLevelFromMapData(engine *WildEncounterEngine, species constants.SpeciesID, env DexNavEnvironment, ctx WildEncounterContext) uint8 {
	headerID := GetCurrentMapWildMonHeaderID(ctx)
	if headerID == model.WildHeaderNone || ctx.Snap == nil {
		return 0
	}
	area := model.WildAreaLand
	if env == DexNavEnvWater {
		area = model.WildAreaWater
	}
	tod := engine.GetTimeOfDayForEncounters(ctx, headerID, area)
	info := getWildMonInfoForArea(ctx.Snap.WildEncounters[headerID].EncounterTypes[tod], area)
	if info == nil {
		return 0
	}
	for _, slot := range info.WildPokemon {
		if slot.Species == species {
			return slot.MinLevel
		}
	}
	return 0
}
