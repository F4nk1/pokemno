// PBH Ref: include/constants/battle_tower.h

package constants

// BattleTowerFunc identifica las funciones de la Torre Batalla.
type BattleTowerFunc uint8

const (
	BattleTowerFuncInit               BattleTowerFunc = 0
	BattleTowerFuncGetData            BattleTowerFunc = 1
	BattleTowerFuncSetData            BattleTowerFunc = 2
	BattleTowerFuncSetOpponent        BattleTowerFunc = 3
	BattleTowerFuncSetBattleWon       BattleTowerFunc = 4
	BattleTowerFuncGiveRibbons        BattleTowerFunc = 5
	BattleTowerFuncSave               BattleTowerFunc = 6
	BattleTowerFuncGetOpponentIntro   BattleTowerFunc = 7
	BattleTowerFuncNOP                BattleTowerFunc = 8
	BattleTowerFuncNOP2               BattleTowerFunc = 9
	BattleTowerFuncLoadPartners       BattleTowerFunc = 10
	BattleTowerFuncPartnerMsg         BattleTowerFunc = 11
	BattleTowerFuncLoadLinkOpponents  BattleTowerFunc = 12
	BattleTowerFuncTryCloseLink       BattleTowerFunc = 13
	BattleTowerFuncSetPartnerGfx      BattleTowerFunc = 14
	BattleTowerFuncSetInterviewData   BattleTowerFunc = 15
	BattleTowerFuncGetOpponentIntro2  BattleTowerFunc = 16
)

// TowerData identifica los campos de datos de la Torre Batalla.
// Nota: se preserva el inicio en 1 (sin entrada 0).
type TowerData uint8

const (
	TowerDataWinStreak       TowerData = 1
	TowerDataWinStreakActive TowerData = 2
	TowerDataLvlMode         TowerData = 3
)

// PartnerMsgID identifica los mensajes mostrados por posibles compañeros
// en la sala de compañeros de combate múltiple de la Torre Batalla.
type PartnerMsgID uint8

const (
	PartnerMsgIDIntro   PartnerMsgID = 0
	PartnerMsgIDMon1    PartnerMsgID = 1
	PartnerMsgIDMon2Ask PartnerMsgID = 2
	PartnerMsgIDAccept  PartnerMsgID = 3
	PartnerMsgIDReject  PartnerMsgID = 4
)

// BattleTowerLinkAction identifica los códigos de comunicación con el compañero en Link Multi.
type BattleTowerLinkAction uint8

const (
	BattleTowerLinkContinue BattleTowerLinkAction = 0
	BattleTowerLinkRetire   BattleTowerLinkAction = 1
)

// BattleTowerLinkStat identifica el estado resultante de comunicación en Link Multi.
type BattleTowerLinkStat uint8

const (
	BattleTowerLinkStatContinue     BattleTowerLinkStat = 0
	BattleTowerLinkStatBothRetire   BattleTowerLinkStat = 1
	BattleTowerLinkStatMemberRetire BattleTowerLinkStat = 2
	BattleTowerLinkStatLeaderRetire BattleTowerLinkStat = 3
)