// PBH Ref: include/global.h (struct BattleFrontier, PlayersApprentice, Apprentice, TrainerHillSave, PyramidBag,
//
//	BattleTowerPokemon, EmeraldBattleTowerRecord, DomeMonData, RentalMon, BattleDomeTrainer),
//	include/battle_tower.h (struct RSBattleTowerRecord), include/battle_frontier.h
//
// Encapsula todo el estado persistente y de sesión del Frente de Batalla sin variables globales mutables.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/setup"
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/persistence"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

const (
	// BattleTowerRecordCount es el número de registros de Torre Batalla recibidos por mezcla de récords (PBH: global.h:447).
	BattleTowerRecordCount = 5
	// FrontierTrainerIDsCount es la longitud del array trainerIds[20] en SaveBlock2.frontier (PBH: global.h:462).
	FrontierTrainerIDsCount = 20
	// RentalMonsCount es la cantidad de Pokémon de alquiler guardados (6 en Fábrica: 3 jugador + 3 rival; PBH: global.h:512).
	RentalMonsCount = constants.FrontierPartySize * 2
	// FrontierBrainOTID es el OTID fijo de los 7 Ases del Frente (PBH: src/frontier_util.c:2600).
	FrontierBrainOTID uint32 = 61226
)

// BattleTowerPokemon modela un Pokémon serializable en Torre Batalla / Colina Desafío
// (PBH: struct BattleTowerPokemon en include/global.h:350-377).
type BattleTowerPokemon struct {
	Species     constants.SpeciesID
	HeldItem    constants.Item
	Moves       [constants.MaxMonMoves]constants.Move
	Level       uint8
	PPBonuses   uint8
	EVs         [constants.NumStats]uint8
	OTID        uint32
	IVs         [constants.NumStats]uint8
	AbilityNum  uint8
	Personality uint32
	Nickname    string
	Friendship  uint8
}

// EmeraldBattleTowerRecord modela un registro de Torre Batalla de Esmeralda
// (PBH: struct EmeraldBattleTowerRecord en include/global.h:379-393).
type EmeraldBattleTowerRecord struct {
	LvlMode       constants.FrontierLevelMode
	FacilityClass constants.FacilityClass
	WinStreak     uint16
	Name          string
	TrainerID     [constants.TrainerIDLength]uint8
	Greeting      [constants.EasyChatBattleWordsCount]constants.ECWord
	SpeechWon     [constants.EasyChatBattleWordsCount]constants.ECWord
	SpeechLost    [constants.EasyChatBattleWordsCount]constants.ECWord
	Party         [constants.MaxFrontierPartySize]BattleTowerPokemon
	Language      constants.Language
	Checksum      uint32
}

// RSBattleTowerRecord modela el formato heredado Rubí/Zafiro para conversión bidireccional
// (PBH: struct RSBattleTowerRecord en include/battle_tower.h:7-17).
type RSBattleTowerRecord struct {
	LvlMode       constants.FrontierLevelMode
	FacilityClass constants.FacilityClass
	WinStreak     uint16
	Name          string
	TrainerID     [constants.TrainerIDLength]uint8
	Greeting      [constants.EasyChatBattleWordsCount]constants.ECWord
	Party         [constants.FrontierPartySize]BattleTowerPokemon
	Checksum      uint32
}

// BattleTowerInterview almacena datos de entrevista TV de Torre Batalla (PBH: global.h:395-402).
type BattleTowerInterview struct {
	PlayerSpecies       constants.SpeciesID
	OpponentSpecies     constants.SpeciesID
	OpponentName        string
	OpponentMonNickname string
	OpponentLanguage    constants.Language
}

// BattleTowerEReaderTrainer almacena el entrenador e-Reader de Torre Batalla (PBH: global.h:404-416).
type BattleTowerEReaderTrainer struct {
	Unk0               uint8
	FacilityClass      constants.FacilityClass
	WinStreak          uint16
	Name               string
	TrainerID          [constants.TrainerIDLength]uint8
	Greeting           [constants.EasyChatBattleWordsCount]constants.ECWord
	FarewellPlayerLost [constants.EasyChatBattleWordsCount]constants.ECWord
	FarewellPlayerWon  [constants.EasyChatBattleWordsCount]constants.ECWord
	Party              [constants.FrontierPartySize]BattleTowerPokemon
	Checksum           uint32
}

// DomeMonData almacena el perfil competitivo de un Pokémon en la Cúpula Batalla (PBH: global.h:419-425).
type DomeMonData struct {
	Moves  [constants.MaxMonMoves]constants.Move
	EVs    [constants.NumStats]uint8
	Nature constants.Nature
}

// RentalMon almacena una ranura de Pokémon de alquiler en Fábrica Batalla / Tienda Portual (PBH: global.h:427-435).
type RentalMon struct {
	MonID       constants.FrontierMonID
	Personality uint32
	IVs         uint8
	AbilityNum  uint8
}

// BattleDomeTrainer almacena el estado de un participante del torneo de 16 en Cúpula Batalla (PBH: global.h:437-443).
type BattleDomeTrainer struct {
	TrainerID    uint16
	IsEliminated bool
	EliminatedAt uint8
	Forfeited    uint8
}

// PyramidBag almacena la Mochila exclusiva de la Pirámide Batalla por modo de nivel
// (PBH: struct PyramidBag en include/global.h:311-319).
type PyramidBag struct {
	ItemID   [constants.FrontierLvlModeCount][constants.PyramidBagItemsCount]constants.Item
	Quantity [constants.FrontierLvlModeCount][constants.PyramidBagItemsCount]uint16
}

// ApprenticeMon almacena una criatura de aprendiz (PBH: struct ApprenticeMon en global.h:328-333).
type ApprenticeMon struct {
	Species constants.SpeciesID
	Moves   [constants.MaxMonMoves]constants.Move
	Item    constants.Item
}

// Apprentice almacena un aprendiz pasado o recibido por mezcla de récords (PBH: struct Apprentice en global.h:337-348).
type Apprentice struct {
	ID           uint8
	LvlMode      constants.FrontierLevelMode
	NumQuestions uint8
	Number       uint8
	Party        [constants.MultiPartySize]ApprenticeMon
	SpeechWon    [constants.EasyChatBattleWordsCount]constants.ECWord
	PlayerID     [constants.TrainerIDLength]uint8
	PlayerName   string
	Language     constants.Language
	Checksum     uint32
}

// ApprenticeQuestion registra una pregunta programada para el aprendiz actual (PBH: global.h:524-533).
type ApprenticeQuestion struct {
	QuestionID      constants.ApprenticeQuestionID
	MonID           uint8
	MoveSlot        uint8
	SuggestedChange bool
	Data            uint16
}

// PlayersApprentice almacena el aprendiz actualmente en entrenamiento (PBH: global.h:535-547).
type PlayersApprentice struct {
	ID                uint8
	LvlMode           uint8 // 0: sin asignar, 1: Lv 50, 2: Nivel Libre
	QuestionsAnswered uint8
	LeadMonID         uint8
	Party             uint8 // 3 bits indicando qué especie de cada par fue elegida
	SaveID            uint8
	SpeciesIDs        [constants.MultiPartySize]uint8
	Questions         [constants.ApprenticeMaxQuestions]ApprenticeQuestion
}

// ApprenticeQuestionRuntime agrupa los datos efímeros de la pregunta activa (PBH: gApprenticeQuestionData).
type ApprenticeQuestionRuntime struct {
	SpeciesID    constants.SpeciesID
	AltSpeciesID constants.SpeciesID
	MoveID1      constants.Move
	MoveID2      constants.Move
	MoveSlot1    uint8
	MoveSlot2    uint8
	QuestionID   constants.ApprenticeQuestionID
}

// TrainerHillSave almacena el estado persistente de Colina Desafío (PBH: struct TrainerHillSave en global.h:936-949).
type TrainerHillSave struct {
	Timer                         uint32
	BestTime                      uint32
	Unk3D6C                       uint8
	ReceivedPrize                 bool
	CheckedFinalTime              bool
	SpokeToOwner                  bool
	HasLost                       bool
	MaybeECardScanDuringChallenge bool
	Field3D6E0F                   bool
	Mode                          constants.TrainerHillMode
}

// TrainerHillRuntime encapsula el estado efímero de una sesión activa en Colina Desafío.
type TrainerHillRuntime struct {
	Active         bool
	CurrentFloor   constants.TrainerHillFloor
	DefeatedFlags  uint8 // 1 bit por entrenador (8 entrenadores en 4 pisos)
	FloorLayout    []uint16
	ActiveModeData *model.TrainerHillModeData
}

// ArenaRuntime almacena la puntuación de los 3 turnos del Dojo Batalla (Mind, Skill, Body).
type ArenaRuntime struct {
	MindPoints  [2]int8
	SkillPoints [2]int8
	BodyPoints  [2]int8
	TurnCounter uint8
}

// PikeRuntime almacena la disposición de las 14 salas y estado efímero de la Sierpe Batalla.
type PikeRuntime struct {
	RoomType             constants.PikeRoomType
	NextRoomTypes        [3]constants.PikeRoomType
	HintedRoomType       constants.PikeRoomType
	HintedRoomIndex      uint8
	HealingRoomsDisabled bool
	WildMonHeaderID      uint8
	TrainerB             uint16
	StatusMon            constants.PikeStatusMon
	StatusFlags          constants.Status1
	InWildMonRoom        bool
	NpcID                uint8
}

// PyramidObjectEvent modela un objeto/entrenador generado proceduralmente en un piso de la Pirámide.
type PyramidObjectEvent struct {
	LocalID    uint8
	GraphicsID constants.ObjEventGfx
	X          int16
	Y          int16
	IsTrainer  bool
	IsHidden   bool
	TrainerID  uint16
}

// PyramidRuntime almacena la disposición procedural del piso actual en la Pirámide Batalla.
type PyramidRuntime struct {
	FloorTemplateID uint8
	EntranceSquare  uint8
	ExitSquare      uint8
	PickedItemsMask uint16
	LayoutOffsets   [constants.NumPyramidFloorSquares]uint8
	Objects         [constants.MaxPyramidTrainers + 8]PyramidObjectEvent
	ObjectCount     uint8
	PlayerStartX    int16
	PlayerStartY    int16
	ExitX           int16
	ExitY           int16
}

// DomeRuntime almacena los equipos seleccionados durante el torneo de 16 en la Cúpula Batalla.
type DomeRuntime struct {
	TrainerSelectedMons [constants.DomeTournamentTrainersCount]uint8 // bitmask de 2 mons elegidos (de 3)
	Round               uint8
	ActiveMatchIndex    uint8
}

// BattleFrontierState reúne todo el estado persistible y operativo del Frente Batalla por jugador
// (PBH: SaveBlock2.frontier + playerApprentice + apprentices + SaveBlock1.trainerHill + runtime).
type BattleFrontierState struct {
	TowerPlayer    EmeraldBattleTowerRecord
	TowerRecords   [BattleTowerRecordCount]EmeraldBattleTowerRecord
	TowerInterview BattleTowerInterview
	EReaderTrainer BattleTowerEReaderTrainer

	ChallengeStatus       constants.ChallengeStatus
	LvlMode               constants.FrontierLevelMode
	ChallengePaused       bool
	DisableRecordBattle   bool
	SelectedPartyMons     [constants.MaxFrontierPartySize]uint16 // 1-indexed (0 = vacío)
	CurChallengeBattleNum uint16
	TrainerIDs            [FrontierTrainerIDsCount]uint16
	WinStreakActiveFlags  constants.FrontierStreakFlag

	TowerWinStreaks       [constants.FrontierModeCount][constants.FrontierLvlModeCount]uint16
	TowerRecordWinStreaks [constants.FrontierModeCount][constants.FrontierLvlModeCount]uint16
	BattledBrainFlags     uint16
	TowerSinglesStreak    uint16
	TowerNumWins          uint16
	TowerBattleOutcome    constants.BattleOutcome
	TowerLvlMode          constants.FrontierLevelMode

	DomeAttemptedSingles50   bool
	DomeAttemptedSinglesOpen bool
	DomeHasWonSingles50      bool
	DomeHasWonSinglesOpen    bool
	DomeAttemptedDoubles50   bool
	DomeAttemptedDoublesOpen bool
	DomeHasWonDoubles50      bool
	DomeHasWonDoublesOpen    bool
	DomeLvlMode              constants.FrontierLevelMode
	DomeBattleMode           constants.FrontierMode
	DomeWinStreaks           [2][constants.FrontierLvlModeCount]uint16
	DomeRecordWinStreaks     [2][constants.FrontierLvlModeCount]uint16
	DomeTotalChampionships   [2][constants.FrontierLvlModeCount]uint16
	DomeTrainers             [constants.DomeTournamentTrainersCount]BattleDomeTrainer
	DomeMonIDs               [constants.DomeTournamentTrainersCount][constants.FrontierPartySize]constants.FrontierMonID
	DomeWinningMoves         [constants.DomeTournamentTrainersCount]constants.Move
	DomePlayerPartyData      [constants.FrontierPartySize]DomeMonData

	PalacePrize            constants.Item
	PalaceWinStreaks       [2][constants.FrontierLvlModeCount]uint16
	PalaceRecordWinStreaks [2][constants.FrontierLvlModeCount]uint16

	ArenaPrize         constants.Item
	ArenaWinStreaks    [constants.FrontierLvlModeCount]uint16
	ArenaRecordStreaks [constants.FrontierLvlModeCount]uint16

	FactoryWinStreaks       [2][constants.FrontierLvlModeCount]uint16
	FactoryRecordWinStreaks [2][constants.FrontierLvlModeCount]uint16
	FactoryRentsCount       [2][constants.FrontierLvlModeCount]uint16
	FactoryRecordRentsCount [2][constants.FrontierLvlModeCount]uint16
	PerformedRentalSwap     bool

	PikePrize           constants.Item
	PikeWinStreaks      [constants.FrontierLvlModeCount]uint16
	PikeRecordStreaks   [constants.FrontierLvlModeCount]uint16
	PikeTotalStreaks    [constants.FrontierLvlModeCount]uint16
	PikeHintedRoomIndex uint8
	PikeHintedRoomType  constants.PikeRoomType
	PikeHealingDisabled bool
	PikeHeldItemsBackup [constants.FrontierPartySize]constants.Item

	PyramidPrize         constants.Item
	PyramidWinStreaks    [constants.FrontierLvlModeCount]uint16
	PyramidRecordStreaks [constants.FrontierLvlModeCount]uint16
	PyramidRandoms       [4]uint16
	PyramidTrainerFlags  uint8
	PyramidBag           PyramidBag
	PyramidLightRadius   uint8

	VerdanturfTentPrize constants.Item
	FallarborTentPrize  constants.Item
	SlateportTentPrize  constants.Item

	RentalMons         [RentalMonsCount]RentalMon
	BattlePoints       uint16
	CardBattlePoints   uint16
	DailyBattlePoints  uint16
	BattlesCount       uint32
	TrainerFlags       uint8
	OpponentNames      [constants.FrontierLvlModeCount]string
	OpponentTrainerIDs [constants.FrontierLvlModeCount][constants.TrainerIDLength]uint8
	SavedGame          bool

	// Aprendices y Colina Desafío
	PlayerApprentice  PlayersApprentice
	Apprentices       [constants.ApprenticeCount]Apprentice
	ApprenticeRuntime *ApprenticeQuestionRuntime
	TrainerHill       TrainerHillSave
	TrainerHillTimes  [constants.NumTrainerHillModes]uint32
	TrainerHillState  TrainerHillRuntime

	// Temporales de sesión de combate / instalación (sustituyen globales GBA gFrontierTempParty, etc.)
	TempParty                [constants.MaxFrontierPartySize]constants.FrontierMonID
	SelectedOrderFromParty   [constants.MaxFrontierPartySize]uint8
	SavedPartyBackup         storage.Party
	OpponentA                uint16
	OpponentB                uint16
	PartnerTrainerID         uint16
	SpecialTrainerBattleType constants.FacilityBattle
	BattleTypeFlags          constants.BattleType
	BattleOutcome            constants.BattleOutcome
	InTentMode               bool
	ActiveTentFacility       constants.FrontierFacility
	LastBufferedText         string
	LastBufferedName1        string
	LastBufferedName2        string

	// Sub-estados de sesión por instalación
	Arena   ArenaRuntime
	Pike    PikeRuntime
	Pyramid PyramidRuntime
	Dome    DomeRuntime

	// Gambler & Maniac diarios (PBH: VAR_FRONTIER_GAMBLER_*, VAR_FRONTIER_MANIAC_FACILITY)
	GamblerWonOrLost bool
}

// NewBattleFrontierState inicializa un estado limpio del Frente de Batalla con trainerIds a 0xFFFF.
func NewBattleFrontierState() *BattleFrontierState {
	st := &BattleFrontierState{}
	for i := range st.TrainerIDs {
		st.TrainerIDs[i] = 0xFFFF
	}
	return st
}

// FrontierManager coordina todos los subsistemas de P10 sobre la sesión de un jugador.
type FrontierManager struct {
	State        *BattleFrontierState
	Session      *world.WorldSession
	Profile      *player.Profile
	EnemyParty   *storage.Party
	SaveManager  *persistence.SaveManager
	SaveBinding  *persistence.SessionBinding
	Rematches    *setup.RematchState
	PlayerID     string
	RecordedData *bstate.BattleState // referencia opcional para consultas de combate grabado
}

// NewFrontierManager crea un gestor del Frente de Batalla conectado a la sesión del jugador.
func NewFrontierManager(
	st *BattleFrontierState,
	sess *world.WorldSession,
	prof *player.Profile,
	enemyParty *storage.Party,
) *FrontierManager {
	if st == nil {
		st = NewBattleFrontierState()
	}
	if enemyParty == nil {
		enemyParty = &storage.Party{}
	}
	return &FrontierManager{
		State:      st,
		Session:    sess,
		Profile:    prof,
		EnemyParty: enemyParty,
	}
}

// --- Helpers internos compartidos por todos los subsistemas P10 ---

func (m *FrontierManager) rng() *rng.RNG {
	if m != nil && m.Session != nil && m.Session.RNG != nil {
		return m.Session.RNG
	}
	return rng.New(1)
}

func (m *FrontierManager) snapshot() *catalog.CatalogSnapshot {
	if m != nil && m.Session != nil {
		return m.Session.Snapshot
	}
	return nil
}

func (m *FrontierManager) battleCfg() config.BattleConfig {
	if m != nil && m.Session != nil {
		return m.Session.BattleCfg
	}
	return config.DefaultBattleConfig()
}

func (m *FrontierManager) bagCtx() bag.BagContext {
	if m != nil && m.Session != nil {
		return m.Session.BagCtx
	}
	return bag.BagContext{Snap: m.snapshot()}
}

func (m *FrontierManager) flagGet(flag constants.FlagID) bool {
	if ws := m.ws(); ws != nil {
		return ws.FlagGet(flag)
	}
	return false
}

func (m *FrontierManager) zeroEnemyParty() {
	if m != nil && m.EnemyParty != nil {
		m.EnemyParty.Zero()
	}
}

func (m *FrontierManager) currentMapLayoutID() constants.LayoutID {
	if m != nil && m.Session != nil && m.Session.Movement != nil && m.Session.Movement.MapView != nil {
		return m.Session.Movement.MapView.Header.LayoutID
	}
	return 0
}

// GetFrontierBrainSymbol satisface battle/state.FrontierPort delegando en GetFronterBrainSymbol.
func (m *FrontierManager) GetFrontierBrainSymbol() uint8 {
	return m.GetFronterBrainSymbol()
}

// ReducePlayerPartyToSelectedMons compacta el equipo del jugador a los Pokémon seleccionados en SelectedOrderFromParty
// (PBH: ReducePlayerPartyToSelectedMons en src/party_menu.c).
func (m *FrontierManager) ReducePlayerPartyToSelectedMons() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	var reduced storage.Party
	count := 0
	for i := 0; i < len(m.State.SelectedOrderFromParty); i++ {
		ord := m.State.SelectedOrderFromParty[i]
		if ord == 0 || int(ord-1) >= len(m.Session.Party.Mons) {
			continue
		}
		reduced.Mons[count] = m.Session.Party.Mons[ord-1]
		count++
	}
	if count > 0 {
		reduced.CalculateCount()
		*m.Session.Party = reduced
	}
}

func speciesInfo(snap *catalog.CatalogSnapshot, species constants.SpeciesID) model.SpeciesInfo {
	if snap == nil {
		return model.SpeciesInfo{}
	}
	return snap.Species[species]
}

func expForLevel(snap *catalog.CatalogSnapshot, rate constants.GrowthRate, level uint8) uint32 {
	if int(level) > constants.MaxLevel {
		level = constants.MaxLevel
	}
	if snap != nil {
		if tbl, ok := snap.ExperienceTables[rate]; ok {
			return tbl[level]
		}
	}
	tables := model.DefaultExperienceTables()
	return tables[rate][level]
}

func isBattleMoveStatus(snap *catalog.CatalogSnapshot, mv constants.Move) bool {
	if snap == nil || mv == constants.MoveNone {
		return true
	}
	return snap.GetMoveInfo(mv).Category == constants.DamageCategoryStatus
}
