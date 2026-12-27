// PBH Ref: include/constants/trainer_hill.h

package constants

// TrainerHillFloor identifica los pisos y áreas de Trainer Hill (base 1).
type TrainerHillFloor uint8

const (
	TrainerHill1F TrainerHillFloor = iota + 1
	TrainerHill2F
	TrainerHill3F
	TrainerHill4F
	TrainerHillRoof
	TrainerHillEntrance
)

// TrainerHillMode identifica el modo de desafío en Trainer Hill.
type TrainerHillMode uint8

const (
	HillModeNormal TrainerHillMode = iota
	HillModeVariety
	HillModeUnique
	HillModeExpert
	NumTrainerHillModes
)

const (
	NumTrainerHillFloors     = 4
	NumTrainerHillFloorsJP   = 2
	NumTrainerHillPrizeLists = 10
)

// TrainerHillFunc identifica las funciones de control/script de Trainer Hill.
type TrainerHillFunc uint8

const (
	TrainerHillFuncStart TrainerHillFunc = iota
	TrainerHillFuncGetOwnerState
	TrainerHillFuncGivePrize
	TrainerHillFuncCheckFinalTime
	TrainerHillFuncResumeTimer
	TrainerHillFuncSetLost
	TrainerHillFuncGetChallengeStatus
	TrainerHillFuncGetChallengeTime
	TrainerHillFuncGetAllFloorsUsed
	TrainerHillFuncGetInEReaderMode
	TrainerHillFuncInChallenge
	TrainerHillFuncPostBattleText
	TrainerHillFuncSetAllTrainerFlags
	TrainerHillFuncGetGameSaved
	TrainerHillFuncSetGameSaved
	TrainerHillFuncClearGameSaved
	TrainerHillFuncGetWon
	TrainerHillFuncSetMode
)

// TrainerHillText identifica los tipos de diálogo de entrenadores en Trainer Hill (base 2).
type TrainerHillText uint8

const (
	TrainerHillTextIntro TrainerHillText = iota + 2
	TrainerHillTextPlayerLost
	TrainerHillTextPlayerWon
	TrainerHillTextAfter
)

const (
	HillTrainersPerFloor     = 2
	NumTrainerHillTrainers   = NumTrainerHillFloors * HillTrainersPerFloor
	NumTrainerHillTrainersJP = NumTrainerHillFloorsJP * HillTrainersPerFloor
)

// TrainerHillPlayerStatus representa los valores devueltos por TrainerHillGetChallengeStatus.
type TrainerHillPlayerStatus uint8

const (
	TrainerHillPlayerStatusLost TrainerHillPlayerStatus = iota
	TrainerHillPlayerStatusECardScanned
	TrainerHillPlayerStatusNormal
)

const TrainerHillOTID uint32 = 0x10000000

// El mapa completo de cada piso de Trainer Hill es de 16x21.
// Los primeros 16x5 superiores corresponden a la zona de entrada/salida,
// y el bloque restante de 16x16 es la porción aleatorizada de la sala
// donde se ubican los entrenadores.
const (
	HillFloorWidth        = 16
	HillFloorHeightMain   = 16
	HillFloorHeightMargin = 5
	HillFloorHeight       = HillFloorHeightMain + HillFloorHeightMargin
)