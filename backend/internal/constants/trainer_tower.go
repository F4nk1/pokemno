// PBH Ref: include/constants/trainer_tower.h
package constants

// TrainerTowerChallengeType identifica el modo de desafío de la Torre Desafío (Trainer Tower).
// Mixed challenges use one of the above 3 for each floor.
type TrainerTowerChallengeType uint8

const (
	ChallengeTypeSingle TrainerTowerChallengeType = iota
	ChallengeTypeDouble
	ChallengeTypeKnockout
	ChallengeTypeMixed

	NumTowerChallengeTypes
)

// TrainerTowerChallengeStatus representa el estado del desafío en curso.
type TrainerTowerChallengeStatus uint8

const (
	TTChallengeStatusLost   TrainerTowerChallengeStatus = iota
	TTChallengeStatusUnk                                // Never set, possibly e-Card related
	TTChallengeStatusNormal                             // Not started or ongoing
)

// TrainerTowerPrize identifica las recompensas de la Torre Desafío.
type TrainerTowerPrize uint8

const (
	TTPrizeHPUp TrainerTowerPrize = iota
	TTPrizeProtein
	TTPrizeIron
	TTPrizeCarbos
	TTPrizeCalcium
	TTPrizeZinc
	TTPrizeBrightPowder
	TTPrizeWhiteHerb
	TTPrizeMentalHerb
	TTPrizeChoiceBand
	TTPrizeKingsRock
	TTPrizeScopeLens
	TTPrizeMetalCoat
	TTPrizeDragonScale
	TTPrizeUpGrade
)

const (
	MaxTrainerTowerFloors uint8  = 8
	MaxTrainersPerFloor   uint8  = 3
	TrainerTowerMaxTime   uint32 = 215999 // 60 * 60 * 60 - 1
)

// TrainerTowerFunc identifica las subfunciones especiales de scripts de la Torre Desafío.
type TrainerTowerFunc uint8

const (
	TrainerTowerFuncInitFloor TrainerTowerFunc = iota
	TrainerTowerFuncGetSpeech
	TrainerTowerFuncDoBattle
	TrainerTowerFuncGetChallengeType
	TrainerTowerFuncClearedFloor
	TrainerTowerFuncGetFloorCleared
	TrainerTowerFuncStartChallenge
	TrainerTowerFuncGetOwnerState
	TrainerTowerFuncGivePrize
	TrainerTowerFuncCheckFinalTime
	TrainerTowerFuncResumeTimer
	TrainerTowerFuncSetLost
	TrainerTowerFuncGetChallengeStatus
	TrainerTowerFuncGetTime
	TrainerTowerFuncShowResults
	TrainerTowerFuncCloseResults
	TrainerTowerFuncCheckDoubles
	TrainerTowerFuncGetNumFloors
	TrainerTowerFuncShouldWarpToCounter
	TrainerTowerFuncEncounterMusic
	TrainerTowerFuncGetBeatChallenge
)

// TrainerTowerText identifica el tipo de diálogo de un entrenador en la Torre Desafío.
type TrainerTowerText uint8

const (
	TrainerTowerTextIntro TrainerTowerText = 2 + iota
	TrainerTowerTextPlayerLost
	TrainerTowerTextPlayerWon
	TrainerTowerTextAfter
)