// PBH Ref: include/berry_crush.h, src/berry_crush.c, src/berry.c:1626-1695,
//
//	include/dodrio_berry_picking.h, src/dodrio_berry_picking.c,
//	include/pokemon_jump.h, src/pokemon_jump.c, include/global.h:288-326
//
// Reglas, validadores, calculadoras Q24.8/premios y récords autoritativos de servidor (sin bucles RFU/sprites GBA).
package minigames

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/economy/shop"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/world/farming"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes compartidas de minijuegos multijugador inalámbricos (PBH: include/link.h, src/data/union_room.h).
const (
	MaxRFUPlayers = 5

	// Berry Crush
	BerryCrushMinPlayers = 2
	BerryCrushMaxPlayers = MaxRFUPlayers
	BerryCrushMaxTime    = 10 * 60 * 60 // 36000 frames (10 min a 60 FPS)

	// Dodrio Berry Picking (nota PBH: mínimo 3 jugadores, NO 2)
	DodrioMinPlayers = 3
	DodrioMaxPlayers = MaxRFUPlayers
	DodrioMaxScore   = uint32(999990)
	DodrioMaxBerries = uint16(9999)
	DodrioPrizeScore = uint32(3000)

	// Pokémon Jump
	PokeJumpMinPlayers = 2
	PokeJumpMaxPlayers = MaxRFUPlayers
	PokeJumpMaxScore   = uint32(99990)
	PokeJumpMaxJumps   = uint16(9999)
	PokeJumpPeakOffset = int8(-30)
)

// =========================================================================
// 1. BERRY CRUSH (PBH: src/berry_crush.c, src/berry.c:1626-1695)
// =========================================================================

// BerryCrushRecords modela SaveBlock2.berryCrush (PBH: struct BerryCrush en include/global.h:321-326).
type BerryCrushRecords struct {
	PressingSpeeds    [4]uint16 // Q8.8 mejor velocidad de pulsación para 2, 3, 4, 5 jugadores
	BerryPowderAmount uint32    // saturado en shop.MaxBerryPowder (99999)
}

type berryCrushEntry struct {
	diff   uint8
	powder uint16
}

// Tabla exacta de 68 bayas gBerryCrush_BerryData (PBH: src/berry.c:1626-1695).
var berryCrushBerryTable = [68]berryCrushEntry{
	{50, 20}, {50, 20}, {50, 20}, {50, 20}, {50, 20}, // Cheri..Aspear
	{50, 30}, {50, 30}, {50, 30}, {50, 30}, {50, 30}, // Leppa..Sitrus
	{60, 50}, {60, 50}, {60, 50}, {60, 50}, {60, 50}, // Figy..Iapapa
	{80, 70}, {80, 70}, {80, 70}, {80, 70}, {80, 70}, // Razz..Pinap
	{100, 100}, {100, 100}, {100, 100}, {100, 100}, {100, 100}, // Pomeg..Grepa
	{130, 150}, {130, 150}, {130, 150}, {130, 150}, {130, 150}, // Tamato..Nomel
	{160, 250}, {160, 250}, {160, 250}, {160, 250}, {160, 250}, // Spelon..Belue
	{80, 70},                                         // Chilan
	{100, 100},                                       // Occa
	{60, 30},                                         // Passho
	{50, 30}, {50, 30}, {50, 30}, {50, 30}, {50, 30}, // Wacan..Kebia
	{50, 20},                                                   // Shuca
	{50, 30}, {50, 30}, {50, 30}, {50, 30}, {50, 30}, {50, 30}, // Coba..Haban
	{60, 50},                                                   // Colbur
	{80, 50},                                                   // Babiri
	{60, 50},                                                   // Roseli
	{180, 500}, {180, 500}, {180, 500}, {180, 500}, {180, 500}, // Liechi..Apicot
	{200, 750}, {200, 750}, // Lansat, Starf
	{150, 200},             // Enigma
	{130, 250},             // Micle
	{200, 750},             // Custap
	{130, 250}, {130, 250}, // Jaboca, Rowap
	{160, 500}, {160, 500}, // Kee, Maranga
	{150, 200}, // Enigma (e-Reader)
}

var (
	berryCrushSyncBonus           = [5]uint16{0, 1, 2, 3, 5}
	berryCrushBigSparkleThreshold = [4]uint16{5, 7, 9, 12} // para 2, 3, 4, 5 jugadores
)

// GetBerryCrushData devuelve la dificultad y polvo base para itemID (respaldo índice 0 = Cheri si inválido).
func GetBerryCrushData(itemID constants.Item) farming.BerryCrushData {
	entry := berryCrushBerryTable[0]
	if itemID >= constants.FirstBerryIndex {
		idx := int(itemID - constants.FirstBerryIndex)
		if idx >= 0 && idx < len(berryCrushBerryTable) {
			entry = berryCrushBerryTable[idx]
		}
	}
	return farming.BerryCrushData{Difficulty: entry.diff, Powder: entry.powder}
}

// BerryCrushSyncBonus devuelve el bono por pulsaciones simultáneas (1..5 jugadores) (PBH: sSyncPressBonus).
func BerryCrushSyncBonus(simultaneousPresses int) uint16 {
	if simultaneousPresses < 1 {
		return 0
	}
	if simultaneousPresses > len(berryCrushSyncBonus) {
		simultaneousPresses = len(berryCrushSyncBonus)
	}
	return berryCrushSyncBonus[simultaneousPresses-1]
}

// BerryCrushBigSparkleThreshold devuelve el umbral de chispas grandes cada 30 frames para playerCount ∈ [2..5].
func BerryCrushBigSparkleThreshold(playerCount int) uint16 {
	if playerCount < BerryCrushMinPlayers || playerCount > BerryCrushMaxPlayers {
		return 0
	}
	return berryCrushBigSparkleThreshold[playerCount-BerryCrushMinPlayers]
}

// CanEnterBerryCrush valida que el jugador posea Bote Polvo y al menos una baya en la mochila
// (PBH: cable_club.inc:970, 1069-1075).
func CanEnterBerryCrush(playerBag *bag.Bag, bagCtx bag.BagContext) bool {
	if playerBag == nil {
		return false
	}
	if !playerBag.CheckHasItem(constants.ItemPowderJar, 1, bagCtx) {
		return false
	}
	for it := constants.FirstBerryIndex; it <= constants.LastBerryIndex; it++ {
		if playerBag.CheckHasItem(it, 1, bagCtx) {
			return true
		}
	}
	return false
}

// BerryCrushInput agrupa las métricas acumuladas de una ronda completada de Machacabayas.
type BerryCrushInput struct {
	PlayerCount         int
	Berries             []constants.Item
	TimeFrames          uint32 // frames a 60 FPS (< BerryCrushMaxTime para victoria)
	NumBigSparkles      uint32
	NumBigSparkleChecks uint32
	RawPlayerPresses    []uint16 // pulsaciones crudas por jugador (SIN bono de sincronización)
}

// BerryCrushResult resume el resultado calculado en aritmética Q24.8 exacta de PBH (PBH: Cmd_TabulateResults & SaveResults).
type BerryCrushResult struct {
	TimedOut       bool
	TargetPresses  uint32
	BasePowder     uint32
	Silkiness      uint8 // 50..100
	PowderAwarded  uint32
	TotalRawPress  uint32
	PressingSpeed  uint16 // Q8.8 pulsaciones/segundo
	NewSpeedRecord bool
}

// CalculateBerryCrushResult calcula sedosidad, polvo de baya, velocidad Q8.8 y actualiza récords/polvo/GameStat
// (PBH: Cmd_TabulateResults & SaveResults en src/berry_crush.c:1052-1105, 2999-3101).
func CalculateBerryCrushResult(
	in BerryCrushInput,
	rec *BerryCrushRecords,
	ws *state.WorldState,
) BerryCrushResult {
	if ws != nil {
		ws.IncrementGameStat(constants.GameStatPlayedBerryCrush)
	}
	if in.PlayerCount < BerryCrushMinPlayers || in.PlayerCount > BerryCrushMaxPlayers {
		return BerryCrushResult{TimedOut: true}
	}
	var targetPresses, basePowder uint32
	for i := 0; i < in.PlayerCount && i < len(in.Berries); i++ {
		d := GetBerryCrushData(in.Berries[i])
		targetPresses += uint32(d.Difficulty)
		basePowder += uint32(d.Powder)
	}
	if in.TimeFrames == 0 || in.TimeFrames >= BerryCrushMaxTime {
		return BerryCrushResult{
			TimedOut:      true,
			TargetPresses: targetPresses,
			BasePowder:    basePowder,
		}
	}

	// Silkiness Q24.8: (numBigSparkles * 50 / numBigSparkleChecks) + 50 (rango 50..100).
	t1 := mathutil.Mul32(mathutil.ToQ24_8(int32(in.NumBigSparkles)), mathutil.ToQ24_8(50))
	if in.NumBigSparkleChecks > 0 {
		t1 = mathutil.Div32(t1, mathutil.ToQ24_8(int32(in.NumBigSparkleChecks)))
	} else {
		t1 = 0
	}
	t1 += mathutil.ToQ24_8(50)
	silkInt := mathutil.Q24_8ToInt(t1)
	silkiness := uint8(silkInt & 0x7F)

	// Berry Powder Q24.8: (basePowder * playerCount) * (silkiness / 100).
	ratio := mathutil.Div32(mathutil.ToQ24_8(silkInt), mathutil.ToQ24_8(100))
	powderQ := mathutil.Mul32(mathutil.ToQ24_8(int32(basePowder*uint32(in.PlayerCount))), ratio)
	powderAwarded := uint32(mathutil.Q24_8ToInt(powderQ))

	var totalRaw uint32
	for _, p := range in.RawPlayerPresses {
		totalRaw += uint32(p)
	}

	// PressingSpeed Q8.8: totalRaw / (timeFrames / 60).
	timeSecQ := mathutil.Div32(mathutil.ToQ24_8(int32(in.TimeFrames)), mathutil.ToQ24_8(60))
	var pressingSpeed uint16
	if timeSecQ > 0 {
		pressingSpeed = uint16(mathutil.Div32(mathutil.ToQ24_8(int32(totalRaw)), timeSecQ) & 0xFFFF)
	}

	newRecord := false
	if rec != nil {
		idx := in.PlayerCount - BerryCrushMinPlayers
		if pressingSpeed > rec.PressingSpeeds[idx] {
			rec.PressingSpeeds[idx] = pressingSpeed
			newRecord = true
		}
		shop.GiveBerryPowder(&rec.BerryPowderAmount, powderAwarded)
	}

	return BerryCrushResult{
		TimedOut:       false,
		TargetPresses:  targetPresses,
		BasePowder:     basePowder,
		Silkiness:      silkiness,
		PowderAwarded:  powderAwarded,
		TotalRawPress:  totalRaw,
		PressingSpeed:  pressingSpeed,
		NewSpeedRecord: newRecord,
	}
}

// =========================================================================
// 2. DODRIO BERRY PICKING (PBH: src/dodrio_berry_picking.c)
// =========================================================================

// BerryPickingRecords modela SaveBlock2.berryPick (PBH: struct BerryPickingResults en include/global.h:296-308).
type BerryPickingRecords struct {
	BestScore          uint32
	BerriesPicked      uint16
	BerriesPickedInRow uint16 // solo rastreado en partidas de 5 jugadores
}

// Tabla exacta sPrizeBerryIds[3][10] (PBH: src/dodrio_berry_picking.c:566-604).
var dodrioPrizeBerries = [3][10]constants.Item{
	// 3 jugadores
	{
		constants.ItemRazzBerry, constants.ItemBlukBerry, constants.ItemNanabBerry, constants.ItemWepearBerry, constants.ItemPinapBerry,
		constants.ItemPinapBerry, constants.ItemWepearBerry, constants.ItemNanabBerry, constants.ItemBlukBerry, constants.ItemRazzBerry,
	},
	// 4 jugadores
	{
		constants.ItemPomegBerry, constants.ItemKelpsyBerry, constants.ItemQualotBerry, constants.ItemHondewBerry, constants.ItemGrepaBerry,
		constants.ItemTamatoBerry, constants.ItemCornnBerry, constants.ItemMagostBerry, constants.ItemRabutaBerry, constants.ItemNomelBerry,
	},
	// 5 jugadores
	{
		constants.ItemSpelonBerry, constants.ItemPamtreBerry, constants.ItemWatmelBerry, constants.ItemDurinBerry, constants.ItemBelueBerry,
		constants.ItemBelueBerry, constants.ItemDurinBerry, constants.ItemWatmelBerry, constants.ItemPamtreBerry, constants.ItemSpelonBerry,
	},
}

// IsMonAllowedInDodrioBerryPicking valida que el Pokémon sea Dodrio y no Huevo
// (PBH: IsMonAllowedInDodrioBerryPicking en src/party_menu.c:2197-2202).
func IsMonAllowedInDodrioBerryPicking(species constants.SpeciesID, isEgg bool) bool {
	return !isEgg && species == constants.SpeciesDodrio
}

// IsDodrioInParty comprueba si el equipo contiene al menos un Dodrio no-Huevo (PBH: IsDodrioInParty).
func IsDodrioInParty(party *storage.Party) bool {
	if party == nil {
		return false
	}
	for i := 0; i < int(party.Count) && i < constants.PartySize; i++ {
		b := &party.Mons[i].Box
		if b.HasSpecies && IsMonAllowedInDodrioBerryPicking(b.Species, b.IsEgg) {
			return true
		}
	}
	return false
}

// DodrioPlayerStats contiene los contadores de bayas recogidas/perdidas por un jugador en Dodrio Berry Picking.
type DodrioPlayerStats struct {
	Blue   uint16
	Green  uint16
	Gold   uint16
	Missed uint16
}

// Score calcula la puntuación exacta: Blue*10 + Green*30 + Gold*50 - Missed*50 (piso 0, techo 999990).
func (d DodrioPlayerStats) Score() uint32 {
	pos := uint32(d.Blue)*10 + uint32(d.Green)*30 + uint32(d.Gold)*50
	neg := uint32(d.Missed) * 50
	if pos <= neg {
		return 0
	}
	s := pos - neg
	if s > DodrioMaxScore {
		return DodrioMaxScore
	}
	return s
}

// TotalBerries devuelve Blue + Green + Gold saturado en 9999 (PBH: GetBerriesPicked).
func (d DodrioPlayerStats) TotalBerries() uint16 {
	sum := uint32(d.Blue) + uint32(d.Green) + uint32(d.Gold)
	if sum > uint32(DodrioMaxBerries) {
		return DodrioMaxBerries
	}
	return uint16(sum)
}

// RollDodrioPrizeBerry selecciona la baya premio aleatoria según playerCount ∈ [3..5] (PBH: SetRandomPrize).
func RollDodrioPrizeBerry(playerCount int, r *rng.RNG) constants.Item {
	setIdx := 0
	if playerCount == 4 {
		setIdx = 1
	} else if playerCount >= 5 {
		setIdx = 2
	}
	roll := 0
	if r != nil {
		roll = int(r.Random() % 10)
	}
	return dodrioPrizeBerries[setIdx][roll]
}

// ResolveDodrioBerryPicking evalúa récords y entrega el premio de 1.er puesto (>= 3000 puntos)
// (PBH: TryUpdateRecords & TryGivePrize en src/dodrio_berry_picking.c:2579-2590, 2800-2814).
func ResolveDodrioBerryPicking(
	playerCount int,
	allPlayers []DodrioPlayerStats,
	localIdx int,
	maxTeamStreak5P uint16,
	prizeBerry constants.Item,
	rec *BerryPickingRecords,
	playerBag *bag.Bag,
	bagCtx bag.BagContext,
) (wonPrize bool, awardedItem constants.Item) {
	if playerCount < DodrioMinPlayers || playerCount > DodrioMaxPlayers || localIdx < 0 || localIdx >= len(allPlayers) {
		return false, constants.ItemNone
	}
	var highest uint32
	for _, st := range allPlayers {
		if sc := st.Score(); sc > highest {
			highest = sc
		}
	}
	local := allPlayers[localIdx]
	localScore := local.Score()
	localBerries := local.TotalBerries()

	if rec != nil {
		if localScore > rec.BestScore {
			rec.BestScore = localScore
		}
		if localBerries > rec.BerriesPicked {
			rec.BerriesPicked = localBerries
		}
		if playerCount == MaxRFUPlayers {
			cappedStreak := maxTeamStreak5P
			if cappedStreak > DodrioMaxBerries {
				cappedStreak = DodrioMaxBerries
			}
			if cappedStreak > rec.BerriesPickedInRow {
				rec.BerriesPickedInRow = cappedStreak
			}
		}
	}

	if highest >= DodrioPrizeScore && localScore == highest && prizeBerry != constants.ItemNone {
		if playerBag == nil || playerBag.AddItem(prizeBerry, 1, bagCtx) {
			return true, prizeBerry
		}
	}
	return false, constants.ItemNone
}

// =========================================================================
// 3. POKÉMON JUMP (PBH: src/pokemon_jump.c)
// =========================================================================

// PokemonJumpRecords modela SaveBlock2.pokeJump (PBH: struct PokemonJumpRecords en include/global.h:288-294).
type PokemonJumpRecords struct {
	JumpsInRow       uint16
	ExcellentsInRow  uint16
	GamesWithMaxPlay uint16
	BestJumpScore    uint32
}

var (
	pokeJumpSyncBonuses = [6]uint32{0, 0, 50, 100, 200, 500}

	pokeJumpPrizeItems = [8]constants.Item{
		constants.ItemLeppaBerry,
		constants.ItemLumBerry,
		constants.ItemSitrusBerry,
		constants.ItemFigyBerry,
		constants.ItemWikiBerry,
		constants.ItemMagoBerry,
		constants.ItemAguavBerry,
		constants.ItemIapapaBerry,
	}

	pokeJumpPrizeThresholds = [5]struct {
		MinScore uint32
		Qty      uint16
	}{
		{20000, 5},
		{16000, 4},
		{12000, 3},
		{8000, 2},
		{5000, 1},
	}
)

// IsSpeciesAllowedInPokemonJump consulta pokemonJumpType desde CatalogSnapshot (PBH: IsSpeciesAllowedInPokemonJump).
func IsSpeciesAllowedInPokemonJump(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	if snap == nil || species == constants.SpeciesNone {
		return false
	}
	info, ok := snap.Species[species]
	return ok && info.PokemonJumpType != constants.PkmnJumpTypeNone
}

// IsPokemonJumpSpeciesInParty comprueba si algún Pokémon no-Huevo del equipo es elegible para Salto Pokémon.
func IsPokemonJumpSpeciesInParty(snap *catalog.CatalogSnapshot, party *storage.Party) bool {
	if party == nil {
		return false
	}
	for i := 0; i < int(party.Count) && i < constants.PartySize; i++ {
		b := &party.Mons[i].Box
		if b.HasSpecies && !b.IsEgg && IsSpeciesAllowedInPokemonJump(snap, b.Species) {
			return true
		}
	}
	return false
}

// PokeJumpSyncBonus devuelve el bono por jugadores simultáneos en pico (-30) (PBH: sScoreBonuses[6]).
func PokeJumpSyncBonus(playersAtPeak int) uint32 {
	if playersAtPeak < 0 {
		return 0
	}
	if playersAtPeak >= len(pokeJumpSyncBonuses) {
		playersAtPeak = len(pokeJumpSyncBonuses) - 1
	}
	return pokeJumpSyncBonuses[playersAtPeak]
}

// PokeJumpSwingPoints suma 10 puntos base + bono de sincronización y satura en PokeJumpMaxScore (99990).
func PokeJumpSwingPoints(currentScore uint32, playersAtPeak int) uint32 {
	next := currentScore + 10 + PokeJumpSyncBonus(playersAtPeak)
	if next > PokeJumpMaxScore {
		return PokeJumpMaxScore
	}
	return next
}

// CalculatePokemonJumpPrize determina cantidad [0..5] y baya premio según la puntuación (PBH: src/pokemon_jump.c:2103-2175).
func CalculatePokemonJumpPrize(score uint32, r *rng.RNG) (constants.Item, uint16) {
	var qty uint16
	for _, th := range pokeJumpPrizeThresholds {
		if score >= th.MinScore {
			qty = th.Qty
			break
		}
	}
	if qty == 0 {
		return constants.ItemNone, 0
	}
	idx := 0
	if r != nil {
		idx = int(r.Random() % uint16(len(pokeJumpPrizeItems)))
	}
	return pokeJumpPrizeItems[idx], qty
}

// IncrementPokemonJumpMaxPlayerGames incrementa GamesWithMaxPlay (techo 9999) al iniciar sesión de 5 jugadores
// (PBH: IncrementGamesWithMaxPlayers en src/pokemon_jump.c:434-443).
func IncrementPokemonJumpMaxPlayerGames(rec *PokemonJumpRecords, playerCount int) {
	if rec != nil && playerCount == MaxRFUPlayers && rec.GamesWithMaxPlay < PokeJumpMaxJumps {
		rec.GamesWithMaxPlay++
	}
}

// ResolvePokemonJump actualiza los récords persistentes y entrega hasta qty unidades limitadas por espacio en mochila
// (PBH: TryUpdateRecords & GetQuantityLimitedByBag en src/pokemon_jump.c:2169-2175, 3917-3954).
func ResolvePokemonJump(
	score uint32,
	jumpsInRow uint16,
	excellentsInRow uint16,
	r *rng.RNG,
	rec *PokemonJumpRecords,
	playerBag *bag.Bag,
	bagCtx bag.BagContext,
) (newRecord bool, prizeItem constants.Item, awardedQty uint16) {
	if score > PokeJumpMaxScore {
		score = PokeJumpMaxScore
	}
	if jumpsInRow > PokeJumpMaxJumps {
		jumpsInRow = PokeJumpMaxJumps
	}
	if excellentsInRow > PokeJumpMaxJumps {
		excellentsInRow = PokeJumpMaxJumps
	}
	if rec != nil {
		if score > rec.BestJumpScore {
			rec.BestJumpScore = score
			newRecord = true
		}
		if jumpsInRow > rec.JumpsInRow {
			rec.JumpsInRow = jumpsInRow
			newRecord = true
		}
		if excellentsInRow > rec.ExcellentsInRow {
			rec.ExcellentsInRow = excellentsInRow
			newRecord = true
		}
	}

	item, qty := CalculatePokemonJumpPrize(score, r)
	if item == constants.ItemNone || qty == 0 {
		return newRecord, constants.ItemNone, 0
	}
	if playerBag == nil {
		return newRecord, item, qty
	}
	// GetQuantityLimitedByBag: reduce qty hasta que quepa en la mochila.
	for qty > 0 && !playerBag.CheckHasSpace(item, qty, bagCtx) {
		qty--
	}
	if qty > 0 && playerBag.AddItem(item, qty, bagCtx) {
		return newRecord, item, qty
	}
	return newRecord, item, 0
}
