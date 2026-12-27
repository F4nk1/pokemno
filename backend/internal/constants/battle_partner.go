// PBH Ref: include/constants/battle_partner.h

package constants

// BattlePartnerID identifica los compañeros de combate (PARTNER_*).
type BattlePartnerID uint8

const (
	PartnerNone   BattlePartnerID = 0
	PartnerSteven BattlePartnerID = 1
	PartnerCount  BattlePartnerID = 2
)