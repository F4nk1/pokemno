// PBH Ref: include/constants/battle_tent.h

package constants

const (
	TentMinLevel = 30

	// The number of battles in each Battle Tent challenge.
	// Battle Tent equivalent of FRONTIER_STAGES_PER_CHALLENGE.
	TentStagesPerChallenge = 3
)

// VerdanturfTentFunc identifica las funciones de la Carpa Batalla de Pueblo Verdegal.
type VerdanturfTentFunc uint8

const (
	VerdanturfTentFuncInit             VerdanturfTentFunc = 0
	VerdanturfTentFuncGetPrize         VerdanturfTentFunc = 1
	VerdanturfTentFuncSetPrize         VerdanturfTentFunc = 2
	VerdanturfTentFuncSetOpponentGfx   VerdanturfTentFunc = 3
	VerdanturfTentFuncGetOpponentIntro VerdanturfTentFunc = 4
	VerdanturfTentFuncSave             VerdanturfTentFunc = 5
	VerdanturfTentFuncSetRandomPrize   VerdanturfTentFunc = 6
	VerdanturfTentFuncGivePrize        VerdanturfTentFunc = 7
)

// FallarborTentFunc identifica las funciones de la Carpa Batalla de Pueblo Pardal.
type FallarborTentFunc uint8

const (
	FallarborTentFuncInit            FallarborTentFunc = 0
	FallarborTentFuncGetPrize        FallarborTentFunc = 1
	FallarborTentFuncSetPrize        FallarborTentFunc = 2
	FallarborTentFuncSave            FallarborTentFunc = 3
	FallarborTentFuncSetRandomPrize  FallarborTentFunc = 4
	FallarborTentFuncGivePrize       FallarborTentFunc = 5
	FallarborTentFuncGetOpponentName FallarborTentFunc = 6
)

// SlateportTentFunc identifica las funciones de la Carpa Batalla de Ciudad Portual.
type SlateportTentFunc uint8

const (
	SlateportTentFuncInit                 SlateportTentFunc = 0
	SlateportTentFuncGetPrize             SlateportTentFunc = 1
	SlateportTentFuncSetPrize             SlateportTentFunc = 2
	SlateportTentFuncSave                 SlateportTentFunc = 3
	SlateportTentFuncSetRandomPrize       SlateportTentFunc = 4
	SlateportTentFuncGivePrize            SlateportTentFunc = 5
	SlateportTentFuncSelectRentMons       SlateportTentFunc = 6
	SlateportTentFuncSwapRentMons         SlateportTentFunc = 7
	SlateportTentFuncGenerateOpponentMons SlateportTentFunc = 8
	SlateportTentFuncGenerateRentalMons   SlateportTentFunc = 9
)