// PBH Ref: include/constants/difficulty.h

package constants

// DifficultyLevel identifica el nivel de dificultad del juego.
type DifficultyLevel uint8

const (
	DifficultyEasy   DifficultyLevel = iota
	DifficultyNormal                 // If you rename this, the word "Normal" in fprint_trainers must be replaced with the new difficulty name.
	DifficultyHard
	DifficultyCount
)

const (
	DifficultyMin DifficultyLevel = 0
	DifficultyMax                 = DifficultyCount - 1
)