// PBH Ref: include/constants/battle_pyramid.h

package constants

const (
	TotalPyramidRounds   = 20
	PickupItemsPerRound  = 10
	MaxPyramidTrainers   = 8

	// Each floor of the Battle Pyramid is 32x32 metatiles, subdivided into a 4x4 grid of 8x8 metatile squares.
	PyramidFloorSquaresWide = 4
	PyramidFloorSquaresHigh = 4
	NumPyramidFloorSquares  = PyramidFloorSquaresWide * PyramidFloorSquaresHigh
)

// PyramidHint identifica las pistas sobre el piso actual en la Pirámide Batalla (HINT_*).
type PyramidHint uint8

const (
	HintExitDirection               PyramidHint = 0
	HintRemainingItems              PyramidHint = 1
	HintRemainingTrainers           PyramidHint = 2
	HintExitShortRemainingTrainers  PyramidHint = 3
	HintExitShortRemainingItems     PyramidHint = 4
	HintExitMediumRemainingTrainers PyramidHint = 5
	HintExitMediumRemainingItems    PyramidHint = 6
	HintExitFarRemainingTrainers    PyramidHint = 7
	HintExitFarRemainingItems       PyramidHint = 8
)

// PyramidObjType identifica los tipos de objeto en un piso de la Pirámide.
type PyramidObjType uint8

const (
	ObjTrainers PyramidObjType = 0
	ObjItems    PyramidObjType = 1
)

// PyramidObjPositions define los patrones de colocación de entrenadores/objetos.
type PyramidObjPositions uint8

const (
	ObjPositionsUniform           PyramidObjPositions = 0
	ObjPositionsInAndNearEntrance PyramidObjPositions = 1
	ObjPositionsInAndNearExit     PyramidObjPositions = 2
	ObjPositionsNearEntrance      PyramidObjPositions = 3
	ObjPositionsNearExit          PyramidObjPositions = 4
)

// BattlePyramidFunc identifica las funciones de sBattlePyramidFunctions / CallBattlePyramidFunction.
type BattlePyramidFunc uint8

const (
	BattlePyramidFuncInit            BattlePyramidFunc = 0
	BattlePyramidFuncGetData         BattlePyramidFunc = 1
	BattlePyramidFuncSetData         BattlePyramidFunc = 2
	BattlePyramidFuncSave            BattlePyramidFunc = 3
	BattlePyramidFuncSetPrize        BattlePyramidFunc = 4
	BattlePyramidFuncGivePrize       BattlePyramidFunc = 5 // unused
	BattlePyramidFuncSeedFloor       BattlePyramidFunc = 6
	BattlePyramidFuncSetItem         BattlePyramidFunc = 7
	BattlePyramidFuncHideItem        BattlePyramidFunc = 8
	BattlePyramidFuncSetTrainers     BattlePyramidFunc = 9
	BattlePyramidFuncShowHintText    BattlePyramidFunc = 10
	BattlePyramidFuncUpdateStreak    BattlePyramidFunc = 11 // unused
	BattlePyramidFuncCurrentLocation BattlePyramidFunc = 12
	BattlePyramidFuncUpdateLight     BattlePyramidFunc = 13
	BattlePyramidFuncClearHeldItems  BattlePyramidFunc = 14
	BattlePyramidFuncSetFloorPalette BattlePyramidFunc = 15
	BattlePyramidFuncStartMenu       BattlePyramidFunc = 16 // unused
	BattlePyramidFuncRestoreParty    BattlePyramidFunc = 17
)

// PyramidData identifica los campos de datos de la Pirámide Batalla (PYRAMID_DATA_*).
type PyramidData uint8

const (
	PyramidDataPrize              PyramidData = 0
	PyramidDataWinStreak          PyramidData = 1
	PyramidDataWinStreakActive    PyramidData = 2
	PyramidDataWinStreak50        PyramidData = 3 // the below streak data are redundant with the above when frontier.lvlMode is correct
	PyramidDataWinStreakOpen      PyramidData = 4
	PyramidDataWinStreakActive50  PyramidData = 5
	PyramidDataWinStreakActiveOpen PyramidData = 6
	PyramidDataTrainerFlags       PyramidData = 7
)

// PyramidLightAction define la acción de actualización del radio de luz.
type PyramidLightAction uint8

const (
	PyramidLightSetRadius  PyramidLightAction = 0
	PyramidLightIncrRadius PyramidLightAction = 1
)

// PyramidLocation identifica la ubicación del jugador respecto a la Pirámide Batalla.
type PyramidLocation uint8

const (
	PyramidLocationNone  PyramidLocation = 0 // Not in the Pyramid
	PyramidLocationFloor PyramidLocation = 1
	PyramidLocationTop   PyramidLocation = 2
)