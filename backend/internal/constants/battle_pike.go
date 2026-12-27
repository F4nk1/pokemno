// PBH Ref: include/constants/battle_pike.h

package constants

const NumPikeRooms = 14

// PikeRoomType identifica los tipos de sala de la Sierpe Batalla (PIKE_ROOM_*).
type PikeRoomType uint8

const (
	PikeRoomSingleBattle PikeRoomType = 0
	PikeRoomHealFull     PikeRoomType = 1
	PikeRoomNPC          PikeRoomType = 2
	PikeRoomStatus       PikeRoomType = 3
	PikeRoomHealPart     PikeRoomType = 4
	PikeRoomWildMons     PikeRoomType = 5
	PikeRoomHardBattle   PikeRoomType = 6
	PikeRoomDoubleBattle PikeRoomType = 7
	PikeRoomBrain        PikeRoomType = 8
	NumPikeRoomTypes     PikeRoomType = 9
)

// PikeRoomChoice identifica la puerta elegida en la Sierpe Batalla.
type PikeRoomChoice uint8

const (
	PikeRoomLeft   PikeRoomChoice = 0
	PikeRoomCenter PikeRoomChoice = 1
	PikeRoomRight  PikeRoomChoice = 2
)

// PikeHint identifica las pistas sobre la siguiente sala (PIKE_HINT_*).
type PikeHint uint8

const (
	PikeHintNostalgia  PikeHint = 0
	PikeHintWhispering PikeHint = 1
	PikeHintPokemon    PikeHint = 2
	PikeHintPeople     PikeHint = 3
	PikeHintBrain      PikeHint = 4
)

// PikeStatusMon identifica el Pokémon que aplica el estado en la sala de estado.
type PikeStatusMon uint8

const (
	PikeStatusMonKirlia   PikeStatusMon = 0
	PikeStatusMonDusclops PikeStatusMon = 1
)

// PikeStatus identifica el estado aplicado en la sala de estado de la Sierpe.
type PikeStatus uint8

const (
	PikeStatusFreeze    PikeStatus = 0
	PikeStatusBurn      PikeStatus = 1
	PikeStatusToxic     PikeStatus = 2
	PikeStatusParalysis PikeStatus = 3
	PikeStatusSleep     PikeStatus = 4
)

// BattlePikeFunc identifica las funciones de sBattlePikeFunctions / CallBattlePikeFunction.
type BattlePikeFunc uint8

const (
	BattlePikeFuncSetRoomType           BattlePikeFunc = 0
	BattlePikeFuncGetData               BattlePikeFunc = 1
	BattlePikeFuncSetData               BattlePikeFunc = 2
	BattlePikeFuncIsFinalRoom           BattlePikeFunc = 3
	BattlePikeFuncSetRoomObjects        BattlePikeFunc = 4
	BattlePikeFuncGetRoomType           BattlePikeFunc = 5
	BattlePikeFuncSetInWildMonRoom      BattlePikeFunc = 6
	BattlePikeFuncClearInWildMonRoom    BattlePikeFunc = 7
	BattlePikeFuncSave                  BattlePikeFunc = 8
	BattlePikeFuncDummy1                BattlePikeFunc = 9
	BattlePikeFuncDummy2                BattlePikeFunc = 10
	BattlePikeFuncGetRoomStatus         BattlePikeFunc = 11
	BattlePikeFuncGetRoomStatusMon      BattlePikeFunc = 12
	BattlePikeFuncHealOneTwoMons        BattlePikeFunc = 13
	BattlePikeFuncBufferNPCMsg          BattlePikeFunc = 14
	BattlePikeFuncStatusScreenFlash     BattlePikeFunc = 15
	BattlePikeFuncIsIn                  BattlePikeFunc = 16
	BattlePikeFuncSetHintRoom           BattlePikeFunc = 17
	BattlePikeFuncGetHintRoomID         BattlePikeFunc = 18
	BattlePikeFuncGetRoomTypeHint       BattlePikeFunc = 19
	BattlePikeFuncClearTrainerIDs       BattlePikeFunc = 20
	BattlePikeFuncGetTrainerIntro       BattlePikeFunc = 21
	BattlePikeFuncGetQueenFightType     BattlePikeFunc = 22
	BattlePikeFuncHealMonsBeforeQueen   BattlePikeFunc = 23
	BattlePikeFuncSetHealRoomsDisabled  BattlePikeFunc = 24
	BattlePikeFuncIsPartyFullHealth     BattlePikeFunc = 25
	BattlePikeFuncSaveHeldItems         BattlePikeFunc = 26
	BattlePikeFuncResetHeldItems        BattlePikeFunc = 27
	BattlePikeFuncInit                  BattlePikeFunc = 28
)

// PikeData identifica los campos de datos de la Sierpe Batalla (PIKE_DATA_*).
type PikeData uint8

const (
	PikeDataPrize           PikeData = 0
	PikeDataWinStreak       PikeData = 1
	PikeDataRecordStreak    PikeData = 2
	PikeDataTotalStreaks    PikeData = 3
	PikeDataWinStreakActive PikeData = 4
)