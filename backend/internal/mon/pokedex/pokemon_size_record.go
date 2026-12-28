// PBH Ref: include/pokemon_size_record.h, src/pokemon_size_record.c
package pokedex

import (
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// Constantes de récords de tamaño de src/pokemon_size_record.c.
const (
	DefaultMaxSize         uint16 = 0x8000 // era 0x8100 en Rubí/Zafiro
	DefaultMaxSizeMagikarp uint16 = 0
)

// SizeCompareResult representa el resultado de comparar el tamaño de un Pokémon (PBH: enum en pokemon_size_record.c).
type SizeCompareResult uint8

const (
	SizeCompareNone SizeCompareResult = iota
	SizeCompareIncorrectSpecies
	SizeCompareSmaller
	SizeCompareLarger
)

// BigMonSizeEntry define un tramo de la curva de distribución de tamaño de Pokémon (PBH: sBigMonSizeTable).
type BigMonSizeEntry struct {
	BaseSize uint16 // unk0
	Scale    uint8  // unk2
	MinHash  uint16 // unk4 (en C los valores negativos se almacenan como u16 módulo 65536)
}

var bigMonSizeTable = [16]BigMonSizeEntry{
	{290, 1, 0},
	{300, 1, 10},
	{400, 2, 110},
	{500, 4, 310},
	{600, 20, 710},
	{700, 50, 2710},
	{800, 100, 7710},
	{900, 150, 17710},
	{1000, 150, 32710},
	{1100, 100, 47710}, // (u16)-17826
	{1200, 50, 57710},  // (u16)-7826
	{1300, 20, 62710},  // (u16)-2826
	{1400, 5, 64710},   // (u16)-826
	{1500, 2, 65210},   // (u16)-326
	{1600, 1, 65410},   // (u16)-126
	{1700, 1, 65510},   // (u16)-26
}

// BigMonSizeTable devuelve una copia de solo lectura de los 16 tramos de sBigMonSizeTable en src/pokemon_size_record.c.
func BigMonSizeTable() [16]BigMonSizeEntry {
	return bigMonSizeTable
}

// GetBoxMonSizeHash calcula el hash de tamaño de 16 bits a partir de personalidad e IVs (PBH: GetBoxMonSizeHash).
func GetBoxMonSizeHash(pkmn *entity.BoxPokemon) uint16 {
	if pkmn == nil {
		return 0
	}
	personality := uint16(pkmn.Personality)
	hpIV := uint16(pkmn.IVs[constants.StatHP] & 0xF)
	attackIV := uint16(pkmn.IVs[constants.StatAtk] & 0xF)
	defenseIV := uint16(pkmn.IVs[constants.StatDef] & 0xF)
	speedIV := uint16(pkmn.IVs[constants.StatSpeed] & 0xF)
	spAtkIV := uint16(pkmn.IVs[constants.StatSpAtk] & 0xF)
	spDefIV := uint16(pkmn.IVs[constants.StatSpDef] & 0xF)

	hibyte := uint32(((attackIV ^ defenseIV) * hpIV) ^ (personality & 0xFF))
	lobyte := uint32(((spAtkIV ^ spDefIV) * speedIV) ^ (personality >> 8))
	return uint16((hibyte << 8) + lobyte)
}

// TranslateBigMonSizeTableIndex encuentra el índice de tramo correspondiente al hash (PBH: TranslateBigMonSizeTableIndex).
func TranslateBigMonSizeTableIndex(sizeHash uint16) uint8 {
	for i := uint8(1); i < 15; i++ {
		if sizeHash < bigMonSizeTable[i].MinHash {
			return i - 1
		}
	}
	return 15
}

// GetMonSize calcula el tamaño escalado de un Pokémon en base a la altura base de la especie y su hash (PBH: GetMonSize).
func GetMonSize(snap *catalog.CatalogSnapshot, species constants.SpeciesID, sizeHash uint16) uint32 {
	var height uint64
	if snap != nil {
		height = uint64(snap.Species[entity.SanitizeSpeciesID(snap, species)].Height)
	}
	idx := TranslateBigMonSizeTableIndex(sizeHash)
	entry := bigMonSizeTable[idx]
	unk0 := uint64(entry.BaseSize)
	unk2 := uint64(entry.Scale)
	unk4 := uint64(entry.MinHash)
	unk0 += (uint64(sizeHash) - unk4) / unk2
	return uint32(height * unk0 / 10)
}

// FormatMonSizeRecord formatea el tamaño (size / 100) eliminando espacios iniciales (PBH: FormatMonSizeRecord).
func FormatMonSizeRecord(size uint32, cfg config.GeneralConfig) string {
	s := ConvertMonHeightToString(size/100, cfg)
	return strings.TrimLeftFunc(s, func(r rune) bool {
		return r < '0' || r > '9'
	})
}

// CompareMonSize compara boxMon con *sizeRecord y actualiza *sizeRecord si el nuevo tamaño es estrictamente mayor
// (PBH: CompareMonSize). Devuelve (resultado, tamañoFormateado).
func CompareMonSize(
	snap *catalog.CatalogSnapshot,
	species constants.SpeciesID,
	boxMon *entity.BoxPokemon,
	sizeRecord *uint16,
	cfg config.GeneralConfig,
) (SizeCompareResult, string) {
	if boxMon == nil || sizeRecord == nil {
		return SizeCompareNone, ""
	}
	if boxMon.IsEggOrBadEgg() || boxMon.EffectiveSpecies() != species {
		return SizeCompareIncorrectSpecies, ""
	}

	sizeParams := GetBoxMonSizeHash(boxMon)
	newSize := GetMonSize(snap, species, sizeParams)
	oldSize := GetMonSize(snap, species, *sizeRecord)
	formatted := FormatMonSizeRecord(newSize, cfg)

	if newSize <= oldSize {
		return SizeCompareSmaller, formatted
	}
	*sizeRecord = sizeParams
	return SizeCompareLarger, formatted
}

// SizeRecordInfo describe el titular actual y tamaño formateado de un récord de especie (PBH: GetMonSizeRecordInfo).
type SizeRecordInfo struct {
	SpeciesName string
	HolderName  string
	SizeText    string
}

// GetMonSizeRecordInfo devuelve los metadatos del récord actual de species (PBH: GetMonSizeRecordInfo).
func GetMonSizeRecordInfo(
	snap *catalog.CatalogSnapshot,
	species constants.SpeciesID,
	sizeRecord uint16,
	playerName string,
	defaultHolderName string, // PBH: gText_Marco
	cfg config.GeneralConfig,
) SizeRecordInfo {
	size := GetMonSize(snap, species, sizeRecord)
	info := SizeRecordInfo{
		SpeciesName: entity.GetSpeciesName(snap, species),
		SizeText:    FormatMonSizeRecord(size, cfg),
	}
	if species == constants.SpeciesMagikarp {
		return info
	}
	if sizeRecord == DefaultMaxSize {
		info.HolderName = defaultHolderName
	} else {
		info.HolderName = playerName
	}
	return info
}

// InitSeedotSizeRecord inicializa VAR_SEEDOT_SIZE_RECORD a DefaultMaxSize (PBH: InitSeedotSizeRecord).
func InitSeedotSizeRecord(varSet func(constants.VarID, uint16)) {
	if varSet != nil {
		varSet(constants.VarSeedotSizeRecord, DefaultMaxSize)
	}
}

// GetSeedotSizeRecordInfo devuelve los metadatos del récord actual de Seedot (PBH: GetSeedotSizeRecordInfo).
func GetSeedotSizeRecordInfo(
	snap *catalog.CatalogSnapshot,
	sizeRecord uint16,
	playerName string,
	defaultHolderName string,
	cfg config.GeneralConfig,
) SizeRecordInfo {
	return GetMonSizeRecordInfo(snap, constants.SpeciesSeedot, sizeRecord, playerName, defaultHolderName, cfg)
}

// CompareSeedotSize compara un Pokémon contra el récord de Seedot y lo actualiza si es mayor (PBH: CompareSeedotSize).
func CompareSeedotSize(
	snap *catalog.CatalogSnapshot,
	boxMon *entity.BoxPokemon,
	sizeRecord *uint16,
	cfg config.GeneralConfig,
) (SizeCompareResult, string) {
	return CompareMonSize(snap, constants.SpeciesSeedot, boxMon, sizeRecord, cfg)
}

// InitLotadSizeRecord inicializa VAR_LOTAD_SIZE_RECORD a DefaultMaxSize (PBH: InitLotadSizeRecord).
func InitLotadSizeRecord(varSet func(constants.VarID, uint16)) {
	if varSet != nil {
		varSet(constants.VarLotadSizeRecord, DefaultMaxSize)
	}
}

// GetLotadSizeRecordInfo devuelve los metadatos del récord actual de Lotad (PBH: GetLotadSizeRecordInfo).
func GetLotadSizeRecordInfo(
	snap *catalog.CatalogSnapshot,
	sizeRecord uint16,
	playerName string,
	defaultHolderName string,
	cfg config.GeneralConfig,
) SizeRecordInfo {
	return GetMonSizeRecordInfo(snap, constants.SpeciesLotad, sizeRecord, playerName, defaultHolderName, cfg)
}

// CompareLotadSize compara un Pokémon contra el récord de Lotad y lo actualiza si es mayor (PBH: CompareLotadSize).
func CompareLotadSize(
	snap *catalog.CatalogSnapshot,
	boxMon *entity.BoxPokemon,
	sizeRecord *uint16,
	cfg config.GeneralConfig,
) (SizeCompareResult, string) {
	return CompareMonSize(snap, constants.SpeciesLotad, boxMon, sizeRecord, cfg)
}

// GiveGiftRibbonToParty otorga una de las 7 cintas de evento (Marine..World) a todos los Pokémon no-huevo del equipo
// y registra ribbonID en giftRibbons[index] (PBH: GiveGiftRibbonToParty en src/pokemon_size_record.c).
func GiveGiftRibbonToParty(
	party []entity.Pokemon,
	giftRibbons *[constants.GiftRibbonsCount]uint8,
	index uint8,
	ribbonID uint8,
	flagSet func(constants.FlagID),
) bool {
	if int(index) >= constants.GiftRibbonsCount || ribbonID > constants.MaxGiftRibbon {
		return false
	}
	if giftRibbons != nil {
		giftRibbons[index] = ribbonID
	}
	// En PBH sGiftRibbonsMonDataIds tiene 7 entradas (Marine..World).
	if index >= 7 {
		return false
	}

	gotRibbon := false
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		mon := &party[i]
		if mon.Box.EffectiveSpecies() == constants.SpeciesNone || mon.Box.IsEgg {
			continue
		}
		switch index {
		case 0:
			mon.Box.MarineRibbon = true
		case 1:
			mon.Box.LandRibbon = true
		case 2:
			mon.Box.SkyRibbon = true
		case 3:
			mon.Box.CountryRibbon = true
		case 4:
			mon.Box.NationalRibbon = true
		case 5:
			mon.Box.EarthRibbon = true
		case 6:
			mon.Box.WorldRibbon = true
		}
		gotRibbon = true
	}

	if gotRibbon && flagSet != nil {
		flagSet(constants.FlagSysRibbonGet)
	}
	return gotRibbon
}
