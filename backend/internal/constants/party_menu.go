// PBH Ref: include/constants/party_menu.h
package constants

// Sentinels de selección de slot del equipo/PC.
const (
	PCMonChosen        uint8 = 0xFE
	PartyNothingChosen uint8 = 0xFF
)

// PartyAilment representa el estado alterado resumido de un Pokémon en el equipo.
type PartyAilment uint8

const (
	AilmentNone PartyAilment = iota
	AilmentPSN
	AilmentPRZ
	AilmentSLP
	AilmentFRZ
	AilmentBRN
	AilmentPKRS
	AilmentFNT
	AilmentFRB
)

// PartyMenuType identifica el contexto de gameplay en el que se solicita elegir un Pokémon del equipo.
type PartyMenuType uint8

const (
	PartyMenuTypeField PartyMenuType = iota
	PartyMenuTypeInBattle
	PartyMenuTypeContest
	PartyMenuTypeChooseMon
	PartyMenuTypeChooseHalf // multi battles, eReader battles, and some battle facilities
	PartyMenuTypeMultiShowcase
	PartyMenuTypeDaycare
	PartyMenuTypeMoveRelearner
	PartyMenuTypeUnionRoomRegister // trading board
	PartyMenuTypeUnionRoomTrade    // trading board
	PartyMenuTypeSpinTrade         // Unused beta for Gen IV's Spin Trade
	PartyMenuTypeMinigame
	PartyMenuTypeStorePyramidHeldItems
)

// PartyAction identifica la acción de gameplay solicitada sobre un Pokémon del equipo.
type PartyAction uint8

const (
	PartyActionChooseMon PartyAction = iota
	PartyActionSendOut
	PartyActionCantSwitch
	PartyActionUseItem
	PartyActionAbilityPrevents
	PartyActionGiveItem
	PartyActionGivePCItem // Unused. Not possible to give non-mail items directly from PC
	PartyActionGiveMailboxMail
	PartyActionSwitch
	PartyActionSwitching
	PartyActionSoftboiled
	PartyActionChooseAndClose
	PartyActionMoveTutor
	PartyActionMinigame
	PartyActionSendMonToBox
	PartyActionChooseFaintedMon
)

// PartyMessage identifica los códigos de mensaje/feedback de acciones del equipo.
type PartyMessage uint8

const (
	PartyMsgChooseMon PartyMessage = iota
	PartyMsgChooseMonOrCancel
	PartyMsgChooseMonAndConfirm
	PartyMsgMoveToWhere
	PartyMsgTeachWhichMon
	PartyMsgUseOnWhichMon
	PartyMsgGiveToWhichMon
	PartyMsgNothingToCut
	PartyMsgCantSurfHere
	PartyMsgAlreadySurfing
	PartyMsgCurrentTooFast
	PartyMsgEnjoyCycling
	PartyMsgAlreadyInUse
	PartyMsgCantUseHere
	PartyMsgNoMonForBattle
	PartyMsgChooseMon2
	PartyMsgNotEnoughHP
	PartyMsgXMonsAreNeeded
	PartyMsgMonsCantBeSame
	PartyMsgNoSameHoldItems
	PartyMsgUnused
	PartyMsgDoWhatWithMon
	PartyMsgRestoreWhichMove
	PartyMsgBoostPPWhichMove
	PartyMsgDoWhatWithItem
	PartyMsgDoWhatWithMail
	PartyMsgAlreadyHoldingOne
	PartyMsgWhichAppliance
	PartyMsgChooseSecondFusion
	PartyMsgNoPokemon
	PartyMsgChooseMonForBox
	PartyMsgMoveItemWhere

	PartyMsgNone PartyMessage = 127
)

// PartyBoxDesc identifica los estados de elegibilidad/orden mostrados por slot del equipo.
type PartyBoxDesc uint8

const (
	PartyBoxDescNoUse PartyBoxDesc = iota
	PartyBoxDescAble3
	PartyBoxDescFirst
	PartyBoxDescSecond
	PartyBoxDescThird
	PartyBoxDescFourth
	PartyBoxDescAble
	PartyBoxDescNotAble
	PartyBoxDescAble2
	PartyBoxDescNotAble2
	PartyBoxDescLearned
	PartyBoxDescHave
	PartyBoxDescDontHave
)

// PCMonSelectionType identifica el propósito de selección de un Pokémon desde las cajas del PC.
type PCMonSelectionType uint8

const (
	SelectPCMonNormal PCMonSelectionType = iota
	SelectPCMonTrade // Also used for Lotad / Seedot size check
	SelectPCMonDaycare
	SelectPCMonMoveTutor
	SelectPCMonMoveDeleter
	SelectPCMonMoveRelearner
)

// CanMoveBeLearned representa el resultado de comprobar si un Pokémon puede aprender un movimiento (MT/MO/Tutor).
type CanMoveBeLearned uint8

const (
	CanLearnMove CanMoveBeLearned = iota
	CannotLearnMove
	AlreadyKnowsMove
	CannotLearnMoveIsEgg
)