// PBH Ref: include/pokemon.h, src/pokemon.c, src/pokeblock.c (gPokeblockFlavorCompatibilityTable),
// src/data/pokemon/trainer_class_lookups.h (gFacilityClassToTrainerClass)
package entity

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
)

// Constantes de entidad Pokémon de include/pokemon.h y src/pokemon.c.
const (
	NumUnownForms     uint8  = 28
	RandomUnownLetter uint8  = 0
	FormSpeciesEnd    uint16 = 0xFFFF
)

// FriendshipEvoThreshold devuelve el umbral de amistad para evolución según P_FRIENDSHIP_EVO_THRESHOLD
// (PBH: src/pokemon.c FRIENDSHIP_EVO_THRESHOLD).
func FriendshipEvoThreshold(cfg config.PokemonConfig) uint8 {
	if cfg.FriendshipEvoThreshold >= constants.Gen8 {
		return 160
	}
	return 220
}

var (
	ppUpGetMask   = [constants.MaxMonMoves]uint8{3, 3 << 2, 3 << 4, 3 << 6}
	ppUpClearMask = [constants.MaxMonMoves]uint8{^uint8(3), ^uint8(3 << 2), ^uint8(3 << 4), ^uint8(3 << 6)}
	ppUpAddValues = [constants.MaxMonMoves]uint8{1, 1 << 2, 1 << 4, 1 << 6}
)

// PPUpGetMask devuelve una copia de las máscaras de lectura de PP Bonus por slot (PBH: gPPUpGetMask).
func PPUpGetMask() [constants.MaxMonMoves]uint8 { return ppUpGetMask }

// PPUpClearMask devuelve una copia de las máscaras de borrado de PP Bonus por slot (PBH: gPPUpClearMask).
func PPUpClearMask() [constants.MaxMonMoves]uint8 { return ppUpClearMask }

// PPUpAddValues devuelve una copia de los incrementos de PP Bonus por slot (PBH: gPPUpAddValues).
func PPUpAddValues() [constants.MaxMonMoves]uint8 { return ppUpAddValues }

var statStageRatios = [constants.MaxStatStage + 1][2]uint8{
	{10, 40}, // -6, MinStatStage
	{10, 35}, // -5
	{10, 30}, // -4
	{10, 25}, // -3
	{10, 20}, // -2
	{10, 15}, // -1
	{10, 10}, //  0, DefaultStatStage
	{15, 10}, // +1
	{20, 10}, // +2
	{25, 10}, // +3
	{30, 10}, // +4
	{35, 10}, // +5
	{40, 10}, // +6, MaxStatStage
}

// StatStageRatios devuelve una copia de los pares {numerador, denominador} por etapa de stat -6..+6 (PBH: gStatStageRatios).
func StatStageRatios() [constants.MaxStatStage + 1][2]uint8 { return statStageRatios }

var expCandyExperienceTable = [5]uint32{
	constants.Exp100 - 1:   100,
	constants.Exp800 - 1:   800,
	constants.Exp3000 - 1:  3000,
	constants.Exp10000 - 1: 10000,
	constants.Exp30000 - 1: 30000,
}

// ExpCandyExperienceTable devuelve una copia de la experiencia otorgada por Caramelo Experiencia (PBH: sExpCandyExperienceTable).
func ExpCandyExperienceTable() [5]uint32 { return expCandyExperienceTable }

var compressedStatuses = [12]constants.Status1{
	constants.Status1None,
	constants.Status1SleepTurn(1),
	constants.Status1SleepTurn(2),
	constants.Status1SleepTurn(3),
	constants.Status1SleepTurn(4),
	constants.Status1SleepTurn(5),
	constants.Status1Poison,
	constants.Status1Burn,
	constants.Status1Freeze,
	constants.Status1Paralysis,
	constants.Status1ToxicPoison,
	constants.Status1Frostbite,
}

// CompressedStatuses devuelve una copia de los 12 estados no volátiles comprimidos (PBH: sCompressedStatuses).
func CompressedStatuses() [12]constants.Status1 { return compressedStatuses }

var pokeblockFlavorCompatibilityTable = [int(constants.NumNatures) * int(constants.FlavorCount)]int8{
	// Spicy, Dry, Sweet, Bitter, Sour
	0, 0, 0, 0, 0, // Hardy
	1, 0, 0, 0, -1, // Lonely
	1, 0, -1, 0, 0, // Brave
	1, -1, 0, 0, 0, // Adamant
	1, 0, 0, -1, 0, // Naughty
	-1, 0, 0, 0, 1, // Bold
	0, 0, 0, 0, 0, // Docile
	0, 0, -1, 0, 1, // Relaxed
	0, -1, 0, 0, 1, // Impish
	0, 0, 0, -1, 1, // Lax
	-1, 0, 1, 0, 0, // Timid
	0, 0, 1, 0, -1, // Hasty
	0, 0, 0, 0, 0, // Serious
	0, -1, 1, 0, 0, // Jolly
	0, 0, 1, -1, 0, // Naive
	-1, 1, 0, 0, 0, // Modest
	0, 1, 0, 0, -1, // Mild
	0, 1, -1, 0, 0, // Quiet
	0, 0, 0, 0, 0, // Bashful
	0, 1, 0, -1, 0, // Rash
	-1, 0, 0, 1, 0, // Calm
	0, 0, 0, 1, -1, // Gentle
	0, 0, -1, 1, 0, // Sassy
	0, -1, 0, 1, 0, // Careful
	0, 0, 0, 0, 0, // Quirky
}

// PokeblockFlavorCompatibilityTable devuelve una copia de la afinidad de cada naturaleza con los 5 sabores
// (PBH: gPokeblockFlavorCompatibilityTable en src/pokeblock.c).
func PokeblockFlavorCompatibilityTable() [int(constants.NumNatures) * int(constants.FlavorCount)]int8 {
	return pokeblockFlavorCompatibilityTable
}

// OriginalTrainerID especifica cómo se asigna el OT ID al crear un Pokémon (PBH: struct OriginalTrainerId).
type OriginalTrainerID struct {
	Method constants.OTIDMethod
	Value  uint32
}

// Constructores equivalentes a las macros OTID_STRUCT_* de include/pokemon.h.
func OTIDPlayerID() OriginalTrainerID { return OriginalTrainerID{Method: constants.OTIDPlayerID} }
func OTIDPreset(value uint32) OriginalTrainerID {
	return OriginalTrainerID{Method: constants.OTIDPreset, Value: value}
}
func OTIDRandomNoShiny() OriginalTrainerID {
	return OriginalTrainerID{Method: constants.OTIDRandomNoShiny}
}

// BoxPokemon representa un Pokémon almacenado en PC (PBH: struct BoxPokemon + PokemonSubstruct0..3).
// En el servidor Go no se aplica el cifrado XOR en memoria de GBA ni el padding de bitfields,
// pero se preservan exactamente todos los campos de estado, invariantes y semántica de PBH.
type BoxPokemon struct {
	Personality          uint32
	OTID                 uint32
	Nickname             string
	Language             constants.Language
	HiddenNatureModifier uint8 // XOR contra GetNatureFromPersonality(Personality)
	IsBadEgg             bool
	HasSpecies           bool
	IsEgg                bool
	BlockBoxRS           bool
	DaysSinceFormChange  uint8 // 0..7
	OTName               string
	Markings             uint8 // 4 bits (0..15)
	CompressedStatus     uint8 // índice en CompressedStatuses
	HPLost               uint16
	ShinyModifier        bool // XOR contra (GetShinyValue(OTID, Personality) < ShinyOdds)

	// Substruct0
	Species    constants.SpeciesID
	TeraType   constants.Type
	HeldItem   constants.Item
	Experience uint32
	PPBonuses  uint8
	Friendship uint8
	Pokeball   constants.PokeBall

	// Substruct1
	Moves            [constants.MaxMonMoves]constants.Move
	PP               [constants.MaxMonMoves]uint8
	EvolutionTracker uint16 // 10 bits combinados (evolutionTracker1:5 | evolutionTracker2:5)
	HyperTrained     [constants.NumStats]bool

	// Substruct2
	EVs    [constants.NumStats]uint8 // HP, Atk, Def, Speed, SpAtk, SpDef
	Cool   uint8
	Beauty uint8
	Cute   uint8
	Smart  uint8
	Tough  uint8
	Sheen  uint8

	// Substruct3
	Pokerus                uint8 // nibble alto: cepa (0..15), nibble bajo: días restantes (0..15)
	MetLocation            uint8
	MetLevel               uint8
	MetGame                constants.GameVersion
	DynamaxLevel           uint8
	OTGender               constants.Gender
	IVs                    [constants.NumStats]uint8 // HP, Atk, Def, Speed, SpAtk, SpDef (0..31)
	GigantamaxFactor       bool
	CoolRibbon             uint8 // 0..4
	BeautyRibbon           uint8 // 0..4
	CuteRibbon             uint8 // 0..4
	SmartRibbon            uint8 // 0..4
	ToughRibbon            uint8 // 0..4
	ChampionRibbon         bool
	WinningRibbon          bool
	VictoryRibbon          bool
	ArtistRibbon           bool
	EffortRibbon           bool
	MarineRibbon           bool
	LandRibbon             bool
	SkyRibbon              bool
	CountryRibbon          bool
	NationalRibbon         bool
	EarthRibbon            bool
	WorldRibbon            bool
	IsShadow               bool
	AbilityNum             uint8 // 0, 1 o 2 (oculta)
	ModernFatefulEncounter bool
}

// Pokemon representa un Pokémon activo en el equipo con estadísticas calculadas (PBH: struct Pokemon).
type Pokemon struct {
	Box       BoxPokemon
	Status    constants.Status1
	Level     uint8
	Mail      uint8
	HP        uint16
	MaxHP     uint16
	Attack    uint16
	Defense   uint16
	Speed     uint16
	SpAttack  uint16
	SpDefense uint16
}

// CreateContext encapsula el estado del jugador y del entorno requerido por CreateBoxMon/CreateMon
// sin depender de globales mutables de GBA.
type CreateContext struct {
	PlayerOTID        uint32
	PlayerName        string
	PlayerGender      constants.Gender
	GameLanguage      constants.Language
	GameVersion       constants.GameVersion
	MetLocation       uint8
	InBattlePyramid   bool
	HasShinyCharm     bool
	HasAtLeastOneBall bool
	LureActive        bool
	ChainFishingRolls uint32
	DexNavActive      bool
	DexNavShinyRolls  uint32
	FlagGet           func(constants.FlagID) bool
	PokemonCfg        config.PokemonConfig
	ItemCfg           config.ItemConfig
	BattleCfg         config.BattleConfig
}

// DefaultCreateContext devuelve un CreateContext con los valores por defecto de PBH.
func DefaultCreateContext() CreateContext {
	return CreateContext{
		GameLanguage:      constants.GameLanguage,
		GameVersion:       constants.DefaultGameVersion,
		HasAtLeastOneBall: true,
		PokemonCfg:        config.DefaultPokemonConfig(),
		ItemCfg:           config.DefaultItemConfig(),
		BattleCfg:         config.DefaultBattleConfig(),
	}
}

// CompressStatus comprime un Status1 en su índice 0..11 de CompressedStatuses (PBH: CompressStatus).
func CompressStatus(status constants.Status1) uint8 {
	for i, s := range compressedStatuses {
		if s == status {
			return uint8(i)
		}
	}
	return 0 // Status1None
}

// UncompressStatus restaura un Status1 desde su índice comprimido (PBH: UncompressStatus).
func UncompressStatus(compressed uint8) constants.Status1 {
	if int(compressed) < len(compressedStatuses) {
		return compressedStatuses[compressed]
	}
	return constants.Status1None
}

// GetUnownLetter extrae el índice 0..27 de forma de Unown desde la personalidad (PBH: GET_UNOWN_LETTER).
func GetUnownLetter(personality uint32) uint8 {
	letter := ((personality & 0x03000000) >> 18) |
		((personality & 0x00030000) >> 12) |
		((personality & 0x00000300) >> 6) |
		(personality & 0x00000003)
	return uint8(letter % uint32(NumUnownForms))
}

// GetUnownSpeciesID devuelve la SpeciesID de la forma de Unown correspondiente a la personalidad (PBH: GetUnownSpeciesId).
func GetUnownSpeciesID(personality uint32) constants.SpeciesID {
	letter := GetUnownLetter(personality)
	if letter == 0 {
		return constants.SpeciesUnown
	}
	return constants.SpeciesID(uint16(letter) + uint16(constants.SpeciesUnownB) - 1)
}

// GetShinyValue calcula el valor shiny de 16 bits (PBH: GET_SHINY_VALUE).
func GetShinyValue(otID, personality uint32) uint16 {
	return uint16(otID>>16) ^ uint16(otID) ^ uint16(personality>>16) ^ uint16(personality)
}

// GetNatureFromPersonality calcula la naturaleza base a partir de la personalidad (PBH: GetNatureFromPersonality).
func GetNatureFromPersonality(personality uint32) constants.Nature {
	return constants.Nature(personality % uint32(constants.NumNatures))
}

// GetNature devuelve la naturaleza base del Pokémon (PBH: GetNature).
func GetNature(mon *Pokemon) constants.Nature {
	if mon == nil {
		return constants.NatureHardy
	}
	return GetNatureFromPersonality(mon.Box.Personality)
}

// ItemToPokeBall convierte un constants.Item de Poké Ball a constants.PokeBall.
func ItemToPokeBall(item constants.Item) constants.PokeBall {
	if item >= constants.Item(constants.PokeBallCount) {
		return constants.BallPoke
	}
	return constants.PokeBall(item)
}

// PokeBallToItem convierte un constants.PokeBall a su constants.Item equivalente.
func PokeBallToItem(ball constants.PokeBall) constants.Item {
	return constants.Item(ball)
}

// --- Métodos auxiliares de BoxPokemon y Pokemon ---

func (b *BoxPokemon) IsEggOrBadEgg() bool {
	return b.IsEgg || b.IsBadEgg
}

// SetSpecies actualiza la especie y mantiene sincronizada la flag HasSpecies (PBH: SetBoxMonData MON_DATA_SPECIES).
func (b *BoxPokemon) SetSpecies(species constants.SpeciesID) {
	b.Species = species
	b.HasSpecies = species != constants.SpeciesNone
}

// SpeciesOrEgg devuelve SpeciesEgg si es un huevo o bad egg válido, o la especie (PBH: MON_DATA_SPECIES_OR_EGG).
func (b *BoxPokemon) SpeciesOrEgg() constants.SpeciesID {
	if b.Species != constants.SpeciesNone && b.IsEggOrBadEgg() {
		return constants.SpeciesEgg
	}
	return b.Species
}

// EffectiveSpecies devuelve SpeciesEgg si es un bad egg, o Species (PBH: MON_DATA_SPECIES).
func (b *BoxPokemon) EffectiveSpecies() constants.SpeciesID {
	if b.IsBadEgg {
		return constants.SpeciesEgg
	}
	return b.Species
}

// EffectiveNickname devuelve el mote efectivo respetando BadEgg ("Huevo malo") y Egg ("Huevo")
// (PBH: GetBoxMonData MON_DATA_NICKNAME en src/pokemon.c).
func (b *BoxPokemon) EffectiveNickname() string {
	if b.IsBadEgg {
		return text.TextBadEgg
	}
	if b.IsEgg {
		return text.TextEggNickname
	}
	return b.Nickname
}

// SetEvolutionTracker asigna el contador de evolución truncado exactamente a 10 bits
// (PBH: SetBoxMonData MON_DATA_EVOLUTION_TRACKER: evolutionTracker1:5 | evolutionTracker2:5).
func (b *BoxPokemon) SetEvolutionTracker(v uint16) {
	b.EvolutionTracker = v & 0x3FF
}

// KnownMovesMask devuelve una máscara de bits indicando qué movimientos de la lista moves
// conoce este BoxPokemon (PBH: GetBoxMonData MON_DATA_KNOWN_MOVES en src/pokemon.c:2777-2795).
func (b *BoxPokemon) KnownMovesMask(moves []constants.Move) uint16 {
	if b == nil || b.Species == constants.SpeciesNone || b.IsEggOrBadEgg() {
		return 0
	}
	var mask uint16
	for i, move := range moves {
		if move == constants.MovesCount || i >= 16 {
			break
		}
		if b.Moves[0] == move || b.Moves[1] == move || b.Moves[2] == move || b.Moves[3] == move {
			mask |= 1 << uint(i)
		}
	}
	return mask
}

// KnownMovesMask devuelve la máscara de bits de movimientos conocidos del Pokémon (PBH: MON_DATA_KNOWN_MOVES).
func (m *Pokemon) KnownMovesMask(moves []constants.Move) uint16 {
	if m == nil {
		return 0
	}
	return m.Box.KnownMovesMask(moves)
}

// IsShiny evalúa si el Pokémon es shiny aplicando ShinyModifier (PBH: MON_DATA_IS_SHINY).
func (b *BoxPokemon) IsShiny() bool {
	natural := GetShinyValue(b.OTID, b.Personality) < constants.ShinyOdds
	return natural != b.ShinyModifier
}

// SetShiny ajusta ShinyModifier para que IsShiny() devuelva el valor indicado (PBH: SetBoxMonData MON_DATA_IS_SHINY).
func (b *BoxPokemon) SetShiny(isShiny bool) {
	natural := GetShinyValue(b.OTID, b.Personality) < constants.ShinyOdds
	b.ShinyModifier = natural != isShiny
}

// HiddenNature devuelve la naturaleza efectiva usada en el cálculo de estadísticas (p. ej. tras usar Menta; PBH: MON_DATA_HIDDEN_NATURE).
func (b *BoxPokemon) HiddenNature() constants.Nature {
	base := uint8(GetNatureFromPersonality(b.Personality))
	return constants.Nature(base ^ b.HiddenNatureModifier)
}

// SetHiddenNature ajusta HiddenNatureModifier para aplicar una naturaleza efectiva (PBH: SetBoxMonData MON_DATA_HIDDEN_NATURE).
func (b *BoxPokemon) SetHiddenNature(nature constants.Nature) {
	base := uint8(GetNatureFromPersonality(b.Personality))
	b.HiddenNatureModifier = base ^ uint8(nature)
}

// EffectiveTeraType resuelve el Tera Tipo efectivo del Pokémon (PBH: MON_DATA_TERA_TYPE).
func (b *BoxPokemon) EffectiveTeraType(snap *catalog.CatalogSnapshot) constants.Type {
	sp := getSpeciesInfo(snap, b.Species)
	if sp.ForceTeraType != constants.TypeNone {
		return sp.ForceTeraType
	}
	if b.TeraType == constants.TypeNone {
		if b.Personality&1 == 0 {
			return sp.Types[0]
		}
		return sp.Types[1]
	}
	return b.TeraType
}

// PackedIVs empaqueta los 6 IVs de 5 bits en un uint32 idéntico a MON_DATA_IVS.
func (b *BoxPokemon) PackedIVs() uint32 {
	return uint32(b.IVs[constants.StatHP]&constants.MaxIVMask) |
		(uint32(b.IVs[constants.StatAtk]&constants.MaxIVMask) << 5) |
		(uint32(b.IVs[constants.StatDef]&constants.MaxIVMask) << 10) |
		(uint32(b.IVs[constants.StatSpeed]&constants.MaxIVMask) << 15) |
		(uint32(b.IVs[constants.StatSpAtk]&constants.MaxIVMask) << 20) |
		(uint32(b.IVs[constants.StatSpDef]&constants.MaxIVMask) << 25)
}

// SetPackedIVs desempaqueta los 6 IVs de 5 bits desde un uint32 (PBH: SetBoxMonData MON_DATA_IVS).
func (b *BoxPokemon) SetPackedIVs(ivs uint32) {
	b.IVs[constants.StatHP] = uint8(ivs & constants.MaxIVMask)
	b.IVs[constants.StatAtk] = uint8((ivs >> 5) & constants.MaxIVMask)
	b.IVs[constants.StatDef] = uint8((ivs >> 10) & constants.MaxIVMask)
	b.IVs[constants.StatSpeed] = uint8((ivs >> 15) & constants.MaxIVMask)
	b.IVs[constants.StatSpAtk] = uint8((ivs >> 20) & constants.MaxIVMask)
	b.IVs[constants.StatSpDef] = uint8((ivs >> 25) & constants.MaxIVMask)
}

// PokerusStrain devuelve el nibble alto del byte Pokérus (0..15; PBH: MON_DATA_POKERUS_STRAIN).
func (b *BoxPokemon) PokerusStrain() uint8 {
	return (b.Pokerus & 0xF0) >> 4
}

// PokerusDaysLeft devuelve el nibble bajo del byte Pokérus (0..15; PBH: MON_DATA_POKERUS_DAYS_LEFT).
func (b *BoxPokemon) PokerusDaysLeft() uint8 {
	return b.Pokerus & 0x0F
}

// SetPokerusStrain establece el nibble alto del byte Pokérus preservando los días restantes.
func (b *BoxPokemon) SetPokerusStrain(strain uint8) {
	b.Pokerus = ((strain & 0x0F) << 4) | (b.Pokerus & 0x0F)
}

// SetPokerusDaysLeft establece el nibble bajo del byte Pokérus preservando la cepa.
func (b *BoxPokemon) SetPokerusDaysLeft(daysLeft uint8) {
	b.Pokerus = (b.Pokerus & 0xF0) | (daysLeft & 0x0F)
}

// RibbonCount devuelve la suma de cintas obtenidas si no es huevo ni vacío (PBH: MON_DATA_RIBBON_COUNT).
func (b *BoxPokemon) RibbonCount() uint32 {
	if b.Species == constants.SpeciesNone || b.IsEggOrBadEgg() {
		return 0
	}
	count := uint32(b.CoolRibbon) + uint32(b.BeautyRibbon) + uint32(b.CuteRibbon) +
		uint32(b.SmartRibbon) + uint32(b.ToughRibbon)
	flags := []bool{
		b.ChampionRibbon, b.WinningRibbon, b.VictoryRibbon, b.ArtistRibbon, b.EffortRibbon,
		b.MarineRibbon, b.LandRibbon, b.SkyRibbon, b.CountryRibbon, b.NationalRibbon,
		b.EarthRibbon, b.WorldRibbon,
	}
	for _, f := range flags {
		if f {
			count++
		}
	}
	return count
}

// PackedRibbons devuelve la máscara de bits de cintas idéntica a MON_DATA_RIBBONS.
func (b *BoxPokemon) PackedRibbons() uint32 {
	if b.Species == constants.SpeciesNone || b.IsEggOrBadEgg() {
		return 0
	}
	var bits uint32
	if b.ChampionRibbon {
		bits |= 1 << 0
	}
	bits |= uint32(b.CoolRibbon&0x7) << 1
	bits |= uint32(b.BeautyRibbon&0x7) << 4
	bits |= uint32(b.CuteRibbon&0x7) << 7
	bits |= uint32(b.SmartRibbon&0x7) << 10
	bits |= uint32(b.ToughRibbon&0x7) << 13
	if b.WinningRibbon {
		bits |= 1 << 16
	}
	if b.VictoryRibbon {
		bits |= 1 << 17
	}
	if b.ArtistRibbon {
		bits |= 1 << 18
	}
	if b.EffortRibbon {
		bits |= 1 << 19
	}
	if b.MarineRibbon {
		bits |= 1 << 20
	}
	if b.LandRibbon {
		bits |= 1 << 21
	}
	if b.SkyRibbon {
		bits |= 1 << 22
	}
	if b.CountryRibbon {
		bits |= 1 << 23
	}
	if b.NationalRibbon {
		bits |= 1 << 24
	}
	if b.EarthRibbon {
		bits |= 1 << 25
	}
	if b.WorldRibbon {
		bits |= 1 << 26
	}
	return bits
}

// SetStatus actualiza el estado no volátil del Pokémon y su versión comprimida en Box (PBH: SetMonData MON_DATA_STATUS).
func (p *Pokemon) SetStatus(status constants.Status1) {
	p.Status = status
	p.Box.CompressedStatus = CompressStatus(status)
}

// SetHP actualiza los PS actuales del Pokémon y sincroniza Box.HPLost (PBH: SetMonData MON_DATA_HP).
func (p *Pokemon) SetHP(hp uint16) {
	p.HP = hp
	if p.MaxHP >= hp {
		p.Box.HPLost = p.MaxHP - hp
	} else {
		p.Box.HPLost = 0
	}
}

// SetHPLost actualiza Box.HPLost y sincroniza p.HP (PBH: SetMonData MON_DATA_HP_LOST).
func (p *Pokemon) SetHPLost(hpLost uint16) {
	p.Box.HPLost = hpLost
	if p.MaxHP >= hpLost {
		p.HP = p.MaxHP - hpLost
	} else {
		p.HP = 0
	}
}

// IsMonShiny devuelve si el Pokémon es shiny (PBH: IsMonShiny).
func IsMonShiny(mon *Pokemon) bool {
	if mon == nil {
		return false
	}
	return mon.Box.IsShiny()
}

// --- Helpers internos de catálogo ---

func getSpeciesInfo(snap *catalog.CatalogSnapshot, species constants.SpeciesID) model.SpeciesInfo {
	if snap == nil {
		return model.SpeciesInfo{}
	}
	return snap.Species[species]
}

// IsSpeciesEnabled comprueba si una especie está habilitada en el catálogo (PBH: IsSpeciesEnabled).
func IsSpeciesEnabled(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	if species == constants.SpeciesEgg {
		return true
	}
	if snap == nil {
		return false
	}
	return snap.Species[species].BaseHP > 0
}

// SanitizeSpeciesID valida la especie o devuelve SpeciesNone (PBH: SanitizeSpeciesId).
func SanitizeSpeciesID(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.SpeciesID {
	if species > constants.NumSpecies || (species != constants.SpeciesNone && !IsSpeciesEnabled(snap, species)) {
		return constants.SpeciesNone
	}
	return species
}

// GetSpeciesBaseStat devuelve la estadística base para el índice statIndex (PBH: GetSpeciesBaseStat).
func GetSpeciesBaseStat(snap *catalog.CatalogSnapshot, species constants.SpeciesID, statIndex constants.Stat) uint8 {
	sp := getSpeciesInfo(snap, SanitizeSpeciesID(snap, species))
	switch statIndex {
	case constants.StatHP:
		return sp.BaseHP
	case constants.StatAtk:
		return sp.BaseAttack
	case constants.StatDef:
		return sp.BaseDefense
	case constants.StatSpeed:
		return sp.BaseSpeed
	case constants.StatSpAtk:
		return sp.BaseSpAttack
	case constants.StatSpDef:
		return sp.BaseSpDefense
	default:
		return 0
	}
}

// GetSpeciesName devuelve el nombre de la especie o el de SpeciesNone si está vacío (PBH: GetSpeciesName).
func GetSpeciesName(snap *catalog.CatalogSnapshot, species constants.SpeciesID) string {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return ""
	}
	if name := snap.Species[s].SpeciesName; name != "" {
		return name
	}
	return snap.Species[constants.SpeciesNone].SpeciesName
}

// GetSpeciesCategory devuelve la categoría de Pokédex de la especie o la de SpeciesNone si está vacía (PBH: GetSpeciesCategory).
func GetSpeciesCategory(snap *catalog.CatalogSnapshot, species constants.SpeciesID) string {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return ""
	}
	if cat := snap.Species[s].CategoryName; cat != "" {
		return cat
	}
	return snap.Species[constants.SpeciesNone].CategoryName
}

// GetSpeciesPokedexDescription devuelve la descripción de Pokédex de la especie (PBH: GetSpeciesPokedexDescription).
func GetSpeciesPokedexDescription(snap *catalog.CatalogSnapshot, species constants.SpeciesID) string {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return ""
	}
	if desc := snap.Species[s].Description; desc != "" {
		return desc
	}
	return snap.Species[constants.SpeciesNone].Description
}

// GetSpeciesHeight devuelve la altura base de la especie en decímetros (PBH: GetSpeciesHeight).
func GetSpeciesHeight(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint16 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).Height
}

// GetSpeciesWeight devuelve el peso base de la especie en hectogramos (PBH: GetSpeciesWeight).
func GetSpeciesWeight(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint16 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).Weight
}

// GetSpeciesBaseHP devuelve los PS base de la especie (PBH: GetSpeciesBaseHP).
func GetSpeciesBaseHP(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint8 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).BaseHP
}

// GetSpeciesBaseAttack devuelve el Ataque base de la especie (PBH: GetSpeciesBaseAttack).
func GetSpeciesBaseAttack(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint8 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).BaseAttack
}

// GetSpeciesBaseDefense devuelve la Defensa base de la especie (PBH: GetSpeciesBaseDefense).
func GetSpeciesBaseDefense(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint8 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).BaseDefense
}

// GetSpeciesBaseSpAttack devuelve el Ataque Especial base de la especie (PBH: GetSpeciesBaseSpAttack).
func GetSpeciesBaseSpAttack(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint8 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).BaseSpAttack
}

// GetSpeciesBaseSpDefense devuelve la Defensa Especial base de la especie (PBH: GetSpeciesBaseSpDefense).
func GetSpeciesBaseSpDefense(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint8 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).BaseSpDefense
}

// GetSpeciesBaseSpeed devuelve la Velocidad base de la especie (PBH: GetSpeciesBaseSpeed).
func GetSpeciesBaseSpeed(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint8 {
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).BaseSpeed
}

// GetSpeciesLevelUpLearnset devuelve los movimientos por nivel de la especie (PBH: GetSpeciesLevelUpLearnset).
func GetSpeciesLevelUpLearnset(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []model.LevelUpMove {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return nil
	}
	if ls := snap.Species[s].LevelUpLearnset; len(ls) > 0 {
		return ls
	}
	return snap.Species[constants.SpeciesNone].LevelUpLearnset
}

// GetSpeciesTeachableLearnset devuelve los movimientos enseñables (MT/MO/Tutor) de la especie (PBH: GetSpeciesTeachableLearnset).
func GetSpeciesTeachableLearnset(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []constants.Move {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return nil
	}
	if ls := snap.Species[s].TeachableLearnset; len(ls) > 0 {
		return ls
	}
	return snap.Species[constants.SpeciesNone].TeachableLearnset
}

// GetSpeciesEggMoves devuelve los movimientos huevo de la especie (PBH: GetSpeciesEggMoves).
func GetSpeciesEggMoves(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []constants.Move {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return nil
	}
	if ls := snap.Species[s].EggMoveLearnset; len(ls) > 0 {
		return ls
	}
	return snap.Species[constants.SpeciesNone].EggMoveLearnset
}

// GetSpeciesEvolutions devuelve las entradas evolutivas de la especie (PBH: GetSpeciesEvolutions).
func GetSpeciesEvolutions(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []model.Evolution {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return nil
	}
	if evos := snap.Species[s].Evolutions; len(evos) > 0 {
		return evos
	}
	return snap.Species[constants.SpeciesNone].Evolutions
}

// GetSpeciesFormTable devuelve la tabla de especies de forma de la especie (PBH: GetSpeciesFormTable).
func GetSpeciesFormTable(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []constants.SpeciesID {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return nil
	}
	if tbl := snap.Species[s].FormSpeciesIDs; len(tbl) > 0 {
		return tbl
	}
	return snap.Species[constants.SpeciesNone].FormSpeciesIDs
}

// GetSpeciesFormChanges devuelve la tabla de cambios de forma de la especie (PBH: GetSpeciesFormChanges).
func GetSpeciesFormChanges(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []model.FormChange {
	s := SanitizeSpeciesID(snap, species)
	if snap == nil {
		return nil
	}
	if tbl := snap.Species[s].FormChangeTable; len(tbl) > 0 {
		return tbl
	}
	return snap.Species[constants.SpeciesNone].FormChangeTable
}

// GetSpeciesType devuelve el tipo de la especie en el slot 0 o 1 (PBH: GetSpeciesType).
func GetSpeciesType(snap *catalog.CatalogSnapshot, species constants.SpeciesID, slot uint8) constants.Type {
	if slot > 1 {
		return constants.TypeNone
	}
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).Types[slot]
}

// GetSpeciesAbility devuelve la habilidad de la especie en el slot 0..2 (PBH: GetSpeciesAbility).
func GetSpeciesAbility(snap *catalog.CatalogSnapshot, species constants.SpeciesID, slot uint8) constants.Ability {
	if slot >= constants.NumAbilitySlots {
		return constants.AbilityNone
	}
	return getSpeciesInfo(snap, SanitizeSpeciesID(snap, species)).Abilities[slot]
}

// IsSpeciesOfType devuelve true si alguno de los dos tipos de la especie coincide con typeID (PBH: IsSpeciesOfType).
func IsSpeciesOfType(snap *catalog.CatalogSnapshot, species constants.SpeciesID, typeID constants.Type) bool {
	sp := getSpeciesInfo(snap, species)
	return sp.Types[0] == typeID || sp.Types[1] == typeID
}

// --- Inicialización y creación de Pokémon ---

// ZeroBoxMonData reinicia todos los campos de un BoxPokemon a cero (PBH: ZeroBoxMonData).
func ZeroBoxMonData(boxMon *BoxPokemon) {
	if boxMon == nil {
		return
	}
	*boxMon = BoxPokemon{}
}

// ZeroMonData reinicia todos los campos de un Pokemon y asigna Mail = MailNone (PBH: ZeroMonData).
func ZeroMonData(mon *Pokemon) {
	if mon == nil {
		return
	}
	*mon = Pokemon{Mail: constants.MailNone}
}

func isValidGenderArg(gender uint8) bool {
	switch gender {
	case uint8(constants.MonMale),
		uint8(constants.MonFemale),
		uint8(constants.MonGenderless),
		uint8(constants.MonGenderRandom):
		return true
	default:
		return false
	}
}

// GetGenderFromSpeciesAndPersonality calcula el género a partir del ratio de especie y la personalidad (PBH: GetGenderFromSpeciesAndPersonality).
func GetGenderFromSpeciesAndPersonality(snap *catalog.CatalogSnapshot, species constants.SpeciesID, personality uint32) constants.MonGender {
	ratio := getSpeciesInfo(snap, species).GenderRatio
	switch constants.MonGender(ratio) {
	case constants.MonMale, constants.MonFemale, constants.MonGenderless:
		return constants.MonGender(ratio)
	}
	if uint32(ratio) > (personality & 0xFF) {
		return constants.MonFemale
	}
	return constants.MonMale
}

// GetBoxMonGender devuelve el género de un BoxPokemon (PBH: GetBoxMonGender).
func GetBoxMonGender(snap *catalog.CatalogSnapshot, boxMon *BoxPokemon) constants.MonGender {
	if boxMon == nil {
		return constants.MonGenderless
	}
	return GetGenderFromSpeciesAndPersonality(snap, boxMon.EffectiveSpecies(), boxMon.Personality)
}

// GetMonGender devuelve el género de un Pokemon (PBH: GetMonGender).
func GetMonGender(snap *catalog.CatalogSnapshot, mon *Pokemon) constants.MonGender {
	if mon == nil {
		return constants.MonGenderless
	}
	return GetBoxMonGender(snap, &mon.Box)
}

// IsPersonalityFemale indica si la personalidad produce una hembra para la especie dada (PBH: IsPersonalityFemale).
func IsPersonalityFemale(snap *catalog.CatalogSnapshot, species constants.SpeciesID, personality uint32) bool {
	return GetGenderFromSpeciesAndPersonality(snap, species, personality) == constants.MonFemale
}

// GetMonPersonality genera una personalidad aleatoria que cumpla género, naturaleza y letra de Unown (PBH: GetMonPersonality).
func GetMonPersonality(r *rng.RNG, snap *catalog.CatalogSnapshot, species constants.SpeciesID, gender uint8, nature constants.Nature, unownLetter uint8) uint32 {
	if !isValidGenderArg(gender) {
		gender = uint8(constants.MonGenderRandom)
	}
	if nature > constants.NatureRandom {
		nature = constants.NatureRandom
	}
	if unownLetter > NumUnownForms {
		unownLetter = RandomUnownLetter
	}
	for {
		personality := r.Random32()
		actualLetter := GetUnownLetter(personality)
		if nature != constants.NatureRandom && nature != GetNatureFromPersonality(personality) {
			continue
		}
		if gender != uint8(constants.MonGenderRandom) && constants.MonGender(gender) != GetGenderFromSpeciesAndPersonality(snap, species, personality) {
			continue
		}
		if unownLetter > 0 && actualLetter != unownLetter-1 {
			continue
		}
		return personality
	}
}

func expForLevel(snap *catalog.CatalogSnapshot, species constants.SpeciesID, level uint8) uint32 {
	if level > constants.MaxLevel {
		level = constants.MaxLevel
	}
	rate := getSpeciesInfo(snap, species).GrowthRate
	if snap != nil {
		if tbl, ok := snap.ExperienceTables[rate]; ok {
			return tbl[level]
		}
	}
	return model.CalcExperienceForLevel(rate, level)
}

// CreateBoxMon inicializa un BoxPokemon siguiendo exactamente las reglas de src/pokemon.c:CreateBoxMon.
func CreateBoxMon(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, boxMon *BoxPokemon, species constants.SpeciesID, level uint8, personality uint32, trainerID OriginalTrainerID) {
	ZeroBoxMonData(boxMon)

	var otID uint32
	var isShiny bool

	flagGet := ctx.FlagGet
	if flagGet == nil {
		flagGet = func(constants.FlagID) bool { return false }
	}

	switch trainerID.Method {
	case constants.OTIDRandomNoShiny:
		otID = r.Random32()
		isShiny = false
	case constants.OTIDPreset:
		otID = trainerID.Value
		isShiny = GetShinyValue(otID, personality) < constants.ShinyOdds
	default: // OTIDPlayerID
		otID = ctx.PlayerOTID
		if ctx.PokemonCfg.FlagForceNoShiny != 0 && flagGet(ctx.PokemonCfg.FlagForceNoShiny) {
			isShiny = false
		} else if ctx.PokemonCfg.FlagForceShiny != 0 && flagGet(ctx.PokemonCfg.FlagForceShiny) {
			isShiny = true
		} else if ctx.PokemonCfg.OnlyObtainableShinies && (ctx.InBattlePyramid || (ctx.BattleCfg.FlagNoCatching != 0 && flagGet(ctx.BattleCfg.FlagNoCatching))) {
			isShiny = false
		} else if ctx.PokemonCfg.NoShiniesWithoutPokeBalls && !ctx.HasAtLeastOneBall {
			isShiny = false
		} else {
			var totalRerolls uint32
			if ctx.HasShinyCharm && ctx.ItemCfg.ShinyCharmAdditionalRolls > 0 {
				totalRerolls += uint32(ctx.ItemCfg.ShinyCharmAdditionalRolls)
			}
			if ctx.LureActive {
				totalRerolls++
			}
			totalRerolls += ctx.ChainFishingRolls
			if ctx.DexNavActive {
				totalRerolls += ctx.DexNavShinyRolls
			}

			shinyPersonality := personality
			for GetShinyValue(otID, shinyPersonality) >= constants.ShinyOdds && totalRerolls > 0 {
				shinyPersonality = r.Random32()
				totalRerolls--
			}
			isShiny = GetShinyValue(otID, shinyPersonality) < constants.ShinyOdds
		}
	}

	boxMon.Personality = personality
	boxMon.OTID = otID
	boxMon.SetShiny(isShiny)
	boxMon.Nickname = GetSpeciesName(snap, species)
	boxMon.Language = ctx.GameLanguage
	boxMon.OTName = ctx.PlayerName
	boxMon.SetSpecies(species)
	boxMon.Experience = expForLevel(snap, species, level)
	boxMon.Friendship = getSpeciesInfo(snap, species).Friendship
	boxMon.MetLocation = ctx.MetLocation
	boxMon.MetLevel = level
	boxMon.MetGame = ctx.GameVersion
	boxMon.Pokeball = constants.BallPoke
	boxMon.OTGender = ctx.PlayerGender

	parity := uint8(boxMon.Personality & 1)
	if parity == 0 {
		boxMon.TeraType = GetSpeciesType(snap, species, 0)
	} else {
		boxMon.TeraType = GetSpeciesType(snap, species, 1)
	}

	// Fórmula de habilidad de Gen 3-4 usada en PBH: solo asigna bit 0 de personalidad si existe segunda habilidad normal.
	if GetSpeciesAbility(snap, species, 1) != constants.AbilityNone {
		boxMon.AbilityNum = parity
	}
}

// CreateMon inicializa un Pokemon completo sin IVs aleatorios ni recálculo de stats (PBH: CreateMon).
func CreateMon(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, mon *Pokemon, species constants.SpeciesID, level uint8, personality uint32, trainerID OriginalTrainerID) {
	ZeroMonData(mon)
	CreateBoxMon(r, snap, ctx, &mon.Box, species, level, personality, trainerID)
	mon.Level = level
	mon.Mail = constants.MailNone
}

// RemoveIVIndexFromList elimina el índice seleccionado desplazando los restantes a la izquierda (PBH: RemoveIVIndexFromList).
func RemoveIVIndexFromList(ivs []constants.Stat, selectedIdx int) {
	var temp [constants.NumStats]constants.Stat
	const sentinel constants.Stat = 0xFF
	for i := 0; i < len(ivs) && i < int(constants.NumStats); i++ {
		temp[i] = ivs[i]
	}
	if selectedIdx >= 0 && selectedIdx < len(ivs) && selectedIdx < int(constants.NumStats) {
		temp[selectedIdx] = sentinel
	}
	j := 0
	for i := 0; i < len(ivs) && i < int(constants.NumStats); i++ {
		if temp[i] != sentinel {
			ivs[j] = temp[i]
			j++
		}
	}
}

// SetBoxMonIVs asigna IVs fijos o aleatorios (respetando PerfectIVCount de especie; PBH: SetBoxMonIVs).
func SetBoxMonIVs(r *rng.RNG, snap *catalog.CatalogSnapshot, mon *BoxPokemon, fixedIV uint8) {
	if fixedIV < constants.UseRandomIVs {
		for i := 0; i < int(constants.NumStats); i++ {
			mon.IVs[i] = fixedIV
		}
		return
	}

	ivRandom := r.Random32()
	species := mon.EffectiveSpecies()

	lo := uint16(ivRandom)
	mon.IVs[constants.StatHP] = uint8(lo & constants.MaxIVMask)
	mon.IVs[constants.StatAtk] = uint8((lo >> 5) & constants.MaxIVMask)
	mon.IVs[constants.StatDef] = uint8((lo >> 10) & constants.MaxIVMask)

	hi := uint16(ivRandom >> 16)
	mon.IVs[constants.StatSpeed] = uint8(hi & constants.MaxIVMask)
	mon.IVs[constants.StatSpAtk] = uint8((hi >> 5) & constants.MaxIVMask)
	mon.IVs[constants.StatSpDef] = uint8((hi >> 10) & constants.MaxIVMask)

	perfectCount := getSpeciesInfo(snap, species).PerfectIVCount
	if perfectCount != 0 {
		availableIVs := [constants.NumStats]constants.Stat{
			constants.StatHP,
			constants.StatAtk,
			constants.StatDef,
			constants.StatSpeed,
			constants.StatSpAtk,
			constants.StatSpDef,
		}
		for i := uint8(0); i < uint8(constants.NumStats) && i < perfectCount; i++ {
			idx := int(r.Random() % uint16(uint8(constants.NumStats)-i))
			selected := availableIVs[idx]
			RemoveIVIndexFromList(availableIVs[:], idx)
			mon.IVs[selected] = constants.MaxPerStatIVs
		}
	}
}

// CreateMonWithIVs crea un Pokemon, asigna IVs y calcula sus estadísticas (PBH: CreateMonWithIVs).
func CreateMonWithIVs(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, mon *Pokemon, species constants.SpeciesID, level uint8, personality uint32, trainerID OriginalTrainerID, fixedIV uint8) {
	CreateMon(r, snap, ctx, mon, species, level, personality, trainerID)
	SetBoxMonIVs(r, snap, &mon.Box, fixedIV)
	CalculateMonStats(mon, snap, ctx.BattleCfg)
}

// CreateRandomMonWithIVs crea un Pokemon con personalidad aleatoria del jugador, IVs y moveset inicial (PBH: CreateRandomMonWithIVs).
func CreateRandomMonWithIVs(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, mon *Pokemon, species constants.SpeciesID, level uint8, fixedIV uint8) {
	CreateMonWithIVs(r, snap, ctx, mon, species, level, r.Random32(), OTIDPlayerID(), fixedIV)
	GiveMonInitialMoveset(mon, snap)
}

// CreateRandomMon crea un Pokemon con IVs y personalidad aleatorios y moveset inicial (PBH: CreateRandomMon).
func CreateRandomMon(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, mon *Pokemon, species constants.SpeciesID, level uint8) {
	CreateRandomMonWithIVs(r, snap, ctx, mon, species, level, constants.UseRandomIVs)
}

// CreateMaleMon crea un Pokemon macho con IVs aleatorios y moveset inicial (PBH: CreateMaleMon).
func CreateMaleMon(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, mon *Pokemon, species constants.SpeciesID, level uint8) {
	personality := GetMonPersonality(r, snap, species, uint8(constants.MonMale), constants.NatureRandom, RandomUnownLetter)
	CreateMonWithIVs(r, snap, ctx, mon, species, level, personality, OTIDPlayerID(), constants.UseRandomIVs)
	GiveMonInitialMoveset(mon, snap)
}

// CreateMonWithIVsPersonality crea un Pokemon con IVs empaquetados y personalidad fijos (PBH: CreateMonWithIVsPersonality).
func CreateMonWithIVsPersonality(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, mon *Pokemon, species constants.SpeciesID, level uint8, packedIVs uint32, personality uint32) {
	CreateMon(r, snap, ctx, mon, species, level, personality, OTIDPlayerID())
	mon.Box.SetPackedIVs(packedIVs)
	CalculateMonStats(mon, snap, ctx.BattleCfg)
	GiveMonInitialMoveset(mon, snap)
}

// CreateEventMon crea un Pokemon marcado con ModernFatefulEncounter (PBH: CreateEventMon).
func CreateEventMon(r *rng.RNG, snap *catalog.CatalogSnapshot, ctx CreateContext, mon *Pokemon, species constants.SpeciesID, level uint8, personality uint32, otID OriginalTrainerID) {
	CreateMon(r, snap, ctx, mon, species, level, personality, otID)
	mon.Box.ModernFatefulEncounter = true
}

// --- Estadísticas, niveles, habilidades y curación ---

// ModifyStatByNature aplica el modificador de naturaleza (+10% / -10%) a una estadística (PBH: ModifyStatByNature).
func ModifyStatByNature(snap *catalog.CatalogSnapshot, nature constants.Nature, stat uint16, statIndex constants.Stat) uint16 {
	if statIndex <= constants.StatHP || statIndex > constants.NumNatureStats {
		return stat
	}
	var info model.NatureInfo
	if snap != nil {
		info = snap.Natures[nature]
	}
	if info.StatUp == info.StatDown {
		return stat
	}
	if statIndex == info.StatUp {
		return uint16(uint32(stat) * 110 / 100)
	}
	if statIndex == info.StatDown {
		return uint16(uint32(stat) * 90 / 100)
	}
	return stat
}

// GetLevelFromExp devuelve el nivel correspondiente a la experiencia acumulada de una especie.
func GetLevelFromExp(snap *catalog.CatalogSnapshot, species constants.SpeciesID, exp uint32) uint8 {
	level := 1
	for level <= constants.MaxLevel && expForLevel(snap, species, uint8(level)) <= exp {
		level++
	}
	return uint8(level - 1)
}

// GetLevelFromMonExp devuelve el nivel actual derivado de la experiencia del Pokemon (PBH: GetLevelFromMonExp).
func GetLevelFromMonExp(snap *catalog.CatalogSnapshot, mon *Pokemon) uint8 {
	if mon == nil {
		return 0
	}
	return GetLevelFromBoxMonExp(snap, &mon.Box)
}

// GetLevelFromBoxMonExp devuelve el nivel actual derivado de la experiencia del BoxPokemon (PBH: GetLevelFromBoxMonExp).
func GetLevelFromBoxMonExp(snap *catalog.CatalogSnapshot, boxMon *BoxPokemon) uint8 {
	if boxMon == nil {
		return 0
	}
	return GetLevelFromExp(snap, boxMon.EffectiveSpecies(), boxMon.Experience)
}

// CalculateMonStats recalcula nivel, PS máx., PS actuales y las 5 estadísticas de combate,
// devolviendo el incremento levelUpHP (PBH: CalculateMonStats).
func CalculateMonStats(mon *Pokemon, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig) int32 {
	if mon == nil {
		return 0
	}
	oldMaxHP := int32(mon.MaxHP)
	currentHP := int32(mon.HP)
	species := mon.Box.EffectiveSpecies()
	friendship := int32(mon.Box.Friendship)
	level := int32(GetLevelFromMonExp(snap, mon))
	nature := mon.Box.HiddenNature()

	mon.Level = uint8(level)

	var iv [constants.NumStats]int32
	var ev [constants.NumStats]int32

	for i := constants.Stat(0); i < constants.NumStats; i++ {
		iv[i] = int32(mon.Box.IVs[i])
		ev[i] = int32(mon.Box.EVs[i])
		if mon.Box.HyperTrained[i] {
			iv[i] = constants.MaxPerStatIVs
		}
		if i == constants.StatHP {
			continue
		}

		baseStat := int32(GetSpeciesBaseStat(snap, species, i))
		n := (((2*baseStat + iv[i] + ev[i]/4) * level) / 100) + 5
		n = int32(ModifyStatByNature(snap, nature, uint16(n), i))
		if battleCfg.FriendshipBoost {
			n = n + ((n * 10 * friendship) / (constants.MaxFriendship * 100))
		}

		switch i {
		case constants.StatAtk:
			mon.Attack = uint16(n)
		case constants.StatDef:
			mon.Defense = uint16(n)
		case constants.StatSpeed:
			mon.Speed = uint16(n)
		case constants.StatSpAtk:
			mon.SpAttack = uint16(n)
		case constants.StatSpDef:
			mon.SpDefense = uint16(n)
		}
	}

	var newMaxHP int32
	if species == constants.SpeciesShedinja {
		newMaxHP = 1
	} else {
		n := 2*int32(GetSpeciesBaseStat(snap, species, constants.StatHP)) + iv[constants.StatHP]
		newMaxHP = (((n + ev[constants.StatHP]/4) * level) / 100) + level + 10
	}

	levelUpHP := newMaxHP - oldMaxHP
	if levelUpHP == 0 {
		levelUpHP = 1
	}
	mon.MaxHP = uint16(newMaxHP)

	// Si el Pokémon ya tenía MaxHP inicializado y estaba debilitado (0 PS), permanece debilitado.
	if currentHP == 0 && oldMaxHP != 0 {
		return levelUpHP
	}

	if newMaxHP > oldMaxHP {
		currentHP += newMaxHP - oldMaxHP
	}
	if currentHP > newMaxHP {
		currentHP = newMaxHP
	}

	mon.SetHP(uint16(currentHP))
	return levelUpHP
}

// BoxMonToMon expande un BoxPokemon en un Pokemon calculando sus estadísticas y restaurando PS perdidos (PBH: BoxMonToMon).
func BoxMonToMon(src *BoxPokemon, dst *Pokemon, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig) {
	if src == nil || dst == nil {
		return
	}
	dst.Box = *src
	dst.Status = UncompressStatus(dst.Box.CompressedStatus)
	dst.HP = 0
	dst.MaxHP = 0
	dst.Mail = constants.MailNone
	hpLost := dst.Box.HPLost
	CalculateMonStats(dst, snap, battleCfg)
	if dst.MaxHP >= hpLost {
		dst.SetHP(dst.MaxHP - hpLost)
	} else {
		dst.SetHP(0)
	}
}

// GetAbilityBySpecies resuelve la habilidad efectiva de una especie según abilityNum,
// con fallback a otras habilidades ocultas y luego a cualquier slot no vacío (PBH: GetAbilityBySpecies).
func GetAbilityBySpecies(snap *catalog.CatalogSnapshot, species constants.SpeciesID, abilityNum uint8) constants.Ability {
	ability := constants.AbilityNone
	if abilityNum < constants.NumAbilitySlots {
		ability = GetSpeciesAbility(snap, species, abilityNum)
	}
	if abilityNum >= constants.NumNormalAbilitySlots {
		for i := uint8(constants.NumNormalAbilitySlots); i < constants.NumAbilitySlots && ability == constants.AbilityNone; i++ {
			ability = GetSpeciesAbility(snap, species, i)
		}
	}
	for i := uint8(0); i < constants.NumAbilitySlots && ability == constants.AbilityNone; i++ {
		ability = GetSpeciesAbility(snap, species, i)
	}
	return ability
}

// GetBoxMonAbility devuelve la habilidad activa de un BoxPokemon.
func GetBoxMonAbility(snap *catalog.CatalogSnapshot, boxMon *BoxPokemon) constants.Ability {
	if boxMon == nil {
		return constants.AbilityNone
	}
	return GetAbilityBySpecies(snap, boxMon.EffectiveSpecies(), boxMon.AbilityNum)
}

// GetMonAbility devuelve la habilidad activa de un Pokemon (PBH: GetMonAbility).
func GetMonAbility(snap *catalog.CatalogSnapshot, mon *Pokemon) constants.Ability {
	if mon == nil {
		return constants.AbilityNone
	}
	return GetBoxMonAbility(snap, &mon.Box)
}

// HealPokemon restaura PS al máximo, elimina el estado no volátil y restaura PP de todos los movimientos (PBH: HealPokemon).
func HealPokemon(mon *Pokemon, snap *catalog.CatalogSnapshot) {
	if mon == nil {
		return
	}
	mon.SetHP(mon.MaxHP)
	mon.SetStatus(constants.Status1None)
	MonRestorePP(mon, snap)
}

// HealBoxPokemon limpia HPLost, estado comprimido y restaura PP en un BoxPokemon (PBH: HealBoxPokemon).
func HealBoxPokemon(boxMon *BoxPokemon, snap *catalog.CatalogSnapshot) {
	if boxMon == nil {
		return
	}
	boxMon.HPLost = 0
	boxMon.CompressedStatus = CompressStatus(constants.Status1None)
	BoxMonRestorePP(boxMon, snap)
}

// UpdateMonPersonality cambia la personalidad de un BoxPokemon preservando brillo,
// naturaleza oculta y Tera Tipo efectivos (PBH: UpdateMonPersonality).
func UpdateMonPersonality(boxMon *BoxPokemon, personality uint32, snap *catalog.CatalogSnapshot) {
	if boxMon == nil {
		return
	}
	isShiny := boxMon.IsShiny()
	hiddenNature := boxMon.HiddenNature()
	teraType := boxMon.EffectiveTeraType(snap)

	boxMon.Personality = personality
	boxMon.SetShiny(isShiny)
	boxMon.SetHiddenNature(hiddenNature)
	boxMon.TeraType = teraType
}

// GetDynamaxLevelHPMultiplier devuelve el multiplicador de PS Dynamax en punto fijo UQ4.12 (PBH: GetDynamaxLevelHPMultiplier).
func GetDynamaxLevelHPMultiplier(dynamaxLevel uint32, inverseMultiplier bool) mathutil.UQ4_12 {
	mult := 1.5 + 0.05*float64(dynamaxLevel)
	if inverseMultiplier {
		return mathutil.ToUQ4_12(1.0 / mult)
	}
	return mathutil.ToUQ4_12(mult)
}

// GetTeraTypeFromPersonality devuelve el Tera Tipo derivado directamente de la paridad de personalidad (PBH: GetTeraTypeFromPersonality).
func GetTeraTypeFromPersonality(mon *Pokemon, snap *catalog.CatalogSnapshot) constants.Type {
	if mon == nil {
		return constants.TypeNone
	}
	sp := getSpeciesInfo(snap, mon.Box.EffectiveSpecies())
	if mon.Box.Personality&1 == 0 {
		return sp.Types[0]
	}
	return sp.Types[1]
}

// CreateEnemyEventMon limpia enemyParty y genera en el slot 0 un Pokémon de evento enemigo
// con IVs aleatorios, moveset inicial y objeto equipado opcional (PBH: CreateEnemyEventMon en src/pokemon.c:1743-1760).
func CreateEnemyEventMon(
	r *rng.RNG,
	snap *catalog.CatalogSnapshot,
	ctx CreateContext,
	enemyParty []Pokemon,
	species constants.SpeciesID,
	level uint8,
	itemID constants.Item,
) {
	for i := range enemyParty {
		ZeroMonData(&enemyParty[i])
	}
	if len(enemyParty) == 0 {
		return
	}
	CreateEventMon(r, snap, ctx, &enemyParty[0], species, level, r.Random32(), OTIDPlayerID())
	SetBoxMonIVs(r, snap, &enemyParty[0].Box, constants.UseRandomIVs)
	GiveMonInitialMoveset(&enemyParty[0], snap)
	if itemID != constants.ItemNone {
		enemyParty[0].Box.HeldItem = itemID
	}
}

type speciesItemEntry struct {
	species constants.SpeciesID
	item    constants.Item
}

var alteringCaveWildMonHeldItems = [9]speciesItemEntry{
	{constants.SpeciesNone, constants.ItemNone},
	{constants.SpeciesMareep, constants.ItemGanlonBerry},
	{constants.SpeciesPineco, constants.ItemApicotBerry},
	{constants.SpeciesHoundour, constants.ItemBigMushroom},
	{constants.SpeciesTeddiursa, constants.ItemPetayaBerry},
	{constants.SpeciesAipom, constants.ItemBerryJuice},
	{constants.SpeciesShuckle, constants.ItemBerryJuice},
	{constants.SpeciesStantler, constants.ItemPetayaBerry},
	{constants.SpeciesSmeargle, constants.ItemSalacBerry},
}

func getWildMonTableIDInAlteringCave(species constants.SpeciesID) int {
	for i := range alteringCaveWildMonHeldItems {
		if alteringCaveWildMonHeldItems[i].species == species {
			return i
		}
	}
	return 0
}

func canFirstMonBoostHeldItemRarity(lead *Pokemon, snap *catalog.CatalogSnapshot, owCfg config.OverworldConfig) bool {
	if lead == nil || lead.Box.IsEgg {
		return false
	}
	ability := GetMonAbility(snap, lead)
	if ability == constants.AbilityCompoundEyes {
		return true
	}
	if owCfg.SuperLuck >= constants.Gen8 && ability == constants.AbilitySuperLuck {
		return true
	}
	return false
}

// SetWildMonHeldItem asigna objetos equipados aleatorios a los Pokémon salvajes enemigos
// aplicando Ojo Compuesto / Afortunado (Gen 8+) y la lista especial de Cueva Cambiante
// (PBH: SetWildMonHeldItem en src/pokemon.c:6068-6126).
func SetWildMonHeldItem(
	r *rng.RNG,
	snap *catalog.CatalogSnapshot,
	playerLead *Pokemon,
	enemyParty []Pokemon,
	battleTypeFlags constants.BattleType,
	isAlteringCave bool,
	owCfg config.OverworldConfig,
) {
	if battleTypeFlags&(constants.BattleTypeLegendary|constants.BattleTypeTrainer|constants.BattleTypePyramid|constants.BattleTypePike) != 0 {
		return
	}

	count := 1
	if constants.IsWildDoubleBattle(battleTypeFlags) {
		count = 2
	}
	if count > len(enemyParty) {
		count = len(enemyParty)
	}

	itemHeldBoost := canFirstMonBoostHeldItemRarity(playerLead, snap, owCfg)
	chanceNoItem := uint16(45)
	chanceNotRare := uint16(95)
	if itemHeldBoost {
		chanceNoItem = 20
		chanceNotRare = 80
	}

	for i := 0; i < count; i++ {
		if enemyParty[i].Box.HeldItem != constants.ItemNone {
			continue
		}

		rnd := r.Random() % 100
		species := enemyParty[i].Box.EffectiveSpecies()
		sp := getSpeciesInfo(snap, species)

		if isAlteringCave {
			alteringID := getWildMonTableIDInAlteringCave(species)
			if alteringID != 0 {
				if rnd < chanceNotRare {
					continue
				}
				enemyParty[i].Box.HeldItem = alteringCaveWildMonHeldItems[alteringID].item
			} else {
				if rnd < chanceNoItem {
					continue
				}
				if rnd < chanceNotRare {
					enemyParty[i].Box.HeldItem = sp.ItemCommon
				} else {
					enemyParty[i].Box.HeldItem = sp.ItemRare
				}
			}
		} else {
			if sp.ItemCommon == sp.ItemRare && sp.ItemCommon != constants.ItemNone {
				enemyParty[i].Box.HeldItem = sp.ItemCommon
			} else {
				if rnd < chanceNoItem {
					continue
				}
				if rnd < chanceNotRare {
					enemyParty[i].Box.HeldItem = sp.ItemCommon
				} else {
					enemyParty[i].Box.HeldItem = sp.ItemRare
				}
			}
		}
	}
}

var facilityClassToTrainerClass = [constants.FacilityClassesCount]constants.TrainerClassID{
	constants.FacilityClassHiker:               constants.TrainerClassHiker,
	constants.FacilityClassAquaGruntM:          constants.TrainerClassTeamAqua,
	constants.FacilityClassPkmnBreederF:        constants.TrainerClassPkmnBreeder,
	constants.FacilityClassCooltrainerM:        constants.TrainerClassCooltrainer,
	constants.FacilityClassBirdKeeper:          constants.TrainerClassBirdKeeper,
	constants.FacilityClassCollector:           constants.TrainerClassCollector,
	constants.FacilityClassAquaGruntF:          constants.TrainerClassTeamAqua,
	constants.FacilityClassSwimmerM:            constants.TrainerClassSwimmerM,
	constants.FacilityClassMagmaGruntM:         constants.TrainerClassTeamMagma,
	constants.FacilityClassExpertM:             constants.TrainerClassExpert,
	constants.FacilityClassBlackBelt:           constants.TrainerClassBlackBelt,
	constants.FacilityClassAquaLeaderArchie:    constants.TrainerClassAquaLeader,
	constants.FacilityClassHexManiac:           constants.TrainerClassHexManiac,
	constants.FacilityClassAromaLady:           constants.TrainerClassAromaLady,
	constants.FacilityClassRuinManiac:          constants.TrainerClassRuinManiac,
	constants.FacilityClassInterviewer:         constants.TrainerClassInterviewer,
	constants.FacilityClassTuberF:              constants.TrainerClassTuberF,
	constants.FacilityClassTuberM:              constants.TrainerClassTuberM,
	constants.FacilityClassCooltrainerF:        constants.TrainerClassCooltrainer,
	constants.FacilityClassLady:                constants.TrainerClassLady,
	constants.FacilityClassBeauty:              constants.TrainerClassBeauty,
	constants.FacilityClassRichBoy:             constants.TrainerClassRichBoy,
	constants.FacilityClassExpertF:             constants.TrainerClassExpert,
	constants.FacilityClassPokemaniac:          constants.TrainerClassPokemaniac,
	constants.FacilityClassMagmaGruntF:         constants.TrainerClassTeamMagma,
	constants.FacilityClassGuitarist:           constants.TrainerClassGuitarist,
	constants.FacilityClassKindler:             constants.TrainerClassKindler,
	constants.FacilityClassCamper:              constants.TrainerClassCamper,
	constants.FacilityClassPicnicker:           constants.TrainerClassPicnicker,
	constants.FacilityClassBugManiac:           constants.TrainerClassBugManiac,
	constants.FacilityClassPsychicM:            constants.TrainerClassPsychic,
	constants.FacilityClassPsychicF:            constants.TrainerClassPsychic,
	constants.FacilityClassGentleman:           constants.TrainerClassGentleman,
	constants.FacilityClassEliteFourSidney:     constants.TrainerClassEliteFour,
	constants.FacilityClassEliteFourPhoebe:     constants.TrainerClassEliteFour,
	constants.FacilityClassLeaderRoxanne:       constants.TrainerClassLeader,
	constants.FacilityClassLeaderBrawly:        constants.TrainerClassLeader,
	constants.FacilityClassLeaderTateAndLiza:   constants.TrainerClassLeader,
	constants.FacilityClassSchoolKidM:          constants.TrainerClassSchoolKid,
	constants.FacilityClassSchoolKidF:          constants.TrainerClassSchoolKid,
	constants.FacilityClassSrAndJr:             constants.TrainerClassSrAndJr,
	constants.FacilityClassPokefanM:            constants.TrainerClassPokefan,
	constants.FacilityClassPokefanF:            constants.TrainerClassPokefan,
	constants.FacilityClassYoungster:           constants.TrainerClassYoungster,
	constants.FacilityClassChampionWallace:     constants.TrainerClassChampion,
	constants.FacilityClassFisherman:           constants.TrainerClassFisherman,
	constants.FacilityClassCyclingTriathleteM:  constants.TrainerClassTriathlete,
	constants.FacilityClassCyclingTriathleteF:  constants.TrainerClassTriathlete,
	constants.FacilityClassRunningTriathleteM:  constants.TrainerClassTriathlete,
	constants.FacilityClassRunningTriathleteF:  constants.TrainerClassTriathlete,
	constants.FacilityClassSwimmingTriathleteM: constants.TrainerClassTriathlete,
	constants.FacilityClassSwimmingTriathleteF: constants.TrainerClassTriathlete,
	constants.FacilityClassDragonTamer:         constants.TrainerClassDragonTamer,
	constants.FacilityClassNinjaBoy:            constants.TrainerClassNinjaBoy,
	constants.FacilityClassBattleGirl:          constants.TrainerClassBattleGirl,
	constants.FacilityClassParasolLady:         constants.TrainerClassParasolLady,
	constants.FacilityClassSwimmerF:            constants.TrainerClassSwimmerF,
	constants.FacilityClassTwins:               constants.TrainerClassTwins,
	constants.FacilityClassSailor:              constants.TrainerClassSailor,
	constants.FacilityClassWally:               constants.TrainerClassRival,
	constants.FacilityClassBrendan:             constants.TrainerClassRival,
	constants.FacilityClassBrendan2:            constants.TrainerClassRival,
	constants.FacilityClassBrendan3:            constants.TrainerClassRival,
	constants.FacilityClassMay:                 constants.TrainerClassRival,
	constants.FacilityClassMay2:                constants.TrainerClassRival,
	constants.FacilityClassMay3:                constants.TrainerClassRival,
	constants.FacilityClassPkmnBreederM:        constants.TrainerClassPkmnBreeder,
	constants.FacilityClassBugCatcher:          constants.TrainerClassBugCatcher,
	constants.FacilityClassPkmnRangerM:         constants.TrainerClassPkmnRanger,
	constants.FacilityClassPkmnRangerF:         constants.TrainerClassPkmnRanger,
	constants.FacilityClassMagmaLeaderMaxie:    constants.TrainerClassMagmaLeader,
	constants.FacilityClassLass:                constants.TrainerClassLass,
	constants.FacilityClassYoungCouple:         constants.TrainerClassYoungCouple,
	constants.FacilityClassOldCouple:           constants.TrainerClassOldCouple,
	constants.FacilityClassSisAndBro:           constants.TrainerClassSisAndBro,
	constants.FacilityClassSteven:              constants.TrainerClassRival,
	constants.FacilityClassSalonMaidenAnabel:   constants.TrainerClassSalonMaiden,
	constants.FacilityClassDomeAceTucker:       constants.TrainerClassDomeAce,
	constants.FacilityClassRed:                 constants.TrainerClassRival,
	constants.FacilityClassLeaf:                constants.TrainerClassRival,
	constants.FacilityClassRSBrendan:           constants.TrainerClassRSProtag,
	constants.FacilityClassRSMay:               constants.TrainerClassRSProtag,
	constants.FacilityClassYoungsterFRLG:       constants.TrainerClassYoungsterFRLG,
	constants.FacilityClassBurglarFRLG:         constants.TrainerClassBurglarFRLG,
	constants.FacilityClassPsychicFFRLG:        constants.TrainerClassPsychicFRLG,
	constants.FacilityClassCoolCoupleFRLG:      constants.TrainerClassCoolCoupleFRLG,
	constants.FacilityClassYoungCoupleFRLG:     constants.TrainerClassYoungCoupleFRLG,
	constants.FacilityClassCrushKinFRLG:        constants.TrainerClassCrushKinFRLG,
	constants.FacilityClassBikerFRLG:           constants.TrainerClassBikerFRLG,
	constants.FacilityClassCueBallFRLG:         constants.TrainerClassCueBallFRLG,
	constants.FacilityClassHikerFRLG:           constants.TrainerClassHikerFRLG,
	constants.FacilityClassCrushGirlFRLG:       constants.TrainerClassCrushGirlFRLG,
	constants.FacilityClassBlackBeltFRLG:       constants.TrainerClassBlackBeltFRLG,
	constants.FacilityClassCamperFRLG:          constants.TrainerClassCamperFRLG,
	constants.FacilityClassPkmnBreederFRLG:     constants.TrainerClassPkmnBreederFRLG,
	constants.FacilityClassBugCatcherFRLG:      constants.TrainerClassBugCatcherFRLG,
	constants.FacilityClassTwinsFRLG:           constants.TrainerClassTwinsFRLG,
	constants.FacilityClassPkmnRangerFFRLG:     constants.TrainerClassPkmnRangerFRLG,
	constants.FacilityClassPkmnRangerMFRLG:     constants.TrainerClassPkmnRangerFRLG,
	constants.FacilityClassCooltrainerMFRLG:    constants.TrainerClassCooltrainerFRLG,
	constants.FacilityClassPicnickerFRLG:       constants.TrainerClassPicnickerFRLG,
	constants.FacilityClassAromaLadyFRLG:       constants.TrainerClassAromaLadyFRLG,
	constants.FacilityClassCooltrainerFFRLG:    constants.TrainerClassCooltrainerFRLG,
	constants.FacilityClassSwimmerMFRLG:        constants.TrainerClassSwimmerMFRLG,
	constants.FacilityClassSailorFRLG:          constants.TrainerClassSailorFRLG,
	constants.FacilityClassSisAndBroFRLG:       constants.TrainerClassSisAndBroFRLG,
	constants.FacilityClassTuberFRLG:           constants.TrainerClassTuberFRLG,
	constants.FacilityClassLadyFRLG:            constants.TrainerClassLadyFRLG,
	constants.FacilityClassSwimmerFFRLG:        constants.TrainerClassSwimmerFFRLG,
	constants.FacilityClassFishermanFRLG:       constants.TrainerClassFishermanFRLG,
	constants.FacilityClassGentlemanFRLG:       constants.TrainerClassGentlemanFRLG,
	constants.FacilityClassJugglerFRLG:         constants.TrainerClassJugglerFRLG,
	constants.FacilityClassSuperNerdFRLG:       constants.TrainerClassSuperNerdFRLG,
	constants.FacilityClassPsychicMFRLG:        constants.TrainerClassPsychicFRLG,
	constants.FacilityClassRockerFRLG:          constants.TrainerClassRockerFRLG,
	constants.FacilityClassEngineerFRLG:        constants.TrainerClassEngineerFRLG,
	constants.FacilityClassScientistFRLG:       constants.TrainerClassScientistFRLG,
	constants.FacilityClassBeautyFRLG:          constants.TrainerClassBeautyFRLG,
	constants.FacilityClassLassFRLG:            constants.TrainerClassLassFRLG,
}

// FacilityClassToTrainerClass convierte un constants.FacilityClass en su TrainerClassID
// (PBH: gFacilityClassToTrainerClass en src/data/pokemon/trainer_class_lookups.h:124-245).
func FacilityClassToTrainerClass(fc constants.FacilityClass) constants.TrainerClassID {
	if fc >= constants.FacilityClassesCount {
		return constants.TrainerClassPkmnTrainer1
	}
	return facilityClassToTrainerClass[fc]
}
