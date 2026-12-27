// PBH Ref: include/constants/trade.h

package constants

// TradeSide identifica el lado participante en un intercambio.
type TradeSide uint8

const (
	TradePlayer TradeSide = iota
	TradePartner
)

// InGameTradeID identifica los intercambios con NPCs dentro del juego.
type InGameTradeID uint8

const (
	InGameTradeSeedot InGameTradeID = iota
	InGameTradePlusle
	InGameTradeHorsea
	InGameTradeMeowth
	// FRLG
	InGameTradeMrMime
	InGameTradeJynx
	InGameTradeNidoran
	InGameTradeFarfetchd
	InGameTradeNidorinoa
	InGameTradeLickitung
	InGameTradeElectrode
	InGameTradeTangela
	InGameTradeSeel
)

// TradeEligibility representa los valores de retorno de CanTradeSelectedMon y CanSpinTradeMon.
type TradeEligibility uint8

const (
	CanTradeMon TradeEligibility = iota
	CantTradeLastMon
	CantTradeNational
	CantTradeEggYet
	CantTradeInvalidMon
	CantTradePartnerEggYet
)

// TradeMonValidity representa los valores de retorno de CheckValidityOfTradeMons.
type TradeMonValidity uint8

const (
	PlayerMonInvalid TradeMonValidity = iota
	BothMonsValid
	PartnerMonInvalid
)

// TradeReadiness representa los valores de retorno de GetGameProgressForLinkTrade.
type TradeReadiness uint8

const (
	TradeBothPlayersReady TradeReadiness = iota
	TradePlayerNotReady
	TradePartnerNotReady
)

// URTradeMsg son los índices de mensajes para sUnionRoomTradeMessages.
type URTradeMsg uint8

const (
	URTradeMsgNone URTradeMsg = iota
	URTradeMsgNotMonPartnerWants
	URTradeMsgNotEgg
	URTradeMsgMonCantBeTradedNow
	URTradeMsgMonCantBeTraded
	URTradeMsgPartnersMonCantBeTraded
	URTradeMsgEggCantBeTraded
	URTradeMsgPartnerCantAcceptMon
	URTradeMsgCantTradeWithPartner1
	URTradeMsgCantTradeWithPartner2
)

// TradeBoardRegisterResult representa los valores de retorno de CanRegisterMonForTradingBoard.
type TradeBoardRegisterResult uint8

const (
	CanRegisterMon TradeBoardRegisterResult = iota
	CantRegisterMonNow
	CantRegisterMon
	CantRegisterEgg
)