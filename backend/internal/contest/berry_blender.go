// PBH Ref: include/berry_blender.h, src/berry_blender.c ([mixto-grafico])
// Motor puro de servidor de la Licuabayas: selección de bayas de 1-3 NPCs (incluyendo
// Maestro Bayas), simulación de aciertos Best/Good/Miss y RPM, cálculo exacto de sabores
// con cancelación cíclica y penalización por negativos/duplicados, determinación de color
// (PBLOCK_CLR_*), suavidad (feel), Pokécubo negro aleatorio y actualización de récords.
// Nota de portado: se descarta el bucle gráfico GBA a 60fps (flechas, partículas, sprites).
// Correcciones PBH aplicadas (#ifdef BUGFIX / #ifdef UBFIX en src/berry_blender.c):
//   - Task_HandleOpponent1 (L1841): no sobreescribir Best por Good a velocidad < 500.
//   - UpdateOpponentScores (L2115): indexar [player][score] y no [score][player].
//   - Blender_AddTextPrinter (L3824): default seguro (el texto gráfico GBA se descarta).
//
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

const (
	BlenderMaxPlayers     = 4
	BlenderNumNPCBerrySet = 5
	BlenderMaxArrowPos    = 0x10000
	BlenderMinArrowSpeed  = 128
	BlenderMaxProgressBar = 1000
)

// BlenderHitKind clasifica un toque de botón en la Licuabayas (Best / Good / Miss).
type BlenderHitKind uint8

const (
	BlenderHitNone BlenderHitKind = 0
	BlenderHitBest BlenderHitKind = 1
	BlenderHitGood BlenderHitKind = 2
	BlenderHitMiss BlenderHitKind = 3
)

// BlenderBerry representa una baya introducida en la Licuabayas (PBH: struct BlenderBerry).
type BlenderBerry struct {
	ItemID  constants.Item
	Name    string
	Flavors [constants.FlavorCount + 1]uint8 // 0..4 sabores + 5 smoothness (feel)
}

// BlenderScoreCounts registra el total de Best / Good / Miss de un participante.
type BlenderScoreCounts struct {
	Best uint16
	Good uint16
	Miss uint16
}

// BerryBlendResult resume el resultado de una sesión de Licuabayas.
type BerryBlendResult struct {
	NumPlayers     uint8
	Berries        [BlenderMaxPlayers]BlenderBerry
	Scores         [BlenderMaxPlayers]BlenderScoreCounts
	Places         [BlenderMaxPlayers]uint8
	MaxRPM         uint32 // centésimas de RPM (ej. 12345 = 123.45 RPM)
	Produced       Pokeblock
	NewSpeedRecord bool
	AddedToCase    bool
}

// Sets exactos de bayas de NPCs (PBH: sOpponentBerrySets en src/berry_blender.c:840-855).
// Valores almacenados como berryID - 1 (0 = Cheri, 1 = Chesto, 2 = Pecha, 3 = Rawst, 4 = Aspear).
var opponentBerrySets = [BlenderNumNPCBerrySet * 2][3]uint8{
	{4, 3, 2}, // jugador eligió Cheri
	{0, 4, 3}, // jugador eligió Chesto
	{1, 0, 4}, // jugador eligió Pecha
	{2, 1, 0}, // jugador eligió Rawst
	{3, 2, 1}, // jugador eligió Aspear

	{0, 2, 3}, // % 5 == 0 (Leppa, Figy, ...)
	{1, 3, 4}, // % 5 == 1 (Oran, Wiki, ...)
	{2, 4, 0}, // % 5 == 2 (Persim, Mago, ...)
	{3, 0, 1}, // % 5 == 3 (Lum, Aguav, ...)
	{4, 1, 2}, // % 5 == 4 (Sitrus, Iapapa, ...)
}

// Bayas del Maestro Bayas (Spelon, Pamtre, Watmel, Durin, Belue -> berryID - 1; PBH: sBerryMasterBerries).
var berryMasterBerries = [5]uint8{
	constants.ItemToBerry(constants.ItemSpelonBerry) - 1,
	constants.ItemToBerry(constants.ItemPamtreBerry) - 1,
	constants.ItemToBerry(constants.ItemWatmelBerry) - 1,
	constants.ItemToBerry(constants.ItemDurinBerry) - 1,
	constants.ItemToBerry(constants.ItemBelueBerry) - 1,
}

var blenderNumPlayersToSpeedDivisor = [5]int32{1, 1, 2, 3, 4}

// Combinaciones aleatorias de 3 sabores (nivel 2) para Pokécubos negros (PBH: sBlackPokeblockFlavorFlags).
var blackPokeblockFlavorFlags = [10]uint8{
	(1 << constants.FlavorSour) | (1 << constants.FlavorBitter) | (1 << constants.FlavorSweet),
	(1 << constants.FlavorSour) | (1 << constants.FlavorSweet) | (1 << constants.FlavorDry),
	(1 << constants.FlavorSour) | (1 << constants.FlavorDry) | (1 << constants.FlavorSpicy),
	(1 << constants.FlavorSour) | (1 << constants.FlavorBitter) | (1 << constants.FlavorDry),
	(1 << constants.FlavorSour) | (1 << constants.FlavorBitter) | (1 << constants.FlavorSpicy),
	(1 << constants.FlavorBitter) | (1 << constants.FlavorSweet) | (1 << constants.FlavorDry),
	(1 << constants.FlavorBitter) | (1 << constants.FlavorSweet) | (1 << constants.FlavorSpicy),
	(1 << constants.FlavorBitter) | (1 << constants.FlavorDry) | (1 << constants.FlavorSpicy),
	(1 << constants.FlavorSweet) | (1 << constants.FlavorDry) | (1 << constants.FlavorSpicy),
	(1 << constants.FlavorSour) | (1 << constants.FlavorSweet) | (1 << constants.FlavorSpicy),
}

// ConvertItemToBlenderBerry traduce un Item de baya a BlenderBerry usando CatalogSnapshot.Berries
// (PBH: ConvertItemToBlenderBerry en src/berry_blender.c:1191-1202).
func ConvertItemToBlenderBerry(snap *catalog.CatalogSnapshot, itemID constants.Item) BlenderBerry {
	b := BlenderBerry{ItemID: itemID}
	berryID := constants.ItemToBerry(itemID)
	var info model.BerryInfo
	if snap != nil {
		info = snap.Berries[berryID]
	}
	b.Name = info.Name
	b.Flavors[constants.FlavorSpicy] = info.Spicy
	b.Flavors[constants.FlavorDry] = info.Dry
	b.Flavors[constants.FlavorSweet] = info.Sweet
	b.Flavors[constants.FlavorBitter] = info.Bitter
	b.Flavors[constants.FlavorSour] = info.Sour
	b.Flavors[constants.FlavorCount] = info.Smoothness
	return b
}

// ChooseBlenderOpponentBerries determina las bayas de los 1-3 NPCs según la baya del jugador y si está el Maestro Bayas
// (PBH: src/berry_blender.c:1525-1560).
func ChooseBlenderOpponentBerries(
	snap *catalog.CatalogSnapshot,
	playerBerry BlenderBerry,
	numPlayers uint8,
	blendMasterPresent bool,
) [BlenderMaxPlayers]BlenderBerry {
	var out [BlenderMaxPlayers]BlenderBerry
	out[0] = playerBerry
	if numPlayers < 2 {
		return out
	}
	if numPlayers > BlenderMaxPlayers {
		numPlayers = BlenderMaxPlayers
	}

	var setID int
	if playerBerry.ItemID == constants.ItemEnigmaBerryEReader {
		for i := 0; i < int(constants.FlavorCount); i++ {
			if playerBerry.Flavors[setID] > playerBerry.Flavors[i] {
				setID = i
			}
		}
		setID += BlenderNumNPCBerrySet
	} else {
		berryIdx := int(constants.ItemToBerry(playerBerry.ItemID)) - 1
		if berryIdx < 0 {
			berryIdx = 0
		}
		setID = berryIdx
		if setID >= BlenderNumNPCBerrySet {
			setID = (setID % BlenderNumNPCBerrySet) + BlenderNumNPCBerrySet
		}
	}

	spelonID := int(constants.ItemToBerry(constants.ItemSpelonBerry))
	playerBerryID := int(constants.ItemToBerry(playerBerry.ItemID))
	for i := uint8(0); i < numPlayers-1; i++ {
		oppBerryZeroIdx := opponentBerrySets[setID][i]
		if blendMasterPresent && numPlayers == 2 {
			bmIdx := setID % len(berryMasterBerries)
			oppBerryZeroIdx = berryMasterBerries[bmIdx]
			diff := uint16(playerBerryID - spelonID)
			if int(diff) < len(berryMasterBerries) && oppBerryZeroIdx >= uint8(len(berryMasterBerries)) {
				oppBerryZeroIdx -= uint8(len(berryMasterBerries))
			}
		}
		oppItem := constants.FirstBerryIndex + constants.Item(oppBerryZeroIdx)
		out[i+1] = ConvertItemToBlenderBerry(snap, oppItem)
	}
	return out
}

// ArrowSpeedToRPM convierte la velocidad interna de la flecha a centésimas de RPM
// (PBH: ArrowSpeedToRPM en src/berry_blender.c:3345-3348).
func ArrowSpeedToRPM(speed uint16) uint32 {
	return (60 * 60 * 100 * uint32(speed)) / BlenderMaxArrowPos
}

// DecideOpponentBlenderHit evalúa la tirada de acierto de un NPC (1..3 o Maestro Bayas)
// (PBH: Task_HandleOpponent1/2/3 y Task_HandleBerryMaster en src/berry_blender.c:1822-1988,
// aplicando BUGFIX L1841 en Opponent 1 para no sobreescribir Best por Good a baja velocidad).
func DecideOpponentBlenderHit(r *rng.RNG, opponentSlot uint8, speed uint16, isBlendMaster bool) BlenderHitKind {
	if isBlendMaster && opponentSlot == 1 {
		return BlenderHitBest
	}
	var rnd uint8
	if r != nil {
		rnd = uint8(r.Random() / 655)
	}
	switch opponentSlot {
	case 1:
		// BUGFIX PBH (src/berry_blender.c:1841): conservar Best cuando speed < 500 y rnd > 75.
		if speed < 500 {
			if rnd > 75 {
				return BlenderHitBest
			}
			return BlenderHitGood
		}
		if speed < 1500 {
			if rnd > 80 {
				return BlenderHitBest
			}
			if uint8(rnd-21) < 60 {
				return BlenderHitGood
			}
			if rnd < 10 {
				return BlenderHitMiss
			}
			return BlenderHitNone
		}
		if rnd > 90 {
			return BlenderHitBest
		}
		if uint8(rnd-71) < 20 {
			return BlenderHitGood
		}
		if rnd < 30 {
			return BlenderHitMiss
		}
		return BlenderHitNone

	case 2:
		if speed < 500 {
			if rnd > 66 {
				return BlenderHitBest
			}
			return BlenderHitGood
		}
		if rnd > 65 {
			return BlenderHitBest
		}
		if rnd > 40 {
			return BlenderHitGood
		}
		if rnd < 10 {
			return BlenderHitMiss
		}
		return BlenderHitNone

	default: // opponentSlot == 3
		if speed < 500 {
			if rnd > 88 {
				return BlenderHitBest
			}
			return BlenderHitGood
		}
		if rnd > 60 {
			return BlenderHitBest
		}
		if rnd > 55 {
			return BlenderHitGood
		}
		if rnd < 5 {
			return BlenderHitMiss
		}
		return BlenderHitNone
	}
}

// ApplyBlenderHit actualiza la velocidad de la Licuabayas y la barra de progreso tras un toque
// (PBH: UpdateSpeedFromHit + UpdateOpponentScores en src/berry_blender.c:2019-2125, con BUGFIX L2115).
func ApplyBlenderHit(speed *int32, progress *int32, numPlayers uint8, hit BlenderHitKind, scores *BlenderScoreCounts) {
	if numPlayers < 2 {
		numPlayers = 2
	}
	if numPlayers > BlenderMaxPlayers {
		numPlayers = BlenderMaxPlayers
	}
	div := blenderNumPlayersToSpeedDivisor[numPlayers]
	switch hit {
	case BlenderHitBest:
		if *speed < 1500 {
			*speed += 384 / div
		} else {
			*speed += 128 / div
		}
		*progress += *speed / 55
		if *progress > BlenderMaxProgressBar {
			*progress = BlenderMaxProgressBar
		}
		if scores != nil {
			scores.Best++
		}
	case BlenderHitGood:
		if *speed < 1500 {
			*speed += 256 / div
		}
		*progress += *speed / 70
		if scores != nil {
			scores.Good++
		}
	case BlenderHitMiss:
		*speed -= 256 / div
		if *speed < BlenderMinArrowSpeed {
			*speed = BlenderMinArrowSpeed
		}
		if scores != nil && scores.Miss < 999 {
			scores.Miss++
		}
	}
}

// CalculatePokeblock calcula exactamente el Pokécubo resultante de mezclar numPlayers bayas a maxRPM
// (PBH: CalculatePokeblock + CalculatePokeblockColor en src/berry_blender.c:2243-2455).
func CalculatePokeblock(r *rng.RNG, berries []BlenderBerry, maxRPM uint32) Pokeblock {
	numPlayers := len(berries)
	if numPlayers == 0 {
		return Pokeblock{}
	}
	if numPlayers > BlenderMaxPlayers {
		numPlayers = BlenderMaxPlayers
	}

	var flavors [constants.FlavorCount + 1]int32
	for i := 0; i < numPlayers; i++ {
		for j := 0; j < int(constants.FlavorCount)+1; j++ {
			flavors[j] += int32(berries[i].Flavors[j])
		}
	}

	// Cancelación cíclica exacta PBH (el orden importa):
	// Spicy -= Dry, Dry -= Sweet, Sweet -= Bitter, Bitter -= Sour, Sour -= original Spicy.
	origSpicy := flavors[constants.FlavorSpicy]
	flavors[constants.FlavorSpicy] -= flavors[constants.FlavorDry]
	flavors[constants.FlavorDry] -= flavors[constants.FlavorSweet]
	flavors[constants.FlavorSweet] -= flavors[constants.FlavorBitter]
	flavors[constants.FlavorBitter] -= flavors[constants.FlavorSour]
	flavors[constants.FlavorSour] -= origSpicy

	var numNegatives int32
	for i := 0; i < int(constants.FlavorCount); i++ {
		if flavors[i] < 0 {
			flavors[i] = 0
			numNegatives++
		}
	}

	for i := 0; i < int(constants.FlavorCount); i++ {
		if flavors[i] > 0 {
			if flavors[i] < numNegatives {
				flavors[i] = 0
			} else {
				flavors[i] -= numNegatives
			}
		}
	}

	// Factor RPM con redondeo exacto PBH.
	rpmMult := int32(maxRPM/333) + 100
	for i := 0; i < int(constants.FlavorCount); i++ {
		val := (flavors[i] * rpmMult) / 10
		rem := val % 10
		val /= 10
		if rem > 4 {
			val++
		}
		flavors[i] = val
	}

	color := calculatePokeblockColor(berries[:numPlayers], flavors, uint8(numNegatives))
	feel := (flavors[constants.FlavorCount] / int32(numPlayers)) - int32(numPlayers)
	if feel < 0 {
		feel = 0
	}
	flavors[constants.FlavorCount] = feel

	if color == PokeblockColorBlack {
		idx := 0
		if r != nil {
			idx = int(r.Random()) % len(blackPokeblockFlavorFlags)
		}
		mask := blackPokeblockFlavorFlags[idx]
		for i := 0; i < int(constants.FlavorCount); i++ {
			if (mask & (1 << i)) != 0 {
				flavors[i] = 2
			} else {
				flavors[i] = 0
			}
		}
	}

	clamp255 := func(v int32) uint8 {
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v)
	}

	return Pokeblock{
		Color:  color,
		Spicy:  clamp255(flavors[constants.FlavorSpicy]),
		Dry:    clamp255(flavors[constants.FlavorDry]),
		Sweet:  clamp255(flavors[constants.FlavorSweet]),
		Bitter: clamp255(flavors[constants.FlavorBitter]),
		Sour:   clamp255(flavors[constants.FlavorSour]),
		Feel:   clamp255(flavors[constants.FlavorCount]),
	}
}

func calculatePokeblockColor(berries []BlenderBerry, flavors [constants.FlavorCount + 1]int32, negativeFlavors uint8) PokeblockColor {
	zeroCount := 0
	for i := 0; i < int(constants.FlavorCount); i++ {
		if flavors[i] == 0 {
			zeroCount++
		}
	}
	if zeroCount == int(constants.FlavorCount) || negativeFlavors > 3 {
		return PokeblockColorBlack
	}

	for i := 0; i < len(berries); i++ {
		for j := i + 1; j < len(berries); j++ {
			if berries[i].ItemID == berries[j].ItemID &&
				(berries[i].ItemID != constants.ItemEnigmaBerryEReader || berries[i].Flavors == berries[j].Flavors) {
				return PokeblockColorBlack
			}
		}
	}

	present := make([]constants.Flavor, 0, constants.FlavorCount)
	for i := constants.Flavor(0); i < constants.FlavorCount; i++ {
		if flavors[i] > 0 {
			present = append(present, i)
		}
	}

	switch len(present) {
	case 4, 5:
		return PokeblockColorWhite
	case 3:
		return PokeblockColorGray
	}

	for i := 0; i < int(constants.FlavorCount); i++ {
		if flavors[i] > 50 {
			return PokeblockColorGold
		}
	}

	if len(present) == 1 {
		switch present[0] {
		case constants.FlavorSpicy:
			return PokeblockColorRed
		case constants.FlavorDry:
			return PokeblockColorBlue
		case constants.FlavorSweet:
			return PokeblockColorPink
		case constants.FlavorBitter:
			return PokeblockColorGreen
		case constants.FlavorSour:
			return PokeblockColorYellow
		}
	}

	if len(present) == 2 {
		primary := present[0]
		if flavors[present[1]] > flavors[present[0]] {
			primary = present[1]
		}
		switch primary {
		case constants.FlavorSpicy:
			return PokeblockColorPurple
		case constants.FlavorDry:
			return PokeblockColorIndigo
		case constants.FlavorSweet:
			return PokeblockColorBrown
		case constants.FlavorBitter:
			return PokeblockColorLiteBlue
		case constants.FlavorSour:
			return PokeblockColorOlive
		}
	}

	return PokeblockColorNone
}

// SortBlenderScores ordena las posiciones de los participantes según la fórmula PBH
// (1_000_000*Best + 1_000*Good + (1000 - Miss); PBH: SortScores en src/berry_blender.c:3588-3614).
func SortBlenderScores(scores [BlenderMaxPlayers]BlenderScoreCounts, numPlayers uint8) [BlenderMaxPlayers]uint8 {
	var places [BlenderMaxPlayers]uint8
	var pts [BlenderMaxPlayers]uint32
	if numPlayers > BlenderMaxPlayers {
		numPlayers = BlenderMaxPlayers
	}
	for i := uint8(0); i < numPlayers; i++ {
		places[i] = i
		pts[i] = 1000000*uint32(scores[i].Best) + 1000*uint32(scores[i].Good) + (1000 - uint32(scores[i].Miss))
	}
	for i := uint8(0); i < numPlayers; i++ {
		for j := uint8(0); j < numPlayers; j++ {
			if pts[places[i]] > pts[places[j]] {
				places[i], places[j] = places[j], places[i]
			}
		}
	}
	return places
}

// BlendWithNPCs ejecuta una sesión completa autoritativa de Licuabayas local contra 1-3 NPCs,
// actualiza estadísticas, récord de RPM, consume la baya de la mochila y añade el Pokécubo a la caja.
func (m *ContestManager) BlendWithNPCs(playerBerryItem constants.Item, numOpponents uint8, playerHits []BlenderHitKind) BerryBlendResult {
	var res BerryBlendResult
	if m == nil || m.State == nil {
		return res
	}
	if numOpponents < 1 {
		numOpponents = 1
	}
	if numOpponents > 3 {
		numOpponents = 3
	}
	numPlayers := numOpponents + 1
	res.NumPlayers = numPlayers

	blendMaster := false
	if ws := m.ws(); ws != nil {
		blendMaster = !ws.FlagGet(constants.FlagHideLilycoveContestHallBlendMaster)
	}
	playerBerry := ConvertItemToBlenderBerry(m.snapshot(), playerBerryItem)
	res.Berries = ChooseBlenderOpponentBerries(m.snapshot(), playerBerry, numPlayers, blendMaster)

	speed := int32(BlenderMinArrowSpeed)
	progress := int32(0)
	maxRPM := ArrowSpeedToRPM(uint16(speed))

	r := m.mainRNG()
	turn := 0
	for progress < BlenderMaxProgressBar && turn < 200 {
		pHit := BlenderHitGood
		if turn < len(playerHits) {
			pHit = playerHits[turn]
		}
		ApplyBlenderHit(&speed, &progress, numPlayers, pHit, &res.Scores[0])
		if rpm := ArrowSpeedToRPM(uint16(speed)); rpm > maxRPM {
			maxRPM = rpm
		}
		for opp := uint8(1); opp < numPlayers && progress < BlenderMaxProgressBar; opp++ {
			hit := DecideOpponentBlenderHit(r, opp, uint16(speed), blendMaster && numOpponents == 1)
			ApplyBlenderHit(&speed, &progress, numPlayers, hit, &res.Scores[opp])
			if rpm := ArrowSpeedToRPM(uint16(speed)); rpm > maxRPM {
				maxRPM = rpm
			}
		}
		turn++
	}

	res.MaxRPM = maxRPM
	res.Places = SortBlenderScores(res.Scores, numPlayers)
	res.Produced = CalculatePokeblock(r, res.Berries[:numPlayers], maxRPM)

	if recIdx := int(numPlayers) - 2; recIdx >= 0 && recIdx < len(m.State.BerryBlenderRecords) {
		if m.State.BerryBlenderRecords[recIdx] < maxRPM {
			m.State.BerryBlenderRecords[recIdx] = maxRPM
			res.NewSpeedRecord = true
		}
	}

	if m.Session != nil && m.Session.Bag != nil {
		m.Session.Bag.RemoveItem(playerBerryItem, 1, m.Session.BagCtx)
	}
	res.AddedToCase = m.AddPokeblock(res.Produced)
	if ws := m.ws(); ws != nil {
		ws.IncrementGameStat(constants.GameStatPokeblocks)
	}
	return res
}
