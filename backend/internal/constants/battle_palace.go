// PBH Ref: include/constants/battle_palace.h

package constants

// BattlePalaceFunc identifica las operaciones del Palacio Batalla (BATTLE_PALACE_FUNC_*).
type BattlePalaceFunc uint8

const (
	BattlePalaceFuncInit             BattlePalaceFunc = 0
	BattlePalaceFuncGetData          BattlePalaceFunc = 1
	BattlePalaceFuncSetData          BattlePalaceFunc = 2
	BattlePalaceFuncGetCommentID     BattlePalaceFunc = 3
	BattlePalaceFuncSetOpponent      BattlePalaceFunc = 4
	BattlePalaceFuncGetOpponentIntro BattlePalaceFunc = 5
	BattlePalaceFuncIncrementStreak  BattlePalaceFunc = 6
	BattlePalaceFuncSave             BattlePalaceFunc = 7
	BattlePalaceFuncSetPrize         BattlePalaceFunc = 8
	BattlePalaceFuncGivePrize        BattlePalaceFunc = 9
)

// PalaceData identifica los campos de datos del Palacio Batalla (PALACE_DATA_*).
type PalaceData uint8

const (
	PalaceDataPrize           PalaceData = 0
	PalaceDataWinStreak       PalaceData = 1
	PalaceDataWinStreakActive PalaceData = 2
)

// PalaceMoveGroup define la preferencia de grupo de movimientos según naturaleza en el Palacio Batalla.
type PalaceMoveGroup uint8

const (
	PalaceMoveGroupAttack  PalaceMoveGroup = 0
	PalaceMoveGroupDefense PalaceMoveGroup = 1
	PalaceMoveGroupSupport PalaceMoveGroup = 2
)