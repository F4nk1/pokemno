// PBH Ref: include/pokedex.h, src/pokedex.c, src/pokemon.c (HandleSetPokedexFlag, HandleSetPokedexFlagFromMon),
// src/data/pokemon/pokedex_orders.h (via CatalogSnapshot.PokedexOrder*)
// Nota de portado ([mixto-grafico]): las pantallas de interfaz, sprites de huellas/entradas y callbacks
// de GBA pertenecen al cliente y se descartan; aquí se porta todo el estado autoritativo de Pokédex
// (bitsets visto/capturado, conteos, completitud, listas ordenadas y formato de medidas).
package pokedex

import (
	"fmt"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// NumDexFlagBytes es el tamaño en bytes de los bitsets Seen y Caught de Pokédex
// (PBH: include/global.h:142 NUM_DEX_FLAG_BYTES = ROUND_BITS_TO_BYTES(POKEMON_SLOTS_NUMBER)).
const NumDexFlagBytes = (int(constants.PokemonSlotsNumber) + 7) / 8

// DexOrder identifica los 6 criterios de ordenación de la lista de Pokédex (PBH: enum en src/pokedex.c:77-85).
type DexOrder uint8

const (
	OrderNumerical DexOrder = iota
	OrderAlphabetical
	OrderHeaviest
	OrderLightest
	OrderTallest
	OrderSmallest
)

// PokedexListEntry representa una entrada autoritativa de la lista de Pokédex (PBH: struct PokedexListItem).
type PokedexListEntry struct {
	DexNum constants.NationalDexOrder
	Seen   bool
	Owned  bool
}

// State almacena el progreso autoritativo de la Pokédex de un jugador
// (PBH: struct Pokedex en SaveBlock2 + dexCaught/dexSeen en SaveBlock1).
type State struct {
	Mode                constants.DexMode
	Order               uint8
	NationalModeEnabled bool
	NationalDexEnabled  bool
	UnownPersonality    uint32
	SpindaPersonality   uint32
	Seen                [NumDexFlagBytes]uint8
	Caught              [NumDexFlagBytes]uint8
}

// Reset reinicia completamente el estado y bitsets de la Pokédex (PBH: ResetPokedex).
func (s *State) Reset() {
	if s == nil {
		return
	}
	*s = State{
		Mode: constants.DexModeHoenn,
	}
}

// GetSetFlag consulta o activa la bandera visto/capturado de una entrada Nacional (PBH: GetSetPokedexFlag).
func (s *State) GetSetFlag(nationalDexNo constants.NationalDexOrder, action constants.DexFlagAction) bool {
	if s == nil || nationalDexNo == constants.NationalDexNone || nationalDexNo > constants.NationalDexCount {
		return false
	}

	idx := uint32(nationalDexNo - 1)
	byteIdx := idx / 8
	mask := uint8(1 << (idx % 8))

	switch action {
	case constants.FlagGetSeen:
		return (s.Seen[byteIdx] & mask) != 0
	case constants.FlagGetCaught:
		return (s.Caught[byteIdx] & mask) != 0
	case constants.FlagSetSeen:
		s.Seen[byteIdx] |= mask
		return false
	case constants.FlagSetCaught:
		s.Caught[byteIdx] |= mask
		return false
	default:
		return false
	}
}

// HandleSetFlag registra visto/capturado y guarda la personalidad del primer Unown o Spinda visto/capturado
// (PBH: HandleSetPokedexFlag en src/pokemon.c).
func (s *State) HandleSetFlag(snap *catalog.CatalogSnapshot, nationalNum constants.NationalDexOrder, action constants.DexFlagAction, personality uint32) {
	if s == nil || nationalNum == constants.NationalDexNone {
		return
	}
	getAction := constants.FlagGetCaught
	if action == constants.FlagSetSeen {
		getAction = constants.FlagGetSeen
	}
	if !s.GetSetFlag(nationalNum, getAction) {
		s.GetSetFlag(nationalNum, action)
		sp := entity.NationalPokedexNumToSpecies(snap, nationalNum)
		if sp == constants.SpeciesUnown {
			s.UnownPersonality = personality
		}
		if sp == constants.SpeciesSpinda {
			s.SpindaPersonality = personality
		}
	}
}

// HandleSetFlagFromMon registra el estado visto/capturado de un Pokémon en la Pokédex (PBH: HandleSetPokedexFlagFromMon).
func (s *State) HandleSetFlagFromMon(snap *catalog.CatalogSnapshot, mon *entity.Pokemon, action constants.DexFlagAction) {
	if s == nil || mon == nil {
		return
	}
	natNum := entity.SpeciesToNationalPokedexNum(snap, mon.Box.EffectiveSpecies())
	s.HandleSetFlag(snap, natNum, action, mon.Box.Personality)
}

// GetNationalCount cuenta cuántos Pokémon de la Pokédex Nacional están vistos o capturados (PBH: GetNationalPokedexCount).
func (s *State) GetNationalCount(action constants.DexFlagAction) uint16 {
	if s == nil {
		return 0
	}
	var count uint16
	for i := constants.NationalDexOrder(1); i <= constants.NationalDexCount; i++ {
		if action == constants.FlagGetSeen || action == constants.FlagGetCaught {
			if s.GetSetFlag(i, action) {
				count++
			}
		}
	}
	return count
}

// GetHoennCount cuenta cuántos Pokémon de la Pokédex de Hoenn están vistos o capturados (PBH: GetHoennPokedexCount).
func (s *State) GetHoennCount(action constants.DexFlagAction) uint16 {
	if s == nil {
		return 0
	}
	var count uint16
	for i := constants.HoennDexOrder(1); uint16(i) < constants.HoennDexCount; i++ {
		if action == constants.FlagGetSeen || action == constants.FlagGetCaught {
			if s.GetSetFlag(entity.HoennToNationalOrder(i), action) {
				count++
			}
		}
	}
	return count
}

// GetKantoCount cuenta cuántos Pokémon de la Pokédex de Kanto están vistos o capturados (PBH: GetKantoPokedexCount).
// Nota: usa KantoToNationalOrder para contemplar evoluciones cruzadas incluidas en KantoDexOrder.
func (s *State) GetKantoCount(action constants.DexFlagAction) uint16 {
	if s == nil {
		return 0
	}
	var count uint16
	for i := constants.KantoDexOrder(1); uint16(i) < constants.KantoDexCount; i++ {
		if action == constants.FlagGetSeen || action == constants.FlagGetCaught {
			if s.GetSetFlag(entity.KantoToNationalOrder(i), action) {
				count++
			}
		}
	}
	return count
}

// GetRegionalCount devuelve el conteo de la Pokédex regional activa (Hoenn o Kanto si isFRLG; PBH: GetRegionalPokedexCount).
func (s *State) GetRegionalCount(action constants.DexFlagAction, isFRLG bool) uint16 {
	if isFRLG {
		return s.GetKantoCount(action)
	}
	return s.GetHoennCount(action)
}

func isMythicalExcluded(snap *catalog.CatalogSnapshot, natDex constants.NationalDexOrder) bool {
	if snap == nil {
		return false
	}
	sp := entity.NationalPokedexNumToSpecies(snap, natDex)
	if sp == constants.SpeciesNone {
		sp = constants.SpeciesID(natDex)
	}
	info := snap.Species[sp]
	return info.IsMythical && !info.DexForceRequired
}

// HasAllHoennMons comprueba si todos los Pokémon obligatorios de Hoenn están capturados (PBH: HasAllHoennMons).
func (s *State) HasAllHoennMons(snap *catalog.CatalogSnapshot) bool {
	if s == nil {
		return false
	}
	for i := constants.HoennDexOrder(1); uint16(i) < constants.HoennDexCount; i++ {
		natDex := entity.HoennToNationalOrder(i)
		if !isMythicalExcluded(snap, natDex) && !s.GetSetFlag(natDex, constants.FlagGetCaught) {
			return false
		}
	}
	return true
}

// HasAllKantoMons comprueba si todos los Pokémon obligatorios de Kanto están capturados (PBH: HasAllKantoMons).
func (s *State) HasAllKantoMons(snap *catalog.CatalogSnapshot) bool {
	if s == nil {
		return false
	}
	for i := constants.KantoDexOrder(1); uint16(i) < constants.KantoDexCount; i++ {
		natDex := entity.KantoToNationalOrder(i)
		if !isMythicalExcluded(snap, natDex) && !s.GetSetFlag(natDex, constants.FlagGetCaught) {
			return false
		}
	}
	return true
}

// HasAllRegionalMons comprueba si la Pokédex regional está completa (PBH: HasAllRegionalMons).
func (s *State) HasAllRegionalMons(snap *catalog.CatalogSnapshot, isFRLG bool) bool {
	if isFRLG {
		return s.HasAllKantoMons(snap)
	}
	return s.HasAllHoennMons(snap)
}

// HasAllMons comprueba si todos los Pokémon obligatorios de la Pokédex Nacional están capturados (PBH: HasAllMons).
func (s *State) HasAllMons(snap *catalog.CatalogSnapshot) bool {
	if s == nil {
		return false
	}
	for i := constants.NationalDexOrder(1); i <= constants.NationalDexCount; i++ {
		if !isMythicalExcluded(snap, i) && !s.GetSetFlag(i, constants.FlagGetCaught) {
			return false
		}
	}
	return true
}

// GetPokedexMonPersonality devuelve la personalidad usada para mostrar una especie en la Pokédex:
// Unown y Spinda devuelven la personalidad del primer ejemplar visto; el resto devuelve 0xFF
// (PBH: GetPokedexMonPersonality en src/pokedex.c:4807-4820).
func (s *State) GetPokedexMonPersonality(species constants.SpeciesID) uint32 {
	if s != nil {
		if species == constants.SpeciesUnown {
			return s.UnownPersonality
		}
		if species == constants.SpeciesSpinda {
			return s.SpindaPersonality
		}
	}
	return 0xFF
}

// CreatePokedexList construye la lista ordenada de entradas visibles de la Pokédex según dexMode y order
// usando las tablas de orden rescatadas en snap (PBH: CreatePokedexList en src/pokedex.c:2174-2305).
func (s *State) CreatePokedexList(
	snap *catalog.CatalogSnapshot,
	dexMode constants.DexMode,
	order DexOrder,
	isFRLG bool,
) []PokedexListEntry {
	if s == nil {
		return nil
	}

	isRegional := true
	dexCount := int(constants.HoennDexCount)
	if isFRLG {
		dexCount = int(constants.KantoDexCount)
	}
	if dexMode == constants.DexModeNational && s.NationalDexEnabled {
		isRegional = false
		dexCount = int(constants.NationalDexCount)
	}

	regionalToNat := func(idx int) constants.NationalDexOrder {
		if isFRLG {
			return entity.KantoToNationalOrder(constants.KantoDexOrder(idx))
		}
		return entity.HoennToNationalOrder(constants.HoennDexOrder(idx))
	}
	natToRegional := func(nat constants.NationalDexOrder) uint16 {
		if isFRLG {
			return uint16(entity.NationalToKantoOrder(nat))
		}
		return uint16(entity.NationalToHoennOrder(nat))
	}

	switch order {
	case OrderNumerical:
		if isRegional {
			entries := make([]PokedexListEntry, dexCount)
			listCount := 0
			for i := 0; i < dexCount; i++ {
				dexNum := regionalToNat(i + 1)
				seen := s.GetSetFlag(dexNum, constants.FlagGetSeen)
				owned := s.GetSetFlag(dexNum, constants.FlagGetCaught)
				entries[i] = PokedexListEntry{DexNum: dexNum, Seen: seen, Owned: owned}
				if seen {
					listCount = i + 1
				}
			}
			return entries[:listCount]
		}
		entries := make([]PokedexListEntry, 0, dexCount)
		listCount := 0
		started := false
		for i := 0; i < dexCount; i++ {
			dexNum := constants.NationalDexOrder(i + 1)
			seen := s.GetSetFlag(dexNum, constants.FlagGetSeen)
			if seen {
				started = true
			}
			if started {
				owned := s.GetSetFlag(dexNum, constants.FlagGetCaught)
				entries = append(entries, PokedexListEntry{DexNum: dexNum, Seen: seen, Owned: owned})
				if seen {
					listCount = len(entries)
				}
			}
		}
		return entries[:listCount]

	case OrderAlphabetical:
		if snap == nil {
			return nil
		}
		entries := make([]PokedexListEntry, 0)
		for _, dexNum := range snap.PokedexOrderAlphabetical {
			if dexNum <= constants.NationalDexCount && (!isRegional || natToRegional(dexNum) != 0) && s.GetSetFlag(dexNum, constants.FlagGetSeen) {
				entries = append(entries, PokedexListEntry{
					DexNum: dexNum,
					Seen:   true,
					Owned:  s.GetSetFlag(dexNum, constants.FlagGetCaught),
				})
			}
		}
		return entries

	case OrderHeaviest:
		if snap == nil {
			return nil
		}
		entries := make([]PokedexListEntry, 0)
		for i := len(snap.PokedexOrderWeight) - 1; i >= 0; i-- {
			dexNum := snap.PokedexOrderWeight[i]
			if dexNum <= constants.NationalDexCount && (!isRegional || natToRegional(dexNum) != 0) && s.GetSetFlag(dexNum, constants.FlagGetCaught) {
				entries = append(entries, PokedexListEntry{DexNum: dexNum, Seen: true, Owned: true})
			}
		}
		return entries

	case OrderLightest:
		if snap == nil {
			return nil
		}
		entries := make([]PokedexListEntry, 0)
		for _, dexNum := range snap.PokedexOrderWeight {
			if dexNum <= constants.NationalDexCount && (!isRegional || natToRegional(dexNum) != 0) && s.GetSetFlag(dexNum, constants.FlagGetCaught) {
				entries = append(entries, PokedexListEntry{DexNum: dexNum, Seen: true, Owned: true})
			}
		}
		return entries

	case OrderTallest:
		if snap == nil {
			return nil
		}
		entries := make([]PokedexListEntry, 0)
		for i := len(snap.PokedexOrderHeight) - 1; i >= 0; i-- {
			dexNum := snap.PokedexOrderHeight[i]
			if dexNum <= constants.NationalDexCount && (!isRegional || natToRegional(dexNum) != 0) && s.GetSetFlag(dexNum, constants.FlagGetCaught) {
				entries = append(entries, PokedexListEntry{DexNum: dexNum, Seen: true, Owned: true})
			}
		}
		return entries

	case OrderSmallest:
		if snap == nil {
			return nil
		}
		entries := make([]PokedexListEntry, 0)
		for _, dexNum := range snap.PokedexOrderHeight {
			if dexNum <= constants.NationalDexCount && (!isRegional || natToRegional(dexNum) != 0) && s.GetSetFlag(dexNum, constants.FlagGetCaught) {
				entries = append(entries, PokedexListEntry{DexNum: dexNum, Seen: true, Owned: true})
			}
		}
		return entries

	default:
		return nil
	}
}

// --- Formato de altura y peso (PBH: ConvertMonHeightToString / ConvertMonWeightToString) ---

func decimalSep(cfg config.GeneralConfig) rune {
	if cfg.DecimalSeparator == 0 {
		return ','
	}
	return cfg.DecimalSeparator
}

func formatMetricMeasurement(num uint32, sep rune, unit string) string {
	var b strings.Builder
	outputted := false

	thousands := num / 1000
	if thousands == 0 {
		b.WriteByte(' ')
	} else {
		b.WriteByte(byte('0' + thousands))
		outputted = true
	}

	hundreds := (num % 1000) / 100
	if hundreds == 0 && !outputted {
		b.WriteByte(' ')
	} else {
		b.WriteByte(byte('0' + hundreds))
	}

	tens := ((num % 1000) % 100) / 10
	ones := ((num % 1000) % 100) % 10
	b.WriteByte(byte('0' + tens))
	b.WriteRune(sep)
	b.WriteByte(byte('0' + ones))
	b.WriteByte(' ')
	b.WriteString(unit)
	return b.String()
}

// ConvertMonHeightToImperialString convierte altura en decímetros a formato pies/pulgadas (PBH: ConvertMonHeightToImperialString).
func ConvertMonHeightToImperialString(height uint32) string {
	// PBH: inches = (height * 10000) / CM_PER_INCH_FACTOR (254)
	inches := (height * 10000) / uint32(constants.CmPerInchFactor)
	if inches%10 >= 5 {
		inches += 10
	}
	feet := inches / uint32(constants.InchesInFootFactor)
	inches = (inches - (feet * uint32(constants.InchesInFootFactor))) / 10
	return fmt.Sprintf("%d'%02d\"", feet, inches)
}

// ConvertMonHeightToMetricString convierte altura en decímetros a metros (PBH: ConvertMonHeightToMetricString).
func ConvertMonHeightToMetricString(height uint32, cfg config.GeneralConfig) string {
	return formatMetricMeasurement(height, decimalSep(cfg), "m.")
}

// ConvertMonHeightToString formatea la altura según GeneralConfig.Units (PBH: ConvertMonHeightToString).
func ConvertMonHeightToString(height uint32, cfg config.GeneralConfig) string {
	if cfg.Units == config.UnitsImperial {
		return ConvertMonHeightToImperialString(height)
	}
	return ConvertMonHeightToMetricString(height, cfg)
}

// ConvertMonWeightToImperialString convierte peso en hectogramos a libras (PBH: ConvertMonWeightToImperialString).
func ConvertMonWeightToImperialString(weight uint32, cfg config.GeneralConfig) string {
	lbs := (weight * 100000) / uint32(constants.DecagramsInPound)
	if lbs%10 >= 5 {
		lbs += 10
	}

	var b strings.Builder
	output := false
	for _, div := range []uint32{100000, 10000, 1000} {
		digit := lbs / div
		lbs %= div
		if digit == 0 && !output {
			b.WriteByte(' ')
		} else {
			output = true
			b.WriteByte(byte('0' + digit))
		}
	}
	b.WriteByte(byte('0' + (lbs / 100)))
	lbs %= 100
	b.WriteRune(decimalSep(cfg))
	b.WriteByte(byte('0' + (lbs / 10)))
	b.WriteString(" lbs.")
	return b.String()
}

// ConvertMonWeightToMetricString convierte peso en hectogramos a kilogramos (PBH: ConvertMonWeightToMetricString).
func ConvertMonWeightToMetricString(weight uint32, cfg config.GeneralConfig) string {
	return formatMetricMeasurement(weight, decimalSep(cfg), "kg.")
}

// ConvertMonWeightToString formatea el peso según GeneralConfig.Units (PBH: ConvertMonWeightToString).
func ConvertMonWeightToString(weight uint32, cfg config.GeneralConfig) string {
	if cfg.Units == config.UnitsImperial {
		return ConvertMonWeightToImperialString(weight, cfg)
	}
	return ConvertMonWeightToMetricString(weight, cfg)
}

func replaceFirstDecimalSeparator(original string, sep rune) string {
	return strings.Replace(original, ".", string(sep), 1)
}

// GetUnknownMonHeightString devuelve la cadena de altura desconocida aplicando el separador decimal configurado
// (PBH: GetUnknownMonHeightString en src/pokedex.c:4272-4278 + src/strings.c:48-49).
func GetUnknownMonHeightString(cfg config.GeneralConfig) string {
	if cfg.Units == config.UnitsImperial {
		return replaceFirstDecimalSeparator("???,? m", decimalSep(cfg))
	}
	return replaceFirstDecimalSeparator("???.? m", decimalSep(cfg))
}

// GetUnknownMonWeightString devuelve la cadena de peso desconocido aplicando el separador decimal configurado
// (PBH: GetUnknownMonWeightString en src/pokedex.c:4280-4286 + src/strings.c:50-51).
func GetUnknownMonWeightString(cfg config.GeneralConfig) string {
	if cfg.Units == config.UnitsImperial {
		return replaceFirstDecimalSeparator("???,? kg", decimalSep(cfg))
	}
	return replaceFirstDecimalSeparator("???.? kg.", decimalSep(cfg))
}
