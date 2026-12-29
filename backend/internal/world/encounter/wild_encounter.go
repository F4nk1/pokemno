// PBH Ref: src/wild_encounter.c, include/wild_encounter.h
package encounter

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	maxEncounterRate uint32 = 2880

	numFeebasSpots  = 6
	numFishingSpot1 = 131
	numFishingSpot2 = 167
	numFishingSpot3 = 149
	numFishingSpots = numFishingSpot1 + numFishingSpot2 + numFishingSpot3 // 447

	wildCheckRepel   uint8 = 1 << 0
	wildCheckKeenEye uint8 = 1 << 1
)

// Umbrales acumulados de probabilidad (PBH: src/data/wild_encounters.json).
var (
	landSlotThresholds     = [12]uint8{20, 40, 50, 60, 70, 80, 85, 90, 94, 98, 99, 100}
	waterSlotThresholds    = [5]uint8{60, 90, 95, 99, 100}
	rockSlotThresholds     = [5]uint8{60, 90, 95, 99, 100}
	headbuttSlotThresholds = [5]uint8{20, 60, 94, 99, 100}
	oldRodThresholds       = [2]uint8{70, 100}
	goodRodThresholds      = [3]uint8{60, 80, 100}
	superRodThresholds     = [5]uint8{40, 80, 95, 99, 100}
	hiddenSlotThresholds   = [3]uint8{60, 90, 100}
)

var route119WaterTileData = [3][3]uint16{
	{0, 45, 0},
	{46, 91, numFishingSpot1},
	{92, 139, numFishingSpot1 + numFishingSpot2},
}

// MassOutbreakState almacena el evento activo de Aparición Masiva (PBH: SaveBlock1 outbreakPokemon*).
type MassOutbreakState struct {
	Species          constants.SpeciesID
	LocationMapNum   uint8
	LocationMapGroup uint8
	Level            uint8
	Moves            [constants.MaxMonMoves]constants.Move
	Probability      uint8
	DaysLeft         uint16
}

// WildEncounterResult describe el encuentro salvaje generado por el motor autoritativo.
type WildEncounterResult struct {
	Triggered  bool
	IsDouble   bool
	IsRoamer   bool
	IsFishing  bool
	IsSurfing  bool
	EnemyParty [2]entity.Pokemon
	EnemyCount int
}

// WildEncounterContext agrupa el estado de entorno necesario para resolver encuentros sin globales.
type WildEncounterContext struct {
	Snap         *catalog.CatalogSnapshot
	World        *state.WorldState
	Move         *movement.WorldMovement
	Party        []entity.Pokemon
	RNG          *rng.RNG
	TimeOfDay    constants.TimeOfDay
	DewfordSeed  uint16
	FrontierPort state.FrontierWorldPort
	TVPort       state.TVSocialPort
	Safari       *SafariZoneState
	InUnionRoom  bool
	ForceDouble  bool
}

// WildEncounterEngine encapsula todo el subsistema de encuentros salvajes, Feebas, Outbreaks, Repel/Lure
// y conexión con Roamers/Safari/ChainFishing sin globales mutables (PBH: src/wild_encounter.c).
type WildEncounterEngine struct {
	Disabled                 bool
	FeebasRNGValue           uint32
	IsFishingEncounter       bool
	IsSurfingEncounter       bool
	ChainFishingDexNavStreak uint8
	Outbreak                 MassOutbreakState
	Roamers                  *RoamerManager
	OwCfg                    config.OverworldConfig
	BattleCfg                config.BattleConfig
	ItemCfg                  config.ItemConfig
}

// NewWildEncounterEngine crea un motor de encuentros salvajes con RoamerManager inicializado.
func NewWildEncounterEngine(owCfg config.OverworldConfig, battleCfg config.BattleConfig, itemCfg config.ItemConfig) *WildEncounterEngine {
	return &WildEncounterEngine{
		Roamers:   NewRoamerManager(constants.RoamerCount),
		OwCfg:     owCfg,
		BattleCfg: battleCfg,
		ItemCfg:   itemCfg,
	}
}

// DisableWildEncounters activa o desactiva los encuentros salvajes estándar (PBH: DisableWildEncounters).
func (e *WildEncounterEngine) DisableWildEncounters(disabled bool) {
	e.Disabled = disabled
}

// FeebasSeedRng inicializa el generador LCG de Feebas (PBH: FeebasSeedRng).
func (e *WildEncounterEngine) FeebasSeedRng(seed uint16) {
	e.FeebasRNGValue = uint32(seed)
}

// FeebasRandom avanza ISO_RANDOMIZE2 y devuelve los 16 bits altos (PBH: FeebasRandom).
func (e *WildEncounterEngine) FeebasRandom() uint16 {
	e.FeebasRNGValue = rng.ISORandomize2(e.FeebasRNGValue)
	return uint16(e.FeebasRNGValue >> 16)
}

// ComputeFeebasSpots calcula los 6 IDs deterministas de casillas de Feebas en Ruta 119 para dewfordSeed
// (PBH: CheckFeebas en src/wild_encounter.c:150-166).
func (e *WildEncounterEngine) ComputeFeebasSpots(dewfordSeed uint16) [numFeebasSpots]uint16 {
	var spots [numFeebasSpots]uint16
	e.FeebasSeedRng(dewfordSeed)
	for i := 0; i < numFeebasSpots; {
		spot := e.FeebasRandom() % numFishingSpots
		if spot == 0 {
			spot = numFishingSpots
		}
		// Salta los 3 tiles inaccesibles del extremo norte de Ruta 119 (1..3).
		if spot < 1 || spot >= 4 {
			spots[i] = spot
			i++
		}
	}
	return spots
}

// GetFeebasFishingSpotID numera los tiles navegables (no cascada) en el tercio section de Ruta 119 (PBH: GetFeebasFishingSpotId).
func GetFeebasFishingSpotID(mv *mapgrid.MapView, targetX, targetY int16, section uint8) uint16 {
	if mv == nil || section >= 3 {
		return 0
	}
	yMin := route119WaterTileData[section][0]
	yMax := route119WaterTileData[section][1]
	spotID := route119WaterTileData[section][2]
	width := mv.Layout.Width

	for y := yMin; y <= yMax; y++ {
		for x := uint16(0); x < width; x++ {
			mb := mv.GetMetatileBehaviorAt(int(x)+mapgrid.MapOffset, int(y)+mapgrid.MapOffset)
			if mapgrid.MetatileBehaviorIsSurfableAndNotWaterfall(mb) {
				spotID++
				if int16(x) == targetX && int16(y) == targetY {
					return spotID
				}
			}
		}
	}
	return spotID + 1
}

// CheckFeebas evalúa si pescar frente al jugador en Ruta 119 produce un encuentro con Feebas (50% en los 6 tiles)
// (PBH: CheckFeebas).
func (e *WildEncounterEngine) CheckFeebas(ctx WildEncounterContext) bool {
	if ctx.Move == nil || ctx.Move.MapView == nil || ctx.Move.Location.MapID() != constants.MapRoute119 {
		return false
	}
	fx, fy := ctx.Move.GetXYCoordsOneStepInFrontOfPlayer()
	x := fx - mapgrid.MapOffset
	y := fy - mapgrid.MapOffset

	var section uint8
	for s := uint8(0); s < 3; s++ {
		if y >= int16(route119WaterTileData[s][0]) && y <= int16(route119WaterTileData[s][1]) {
			section = s
		}
	}
	if ctx.RNG != nil && (ctx.RNG.Random()%100) > 49 {
		return false
	}
	spots := e.ComputeFeebasSpots(ctx.DewfordSeed)
	spotID := GetFeebasFishingSpotID(ctx.Move.MapView, x, y, section)
	for _, s := range spots {
		if s == spotID {
			return true
		}
	}
	return false
}

func isLureActive(ws *state.WorldState) bool {
	if ws == nil {
		return false
	}
	v := ws.VarGet(constants.VarRepelStepCount)
	return constants.IsLastUsedLure(v) && constants.RepelLureSteps(v) != 0
}

func isRepelActive(ws *state.WorldState) bool {
	if ws == nil {
		return false
	}
	v := ws.VarGet(constants.VarRepelStepCount)
	return !constants.IsLastUsedLure(v) && constants.RepelLureSteps(v) != 0
}

func pickThresholdIndex(roll uint8, thresholds []uint8) uint8 {
	for i, t := range thresholds {
		if roll < t {
			return uint8(i)
		}
	}
	return uint8(len(thresholds) - 1)
}

// ChooseWildMonIndexLand selecciona uno de los 12 slots de hierba aplicando inversión 20% por Atrayente (PBH: ChooseWildMonIndex_Land).
func ChooseWildMonIndexLand(ws *state.WorldState, r *rng.RNG) uint8 {
	var roll uint8
	if r != nil {
		roll = uint8(r.Random() % 100)
	}
	idx := pickThresholdIndex(roll, landSlotThresholds[:])
	if isLureActive(ws) && r != nil && (r.Random()%10) < 2 {
		idx = 11 - idx
	}
	return idx
}

// ChooseWildMonIndexWater selecciona uno de los 5 slots de agua (PBH: ChooseWildMonIndex_Water).
func ChooseWildMonIndexWater(ws *state.WorldState, r *rng.RNG) uint8 {
	var roll uint8
	if r != nil {
		roll = uint8(r.Random() % 100)
	}
	idx := pickThresholdIndex(roll, waterSlotThresholds[:])
	if isLureActive(ws) && r != nil && (r.Random()%10) < 2 {
		idx = 4 - idx
	}
	return idx
}

// ChooseWildMonIndexRocks selecciona uno de los 5 slots de Golpe Roca (PBH: ChooseWildMonIndex_Rocks).
func ChooseWildMonIndexRocks(ws *state.WorldState, r *rng.RNG) uint8 {
	var roll uint8
	if r != nil {
		roll = uint8(r.Random() % 100)
	}
	idx := pickThresholdIndex(roll, rockSlotThresholds[:])
	if isLureActive(ws) && r != nil && (r.Random()%10) < 2 {
		idx = 4 - idx
	}
	return idx
}

// ChooseWildMonIndexFishing selecciona el slot de pesca según la caña (PBH: ChooseWildMonIndex_Fishing).
func ChooseWildMonIndexFishing(rod constants.RodType, ws *state.WorldState, r *rng.RNG) uint8 {
	var roll uint8
	if r != nil {
		roll = uint8(r.Random() % 100)
	}
	swap := isLureActive(ws) && r != nil && (r.Random()%10) < 2
	var idx uint8
	switch rod {
	case constants.OldRod:
		idx = pickThresholdIndex(roll, oldRodThresholds[:])
		if swap {
			idx = 1 - idx
		}
	case constants.GoodRod:
		idx = 2 + pickThresholdIndex(roll, goodRodThresholds[:])
		if swap {
			idx = 6 - idx
		}
	case constants.SuperRod:
		idx = 5 + pickThresholdIndex(roll, superRodThresholds[:])
		if swap {
			idx = 14 - idx
		}
	}
	return idx
}

// ChooseWildMonIndexHeadbutt selecciona uno de los 5 slots de Golpe Cabeza (PBH: ChooseWildMonIndex_Headbutt).
func ChooseWildMonIndexHeadbutt(ws *state.WorldState, r *rng.RNG) uint8 {
	var roll uint8
	if r != nil {
		roll = uint8(r.Random() % 100)
	}
	idx := pickThresholdIndex(roll, headbuttSlotThresholds[:])
	if isLureActive(ws) && r != nil && (r.Random()%10) < 2 {
		idx = 4 - idx
	}
	return idx
}

// ChooseHiddenMonIndex selecciona uno de los 3 slots ocultos (PBH: ChooseHiddenMonIndex).
func ChooseHiddenMonIndex(r *rng.RNG) uint8 {
	var roll uint8
	if r != nil {
		roll = uint8(r.Random() % 100)
	}
	return pickThresholdIndex(roll, hiddenSlotThresholds[:])
}

func getMaxLevelOfSpeciesInWildTable(table []model.WildPokemon, species constants.SpeciesID) uint8 {
	var maxLvl uint8
	for _, entry := range table {
		if entry.Species == species && entry.MaxLevel > maxLvl {
			maxLvl = entry.MaxLevel
		}
	}
	return maxLvl
}

// ChooseWildMonLevel determina el nivel del Pokémon salvaje considerando Atrayente y Entusiasmo/Espíritu Vital/Presión
// (PBH: ChooseWildMonLevel).
func ChooseWildMonLevel(table []model.WildPokemon, idx uint8, ctx WildEncounterContext) uint8 {
	if int(idx) >= len(table) {
		return 1
	}
	slot := table[idx]
	if isLureActive(ctx.World) {
		if maxLvl := getMaxLevelOfSpeciesInWildTable(table, slot.Species); maxLvl > 0 {
			return maxLvl + 1
		}
		return slot.MaxLevel + 1
	}

	minLvl, maxLvl := slot.MinLevel, slot.MaxLevel
	if maxLvl < minLvl {
		minLvl, maxLvl = maxLvl, minLvl
	}
	span := uint16(maxLvl-minLvl) + 1
	var roll uint8
	if ctx.RNG != nil && span > 0 {
		roll = uint8(ctx.RNG.Random() % span)
	}
	if len(ctx.Party) > 0 && !ctx.Party[0].Box.IsEgg && ctx.Party[0].Box.Species != constants.SpeciesNone {
		ab := entity.GetMonAbility(ctx.Snap, &ctx.Party[0])
		if ab == constants.AbilityHustle || ab == constants.AbilityVitalSpirit || ab == constants.AbilityPressure {
			if ctx.RNG != nil && (ctx.RNG.Random()%2) == 0 {
				return maxLvl
			}
			if roll != 0 {
				roll--
			}
		}
	}
	return minLvl + roll
}

// GetCurrentMapWildMonHeaderID devuelve el índice del WildPokemonHeader en CatalogSnapshot.WildEncounters
// aplicando la tabla de Cueva Cambiante si procede, o model.WildHeaderNone si no existe
// (PBH: GetCurrentMapWildMonHeaderId).
func GetCurrentMapWildMonHeaderID(ctx WildEncounterContext) uint16 {
	if ctx.Snap == nil || ctx.Move == nil {
		return model.WildHeaderNone
	}
	mg := uint8(ctx.Move.Location.MapGroup)
	mn := uint8(ctx.Move.Location.MapNum)
	for i, hdr := range ctx.Snap.WildEncounters {
		if hdr.MapGroup == mg && hdr.MapNum == mn {
			idx := uint16(i)
			if ctx.Move.Location.MapID() == constants.MapAlteringCave && ctx.World != nil {
				ac := ctx.World.VarGet(constants.VarAlteringCaveWildSet)
				if ac >= uint16(constants.NumAlteringCaveTables) {
					ac = 0
				}
				if int(idx+ac) < len(ctx.Snap.WildEncounters) {
					idx += ac
				}
			}
			return idx
		}
	}
	return model.WildHeaderNone
}

func getWildMonInfoForArea(types model.WildEncounterTypes, area model.WildPokemonArea) *model.WildPokemonInfo {
	switch area {
	case model.WildAreaLand:
		return types.LandMonsInfo
	case model.WildAreaWater:
		return types.WaterMonsInfo
	case model.WildAreaRocks:
		return types.RockSmashMonsInfo
	case model.WildAreaFishing:
		return types.FishingMonsInfo
	case model.WildAreaTree:
		return types.HeadbuttMonsInfo
	case model.WildAreaHidden:
		return types.HiddenMonsInfo
	default:
		return types.LandMonsInfo
	}
}

// GetTimeOfDayForEncounters resuelve la franja horaria de tablas de encuentro (PBH: GetTimeOfDayForEncounters).
func (e *WildEncounterEngine) GetTimeOfDayForEncounters(ctx WildEncounterContext, headerID uint16, area model.WildPokemonArea) constants.TimeOfDay {
	if !e.OwCfg.TimeOfDayEncounters {
		return constants.TimeOfDayDefault
	}
	if ctx.FrontierPort != nil && (ctx.FrontierPort.InBattlePike() || ctx.FrontierPort.InBattlePyramid()) {
		return e.OwCfg.TimeOfDayFallback
	}
	tod := ctx.TimeOfDay
	if int(tod) >= int(constants.TimesOfDayCount) {
		tod = constants.TimeOfDayDefault
	}
	if ctx.Snap != nil && int(headerID) < len(ctx.Snap.WildEncounters) {
		info := getWildMonInfoForArea(ctx.Snap.WildEncounters[headerID].EncounterTypes[tod], area)
		if info == nil && !e.OwCfg.TimeOfDayDisableFallback {
			return e.OwCfg.TimeOfDayFallback
		}
	}
	return clock.GenConfigTimeOfDay(e.OwCfg, tod)
}

func (e *WildEncounterEngine) pickWildMonNature(species constants.SpeciesID, ctx WildEncounterContext) constants.Nature {
	if ctx.Safari != nil && ctx.Safari.Active && ctx.RNG != nil && (ctx.RNG.Random()%100) < 80 {
		if pb := ctx.Safari.GetActivePokeblock(ctx.Move); pb != nil {
			var natures [constants.NumNatures]constants.Nature
			for i := 0; i < int(constants.NumNatures); i++ {
				natures[i] = constants.Nature(i)
			}
			for i := len(natures) - 1; i > 0; i-- {
				j := int(ctx.RNG.Random()) % (i + 1)
				natures[i], natures[j] = natures[j], natures[i]
			}
			for _, nat := range natures {
				if PokeblockGetGain(nat, *pb) > 0 {
					return nat
				}
			}
		}
	}
	return GetSynchronizedNature(WildMonOrigin, species, ctx.Party, ctx.Snap, e.OwCfg, ctx.RNG)
}

// CreateWildMon construye un entity.Pokemon salvaje aplicando Sincronía, Gran Encanto y Pokécubo Safari
// (PBH: CreateWildMon).
func (e *WildEncounterEngine) CreateWildMon(species constants.SpeciesID, level uint8, ctx WildEncounterContext) entity.Pokemon {
	gender := GetSynchronizedGender(WildMonOrigin, ctx.Party, ctx.Snap, ctx.RNG)
	nature := e.pickWildMonNature(species, ctx)
	pid := entity.GetMonPersonality(ctx.RNG, ctx.Snap, species, gender, nature, entity.RandomUnownLetter)

	var mon entity.Pokemon
	createCtx := entity.CreateContext{BattleCfg: e.BattleCfg}
	entity.CreateMonWithIVs(ctx.RNG, ctx.Snap, createCtx, &mon, species, level, pid, entity.OTIDPlayerID(), constants.UseRandomIVs)
	return mon
}

func (e *WildEncounterEngine) isWildLevelAllowedByRepel(wildLevel uint8, ctx WildEncounterContext) bool {
	if !isRepelActive(ctx.World) {
		return true
	}
	includeFainted := e.ItemCfg.RepelIncludeFainted == constants.Gen1 || e.ItemCfg.RepelIncludeFainted >= constants.Gen6
	limit := min(len(ctx.Party), constants.PartySize)
	for i := 0; i < limit; i++ {
		if ctx.Party[i].Box.Species == constants.SpeciesNone {
			continue
		}
		if includeFainted || ctx.Party[i].HP != 0 {
			if !ctx.Party[i].Box.IsEgg {
				return wildLevel >= ctx.Party[i].Level
			}
		}
	}
	return false
}

func isAbilityAllowingEncounter(level uint8, ctx WildEncounterContext) bool {
	if len(ctx.Party) == 0 || ctx.Party[0].Box.IsEgg || ctx.Party[0].Box.Species == constants.SpeciesNone {
		return true
	}
	ab := entity.GetMonAbility(ctx.Snap, &ctx.Party[0])
	if ab == constants.AbilityKeenEye || ab == constants.AbilityIntimidate {
		leadLvl := ctx.Party[0].Level
		if leadLvl > 5 && level <= leadLvl-5 && (ctx.RNG == nil || (ctx.RNG.Random()%2) == 0) {
			return false
		}
	}
	return true
}

func tryGetAbilityInfluencedWildMonIndex(
	table []model.WildPokemon,
	targetType constants.Type,
	ability constants.Ability,
	ctx WildEncounterContext,
) (uint8, bool) {
	if !isLeadAbility(ctx.Party, ctx.Snap, ability) || ctx.Snap == nil || len(table) == 0 {
		return 0, false
	}
	if ctx.RNG != nil && (ctx.RNG.Random()%2) != 0 {
		return 0, false
	}
	valid := make([]uint8, 0, len(table))
	for i, slot := range table {
		sp := ctx.Snap.Species[slot.Species]
		if sp.Types[0] == targetType || sp.Types[1] == targetType {
			valid = append(valid, uint8(i))
		}
	}
	if len(valid) == 0 || len(valid) == len(table) {
		return 0, false
	}
	pick := 0
	if ctx.RNG != nil {
		pick = int(ctx.RNG.Random()) % len(valid)
	}
	return valid[pick], true
}

func (e *WildEncounterEngine) tryGenerateWildMon(info *model.WildPokemonInfo, area model.WildPokemonArea, flags uint8, ctx WildEncounterContext) (entity.Pokemon, bool) {
	if info == nil || len(info.WildPokemon) == 0 {
		return entity.Pokemon{}, false
	}
	table := info.WildPokemon
	var idx uint8
	switch area {
	case model.WildAreaLand, model.WildAreaWater:
		matched := false
		if i, ok := tryGetAbilityInfluencedWildMonIndex(table, constants.TypeSteel, constants.AbilityMagnetPull, ctx); ok {
			idx, matched = i, true
		} else if i, ok := tryGetAbilityInfluencedWildMonIndex(table, constants.TypeElectric, constants.AbilityStatic, ctx); ok {
			idx, matched = i, true
		} else if e.OwCfg.LightningRod >= constants.Gen8 {
			if i, ok := tryGetAbilityInfluencedWildMonIndex(table, constants.TypeElectric, constants.AbilityLightningRod, ctx); ok {
				idx, matched = i, true
			}
		}
		if !matched && e.OwCfg.FlashFire >= constants.Gen8 {
			if i, ok := tryGetAbilityInfluencedWildMonIndex(table, constants.TypeFire, constants.AbilityFlashFire, ctx); ok {
				idx, matched = i, true
			}
		}
		if !matched && e.OwCfg.Harvest >= constants.Gen8 {
			if i, ok := tryGetAbilityInfluencedWildMonIndex(table, constants.TypeGrass, constants.AbilityHarvest, ctx); ok {
				idx, matched = i, true
			}
		}
		if !matched && e.OwCfg.StormDrain >= constants.Gen8 {
			if i, ok := tryGetAbilityInfluencedWildMonIndex(table, constants.TypeWater, constants.AbilityStormDrain, ctx); ok {
				idx, matched = i, true
			}
		}
		if !matched {
			if area == model.WildAreaLand {
				idx = ChooseWildMonIndexLand(ctx.World, ctx.RNG)
			} else {
				idx = ChooseWildMonIndexWater(ctx.World, ctx.RNG)
			}
		}
	case model.WildAreaRocks:
		idx = ChooseWildMonIndexRocks(ctx.World, ctx.RNG)
	case model.WildAreaTree:
		idx = ChooseWildMonIndexHeadbutt(ctx.World, ctx.RNG)
	case model.WildAreaHidden:
		idx = ChooseHiddenMonIndex(ctx.RNG)
	}

	if int(idx) >= len(table) {
		idx = uint8(len(table) - 1)
	}
	level := ChooseWildMonLevel(table, idx, ctx)
	if (flags&wildCheckRepel) != 0 && !e.isWildLevelAllowedByRepel(level, ctx) {
		return entity.Pokemon{}, false
	}
	isBattlePike := ctx.FrontierPort != nil && ctx.FrontierPort.InBattlePike()
	if !isBattlePike && (flags&wildCheckKeenEye) != 0 && !isAbilityAllowingEncounter(level, ctx) {
		return entity.Pokemon{}, false
	}
	return e.CreateWildMon(table[idx].Species, level, ctx), true
}

// WildEncounterCheck aplica todos los modificadores de tasa (bici, flautas, amuleto, atrayente, habilidades líderes)
// y evalúa la tirada sobre 2880 (PBH: WildEncounterCheck).
func (e *WildEncounterEngine) WildEncounterCheck(baseRate uint8, ignoreAbility bool, ctx WildEncounterContext) bool {
	rate := uint32(baseRate) * 16
	if ctx.Move != nil && ctx.Move.TestPlayerAvatarFlags(movement.PlayerAvatarFlagBike) {
		rate = rate * 80 / 100
	}
	if ctx.World != nil {
		if ctx.World.FlagGet(constants.FlagSysEncUpItem) {
			rate += rate / 2
		} else if ctx.World.FlagGet(constants.FlagSysEncDownItem) {
			rate /= 2
		}
	}
	if len(ctx.Party) > 0 && ctx.Party[0].Box.HeldItem == constants.ItemCleanseTag {
		rate = rate * 2 / 3
	}
	if isLureActive(ctx.World) {
		rate *= 2
	}
	if !ignoreAbility && len(ctx.Party) > 0 && !ctx.Party[0].Box.IsEgg && ctx.Party[0].Box.Species != constants.SpeciesNone {
		ab := entity.GetMonAbility(ctx.Snap, &ctx.Party[0])
		inPyramid := ctx.FrontierPort != nil && ctx.FrontierPort.InBattlePyramid()
		var savedWeather constants.Weather
		if ctx.World != nil {
			savedWeather = ctx.World.GetSavedWeather()
		}
		switch ab {
		case constants.AbilityStench:
			if inPyramid {
				rate = rate * 3 / 4
			} else {
				rate /= 2
			}
		case constants.AbilityIlluminate, constants.AbilityArenaTrap, constants.AbilityNoGuard:
			rate *= 2
		case constants.AbilityWhiteSmoke, constants.AbilityQuickFeet:
			rate /= 2
		case constants.AbilitySandVeil:
			if savedWeather == constants.WeatherSandstorm {
				rate /= 2
			}
		case constants.AbilitySnowCloak:
			if savedWeather == constants.WeatherSnow {
				rate /= 2
			}
		case constants.AbilityInfiltrator:
			if e.OwCfg.Infiltrator >= constants.Gen8 {
				rate /= 2
			}
		}
	}
	if rate > maxEncounterRate {
		rate = maxEncounterRate
	}
	if ctx.RNG == nil {
		return rate > 0
	}
	return uint32(ctx.RNG.Random())%maxEncounterRate < rate
}

func (e *WildEncounterEngine) doMassOutbreakTest(ctx WildEncounterContext) bool {
	if e.Outbreak.Species == constants.SpeciesNone || ctx.Move == nil {
		return false
	}
	if uint8(ctx.Move.Location.MapNum) == e.Outbreak.LocationMapNum &&
		uint8(ctx.Move.Location.MapGroup) == e.Outbreak.LocationMapGroup {
		return ctx.RNG == nil || uint8(ctx.RNG.Random()%100) < e.Outbreak.Probability
	}
	return false
}

func (e *WildEncounterEngine) setUpMassOutbreakEncounter(flags uint8, ctx WildEncounterContext) (entity.Pokemon, bool) {
	if (flags&wildCheckRepel) != 0 && !e.isWildLevelAllowedByRepel(e.Outbreak.Level, ctx) {
		return entity.Pokemon{}, false
	}
	mon := e.CreateWildMon(e.Outbreak.Species, e.Outbreak.Level, ctx)
	for i := 0; i < constants.MaxMonMoves; i++ {
		mon.Box.Moves[i] = e.Outbreak.Moves[i]
	}
	return mon, true
}

func areLegendariesInSootopolisPreventingEncounters(ctx WildEncounterContext) bool {
	if ctx.Move == nil || ctx.World == nil {
		return false
	}
	if ctx.Move.Location.MapID() != constants.MapSootopolisCity {
		return false
	}
	return ctx.World.FlagGet(constants.FlagLegendariesInSootopolis)
}

func countUsablePartyMons(party []entity.Pokemon) int {
	n := 0
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		if party[i].HP > 0 && !party[i].Box.IsEgg && party[i].Box.Species != constants.SpeciesNone {
			n++
		}
	}
	return n
}

// TryDoDoubleWildBattle determina si un encuentro salvaje debe convertirse en combate doble
// (PBH: TryDoDoubleWildBattle).
func (e *WildEncounterEngine) TryDoDoubleWildBattle(ctx WildEncounterContext) bool {
	if ctx.Safari != nil && ctx.Safari.Active {
		return false
	}
	if e.BattleCfg.DoubleWildRequire2Mons && countUsablePartyMons(ctx.Party) < 2 {
		return false
	}
	if ctx.Move != nil && ctx.Move.IsNPCFollowerWildBattle() && ctx.Move.FollowerNPCCfg.WildBattleVs2 {
		return true
	}
	if ctx.ForceDouble {
		return true
	}
	if e.BattleCfg.FlagForceDoubleWild != 0 && ctx.World != nil && ctx.World.FlagGet(e.BattleCfg.FlagForceDoubleWild) {
		return true
	}
	if e.BattleCfg.DoubleWildChance != 0 && ctx.RNG != nil && int(ctx.RNG.Random()%100)+1 <= int(e.BattleCfg.DoubleWildChance) {
		return true
	}
	return false
}

// StandardWildEncounter ejecuta el flujo completo de encuentro salvaje por paso (tierra o agua)
// (PBH: StandardWildEncounter).
func (e *WildEncounterEngine) StandardWildEncounter(curMB, prevMB constants.MetatileBehavior, ctx WildEncounterContext) WildEncounterResult {
	if e.Disabled {
		return WildEncounterResult{}
	}
	headerID := GetCurrentMapWildMonHeaderID(ctx)
	if headerID == model.WildHeaderNone {
		return WildEncounterResult{}
	}
	isLand := mapgrid.MetatileBehaviorIsLandWildEncounter(curMB)
	isWater := mapgrid.MetatileBehaviorIsWaterWildEncounter(curMB) ||
		(ctx.Move != nil && ctx.Move.TestPlayerAvatarFlags(movement.PlayerAvatarFlagSurfing) && mapgrid.MetatileBehaviorIsBridgeOverWater(curMB))
	if !isLand && !isWater {
		return WildEncounterResult{}
	}

	area := model.WildAreaLand
	if !isLand {
		area = model.WildAreaWater
		if areLegendariesInSootopolisPreventingEncounters(ctx) {
			return WildEncounterResult{}
		}
	}

	tod := e.GetTimeOfDayForEncounters(ctx, headerID, area)
	info := getWildMonInfoForArea(ctx.Snap.WildEncounters[headerID].EncounterTypes[tod], area)
	if info == nil {
		return WildEncounterResult{}
	}
	if prevMB != curMB && ctx.RNG != nil && (ctx.RNG.Random()%100) >= 60 {
		return WildEncounterResult{}
	}
	if !e.WildEncounterCheck(info.EncounterRate, false, ctx) {
		return WildEncounterResult{}
	}

	// Intento de Errante
	if e.Roamers != nil && ctx.Move != nil {
		if roamMon, roamIdx, ok := e.Roamers.TryStartRoamerEncounter(
			uint8(ctx.Move.Location.MapGroup),
			uint8(ctx.Move.Location.MapNum),
			ctx.Snap,
			e.BattleCfg,
			ctx.RNG,
		); ok {
			if !e.isWildLevelAllowedByRepel(e.Roamers.Roamers[roamIdx].Level, ctx) {
				return WildEncounterResult{}
			}
			return WildEncounterResult{
				Triggered:  true,
				IsRoamer:   true,
				EnemyParty: [2]entity.Pokemon{roamMon},
				EnemyCount: 1,
			}
		}
	}

	// Aparición Masiva (solo tierra)
	if isLand && e.doMassOutbreakTest(ctx) {
		if mon, ok := e.setUpMassOutbreakEncounter(wildCheckRepel|wildCheckKeenEye, ctx); ok {
			if ctx.TVPort != nil {
				ctx.TVPort.OnWildEncounter(mon.Box.Species)
			}
			return WildEncounterResult{
				Triggered:  true,
				EnemyParty: [2]entity.Pokemon{mon},
				EnemyCount: 1,
			}
		}
	}

	// Encuentro regular
	mon1, ok := e.tryGenerateWildMon(info, area, wildCheckRepel|wildCheckKeenEye, ctx)
	if !ok {
		return WildEncounterResult{}
	}
	e.IsSurfingEncounter = !isLand
	res := WildEncounterResult{
		Triggered:  true,
		IsSurfing:  !isLand,
		EnemyParty: [2]entity.Pokemon{mon1},
		EnemyCount: 1,
	}
	if e.TryDoDoubleWildBattle(ctx) {
		if mon2, ok2 := e.tryGenerateWildMon(info, area, wildCheckKeenEye, ctx); ok2 {
			res.IsDouble = true
			res.EnemyParty = [2]entity.Pokemon{mon2, mon1}
			res.EnemyCount = 2
		}
	}
	if ctx.TVPort != nil {
		ctx.TVPort.OnWildEncounter(mon1.Box.Species)
	}
	return res
}

// RockSmashWildEncounter resuelve un encuentro al usar Golpe Roca (PBH: RockSmashWildEncounter).
func (e *WildEncounterEngine) RockSmashWildEncounter(ctx WildEncounterContext) WildEncounterResult {
	headerID := GetCurrentMapWildMonHeaderID(ctx)
	if headerID == model.WildHeaderNone {
		return WildEncounterResult{}
	}
	tod := e.GetTimeOfDayForEncounters(ctx, headerID, model.WildAreaRocks)
	info := ctx.Snap.WildEncounters[headerID].EncounterTypes[tod].RockSmashMonsInfo
	if info == nil || !e.WildEncounterCheck(info.EncounterRate, true, ctx) {
		return WildEncounterResult{}
	}
	mon1, ok := e.tryGenerateWildMon(info, model.WildAreaRocks, wildCheckRepel|wildCheckKeenEye, ctx)
	if !ok {
		return WildEncounterResult{}
	}
	res := WildEncounterResult{Triggered: true, EnemyParty: [2]entity.Pokemon{mon1}, EnemyCount: 1}
	if e.TryDoDoubleWildBattle(ctx) {
		if mon2, ok2 := e.tryGenerateWildMon(info, model.WildAreaRocks, wildCheckRepel|wildCheckKeenEye, ctx); ok2 {
			res.IsDouble = true
			res.EnemyParty = [2]entity.Pokemon{mon2, mon1}
			res.EnemyCount = 2
		}
	}
	return res
}

// HeadbuttWildEncounter resuelve un encuentro al usar Golpe Cabeza (PBH: HeadbuttWildEncounter).
func (e *WildEncounterEngine) HeadbuttWildEncounter(ctx WildEncounterContext) WildEncounterResult {
	headerID := GetCurrentMapWildMonHeaderID(ctx)
	if headerID == model.WildHeaderNone {
		return WildEncounterResult{}
	}
	tod := e.GetTimeOfDayForEncounters(ctx, headerID, model.WildAreaTree)
	info := ctx.Snap.WildEncounters[headerID].EncounterTypes[tod].HeadbuttMonsInfo
	if info == nil || !e.WildEncounterCheck(info.EncounterRate, true, ctx) {
		return WildEncounterResult{}
	}
	mon1, ok := e.tryGenerateWildMon(info, model.WildAreaTree, wildCheckRepel|wildCheckKeenEye, ctx)
	if !ok {
		return WildEncounterResult{}
	}
	return WildEncounterResult{Triggered: true, EnemyParty: [2]entity.Pokemon{mon1}, EnemyCount: 1}
}

// SweetScentWildEncounter fuerza un encuentro inmediato sin checks de tasa ni Repel (PBH: SweetScentWildEncounter).
func (e *WildEncounterEngine) SweetScentWildEncounter(ctx WildEncounterContext) WildEncounterResult {
	headerID := GetCurrentMapWildMonHeaderID(ctx)
	if headerID == model.WildHeaderNone || ctx.Move == nil || ctx.Move.MapView == nil {
		return WildEncounterResult{}
	}
	px, py := ctx.Move.PlayerGetDestCoords()
	mb := ctx.Move.MapView.GetMetatileBehaviorAt(int(px), int(py))
	isLand := mapgrid.MetatileBehaviorIsLandWildEncounter(mb)
	isWater := mapgrid.MetatileBehaviorIsWaterWildEncounter(mb)
	if !isLand && !isWater {
		return WildEncounterResult{}
	}
	area := model.WildAreaLand
	if !isLand {
		area = model.WildAreaWater
		if areLegendariesInSootopolisPreventingEncounters(ctx) {
			return WildEncounterResult{}
		}
	}
	tod := e.GetTimeOfDayForEncounters(ctx, headerID, area)
	info := getWildMonInfoForArea(ctx.Snap.WildEncounters[headerID].EncounterTypes[tod], area)
	if info == nil {
		return WildEncounterResult{}
	}
	if e.Roamers != nil {
		if roamMon, _, ok := e.Roamers.TryStartRoamerEncounter(
			uint8(ctx.Move.Location.MapGroup),
			uint8(ctx.Move.Location.MapNum),
			ctx.Snap,
			e.BattleCfg,
			ctx.RNG,
		); ok {
			return WildEncounterResult{Triggered: true, IsRoamer: true, EnemyParty: [2]entity.Pokemon{roamMon}, EnemyCount: 1}
		}
	}
	if isLand && e.doMassOutbreakTest(ctx) {
		if mon, ok := e.setUpMassOutbreakEncounter(0, ctx); ok {
			return WildEncounterResult{Triggered: true, EnemyParty: [2]entity.Pokemon{mon}, EnemyCount: 1}
		}
	}
	mon, ok := e.tryGenerateWildMon(info, area, 0, ctx)
	if !ok {
		return WildEncounterResult{}
	}
	return WildEncounterResult{Triggered: true, IsSurfing: !isLand, EnemyParty: [2]entity.Pokemon{mon}, EnemyCount: 1}
}

// FishingWildEncounter genera un Pokémon pescado (priorizando Feebas en Ruta 119) y actualiza la racha Chain Fishing
// (PBH: FishingWildEncounter).
func (e *WildEncounterEngine) FishingWildEncounter(rod constants.RodType, ctx WildEncounterContext) WildEncounterResult {
	e.IsFishingEncounter = true
	var mon entity.Pokemon
	if e.CheckFeebas(ctx) {
		feebasTable := []model.WildPokemon{{MinLevel: 20, MaxLevel: 25, Species: constants.SpeciesFeebas}}
		lvl := ChooseWildMonLevel(feebasTable, 0, ctx)
		mon = e.CreateWildMon(constants.SpeciesFeebas, lvl, ctx)
	} else {
		headerID := GetCurrentMapWildMonHeaderID(ctx)
		if headerID == model.WildHeaderNone {
			return WildEncounterResult{}
		}
		tod := e.GetTimeOfDayForEncounters(ctx, headerID, model.WildAreaFishing)
		info := ctx.Snap.WildEncounters[headerID].EncounterTypes[tod].FishingMonsInfo
		if info == nil || len(info.WildPokemon) == 0 {
			return WildEncounterResult{}
		}
		idx := ChooseWildMonIndexFishing(rod, ctx.World, ctx.RNG)
		if int(idx) >= len(info.WildPokemon) {
			idx = uint8(len(info.WildPokemon) - 1)
		}
		lvl := ChooseWildMonLevel(info.WildPokemon, idx, ctx)
		if e.ChainFishingDexNavStreak < 20 {
			e.ChainFishingDexNavStreak++
		}
		mon = e.CreateWildMon(info.WildPokemon[idx].Species, lvl, ctx)
	}
	if ctx.World != nil {
		ctx.World.IncrementGameStat(constants.GameStatFishingEncounters)
	}
	return WildEncounterResult{
		Triggered:  true,
		IsFishing:  true,
		EnemyParty: [2]entity.Pokemon{mon},
		EnemyCount: 1,
	}
}

// DoesCurrentMapHaveFishingMons indica si el mapa actual tiene tabla de pesca (PBH: DoesCurrentMapHaveFishingMons).
func (e *WildEncounterEngine) DoesCurrentMapHaveFishingMons(ctx WildEncounterContext) bool {
	headerID := GetCurrentMapWildMonHeaderID(ctx)
	if headerID == model.WildHeaderNone {
		return false
	}
	tod := e.GetTimeOfDayForEncounters(ctx, headerID, model.WildAreaFishing)
	return ctx.Snap.WildEncounters[headerID].EncounterTypes[tod].FishingMonsInfo != nil
}

// DoesCurrentMapHaveHeadbuttMons indica si el mapa actual tiene tabla de Golpe Cabeza (PBH: DoesCurrentMapHaveHeadbuttMons).
func (e *WildEncounterEngine) DoesCurrentMapHaveHeadbuttMons(ctx WildEncounterContext) bool {
	headerID := GetCurrentMapWildMonHeaderID(ctx)
	if headerID == model.WildHeaderNone {
		return false
	}
	tod := e.GetTimeOfDayForEncounters(ctx, headerID, model.WildAreaTree)
	return ctx.Snap.WildEncounters[headerID].EncounterTypes[tod].HeadbuttMonsInfo != nil
}

// UpdateRepelCounter decrementa VAR_REPEL_STEP_COUNT preservando el bit REPEL_LURE_MASK
// y devuelve true cuando llega a 0 (disparando EventScript_SprayWoreOff) (PBH: UpdateRepelCounter).
func UpdateRepelCounter(ws *state.WorldState, frontier state.FrontierWorldPort, inUnionRoom bool) bool {
	if ws == nil || inUnionRoom {
		return false
	}
	if frontier != nil && (frontier.InBattlePike() || frontier.InBattlePyramid()) {
		return false
	}
	raw := ws.VarGet(constants.VarRepelStepCount)
	steps := constants.RepelLureSteps(raw)
	if steps == 0 {
		return false
	}
	steps--
	if constants.IsLastUsedLure(raw) {
		ws.VarSet(constants.VarRepelStepCount, steps|constants.RepelLureMask)
	} else {
		ws.VarSet(constants.VarRepelStepCount, steps)
	}
	return steps == 0
}
