// PBH Ref: include/constants/mystery_gift.h
package constants

// MysteryGiftCardQuery identifica las consultas de estadísticas de una Wonder Card.
type MysteryGiftCardQuery uint8

const (
	GetNumStamps MysteryGiftCardQuery = iota
	GetMaxStamps
	GetCardBattlesWon
	GetCardBattlesLost
	GetCardNumTrades
)

// WonderCardStat identifica los índices de estadísticas almacenadas en una Wonder Card.
type WonderCardStat uint8

const (
	CardStatBattlesWon WonderCardStat = iota
	CardStatBattlesLost
	CardStatNumTrades
	CardStatNumStamps
	CardStatMaxStamps
)

// WonderCardType representa los valores del campo type de una Wonder Card.
type WonderCardType uint8

const (
	CardTypeGift     WonderCardType = iota // Normal "Wonder Card"
	CardTypeStamp                          // "Stamp Card"
	CardTypeLinkStat                       // Referred to as the "Battle Card", shows battle and trade stats
	CardTypeCount
)

// MysteryGiftSendType representa los valores del campo sendType de Wonder Card/News.
type MysteryGiftSendType uint8

const (
	SendTypeDisallowed MysteryGiftSendType = iota
	SendTypeAllowed
	SendTypeAllowedAlways
)

// MysteryGiftCardCompare representa los valores de retorno de MysteryGift_CompareCardFlags.
type MysteryGiftCardCompare uint8

const (
	HasNoCard MysteryGiftCardCompare = iota
	HasSameCard
	HasDiffCard
)

// The number of battles needed to be recorded on a Battle Card to win a prize.
const RequiredCardBattles = 3

// WonderStampField identifica los dos campos de 16 bits de un sello (32 bits en total):
// los primeros 16 bits son la especie y los segundos 16 bits son el ID.
type WonderStampField uint8

const (
	StampSpecies WonderStampField = iota
	StampID
)

// Constantes generales de Wonder Card y Wonder News.
const (
	// Number of different types/colors of Wonder Card and News backgrounds.
	NumWonderBGs = 8

	MaxWonderCardStat = 999

	WonderCardFlagOffset = 1000
)

// WonderNewsReward representa el estado de recompensa al enviar/recibir Wonder News.
type WonderNewsReward uint8

const (
	NewsRewardNone WonderNewsReward = iota
	NewsRewardRecvSmall
	NewsRewardRecvBig
	NewsRewardWaiting
	NewsRewardSentSmall
	NewsRewardSentBig
	NewsRewardAtMax
)