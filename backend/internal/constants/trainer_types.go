// PBH Ref: include/constants/trainer_types.h
package constants

// TrainerType define el comportamiento de detección en overworld de un NPC entrenador.
type TrainerType uint8

const (
	TrainerTypeNone TrainerType = iota
	TrainerTypeNormal
	TrainerTypeSeeAllDirections
	TrainerTypeBuried
)