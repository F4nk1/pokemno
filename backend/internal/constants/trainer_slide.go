// PBH Ref: include/constants/trainer_slide.h

package constants

// ComparisonOperator define los operadores de comparación para condiciones de
// disparo de diálogos/slides de entrenador en combate.
type ComparisonOperator uint8

const (
	LessThan ComparisonOperator = iota
	Equal
	GreaterThan
	LessThanOrEqual
	GreaterThanOrEqual
	NotEqual
)

// TrainerSlideType identifica los eventos de combate que disparan un slide/diálogo
// de entrenador.
type TrainerSlideType uint8

const (
	TrainerSlideNone TrainerSlideType = iota
	TrainerSlideBeforeFirstTurn
	TrainerSlidePlayerLandsFirstCriticalHit
	TrainerSlideEnemyLandsFirstCriticalHit
	TrainerSlidePlayerLandsFirstSuperEffectiveHit
	TrainerSlidePlayerLandsFirstSTABMove
	TrainerSlidePlayerLandsFirstDown
	TrainerSlideEnemyMonUnaffected
	TrainerSlideLastSwitchin
	TrainerSlideLastHalfHP
	TrainerSlideLastLowHP
	TrainerSlideMegaEvolution
	TrainerSlideZMove
	TrainerSlideDynamax
	TrainerSlideCount
)

const (
	TrainerSlidesPerArray = 8
	TrainerSlideArraySize = (int(TrainerSlideCount) + TrainerSlidesPerArray - 1) / TrainerSlidesPerArray
)

// TrainerSlideTarget identifica qué entrenador participa como emisor del slide.
type TrainerSlideTarget uint8

const (
	TrainerSlideTargetNone TrainerSlideTarget = iota
	TrainerSlideTargetTrainerA
	TrainerSlideTargetTrainerB
	TrainerSlideTargetTrainerPartner
)