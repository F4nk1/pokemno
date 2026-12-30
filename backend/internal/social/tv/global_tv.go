// PBH Ref: include/global.tv.h, include/global.h:1133-1143
package tv

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// Constantes estructurales de TV y Pokénoticias (PBH: include/constants/tv.h, include/global.h, src/tv.c).
const (
	// LastTVShowIdx es la ranura 24 reservada como área temporal/staging (PBH: LAST_TVSHOW_IDX = TV_SHOWS_COUNT - 1 = 24).
	LastTVShowIdx = int(constants.TVShowsCount) - 1

	// NoActiveTVShow centinela devuelto cuando no hay programas activos en emisión (PBH: 0xFF).
	NoActiveTVShow uint8 = 0xFF

	// Grupos de programas de TV (PBH: TVGROUP_* en src/tv.c:17-22).
	TVGroupNone      uint8 = 0
	TVGroupNormal    uint8 = 1
	TVGroupRecordMix uint8 = 2
	TVGroupOutbreak  uint8 = 3

	// Tipos de combate para TVSHOW_BATTLE_UPDATE (PBH: src/tv.c:1272-1279).
	TVBattleTypeSingle uint8 = 0
	TVBattleTypeDouble uint8 = 1
	TVBattleTypeMulti  uint8 = 2

	// Juegos para TVSHOW_FIND_THAT_GAMER (PBH: src/tv.c:66-67).
	TVGameSlotMachine uint8 = 0
	TVGameRoulette    uint8 = 1

	// Resultados de encuentro para TVSHOW_BREAKING_NEWS (PBH: src/tv.c:2112-2128).
	TVBreakingOutcomeCaught  uint8 = 0
	TVBreakingOutcomeWon     uint8 = 1
	TVBreakingOutcomeRanOut  uint8 = 2
	TVBreakingOutcomeMonFled uint8 = 3
)

// PokeNews representa un evento de Pokénoticias almacenado en SaveBlock1.pokeNews[16]
// (PBH: typedef struct PokeNews en include/global.tv.h:466-471).
type PokeNews struct {
	Kind         constants.PokeNewsType
	State        constants.PokeNewsState
	DayCountdown uint16
}

// GabbyAndTyData almacena el seguimiento de entrevistas y combates con Teo y Gabi
// (PBH: struct GabbyAndTyData en include/global.tv.h:473-493).
type GabbyAndTyData struct {
	Mon1                   constants.SpeciesID
	Mon2                   constants.SpeciesID
	LastMove               constants.Move
	Quote                  constants.ECWord // inicializado a ECEmptyWord (0xFFFF)
	MapSec                 constants.MapSection
	BattleNum              uint8
	BattleTookMoreThanOne  bool
	PlayerLostAMon         bool
	PlayerUsedHealingItem  bool
	PlayerThrewABall       bool
	OnAir                  bool
	BattleTookMoreThanOne2 bool // copia archivada para GabbyAndTyGetLastBattleTrivia
	PlayerLostAMon2        bool
	PlayerUsedHealingItem2 bool
	PlayerThrewABall2      bool
}

// --- Payloads tipados para los 32 tipos de programas de TV (PBH: union TVShow en include/global.tv.h:6-464) ---

type TVShowFanClubLetter struct {
	Species    constants.SpeciesID
	Words      [6]constants.ECWord
	PlayerName string
	Language   constants.Language
}

type TVShowRecentHappenings struct {
	Species    constants.SpeciesID
	Words      [6]constants.ECWord
	PlayerName string
	Language   constants.Language
}

type TVShowPkmnFanClubOpinions struct {
	Species             constants.SpeciesID
	FriendshipHighNybbl uint8 // 0..15
	QuestionAsked       uint8 // 0..15
	PlayerName          string
	Language            constants.Language
	PokemonNameLanguage constants.Language
	Nickname            string
	Words18             [2]constants.ECWord
	Words               [2]constants.ECWord
}

type TVShowDummy struct {
	Words    [2]constants.ECWord
	Species  constants.SpeciesID
	Name     string
	Language constants.Language
}

type TVShowNameRaterShow struct {
	Species             constants.SpeciesID
	PokemonName         string
	TrainerName         string
	Random              uint8 // 0..2
	Random2             uint8 // 0..1
	RandomSpecies       constants.SpeciesID
	Language            constants.Language
	PokemonNameLanguage constants.Language
}

type TVShowBravoTrainerPokemonProfile struct {
	Species             constants.SpeciesID
	Words               [2]constants.ECWord
	PokemonNickname     string
	ContestCategory     constants.ContestCategory
	ContestRank         uint8
	ContestResult       uint8
	Move                constants.Move
	PlayerName          string
	Language            constants.Language
	PokemonNameLanguage constants.Language
}

type TVShowBravoTrainerBattleTowerProfile struct {
	PlayerName        string
	Species           constants.SpeciesID
	OpponentName      string
	DefeatedSpecies   constants.SpeciesID
	NumFights         uint16
	Words             [1]constants.ECWord
	BTLevel           uint8
	InterviewResponse uint8
	WonTheChallenge   bool
	PlayerLanguage    constants.Language
	OpponentLanguage  constants.Language
}

type TVShowContestLiveUpdates struct {
	LosingSpecies          constants.SpeciesID
	LosingTrainerName      string
	LoserAppealFlag        constants.ContestLiveLoserFlag
	Round1Placing          uint8
	Round2Placing          uint8
	WinnerAppealFlag       constants.ContestLiveWinnerFlag
	Move                   constants.Move
	WinningSpecies         constants.SpeciesID
	WinningTrainerName     string
	Category               constants.ContestCategory
	WinningTrainerLanguage constants.Language
	LosingTrainerLanguage  constants.Language
}

type TVShow3CheersForPokeblocks struct {
	Sheen                uint8
	Flavor               uint8
	Color                uint8
	WorstBlenderName     string
	PlayerName           string
	Language             constants.Language
	WorstBlenderLanguage constants.Language
}

type TVShowBattleUpdate struct {
	SpeciesOpponent      constants.SpeciesID
	PlayerName           string
	LinkOpponentName     string
	Move                 constants.Move
	SpeciesPlayer        constants.SpeciesID
	BattleType           uint8 // TVBattleTypeSingle/Double/Multi
	Language             constants.Language
	LinkOpponentLanguage constants.Language
}

type TVShowFanClubSpecial struct {
	PlayerName       string
	IDLo             uint8
	IDHi             uint8
	IdolName         string
	Words            [1]constants.ECWord
	Score            uint8
	Language         constants.Language
	IdolNameLanguage constants.Language
}

type TVShowLilycoveContestLady struct {
	PlayerName          string
	ContestCategory     constants.ContestCategory
	Nickname            string
	PokeblockState      constants.ContestLadyPerformance
	Language            constants.Language
	PokemonNameLanguage constants.Language
}

type TVShowPokemonTodayCaught struct {
	Language   constants.Language
	Language2  constants.Language
	Nickname   string
	Ball       uint8
	Species    constants.SpeciesID
	NBallsUsed uint8
	PlayerName string
}

type TVShowSmartShopper struct {
	PriceReduced bool
	Language     constants.Language
	ItemIDs      [3]constants.Item
	ItemAmounts  [3]uint16
	ShopLocation constants.MapSection
	PlayerName   string
}

type TVShowPokemonTodayFailed struct {
	Language   constants.Language
	Species    constants.SpeciesID // playerMon1
	Species2   constants.SpeciesID // lastOpponent
	NBallsUsed uint8
	Outcome    constants.BattleOutcome
	Location   constants.MapSection
	PlayerName string
}

type TVShowFishingAdvice struct {
	NBites     uint8
	NFails     uint8
	Species    constants.SpeciesID
	Language   constants.Language
	PlayerName string
}

type TVShowWorldOfMasters struct {
	NumPokeCaught uint16
	CaughtPoke    constants.SpeciesID
	Steps         uint16
	Species       constants.SpeciesID
	Location      constants.MapSection
	Language      constants.Language
	PlayerName    string
}

type TVShowTodaysRivalTrainer struct {
	DexCount       uint16
	BadgeCount     uint8
	NSilverSymbols uint8
	NGoldSymbols   uint8
	Location       constants.MapSection
	BattlePoints   uint16
	MapLayoutID    constants.LayoutID
	Language       constants.Language
	PlayerName     string
}

type TVShowTrendWatcher struct {
	Words      [2]constants.ECWord
	Gender     constants.TrainerGender
	Language   constants.Language
	PlayerName string
}

type TVShowTreasureInvestigators struct {
	Item        constants.Item
	Location    constants.MapSection
	Language    constants.Language
	MapLayoutID constants.LayoutID
	PlayerName  string
}

type TVShowFindThatGamer struct {
	Won        bool
	WhichGame  uint8 // TVGameSlotMachine / TVGameRoulette
	NCoins     uint16
	Language   constants.Language
	PlayerName string
}

type TVShowBreakingNews struct {
	LastOpponentSpecies constants.SpeciesID
	Location            constants.MapSection
	Outcome             uint8 // TVBreakingOutcome*
	CaughtMonBall       constants.Item
	Balls               uint16
	Poke1Species        constants.SpeciesID
	LastUsedMove        constants.Move
	Language            constants.Language
	PlayerName          string
}

type TVShowSecretBaseVisit struct {
	AvgLevel       uint8
	NumDecorations uint8
	Decorations    [4]constants.DecorationID
	Species        constants.SpeciesID
	Move           constants.Move
	Language       constants.Language
	PlayerName     string
}

type TVShowLottoWinner struct {
	Item       constants.Item
	WhichPrize uint8 // 4 - var8004: 0=Jackpot, 1=1st, 2=2nd, 3=3rd
	Language   constants.Language
	PlayerName string
}

type TVShowBattleSeminar struct {
	Move        constants.Move
	FoeSpecies  constants.SpeciesID
	Species     constants.SpeciesID
	OtherMoves  [3]constants.Move
	BetterMove  constants.Move
	NOtherMoves uint8
	Language    constants.Language
	PlayerName  string
}

type TVShowTrainerFanClub struct {
	Words      [2]constants.ECWord
	Language   constants.Language
	PlayerName string
}

type TVShowCuties struct {
	NRibbons            uint8
	SelectedRibbon      uint8
	Nickname            string
	Language            constants.Language
	PokemonNameLanguage constants.Language
	PlayerName          string
}

type TVShowFrontier struct {
	WinStreak       uint16
	Species1        constants.SpeciesID
	Species2        constants.SpeciesID
	Species3        constants.SpeciesID
	Species4        constants.SpeciesID
	Language        constants.Language
	FacilityAndMode uint8
	PlayerName      string
}

type TVShowNumberOne struct {
	Count      uint16
	ActionIdx  uint8 // 0..6
	Language   constants.Language
	PlayerName string
}

type TVShowSecretBaseSecrets struct {
	StepsInBase            uint16
	BaseOwnersName         string
	Flags                  uint32
	Item                   constants.Item
	SavedState             uint8
	PlayerName             string
	Language               constants.Language
	BaseOwnersNameLanguage constants.Language
}

type TVShowSafariFanClub struct {
	MonsCaught     uint8
	PokeblocksUsed uint8
	Language       constants.Language
	PlayerName     string
}

type TVShowMassOutbreak struct {
	Moves            [constants.MaxMonMoves]constants.Move
	Species          constants.SpeciesID
	LocationMapNum   uint8
	LocationMapGroup uint8
	Probability      uint8
	Level            uint8
	DaysLeft         uint16
	Language         constants.Language
}

// TVShow representa una ranura de SaveBlock1.tvShows[25] con cabecera común y payload tipado por Kind
// (PBH: union TVShow en include/global.tv.h:6-464).
type TVShow struct {
	Kind          constants.TVShowID
	Active        bool
	SrcTrainerID3 uint16
	SrcTrainerID2 uint16
	SrcTrainerID  uint16
	TrainerID     uint16

	FanClubLetter      TVShowFanClubLetter
	RecentHappenings   TVShowRecentHappenings
	FanClubOpinions    TVShowPkmnFanClubOpinions
	Dummy              TVShowDummy
	NameRaterShow      TVShowNameRaterShow
	BravoTrainer       TVShowBravoTrainerPokemonProfile
	BravoTrainerTower  TVShowBravoTrainerBattleTowerProfile
	ContestLiveUpdates TVShowContestLiveUpdates
	ThreeCheers        TVShow3CheersForPokeblocks
	BattleUpdate       TVShowBattleUpdate
	FanClubSpecial     TVShowFanClubSpecial
	ContestLady        TVShowLilycoveContestLady
	PokemonToday       TVShowPokemonTodayCaught
	SmartShopper       TVShowSmartShopper
	PokemonTodayFailed TVShowPokemonTodayFailed
	PokemonAngler      TVShowFishingAdvice
	WorldOfMasters     TVShowWorldOfMasters
	RivalTrainer       TVShowTodaysRivalTrainer
	TrendWatcher       TVShowTrendWatcher
	TreasureInvest     TVShowTreasureInvestigators
	FindThatGamer      TVShowFindThatGamer
	BreakingNews       TVShowBreakingNews
	SecretBaseVisit    TVShowSecretBaseVisit
	LottoWinner        TVShowLottoWinner
	BattleSeminar      TVShowBattleSeminar
	TrainerFanClub     TVShowTrainerFanClub
	Cuties             TVShowCuties
	Frontier           TVShowFrontier
	NumberOne          TVShowNumberOne
	SecretBaseSecrets  TVShowSecretBaseSecrets
	SafariFanClub      TVShowSafariFanClub
	MassOutbreak       TVShowMassOutbreak
}

// TVBroadcastFrame describe un paso de emisión de DoTVShow / DoTVShowInSearchOfTrainers / DoPokeNews
// para renderizado desacoplado en cliente Godot.
type TVBroadcastFrame struct {
	ShowKind      constants.TVShowID
	PokeNewsKind  constants.PokeNewsType
	State         uint8
	TextGroupKey  string
	Var1          string
	Var2          string
	Var3          string
	EasyChatWords []constants.ECWord
	Done          bool
}

// TVState encapsula todo el estado persistente y efímero del sistema de televisión por sesión/jugador
// (cero variables globales mutables; PBH: SaveBlock1.{tvShows,pokeNews,gabbyAndTyData} + static vars en src/tv.c:58-76).
type TVState struct {
	Shows      [constants.TVShowsCount]TVShow
	PokeNews   [constants.PokeNewsCount]PokeNews
	GabbyAndTy GabbyAndTyData

	// Estado efímero de ejecución de entrevistas y emisión (PBH: src/tv.c:58-76).
	CurTVShowSlot      int8
	TVShowState        uint8
	AnglerSpecies      constants.SpeciesID
	AnglerBites        uint8
	AnglerFails        uint8
	FindThatGamerCoins uint16
	FindThatGamerGame  uint8
	SecretBaseRandActs [3]uint8
}

// NewTVState crea un TVState inicializado limpio (incluyendo GabbyAndTy.Quote = ECEmptyWord).
func NewTVState() *TVState {
	st := &TVState{
		CurTVShowSlot: -1,
	}
	st.ResetGabbyAndTy()
	return st
}
