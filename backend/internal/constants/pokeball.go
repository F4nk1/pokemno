// PBH Ref: include/constants/pokeball.h
package constants

// PokeBall identifica el tipo de Poké Ball usada para capturar o almacenar un Pokémon.
type PokeBall uint8

const (
	BallStrange PokeBall = iota
	BallPoke
	BallGreat
	BallUltra
	BallMaster
	BallPremier
	BallHeal
	BallNet
	BallNest
	BallDive
	BallDusk
	BallTimer
	BallQuick
	BallRepeat
	BallLuxury
	BallLevel
	BallLure
	BallMoon
	BallFriend
	BallLove
	BallFast
	BallHeavy
	BallDream
	BallSafari
	BallSport
	BallPark
	BallBeast
	BallCherish
	PokeBallCount
)