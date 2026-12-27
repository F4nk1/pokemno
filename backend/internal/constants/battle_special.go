// PBH Ref: include/constants/battle_special.h

package constants

// MultiBattleType identifica los tipos y flags para combates múltiples especiales.
type MultiBattleType uint8

const (
	MultiBattle2Vs2        MultiBattleType = 0
	MultiBattle2VsWild     MultiBattleType = 1
	MultiBattle2Vs1        MultiBattleType = 2
	MultiBattleChooseMons  MultiBattleType = 0x80
)