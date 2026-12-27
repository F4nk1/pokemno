// PBH Ref: include/constants/daycare.h

package constants

// ParentCompatibility representa las puntuaciones de compatibilidad entre padres en la guardería.
type ParentCompatibility uint8

const (
	ParentsIncompatible     ParentCompatibility = 0
	ParentsLowCompatibility ParentCompatibility = 20
	ParentsMedCompatibility ParentCompatibility = 50
	ParentsMaxCompatibility ParentCompatibility = 70
)

// DaycareState identifica el estado de la guardería.
type DaycareState uint8

const (
	DaycareNoMons DaycareState = iota
	DaycareEggWaiting
	DaycareOneMon
	DaycareTwoMons
)

const (
	EggGenderMale uint16 = 0x8000 // used to create a male egg from a female-only parent species (e.g. Nidoran)

	DaycareLevelMenuExit uint8 = 5
	DaycareExitedLevelMenu uint8 = 2 // would be redundant with above if GF had used the same value

	// Array buffers
	EggMovesArrayCount = 19
)

// EggHatchLevel replica la macro EGG_HATCH_LEVEL sin acoplar package constants a config.
// Equivalente en C: ((P_EGG_HATCH_LEVEL >= GEN_4) ? 1 : 5)
func EggHatchLevel(peggHatchLevelGen Gen) uint8 {
	if peggHatchLevelGen >= Gen4 {
		return 1
	}
	return 5
}

// EggLvlUpMovesArrayCount replica la macro EGG_LVL_UP_MOVES_ARRAY_COUNT sin acoplar a otros módulos.
// Equivalente en C: (MAX_LEVEL_UP_MOVES > 50 ? MAX_LEVEL_UP_MOVES : 50)
func EggLvlUpMovesArrayCount(maxLevelUpMoves int) int {
	if maxLevelUpMoves > 50 {
		return maxLevelUpMoves
	}
	return 50
}