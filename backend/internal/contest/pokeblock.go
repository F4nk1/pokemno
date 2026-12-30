// PBH Ref: include/pokeblock.h, src/pokeblock.c
// Gestión de la Caja de Pokécubos (40 ranuras), tabla de afinidad de sabores por naturaleza
// (25 naturalezas x 5 sabores), consulta de nivel/suavidad/sabor dominante y nombres.
// Nota de portado: se descartan el menú visual GBA, sprites y scrolling de src/pokeblock.c.
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// PokeblockColor identifica el color de un Pokécubo (PBH: PBLOCK_CLR_* en include/pokeblock.h:7-23).
type PokeblockColor uint8

const (
	PokeblockColorNone     PokeblockColor = 0
	PokeblockColorRed      PokeblockColor = 1
	PokeblockColorBlue     PokeblockColor = 2
	PokeblockColorPink     PokeblockColor = 3
	PokeblockColorGreen    PokeblockColor = 4
	PokeblockColorYellow   PokeblockColor = 5
	PokeblockColorPurple   PokeblockColor = 6
	PokeblockColorIndigo   PokeblockColor = 7
	PokeblockColorBrown    PokeblockColor = 8
	PokeblockColorLiteBlue PokeblockColor = 9
	PokeblockColorOlive    PokeblockColor = 10
	PokeblockColorGray     PokeblockColor = 11
	PokeblockColorBlack    PokeblockColor = 12
	PokeblockColorWhite    PokeblockColor = 13
	PokeblockColorGold     PokeblockColor = 14
)

// PokeblockField identifica un campo consultable en GetPokeblockData (PBH: PBLOCK_* en include/pokeblock.h:25-34).
type PokeblockField uint8

const (
	PokeblockFieldColor  PokeblockField = 0
	PokeblockFieldSpicy  PokeblockField = 1
	PokeblockFieldDry    PokeblockField = 2
	PokeblockFieldSweet  PokeblockField = 3
	PokeblockFieldBitter PokeblockField = 4
	PokeblockFieldSour   PokeblockField = 5
	PokeblockFieldFeel   PokeblockField = 6
)

// PokeblockMaxFeel es el tope de suavidad (feel) mostrado en GBA (PBH: POKEBLOCK_MAX_FEEL = 99).
const PokeblockMaxFeel uint8 = 99

// Pokeblock modela una entrada de la Caja de Pokécubos (PBH: struct Pokeblock en include/global.h).
type Pokeblock struct {
	Color  PokeblockColor
	Spicy  uint8
	Dry    uint8
	Sweet  uint8
	Bitter uint8
	Sour   uint8
	Feel   uint8
}

// ToWorldData convierte un Pokeblock al DTO desacoplado de world/state (Safari Zone).
func (p Pokeblock) ToWorldData() wstate.PokeblockData {
	return wstate.PokeblockData{
		Color:  uint8(p.Color),
		Spicy:  p.Spicy,
		Dry:    p.Dry,
		Sweet:  p.Sweet,
		Bitter: p.Bitter,
		Sour:   p.Sour,
		Feel:   p.Feel,
	}
}

// PokeblockFromWorldData construye un Pokeblock desde wstate.PokeblockData.
func PokeblockFromWorldData(d wstate.PokeblockData) Pokeblock {
	return Pokeblock{
		Color:  PokeblockColor(d.Color),
		Spicy:  d.Spicy,
		Dry:    d.Dry,
		Sweet:  d.Sweet,
		Bitter: d.Bitter,
		Sour:   d.Sour,
		Feel:   d.Feel,
	}
}

// Tabla exacta de afinidad de sabores por naturaleza (25 naturalezas x 5 sabores: Spicy, Dry, Sweet, Bitter, Sour)
// (PBH: gPokeblockFlavorCompatibilityTable en src/pokeblock.c:141-169).
var pokeblockFlavorCompatibilityTable = [constants.NumNatures][constants.FlavorCount]int8{
	constants.NatureHardy:   {0, 0, 0, 0, 0},
	constants.NatureLonely:  {1, 0, 0, 0, -1},
	constants.NatureBrave:   {1, 0, -1, 0, 0},
	constants.NatureAdamant: {1, -1, 0, 0, 0},
	constants.NatureNaughty: {1, 0, 0, -1, 0},
	constants.NatureBold:    {-1, 0, 0, 0, 1},
	constants.NatureDocile:  {0, 0, 0, 0, 0},
	constants.NatureRelaxed: {0, 0, -1, 0, 1},
	constants.NatureImpish:  {0, -1, 0, 0, 1},
	constants.NatureLax:     {0, 0, 0, -1, 1},
	constants.NatureTimid:   {-1, 0, 1, 0, 0},
	constants.NatureHasty:   {0, 0, 1, 0, -1},
	constants.NatureSerious: {0, 0, 0, 0, 0},
	constants.NatureJolly:   {0, -1, 1, 0, 0},
	constants.NatureNaive:   {0, 0, 1, -1, 0},
	constants.NatureModest:  {-1, 1, 0, 0, 0},
	constants.NatureMild:    {0, 1, 0, 0, -1},
	constants.NatureQuiet:   {0, 1, -1, 0, 0},
	constants.NatureBashful: {0, 0, 0, 0, 0},
	constants.NatureRash:    {0, 1, 0, -1, 0},
	constants.NatureCalm:    {-1, 0, 0, 1, 0},
	constants.NatureGentle:  {0, 0, 0, 1, -1},
	constants.NatureSassy:   {0, 0, -1, 1, 0},
	constants.NatureCareful: {0, -1, 0, 1, 0},
	constants.NatureQuirky:  {0, 0, 0, 0, 0},
}

var pokeblockNames = [PokeblockColorGold + 1]string{
	PokeblockColorNone:     "",
	PokeblockColorRed:      "Pokécubo rojo",
	PokeblockColorBlue:     "Pokécubo azul",
	PokeblockColorPink:     "Pokécubo rosa",
	PokeblockColorGreen:    "Pokécubo verde",
	PokeblockColorYellow:   "Pokécubo amarillo",
	PokeblockColorPurple:   "Pokécubo morado",
	PokeblockColorIndigo:   "Pokécubo añil",
	PokeblockColorBrown:    "Pokécubo marrón",
	PokeblockColorLiteBlue: "Pokécubo celeste",
	PokeblockColorOlive:    "Pokécubo oliva",
	PokeblockColorGray:     "Pokécubo gris",
	PokeblockColorBlack:    "Pokécubo negro",
	PokeblockColorWhite:    "Pokécubo blanco",
	PokeblockColorGold:     "Pokécubo dorado",
}

var favoritePokeblocksTable = [constants.FlavorCount]Pokeblock{
	constants.FlavorSpicy:  {Color: PokeblockColorRed, Spicy: 20, Feel: 20},
	constants.FlavorDry:    {Color: PokeblockColorBlue, Dry: 20, Feel: 20},
	constants.FlavorSweet:  {Color: PokeblockColorPink, Sweet: 20, Feel: 20},
	constants.FlavorBitter: {Color: PokeblockColorGreen, Bitter: 20, Feel: 20},
	constants.FlavorSour:   {Color: PokeblockColorYellow, Sour: 20, Feel: 20},
}

// ClearPokeblocks vacía las 40 ranuras de la Caja de Pokécubos (PBH: ClearPokeblocks en src/pokeblock.c:1316-1322).
func (m *ContestManager) ClearPokeblocks() {
	if m == nil || m.State == nil {
		return
	}
	for i := range m.State.Pokeblocks {
		m.State.Pokeblocks[i] = Pokeblock{}
	}
}

// GetFirstFreePokeblockSlot devuelve el índice de la primera ranura vacía o -1 si está llena
// (PBH: GetFirstFreePokeblockSlot en src/pokeblock.c:1348-1359).
func (m *ContestManager) GetFirstFreePokeblockSlot() int8 {
	if m == nil || m.State == nil {
		return -1
	}
	for i := 0; i < constants.PokeblocksCount; i++ {
		if m.State.Pokeblocks[i].Color == PokeblockColorNone {
			return int8(i)
		}
	}
	return -1
}

// AddPokeblock añade un Pokécubo en la primera ranura libre (PBH: AddPokeblock en src/pokeblock.c:1361-1374).
func (m *ContestManager) AddPokeblock(p Pokeblock) bool {
	slot := m.GetFirstFreePokeblockSlot()
	if slot < 0 {
		return false
	}
	m.State.Pokeblocks[slot] = p
	return true
}

// TryClearPokeblock elimina el Pokécubo en slot si existe (PBH: TryClearPokeblock en src/pokeblock.c:1376-1387).
func (m *ContestManager) TryClearPokeblock(slot uint8) bool {
	if m == nil || m.State == nil || int(slot) >= constants.PokeblocksCount {
		return false
	}
	if m.State.Pokeblocks[slot].Color == PokeblockColorNone {
		return false
	}
	m.State.Pokeblocks[slot] = Pokeblock{}
	return true
}

// CompactPokeblocks compacta las ranuras no vacías hacia el inicio preservando orden.
func (m *ContestManager) CompactPokeblocks() {
	if m == nil || m.State == nil {
		return
	}
	var dst [constants.PokeblocksCount]Pokeblock
	w := 0
	for i := 0; i < constants.PokeblocksCount; i++ {
		if m.State.Pokeblocks[i].Color != PokeblockColorNone {
			dst[w] = m.State.Pokeblocks[i]
			w++
		}
	}
	m.State.Pokeblocks = dst
}

// GetPokeblockData devuelve el valor del campo solicitado (PBH: GetPokeblockData en src/pokeblock.c:1389-1407).
func GetPokeblockData(p *Pokeblock, field PokeblockField) int16 {
	if p == nil {
		return 0
	}
	switch field {
	case PokeblockFieldColor:
		return int16(p.Color)
	case PokeblockFieldSpicy:
		return int16(p.Spicy)
	case PokeblockFieldDry:
		return int16(p.Dry)
	case PokeblockFieldSweet:
		return int16(p.Sweet)
	case PokeblockFieldBitter:
		return int16(p.Bitter)
	case PokeblockFieldSour:
		return int16(p.Sour)
	case PokeblockFieldFeel:
		return int16(p.Feel)
	default:
		return 0
	}
}

// GetHighestPokeblocksFlavorLevel devuelve el nivel más alto entre los 5 sabores
// (PBH: GetHighestPokeblocksFlavorLevel en src/pokeblock.c:1324-1337).
// Nota: PBH en C usa `for (i = PBLOCK_SPICY; i < FLAVOR_COUNT; i++)` con `PBLOCK_SPICY + i`
// pero `PBLOCK_SPICY == 1`, por lo que en realidad recorre índices 2, 3, 4, 5 (Dry, Sweet, Bitter, Sour)
// tras inicializar `maxFlavor = Spicy`; es exactamente el máximo de los 5 sabores.
func GetHighestPokeblocksFlavorLevel(p *Pokeblock) uint8 {
	if p == nil {
		return 0
	}
	maxVal := p.Spicy
	for _, v := range [4]uint8{p.Dry, p.Sweet, p.Bitter, p.Sour} {
		if v > maxVal {
			maxVal = v
		}
	}
	return maxVal
}

// GetPokeblocksFeel devuelve la suavidad (feel) acotada a POKEBLOCK_MAX_FEEL (99)
// (PBH: GetPokeblocksFeel en src/pokeblock.c:1339-1346).
func GetPokeblocksFeel(p *Pokeblock) uint8 {
	if p == nil {
		return 0
	}
	if p.Feel > PokeblockMaxFeel {
		return PokeblockMaxFeel
	}
	return p.Feel
}

// PokeblockGetGain calcula la ganancia neta de afinidad para una naturaleza dada
// (PBH: PokeblockGetGain en src/pokeblock.c:1409-1422).
func PokeblockGetGain(nature constants.Nature, p *Pokeblock) int16 {
	if p == nil || nature >= constants.NumNatures {
		return 0
	}
	flavors := [constants.FlavorCount]uint8{p.Spicy, p.Dry, p.Sweet, p.Bitter, p.Sour}
	var total int16
	for f := constants.Flavor(0); f < constants.FlavorCount; f++ {
		if flavors[f] > 0 {
			total += int16(flavors[f]) * int16(pokeblockFlavorCompatibilityTable[nature][f])
		}
	}
	return total
}

// PokeblockName devuelve el nombre localizado del Pokécubo según su color (PBH: PokeblockCopyName).
func PokeblockName(p *Pokeblock) string {
	if p == nil || int(p.Color) >= len(pokeblockNames) {
		return ""
	}
	return pokeblockNames[p.Color]
}

// MonFavoritePokeblockName devuelve el nombre del Pokécubo favorito de nature y true si tiene preferencia
// (PBH: CopyMonFavoritePokeblockName en src/pokeblock.c:1430-1444).
func MonFavoritePokeblockName(nature constants.Nature) (string, bool) {
	for i := constants.Flavor(0); i < constants.FlavorCount; i++ {
		if PokeblockGetGain(nature, &favoritePokeblocksTable[i]) > 0 {
			return pokeblockNames[PokeblockColor(i+1)], true
		}
	}
	return "", false
}

// GetPokeblocksFlavor devuelve el sabor predominante del Pokécubo (PBH: GetPokeblocksFlavor en src/pokeblock.c:1446-1458).
func GetPokeblocksFlavor(p *Pokeblock) constants.Flavor {
	if p == nil {
		return constants.FlavorSpicy
	}
	best := constants.FlavorSpicy
	bestVal := GetPokeblockData(p, PokeblockFieldSpicy)
	for f := constants.Flavor(1); f < constants.FlavorCount; f++ {
		val := GetPokeblockData(p, PokeblockField(f+1))
		if bestVal < val {
			best = f
			bestVal = val
		}
	}
	return best
}
