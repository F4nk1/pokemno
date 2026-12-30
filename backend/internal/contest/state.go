// PBH Ref: include/contest.h, include/pokeblock.h, include/berry_blender.h, include/global.h
// (struct Pokeblock, ContestWinner, Contest, ContestantStatus, ContestAppealMoveResults,
// ContestAIInfo, ContestExcitement, ContestFinalStandings, ContestTV)
// Encapsula todo el estado persistente y efímero de Concursos, Pokécubos, Licuabayas y
// Condiciones del PokéNav sin variables globales mutables.
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/world"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// ContestStringID identifica las cadenas de estado de exhibición de Concursos
// (PBH: enum CONTEST_STRING_* en include/contest.h:7-72).
type ContestStringID uint8

const (
	ContestStringMoreConscious        ContestStringID = 0
	ContestStringNoAppeal             ContestStringID = 1
	ContestStringSettleDown           ContestStringID = 2
	ContestStringObliviousToOthers    ContestStringID = 3
	ContestStringLessAware            ContestStringID = 4
	ContestStringStoppedCaring        ContestStringID = 5
	ContestStringStartleAttempt       ContestStringID = 6
	ContestStringDazzleAttempt        ContestStringID = 7
	ContestStringJudgeLookAway2       ContestStringID = 8
	ContestStringUnnerveAttempt       ContestStringID = 9
	ContestStringNervous              ContestStringID = 10
	ContestStringUnnerveWaiting       ContestStringID = 11
	ContestStringTauntWell            ContestStringID = 12
	ContestStringRegainedForm         ContestStringID = 13
	ContestStringJamWell              ContestStringID = 14
	ContestStringHustleStandout       ContestStringID = 15
	ContestStringWorkHardUnnoticed    ContestStringID = 16
	ContestStringWorkBefore           ContestStringID = 17
	ContestStringAppealNotWell        ContestStringID = 18
	ContestStringWorkPreceding        ContestStringID = 19
	ContestStringAppealNotWell2       ContestStringID = 20
	ContestStringAppealNotShownWell   ContestStringID = 21
	ContestStringAppealSlightlyWell   ContestStringID = 22
	ContestStringAppealPrettyWell     ContestStringID = 23
	ContestStringAppealExcellently    ContestStringID = 24
	ContestStringAppealDud            ContestStringID = 25
	ContestStringAppealNotVeryWell    ContestStringID = 26
	ContestStringAppealSlightlyWell2  ContestStringID = 27
	ContestStringAppealPrettyWell2    ContestStringID = 28
	ContestStringAppealVeryWell       ContestStringID = 29
	ContestStringAppealExcellently2   ContestStringID = 30
	ContestStringSameTypeGood         ContestStringID = 31
	ContestStringDiffTypeGood         ContestStringID = 32
	ContestStringStoodOutAsMuch       ContestStringID = 33
	ContestStringNotAsWell            ContestStringID = 34
	ContestStringConditionRose        ContestStringID = 35
	ContestStringHotStatus            ContestStringID = 36
	ContestStringMoveUpLine           ContestStringID = 37
	ContestStringMoveBackLine         ContestStringID = 38
	ContestStringScrambleOrder        ContestStringID = 39
	ContestStringJudgeExpectantly2    ContestStringID = 40
	ContestStringWentOverWell         ContestStringID = 41
	ContestStringWentOverVeryWell     ContestStringID = 42
	ContestStringAppealComboExcellent ContestStringID = 43
	ContestStringAvertGaze            ContestStringID = 44
	ContestStringAvoidSeeing          ContestStringID = 45
	ContestStringNotFazed             ContestStringID = 46
	ContestStringLittleDistracted     ContestStringID = 47
	ContestStringAttemptStartle       ContestStringID = 48
	ContestStringLookedDown           ContestStringID = 49
	ContestStringTurnedBack           ContestStringID = 50
	ContestStringUtterCry             ContestStringID = 51
	ContestStringLeaptUp              ContestStringID = 52
	ContestStringTrippedOver          ContestStringID = 53
	ContestStringMessedUp2            ContestStringID = 54
	ContestStringFailedTargetNervous  ContestStringID = 55
	ContestStringFailedAnyoneNervous  ContestStringID = 56
	ContestStringIgnored              ContestStringID = 57
	ContestStringNoConditionImprove   ContestStringID = 58
	ContestStringBadConditionWeak     ContestStringID = 59
	ContestStringUnaffected           ContestStringID = 60
	ContestStringAttractedAttention   ContestStringID = 61
	ContestStringNone                 ContestStringID = 255
)

// ContestWinner almacena un cuadro ganador de Concurso en la Sala o el Museo de Calagua
// (PBH: struct ContestWinner en include/global.h).
type ContestWinner struct {
	Personality uint32
	OTID        uint32
	Species     constants.SpeciesID
	ContestCat  constants.ContestCategory
	MonName     string
	TrainerName string
	ContestRank constants.ContestRank
	IsShiny     bool
}

// ContestantStatus almacena el estado turno a turno de cada uno de los 4 concursantes
// (PBH: struct ContestantStatus en include/contest.h:158-206).
type ContestantStatus struct {
	BaseAppeal                 int16
	Appeal                     int16
	PointTotal                 int16
	CurrMove                   constants.Move
	PrevMove                   constants.Move
	MoveCategory               constants.ContestCategory
	Ranking                    uint8
	MoveRepeatCount            uint8
	NoMoreTurns                bool
	Nervous                    bool
	NumTurnsSkipped            uint8
	Condition                  int8 // condición en puntos (0, 10, 20, 30; estrellas = Condition / 10)
	Jam                        uint8
	JamReduction               uint8
	Resistant                  bool
	Immune                     bool
	MoreEasilyStartled         bool
	UsedRepeatableMove         bool
	ConditionMod               model.ConditionChange // ConditionNoChange, ConditionGain, ConditionLose
	TurnOrderMod               uint8                 // 1: definido, 2: aleatorio
	TurnOrderModAction         uint8                 // 1: primero, 2: último, 3: aleatorio
	TurnSkipped                bool
	Exploded                   bool
	OverrideCategoryExcitement bool
	AppealTripleCondition      bool
	JamSafetyCount             uint8
	EffectStringID             ContestStringID
	EffectStringID2            ContestStringID
	RepeatedMove               bool
	CompletedComboFlag         bool
	HasJudgesAttention         bool
	JudgesAttentionWasRemoved  bool
	UsedComboMove              bool
	CompletedCombo             uint8
	ComboAppealBonus           uint8
	RepeatJam                  uint8
	NextTurnOrder              uint8
	AttentionLevel             uint8
	ContestantAnimTarget       uint8
}

// ContestAppealResults resume los sustos y nerviosismo producidos por la exhibición en curso
// (PBH: struct ContestAppealMoveResults en include/contest.h:208-216).
type ContestAppealResults struct {
	TurnOrder     [constants.ContestantCount]uint8
	Jam           int16
	Jam2          int16
	JamQueue      [5]uint8
	UnnervedPokes [constants.ContestantCount]uint8
	Contestant    uint8
}

// ContestExcitement almacena el entusiasmo y bloqueo de aplauso del turno
// (PBH: struct ContestExcitement en include/contest.h:236-242).
type ContestExcitement struct {
	MoveExcitement        int8
	Frozen                bool
	Freezer               uint8
	ExcitementAppealBonus int8
}

// ContestFinalStandings representa el registro ordenado de clasificación final
// (PBH: struct ContestFinalStandings en include/contest.h:252-258).
type ContestFinalStandings struct {
	TotalPoints  int32
	Round1Points int32
	Random       int32
	Contestant   int32
}

// ContestTV captura las métricas de un concurso para los programas de TV (PBH: struct ContestTV).
type ContestTV struct {
	Appeals          [constants.ContestNumAppeals]constants.Move
	Move             constants.Move
	WinnerFlags      uint8
	LoserFlags       uint8
	MadeAppeal       bool
	MadeExcitingMove bool
}

// ContestSessionState agrupa el estado en curso de un concurso de 5 exhibiciones
// (PBH: struct Contest + globals gContestMons/gContestMon*Points).
type ContestSessionState struct {
	Active            bool
	Category          constants.ContestCategory
	Rank              constants.ContestRank
	PlayerMoveChoice  uint8
	AppealNumber      uint8
	TurnNumber        uint8
	CurrentContestant uint8
	ApplauseLevel     int8
	PrevTurnOrder     [constants.ContestantCount]uint8
	TurnOrder         [constants.ContestantCount]uint8
	MoveHistory       [constants.ContestNumAppeals][constants.ContestantCount]constants.Move
	ExcitementHistory [constants.ContestNumAppeals][constants.ContestantCount]int8

	Contestants       [constants.ContestantCount]model.ContestOpponent
	Status            [constants.ContestantCount]ContestantStatus
	Round1Points      [constants.ContestantCount]int16
	Round2Points      [constants.ContestantCount]int16
	AppealPointTotals [constants.ContestantCount]int16
	TotalPoints       [constants.ContestantCount]int16
	FinalStandings    [constants.ContestantCount]uint8
	PlayerMonIndex    uint8
	PartyIndex        uint8
	AppealResults     ContestAppealResults
	Excitement        ContestExcitement
	TV                [constants.ContestantCount]ContestTV
}

// ContestState reúne el estado persistible y de sesión de Concursos, Pokécubos y Licuabayas por jugador
// (PBH: SaveBlock1.pokeblocks, contestWinners, berryBlenderRecords, contestLinkResults + sesión activa).
type ContestState struct {
	// Persistentes (SaveBlock1 / SaveBlock2)
	Pokeblocks          [constants.PokeblocksCount]Pokeblock
	ContestWinners      [constants.NumContestWinners]ContestWinner
	BerryBlenderRecords [3]uint32                                                           // 2, 3 y 4 jugadores (en centésimas de RPM, ej. 12345 = 123.45 RPM)
	ContestLinkResults  [constants.ContestCategoriesCount][constants.ContestantCount]uint16 // [cat][placing], tope 9999 en PBH

	// Flags/variables de enlace y ganador reciente (sin globales mutables)
	LinkContestFlags        constants.LinkContestFlag
	LinkLeaderIndex         uint8
	NumLinkPlayers          uint8
	IsLinkContest           bool
	CurContestWinner        ContestWinner
	CurWinnerIsForArtist    bool
	CurWinnerSaveIdx        uint8
	HighestRibbonRank       uint8
	ContestRNG              rng.Sfc32State
	LastPokeblockMonID      uint8
	LastPokeblockGain       int16
	LastBufferedTrainerName string
	LastBufferedMonName     string
	LastBufferedSpeciesName string

	// Sesión de concurso activa
	Run ContestSessionState
}

// NewContestState inicializa un estado limpio de Concursos/Pokécubos con RNG dedicado.
func NewContestState(seed uint32) *ContestState {
	st := &ContestState{
		ContestRNG: rng.LocalRandomSeed(seed),
	}
	for i := range st.Run.Status {
		st.Run.Status[i].EffectStringID = ContestStringNone
		st.Run.Status[i].EffectStringID2 = ContestStringNone
	}
	return st
}

// ContestManager coordina los subsistemas de P11 sobre la sesión del jugador.
type ContestManager struct {
	State      *ContestState
	Session    *world.WorldSession
	Profile    *player.Profile
	PCStorage  *storage.PokemonStorage
	ContestCfg config.ContestConfig
}

// NewContestManager crea un gestor de P11 conectado a la sesión y perfil del jugador.
func NewContestManager(
	st *ContestState,
	sess *world.WorldSession,
	prof *player.Profile,
	pc *storage.PokemonStorage,
) *ContestManager {
	if st == nil {
		st = NewContestState(1)
	}
	return &ContestManager{
		State:      st,
		Session:    sess,
		Profile:    prof,
		PCStorage:  pc,
		ContestCfg: config.DefaultContestConfig(),
	}
}

func (m *ContestManager) ws() *wstate.WorldState {
	if m != nil && m.Session != nil {
		return m.Session.State
	}
	return nil
}

func (m *ContestManager) snapshot() *catalog.CatalogSnapshot {
	if m != nil && m.Session != nil {
		return m.Session.Snapshot
	}
	return nil
}

func (m *ContestManager) mainRNG() *rng.RNG {
	if m != nil && m.Session != nil && m.Session.RNG != nil {
		return m.Session.RNG
	}
	return rng.New(1)
}
