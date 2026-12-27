// PBH Ref: include/constants/trainer_card.h

package constants

const (
	TrainerCardProfileLength  = 4
	TrainerCardStickerTypes   = 3
	NumLinkTrainerCardClasses = 8
)

// TrainerCardType identifica la versión/formato de la Tarjeta de Entrenador.
type TrainerCardType uint8

const (
	CardTypeFRLG TrainerCardType = iota
	CardTypeRS
	CardTypeEmerald
)

// MonIconTint identifica el tinte seleccionado para los iconos de Pokémon en la
// Tarjeta de Entrenador (campo de datos persistido y compartido entre jugadores).
type MonIconTint uint8

const (
	MonIconTintNormal MonIconTint = iota
	MonIconTintBlack
	MonIconTintPink
	MonIconTintSepia
)