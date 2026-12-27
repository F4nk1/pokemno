// PBH Ref: include/constants/battle_z_move_effects.h

package constants

// ZEffect identifica los efectos secundarios de los movimientos Z de estado.
type ZEffect uint8

const (
	ZEffectNone ZEffect = iota
	ZEffectResetStats
	ZEffectAllStatsUp1
	ZEffectBoostCrits
	ZEffectFollowMe
	ZEffectCurse
	ZEffectRecoverHP
	ZEffectRestoreReplacementHP

	ZEffectAtkUp1
	ZEffectDefUp1
	ZEffectSpdUp1
	ZEffectSpAtkUp1
	ZEffectSpDefUp1
	ZEffectAccUp1
	ZEffectEvsnUp1

	ZEffectAtkUp2
	ZEffectDefUp2
	ZEffectSpdUp2
	ZEffectSpAtkUp2
	ZEffectSpDefUp2
	ZEffectAccUp2
	ZEffectEvsnUp2

	ZEffectAtkUp3
	ZEffectDefUp3
	ZEffectSpdUp3
	ZEffectSpAtkUp3
	ZEffectSpDefUp3
	ZEffectAccUp3
	ZEffectEvsnUp3
)