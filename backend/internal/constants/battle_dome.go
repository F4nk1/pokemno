// PBH Ref: include/constants/battle_dome.h

package constants

// DomeRound identifica las rondas del Torneo de la Cúpula Batalla (DOME_ROUND*).
type DomeRound uint8

const (
	DomeRound1      DomeRound = 0
	DomeRound2      DomeRound = 1
	DomeSemifinal   DomeRound = 2
	DomeFinal       DomeRound = 3
	DomeRoundsCount DomeRound = 4
)

const (
	// DomeTournamentTrainersCount (16) se define en include/constants/global.h.
	DomeTournamentTrainersCount = 16
	DomeTournamentMatchesCount = DomeTournamentTrainersCount - 1
	DomeBattlePartySize        = 2
)

// DomeMatchOutcome representa el resultado de un combate en la Cúpula.
type DomeMatchOutcome uint8

const (
	DomePlayerWonMatch  DomeMatchOutcome = 1
	DomePlayerLostMatch DomeMatchOutcome = 2
	DomePlayerRetired   DomeMatchOutcome = 9
)

// BattleDomeFunc identifica las operaciones de la Cúpula Batalla (BATTLE_DOME_FUNC_*).
type BattleDomeFunc uint8

const (
	BattleDomeFuncInit                  BattleDomeFunc = 0
	BattleDomeFuncGetData               BattleDomeFunc = 1
	BattleDomeFuncSetData               BattleDomeFunc = 2
	BattleDomeFuncGetRoundText          BattleDomeFunc = 3
	BattleDomeFuncGetOpponentName       BattleDomeFunc = 4
	BattleDomeFuncInitOpponentParty     BattleDomeFunc = 5
	BattleDomeFuncShowOpponentInfo      BattleDomeFunc = 6
	BattleDomeFuncShowTourneyTree       BattleDomeFunc = 7
	BattleDomeFuncShowPrevTourneyTree   BattleDomeFunc = 8
	BattleDomeFuncSetOpponentID         BattleDomeFunc = 9
	BattleDomeFuncSetOpponentGfx        BattleDomeFunc = 10
	BattleDomeFuncShowStaticTourneyTree BattleDomeFunc = 11
	BattleDomeFuncResolveWinners        BattleDomeFunc = 12
	BattleDomeFuncSave                  BattleDomeFunc = 13
	BattleDomeFuncIncrementStreak       BattleDomeFunc = 14
	BattleDomeFuncSetTrainers           BattleDomeFunc = 15
	BattleDomeFuncResetSketch           BattleDomeFunc = 16
	BattleDomeFuncRestoreHeldItems      BattleDomeFunc = 17
	BattleDomeFuncReduceParty           BattleDomeFunc = 18
	BattleDomeFuncCompareSeeds          BattleDomeFunc = 19
	BattleDomeFuncGetWinnerName         BattleDomeFunc = 20
	BattleDomeFuncInitResultsTree       BattleDomeFunc = 21
	BattleDomeFuncInitTrainers          BattleDomeFunc = 22
)

// DomeData identifica los campos de datos de la Cúpula Batalla (DOME_DATA_*).
type DomeData uint8

const (
	DomeDataWinStreak            DomeData = 0
	DomeDataWinStreakActive      DomeData = 1
	DomeDataAttemptedSingles50   DomeData = 2
	DomeDataAttemptedSinglesOpen DomeData = 3
	DomeDataHasWonSingles50      DomeData = 4
	DomeDataHasWonSinglesOpen    DomeData = 5
	DomeDataAttemptedChallenge   DomeData = 6
	DomeDataHasWonChallenge      DomeData = 7
	DomeDataSelectedMons         DomeData = 8
	DomeDataPrevTourneyType      DomeData = 9
)

// ID for Exit/Cancel on the tourney tree.
const TourneyTreeCloseButton = 31

// TourneyTreeSelection representa la selección en el árbol del torneo.
type TourneyTreeSelection uint8

const (
	TourneyTreeSelectedClose   TourneyTreeSelection = 0
	TourneyTreeNoSelection     TourneyTreeSelection = 1
	TourneyTreeSelectedTrainer TourneyTreeSelection = 2
	TourneyTreeSelectedMatch   TourneyTreeSelection = 3
)

// InfoCardMode define los modos de visualización de la tarjeta del torneo.
type InfoCardMode uint8

const (
	InfoCardNextOpponent InfoCardMode = 0
	InfoCardTrainer      InfoCardMode = 1
	InfoCardMatch        InfoCardMode = 2
)

// InfoCardInput identifica las entradas de navegación sobre las tarjetas de info.
type InfoCardInput uint8

const (
	InfoCardInputNone     InfoCardInput = 0
	TrainerCardInputUp    InfoCardInput = 1
	TrainerCardInputDown  InfoCardInput = 2
	TrainerCardInputLeft  InfoCardInput = 3
	TrainerCardInputRight InfoCardInput = 4
	MatchCardInputUp      InfoCardInput = 5
	MatchCardInputDown    InfoCardInput = 6
	MatchCardInputLeft    InfoCardInput = 7
	MatchCardInputRight   InfoCardInput = 8
	InfoCardInputAB       InfoCardInput = 9
)

// CardMoveFlag controla el desplazamiento visual de las tarjetas del torneo.
type CardMoveFlag uint8

const (
	CardAlternateSlot CardMoveFlag = 1 << 0 // When set, uses an alternate slot to store the incoming card sprites
	MoveCardRight     CardMoveFlag = 1 << 1
	MoveCardDown      CardMoveFlag = 1 << 2
	MoveCardLeft      CardMoveFlag = 1 << 3
	MoveCardUp        CardMoveFlag = 1 << 4
	MoveCard                       = MoveCardRight | MoveCardDown | MoveCardLeft | MoveCardUp
)

// DomeWinText identifica los textos de sBattleDomeWinTexts.
type DomeWinText uint8

const (
	DomeTextNoWinnerYet    DomeWinText = 0
	DomeTextWonUsingMove   DomeWinText = 1
	DomeTextChampUsingMove DomeWinText = 2
	DomeTextWonOnForfeit   DomeWinText = 3
	DomeTextChampOnForfeit DomeWinText = 4
	DomeTextWonNoMoves     DomeWinText = 5
	DomeTextChampNoMoves   DomeWinText = 6
)

// Offsets/start positions within sBattleDomeOpponentStatsTexts.
const (
	DomeTextTwoGoodStats = 0
	DomeTextOneGoodStat  = 15
	DomeTextTwoBadStats  = 21
	DomeTextOneBadStat   = 36
	DomeTextWellBalanced = 42

	DomeTextHP    = 0
	DomeTextAtk   = 5
	DomeTextDef   = 9
	DomeTextSpeed = 12
	DomeTextSpAtk = 14
)

// MovePointType determina los puntos de estilo de combate en la Cúpula Batalla.
type MovePointType uint8

const (
	MovePointsCombo     MovePointType = 0  // Moves that work well in combination: moves that cause or are affected by weather/terrain, Stockpile+, entry hazards, sleep inflictions & effects benefiting from it, offensive boosts of a single stat with at least two stages or at least two stats, and several other effects
	MovePointsStatRaise MovePointType = 1
	MovePointsStatLower MovePointType = 2
	MovePointsRare      MovePointType = 3  // Moves that appear in less than 5% of levelup learnsets
	MovePointsHeal      MovePointType = 4  // Moves that heal
	MovePointsRisky     MovePointType = 5  // Move effects deemed risky by the Emerald developers (excluding High Jump Kick and others for some reason)
	MovePointsStatus    MovePointType = 6  // Moves that cause status effects without dealing damage
	MovePointsDmg       MovePointType = 7  // Moves that deal damage (BP > 0)
	MovePointsDef       MovePointType = 8  // Moves like screens, accuracy-lowers or evasiveness-raisers, (special) defense raisers, protect etc.
	MovePointsAccurate  MovePointType = 9  // Moves with 100% accuracy (or that are guaranteed hits)
	MovePointsPowerful  MovePointType = 10 // Moves with 100 BP or more
	MovePointsPopular   MovePointType = 11 // TM/HM moves with 90 BP or more or those that raise a single offensive stat by at least 2 stages
	MovePointsLuck      MovePointType = 12 // Move effects that depend on luck and moves with Accuracy of <= 50%
	MovePointsStrong    MovePointType = 13 // Moves with 90 BP or more
	MovePointsLowPP     MovePointType = 14 // Moves with 5 PP or less
	MovePointsEffect    MovePointType = 15 // Moves with additional effects
	NumMovePointTypes   MovePointType = 16
)

// DomeBattleStyle identifica los estilos de combate para sBattleDomeOpponentStyleTexts.
type DomeBattleStyle uint8

const (
	DomeBattleStyleRisky           DomeBattleStyle = 0
	DomeBattleStyleStall           DomeBattleStyle = 1
	DomeBattleStyleVaried          DomeBattleStyle = 2
	DomeBattleStyleComboHigh       DomeBattleStyle = 3
	DomeBattleStyleRareMoves       DomeBattleStyle = 4
	DomeBattleStyleRareMove        DomeBattleStyle = 5
	DomeBattleStyleHP              DomeBattleStyle = 6
	DomeBattleStyleStorePower      DomeBattleStyle = 7
	DomeBattleStyleEnfeebleLow     DomeBattleStyle = 8
	DomeBattleStyleLuck            DomeBattleStyle = 9
	DomeBattleStyleRegal           DomeBattleStyle = 10
	DomeBattleStyleLowPP           DomeBattleStyle = 11
	DomeBattleStyleStatusAtk       DomeBattleStyle = 12
	DomeBattleStyleEndure          DomeBattleStyle = 13
	DomeBattleStyleStatus          DomeBattleStyle = 14
	DomeBattleStyleStraightforward DomeBattleStyle = 15
	DomeBattleStyleAggressive      DomeBattleStyle = 16
	DomeBattleStyleDef             DomeBattleStyle = 17
	DomeBattleStyleEnfeebleHigh    DomeBattleStyle = 18
	DomeBattleStylePopularPower    DomeBattleStyle = 19
	DomeBattleStyleComboLow        DomeBattleStyle = 20
	DomeBattleStyleAccurate        DomeBattleStyle = 21
	DomeBattleStylePowerful        DomeBattleStyle = 22
	DomeBattleStyleAtkOverDef      DomeBattleStyle = 23
	DomeBattleStyleDefOverAtk      DomeBattleStyle = 24
	DomeBattleStylePopularStrong   DomeBattleStyle = 25
	DomeBattleStyleEffects         DomeBattleStyle = 26
	DomeBattleStyleBalanced        DomeBattleStyle = 27
	DomeBattleStyleUnused1         DomeBattleStyle = 28
	DomeBattleStyleUnused2         DomeBattleStyle = 29
	DomeBattleStyleUnused3         DomeBattleStyle = 30
	DomeBattleStyleUnused4         DomeBattleStyle = 31
	NumBattleStyles                DomeBattleStyle = 32
)