// PBH Ref: include/constants/frontier_util.h
package constants

// FrontierTextType identifica el tipo de texto contextual de un combate del Frente Batalla.
type FrontierTextType uint8

const (
	FrontierBeforeText FrontierTextType = iota
	FrontierPlayerLostText
	FrontierPlayerWonText
)

// FrontierBrainStatus representa los valores de retorno de GetFrontierBrainStatus.
type FrontierBrainStatus uint8

const (
	FrontierBrainNotReady FrontierBrainStatus = iota
	FrontierBrainSilver
	FrontierBrainGold
	FrontierBrainStreak     // for encountering the brain after getting both symbols
	FrontierBrainStreakLong // for encountering the brain after getting both symbols
)

// FrontierUtilFunc identifica las subfunciones de utilidad invocadas por scripts del Frente Batalla.
type FrontierUtilFunc uint8

const (
	FrontierUtilFuncGetStatus FrontierUtilFunc = iota
	FrontierUtilFuncGetData
	FrontierUtilFuncSetData
	FrontierUtilFuncSetPartyOrder
	FrontierUtilFuncSoftReset
	FrontierUtilFuncSetTrainers
	FrontierUtilFuncSaveParty
	FrontierUtilFuncResultsWindow
	FrontierUtilFuncCheckAirTVShow
	FrontierUtilFuncGetBrainStatus
	FrontierUtilFuncIsBrain
	FrontierUtilFuncGiveBattlePoints
	FrontierUtilFuncGetFacilitySymbols
	FrontierUtilFuncGiveFacilitySymbol
	FrontierUtilFuncCheckBattleType
	FrontierUtilFuncCheckIneligible
	FrontierUtilFuncCheckVisitTrainer
	FrontierUtilFuncIncrementStreak
	FrontierUtilFuncRestoreHeldItems
	FrontierUtilFuncSaveBattle
	FrontierUtilFuncBufferTrainerName
	FrontierUtilFuncResetSketchMoves
	FrontierUtilFuncSetBrainObject
)

// FrontierDataField identifica los campos consultables/modificables del estado del desafío del Frente Batalla.
type FrontierDataField uint8

const (
	FrontierDataChallengeStatus FrontierDataField = iota
	FrontierDataLvlMode
	FrontierDataBattleNum
	FrontierDataPaused
	FrontierDataSelectedMonOrder
	FrontierDataBattleOutcome
	FrontierDataRecordDisabled
	FrontierDataHeardBrainSpeech
)

// FrontierStreakFlag es la máscara de bits de rachas activas por instalación y modalidad del Frente Batalla.
type FrontierStreakFlag uint32

const (
	StreakTowerSingles50 FrontierStreakFlag = 1 << iota
	StreakTowerSinglesOpen
	StreakDomeSingles50
	StreakDomeSinglesOpen
	StreakPalaceSingles50
	StreakPalaceSinglesOpen
	StreakArena50
	StreakArenaOpen
	StreakFactorySingles50
	StreakFactorySinglesOpen
	StreakPike50
	StreakPikeOpen
	StreakPyramid50
	StreakPyramidOpen
	StreakTowerDoubles50
	StreakTowerDoublesOpen
	StreakTowerMultis50
	StreakTowerMultisOpen
	StreakTowerLinkMultis50
	StreakTowerLinkMultisOpen
	StreakDomeDoubles50
	StreakDomeDoublesOpen
	StreakPalaceDoubles50
	StreakPalaceDoublesOpen
	StreakFactoryDoubles50
	StreakFactoryDoublesOpen
)