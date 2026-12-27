// PBH Ref: include/constants/global.h
package constants

// GameVersion identifica la versión de juego de origen (usado en metadatos de Pokémon y compatibilidad).
// Invalid Versions show as "----------" in Gen 4 and Gen 5's summary screen.
// In Gens 6 and 7, invalid versions instead show "a distant land" in the summary screen.
// In Gen 4 only, migrated Pokémon with Diamond, Pearl, or Platinum's ID show as "----------".
// Gen 5 and up read Diamond, Pearl, or Platinum's ID as "Sinnoh".
// In Gen 4 and up, migrated Pokémon with HeartGold or SoulSilver's ID show the otherwise unused "Johto" string.
// PBH Ref: include/config/general.h (constantes de generación promovidas a constants)
type Gen uint8

const (
	Gen1 Gen = iota
	Gen2
	Gen3
	Gen4
	Gen5
	Gen6
	Gen7
	Gen8
	Gen9

	GenCount  = 9
	GenLatest = Gen9
)

type GameVersion uint8

const (
	VersionSapphire   GameVersion = 1
	VersionRuby       GameVersion = 2
	VersionEmerald    GameVersion = 3
	VersionFireRed    GameVersion = 4
	VersionLeafGreen  GameVersion = 5
	VersionHeartGold  GameVersion = 7
	VersionSoulSilver GameVersion = 8
	VersionDiamond    GameVersion = 10
	VersionPearl      GameVersion = 11
	VersionPlatinum   GameVersion = 12
	VersionGameCube   GameVersion = 15

	NumVersions = VersionGameCube
)

// Language identifica el idioma de origen del juego/Pokémon.
type Language uint8

const (
	LanguageJapanese Language = 1
	LanguageEnglish  Language = 2
	LanguageFrench   Language = 3
	LanguageItalian  Language = 4
	LanguageGerman   Language = 5
	LanguageKorean   Language = 6 // 6 goes unused but the theory is it was meant to be Korean
	LanguageSpanish  Language = 7

	NumLanguages = LanguageSpanish
)

// Valores por defecto de la compilación PBH (Emerald en español).
const (
	DefaultGameVersion = VersionEmerald
	IsFRLG             = false
	GameLanguage       = LanguageSpanish
)

// Party sizes.
const (
	PartySize                = 6
	MultiPartySize           = PartySize / 2
	FrontierPartySize        = 3
	FrontierDoublesPartySize = 4
	FrontierMultiPartySize   = 2
	MaxFrontierPartySize     = FrontierDoublesPartySize // max(3, max(4, 2))
	UnionRoomPartySize       = 2
)

// Capacities of various saveblock objects.
const (
	DaycareMonCount           = 2
	PokeblocksCount           = 40
	ObjectEventsCount         = 16
	MailCount                 = 10 + PartySize
	SecretBasesCount          = 20
	PokeNewsCount             = 16
	PCItemsCount              = 50
	ObjectEventTemplatesCount = 64
	DecorMaxSecretBase        = 16
	DecorMaxPlayersHouse      = 12
	ApprenticeCount           = 4
	ApprenticeMaxQuestions    = 9
	MaxRematchEntries         = 100 // only REMATCH_TABLE_ENTRIES (78) are used
	NumContestWinners         = 13
	UnionRoomKBRowCount       = 10
	GiftRibbonsCount          = 11
	SavedTrendsCount          = 5
	PyramidBagItemsCount      = 10
	RoamerCount               = 1 // Number of maximum concurrent active roamers
)

// Bag constants.
const (
	BagItemsCount     = 30
	BagKeyItemsCount  = 30
	BagPokeBallsCount = 16
	BagTMHMCount      = 64
	BagBerriesCount   = 46
)

// Ranking Hall constants.
// 7 facilities for single mode + tower double mode + tower multi mode.
// Excludes link modes. See RANKING_HALL_* in include/constants/battle_frontier.h
const (
	HallFacilitiesCount = 9
	// Received via record mixing, 1 for each player other than yourself
	HallRecordsCount = 3
)

// FrontierLevelMode representa los modos de nivel del Frente Batalla.
type FrontierLevelMode uint8

const (
	FrontierLvl50 FrontierLevelMode = iota
	FrontierLvlOpen
	FrontierLvlTent // Special usage for indicating Battle Tent
)

const FrontierLvlModeCount = FrontierLvlTent

// Constantes generales de combate, entrenadores y concursos.
const (
	TrainerIDLength = 4
	MaxMonMoves     = 4
	AllMovesMask    = (1 << MaxMonMoves) - 1

	ContestantCount = 4
)

// ContestCategory identifica las cinco categorías de Concursos Pokémon.
type ContestCategory uint8

const (
	ContestCategoryCool ContestCategory = iota
	ContestCategoryBeautiful
	ContestCategoryCute
	ContestCategoryClever
	ContestCategoryTough
	ContestCategoriesCount
)

const (
	ContestCategoryBeauty = ContestCategoryBeautiful
	ContestCategorySmart  = ContestCategoryClever
)

// String lengths.
const (
	ItemNameLength           = 20
	ItemNamePluralLength     = ItemNameLength + 2 // 2 is used for the instance where a word's suffix becomes y->ies
	PokemonNameLength        = 12
	VanillaPokemonNameLength = 10
	PokemonNameBufferSize    = 20 // max(20, PokemonNameLength + 1); frequently used buffer size, larger than necessary
	PlayerNameLength         = 7
	MailWordsCount           = 9
	EasyChatBattleWordsCount = 6
	MoveNameLength           = 16
	NumQuestionnaireWords    = 4
	QuizQuestionLen          = 9
	WonderCardTextLength     = 40
	WonderNewsTextLength     = 40
	WonderCardBodyTextLines  = 4
	WonderNewsBodyTextLines  = 10
	TypeNameLength           = 10
	AbilityNameLength        = 16
	TrainerNameLength        = 10
	CodeNameLength           = 11

	MaxStampCardStamps = 7
)

// Gender representa el género del jugador/personaje.
type Gender uint8

const (
	Male Gender = iota
	Female
	GenderCount
)

// Constantes de los ancianos de Ciudad Malvalona (Mauville Old Men).
const (
	NumBardSongWords    = 6
	NumStorytellerTales = 4
	NumTraderItems      = 4
	GiddyMaxTales       = 10
	GiddyMaxQuestions   = 8
)

// OptionsButtonMode representa el modo de botones en opciones del jugador.
type OptionsButtonMode uint8

const (
	OptionsButtonModeNormal OptionsButtonMode = iota
	OptionsButtonModeLR
	OptionsButtonModeLEqualsA
)

// OptionsTextSpeed representa la velocidad de texto en opciones del jugador.
type OptionsTextSpeed uint8

const (
	OptionsTextSpeedSlow OptionsTextSpeed = iota
	OptionsTextSpeedMid
	OptionsTextSpeedFast
	OptionsTextSpeedInstant
)

// OptionsSound representa el modo de salida de audio en opciones del jugador.
type OptionsSound uint8

const (
	OptionsSoundMono OptionsSound = iota
	OptionsSoundStereo
)

// OptionsBattleStyle representa el estilo de combate (Cambio / Mantener) en opciones del jugador.
type OptionsBattleStyle uint8

const (
	OptionsBattleStyleShift OptionsBattleStyle = iota
	OptionsBattleStyleSet
)

// Direction representa direcciones cardinales y diagonales en el overworld.
type Direction uint8

const (
	DirNone Direction = iota
	DirSouth
	DirNorth
	DirWest
	DirEast
	DirSouthwest
	DirSoutheast
	DirNorthwest
	DirNortheast
)

const CardinalDirectionCount = DirSouthwest

// Connection identifica el tipo de conexión entre mapas del overworld.
type Connection int8

const (
	ConnectionInvalid Connection = iota - 1
	ConnectionNone
	ConnectionSouth
	ConnectionNorth
	ConnectionWest
	ConnectionEast
	ConnectionDive
	ConnectionEmerge
)