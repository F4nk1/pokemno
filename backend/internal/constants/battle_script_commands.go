// PBH Ref: include/constants/battle_script_commands.h

package constants

// BattleScriptOpcode define todos los opcodes del intérprete de scripts de batalla.
type BattleScriptOpcode uint16

const (
	BScrOpAttackCanceler BattleScriptOpcode = iota
	BScrOpAccuracyCheck
	BScrOpPrintAttackString
	BScrOpPrintSelectionStringFromTable
	BScrOpCritCalc
	BScrOpDamageCalc
	BScrOpTypeCalc
	BScrOpMultiHitResultMessage
	BScrOpAttackAnimation
	BScrOpWaitAnimation
	BScrOpHealthBarUpdate
	BScrOpDataHPUpdate
	BScrOpCritMessage
	BScrOpEffectivenessSound
	BScrOpResultMessage
	BScrOpPrintString
	BScrOpPrintSelectionString
	BScrOpWaitMessage
	BScrOpPrintFromTable
	BScrOpSetPreAttackAdditionalEffect
	BScrOpSetAdditionalEffects
	BScrOpSetEffectPrimary
	BScrOpSetEffectSecondary
	BScrOpClearVolatile
	BScrOpTryFaintMon
	BScrOpDoFaintAnimation
	BScrOpClearEffectsOnFaint
	BScrOpJumpIfStatus
	BScrOpJumpIfVolatile
	BScrOpJumpIfAbility
	BScrOpJumpIfSideAffecting
	BScrOpJumpIfStat
	BScrOpJumpIfStatIgnoreContrary
	BScrOpJumpBasedOnType
	BScrOpGetExp
	BScrOpCheckTeamsLost
	BScrOpMoveValuesCleanup
	BScrOpSetMultiHit
	BScrOpDecrementMultiHit
	BScrOpGoto
	BScrOpJumpIfByte
	BScrOpJumpIfHalfword
	BScrOpJumpIfWord
	BScrOpJumpIfArrayEqual
	BScrOpJumpIfArrayNotEqual
	BScrOpSetByte
	BScrOpAddByte
	BScrOpSubByte
	BScrOpCopyArray
	BScrOpCopyArrayWithIndex
	BScrOpOrByte
	BScrOpOrHalfword
	BScrOpOrWord
	BScrOpBicByte
	BScrOpBicHalfword
	BScrOpBicWord
	BScrOpPause
	BScrOpWaitState
	BScrOpTrySelfConfusionDmgFormChange
	BScrOpReturn
	BScrOpEnd
	BScrOpEnd2
	BScrOpEnd3
	BScrOpSetChargingTurn
	BScrOpCall
	BScrOpSetRoost
	BScrOpJumpIfAbilityPresent
	BScrOpEndSelectionScript
	BScrOpPlayAnimation
	BScrOpPlayAnimationVar
	BScrOpJumpIfSemiInvulnerable
	BScrOpTrainerSlideIn
	BScrOpMoveEnd
	BScrOpSetHealBlock
	BScrOpReturnAtkToBall
	BScrOpGetSwitchedMonData
	BScrOpSwitchInDataUpdate
	BScrOpSwitchInAnim
	BScrOpJumpIfCantSwitch
	BScrOpOpenPartyScreen
	BScrOpSwitchHandleOrder
	BScrOpSwitchInEffects
	BScrOpSwitchInEvents
	BScrOpPlaySE
	BScrOpFanfare
	BScrOpPlayFaintCry
	BScrOpEndLinkBattle
	BScrOpReturnToBall
	BScrOpHandleLearnNewMove
	BScrOpYesNoBoxLearnMove
	BScrOpYesNoBoxStopLearningMove
	BScrOpHitAnimation
	BScrOpGetMoneyReward
	BScrOpUpdateBattlerMoves
	BScrOpSwapAttackerWithTarget
	BScrOpIncrementGameStat
	BScrOpDrawPartyStatusSummary
	BScrOpHidePartyStatusSummary
	BScrOpJumpToCalledMove
	BScrOpStatusAnimation
	BScrOpFutureSightTargetFailure
	BScrOpGetPossibleNextTarget
	BScrOpYesNoBox
	BScrOpCancelAllActions
	BScrOpSetGravity
	BScrOpRemoveItem
	BScrOpAtkNameInBuff1
	BScrOpDrawLvlUpBox
	BScrOpResetSentMonsValue
	BScrOpSetAtkToPlayer0
	BScrOpMakeVisible
	BScrOpRecordAbility
	BScrOpBufferMoveToLearn
	BScrOpJumpIfPlayerRan
	BScrOpHPThresholds
	BScrOpHPThresholds2
	BScrOpUseItemOnOpponent
	BScrOpSetProtectLike
	BScrOpTryExplosion
	BScrOpSetAtkHPToZero
	BScrOpJumpIfNextTargetValid
	BScrOpTryHealHalfHealth
	BScrOpSetFieldWeather
	BScrOpSetReflect
	BScrOpSetSeeded
	BScrOpManipulateDamage
	BScrOpTrySetRest
	BScrOpJumpIfUproarWakes
	BScrOpStockpile
	BScrOpStockpileToBaseDamage
	BScrOpStockpileToHPHeal
	BScrOpStatBuffChange
	BScrOpNormaliseBuffs
	BScrOpSetBide
	BScrOpTwoTurnMovesChargeStringAndAnimation
	BScrOpTryNonVolatileStatus
	BScrOpInitMultiHitString
	BScrOpForceRandomSwitch
	BScrOpTryConversionTypeChange
	BScrOpGivePayDayMoney
	BScrOpSetLightScreen
	BScrOpTryKO
	BScrOpCheckNonVolatileTrigger
	BScrOpCopyBideDmg
	BScrOpAnimateWildPokemonAfterFailedPokeBall
	BScrOpTryInfatuating
	BScrOpUpdateStatusIcon
	BScrOpSetMist
	BScrOpSetFocusEnergy
	BScrOpTransformDataExecution
	BScrOpSetSubstitute
	BScrOpMimicAttackCopy
	BScrOpSetCalledMove
	BScrOpDisableLastUsedAttack
	BScrOpTrySetEncore
	BScrOpPainSplitDmgCalc
	BScrOpSetTypeToRandomResistance
	BScrOpSetAlwaysHitFlag
	BScrOpCopyMovePermanently
	BScrOpSetTailwind
	BScrOpTrySpitePPReduce
	BScrOpHealPartyStatus
	BScrOpCurseTarget
	BScrOpTrySetSpikes
	BScrOpSetVolatile
	BScrOpTrySetPerishSong
	BScrOpJumpIfConfusedAndStatMaxed
	BScrOpSetEmbargo
	BScrOpPresentDamageCalculation
	BScrOpSetSafeguard
	BScrOpJumpIfNoPursuitSwitchDmg
	BScrOpTryActivateItem
	BScrOpHalveHP
	BScrOpCopyFoeStats
	BScrOpRapidSpinFree
	BScrOpRecoverBasedOnSunlight
	BScrOpSetStickyWeb
	BScrOpSelectFirstValidTarget
	BScrOpSetFutureAttack
	BScrOpTryDoBeatUp
	BScrOpSetSemiInvulnerableBit
	BScrOpTryMemento
	BScrOpSetForcedTarget
	BScrOpCureStatusWithMove
	BScrOpSetTorment
	BScrOpSetTaunt
	BScrOpTrySetHelpingHand
	BScrOpTrySwapItems
	BScrOpTryCopyAbility
	BScrOpTryWish
	BScrOpSetToxicSpikes
	BScrOpSetGastroAcid
	BScrOpSetYawn
	BScrOpSetRoom
	BScrOpTrySwapAbilities
	BScrOpTryImprison
	BScrOpSetStealthRock
	BScrOpTrySetVolatile
	BScrOpTrySetMagicCoat
	BScrOpTrySetSnatch
	BScrOpSwitchOutAbilities
	BScrOpJumpIfHasNoHP
	BScrOpPickup
	BScrOpSetTypeBasedHalvers
	BScrOpJumpIfSubstituteBlocks
	BScrOpTryRecycleItem
	BScrOpSetTypeToEnvironment
	BScrOpPursuitDoubles
	BScrOpSnatchSetBattlers
	BScrOpHandleBallThrow
	BScrOpGiveCaughtMon
	BScrOpTrySetCaughtMonDexFlags
	BScrOpDisplayDexInfo
	BScrOpTryGiveCaughtMonNick
	BScrOpSortBattlers
	BScrOpRemoveAttackerStatus1
	BScrOpFinishAction
	BScrOpFinishTurn
	BScrOpTrainerSlideOut
	BScrOpSetTelekinesis
	BScrOpSwapStatStages
	BScrOpAverageStats
	BScrOpJumpIfCaptivateAffected
	BScrOpSetNonVolatileStatus
	BScrOpTryOverwriteAbility

	// Expansion users, please don't use any of the unused commands.
	// They are reserved for expansion usage.
	// Use callnatives instead.
	BScrOpUnused1
	BScrOpUnused2
	BScrOpUnused3
	BScrOpUnused4
	BScrOpUnused5
	BScrOpUnused6
	BScrOpUnused7
	BScrOpUnused8
	BScrOpUnused9
	BScrOpUnused10
	BScrOpUnused11
	BScrOpUnused12
	BScrOpUnused13
	BScrOpUnused14
	BScrOpUnused15
	BScrOpUnused16
	BScrOpUnused17
	BScrOpUnused18
	BScrOpUnused19
	BScrOpUnused20
	BScrOpUnused21
	BScrOpUnused22
	BScrOpUnused23
	BScrOpUnused24
	BScrOpUnused25
	BScrOpUnused26
	BScrOpUnused27
	BScrOpUnused28
	BScrOpUnused29
	BScrOpUnused30
	BScrOpCallNative
)

// BattleScriptingOffset preserva los offsets originales de los campos de BattleScripting.
// En C eran macros de aritmética de punteros `(gBattleScripting + offset)`.
type BattleScriptingOffset uint8

const (
	SUnused0x00             BattleScriptingOffset = 0x00 // unused_0x00
	SUnused0x04             BattleScriptingOffset = 0x04 // unused_0x04
	SMultiHitString         BattleScriptingOffset = 0x08 // multihitString
	SExpCatch               BattleScriptingOffset = 0x0E // expOnCatch
	SUnused                 BattleScriptingOffset = 0x0F // unused
	SBAnimArg1              BattleScriptingOffset = 0x10 // animArg1
	SBAnimArg2              BattleScriptingOffset = 0x11 // animArg2
	SSavedStringID          BattleScriptingOffset = 0x12 // savedStringId
	SMoveEndState           BattleScriptingOffset = 0x14 // moveendState
	SSavedStatChanger       BattleScriptingOffset = 0x15 // savedStatChanger
	SShiftSwitched          BattleScriptingOffset = 0x16 // shiftSwitched
	SBattler                BattleScriptingOffset = 0x17 // battler
	SBAnimTurn              BattleScriptingOffset = 0x18 // animTurn
	SBAnimTargetsHit        BattleScriptingOffset = 0x19 // animTargetsHit
	SStatChanger            BattleScriptingOffset = 0x1A // statChanger
	SStatAnimPlayed         BattleScriptingOffset = 0x1B // statAnimPlayed
	SGiveExpState           BattleScriptingOffset = 0x1C // getexpState
	SBattleStyle            BattleScriptingOffset = 0x1D // battleStyle
	SLvlBoxState            BattleScriptingOffset = 0x1E // drawlvlupboxState
	SLearnMoveState         BattleScriptingOffset = 0x1F // learnMoveState
	SSavedBattler           BattleScriptingOffset = 0x20 // savedBattler
	SReshowMainState        BattleScriptingOffset = 0x21 // reshowMainState
	SReshowHelperState      BattleScriptingOffset = 0x22 // reshowHelperState
	SLvlUpHP                BattleScriptingOffset = 0x23 // levelUpHP
	SWindowsType            BattleScriptingOffset = 0x24 // windowsType
	SMultiplayerID          BattleScriptingOffset = 0x25 // multiplayerId
	SSpecialTrainerBtlType  BattleScriptingOffset = 0x26 // specialTrainerBattleType
	SMonCaught              BattleScriptingOffset = 0x27 // monCaught
	SSavedDmg               BattleScriptingOffset = 0x28 // savedDmg
	SUnused0x2C             BattleScriptingOffset = 0x2C // unused_0x2c
	SMoveEffect             BattleScriptingOffset = 0x2E // moveEffect
	SUnused0x30             BattleScriptingOffset = 0x30 // unused_0x30
	SIllusionNickHack       BattleScriptingOffset = 0x32 // illusionNickHack
	SFixedAbilityPopup      BattleScriptingOffset = 0x33 // fixedPopup
	SAbilityOverwrite       BattleScriptingOffset = 0x34 // abilityPopupOverwrite
	SSwitchCase             BattleScriptingOffset = 0x36 // switchCase
	SBerryOverride          BattleScriptingOffset = 0x37 // overrideBerryRequirements
	SStickyWebStatDrop      BattleScriptingOffset = 0x38 // stickyWebStatDrop
)

// BattleCommEntry identifica las entradas del array de comunicación de batalla.
// Nota: cMULTISTRING_CHOOSER y cMISS_TYPE en C eran alias hacia MultistringChooser y MissType.
type BattleCommEntry uint8

const (
	MultiuseState                   BattleCommEntry = 0
	CursorPosition                  BattleCommEntry = 1
	TaskID                          BattleCommEntry = 1 // task Id and cursor position share the same field
	SpritesInitState1               BattleCommEntry = 1 // shares the Id as well
	SpritesInitState2               BattleCommEntry = 2
	MoveEffectByte                  BattleCommEntry = 3
	ActionsConfirmedCount           BattleCommEntry = 4
	MultistringChooser              BattleCommEntry = 5
	MissType                        BattleCommEntry = 6
	MsgDisplay                      BattleCommEntry = 7
	BattleCommunicationEntriesCount BattleCommEntry = 8

	CMultistringChooser = MultistringChooser
	CMissType           = MissType
)

// BattleScriptBattler identifica el battler objetivo en comandos de scripts de batalla (BS_*).
type BattleScriptBattler uint8

const (
	BSTarget             BattleScriptBattler = 0
	BSAttacker           BattleScriptBattler = 1
	BSEffectBattler      BattleScriptBattler = 2
	BSFainted            BattleScriptBattler = 3
	BSAttackerWithPartner BattleScriptBattler = 4 // for Cmd_updatestatusicon
	BSFaintedMultiple1   BattleScriptBattler = 5 // for openpartyscreen
	BSFaintedMultiple2   BattleScriptBattler = 6 // for openpartyscreen
	BSBattler0           BattleScriptBattler = 7
	BSAttackerSide       BattleScriptBattler = 8 // for Cmd_jumpifability
	BSTargetSide         BattleScriptBattler = 9 // for Cmd_jumpifability
	BSScripting          BattleScriptBattler = 10
	BSPlayer1            BattleScriptBattler = 11
	BSOpponent1          BattleScriptBattler = 12
	BSPlayer2            BattleScriptBattler = 13 // for Cmd_updatestatusicon
	BSOpponent2          BattleScriptBattler = 14
	BSAbilityBattler     BattleScriptBattler = 15
	BSAttackerPartner    BattleScriptBattler = 16
)

// CompareOp identifica los operadores de comparación en scripts de batalla (CMP_*).
type CompareOp uint8

const (
	CmpEqual        CompareOp = 0
	CmpNotEqual     CompareOp = 1
	CmpGreaterThan  CompareOp = 2
	CmpLessThan     CompareOp = 3
	CmpCommonBits   CompareOp = 4
	CmpNoCommonBits CompareOp = 5
)

// Cmd_manipulatedamage
const Dmg1EighthTargetHP = 0 // Used by bad dreams

// Cmd_jumpifcantswitch
const SwitchIgnoreEscapePrevention = 1 << 7

// StatChangeFlag representa los flags para Cmd_statbuffchange.
type StatChangeFlag uint8

const (
	StatChangeAllowPtr           StatChangeFlag = 1 << 0 // If set, allow use of jumpptr. If not set and unable to raise/lower stats, jump to failInstr.
	StatChangeMirrorArmor        StatChangeFlag = 1 << 1 // Stat change redirection caused by Mirror Armor ability.
	StatChangeOnlyChecking       StatChangeFlag = 1 << 2 // Checks if the stat change can occur. Does not change stats or play stat change animation.
	StatChangeNotProtectAffected StatChangeFlag = 1 << 3
	StatChangeUpdateMoveEffect   StatChangeFlag = 1 << 4
	StatChangeCheckPrevention    StatChangeFlag = 1 << 5
	StatChangeCertain            StatChangeFlag = 1 << 6
)

// StatBitFlag representa los flags de stats para TryPlayStatChangeAnimation.
type StatBitFlag uint8

const (
	BitHP      StatBitFlag = 1 << 0
	BitAtk     StatBitFlag = 1 << 1
	BitDef     StatBitFlag = 1 << 2
	BitSpeed   StatBitFlag = 1 << 3
	BitSpAtk   StatBitFlag = 1 << 4
	BitSpDef   StatBitFlag = 1 << 5
	BitAcc     StatBitFlag = 1 << 6
	BitEvasion StatBitFlag = 1 << 7
)

// Flag for first argument to openpartyscreen.
const PartyScreenOptional = 1 << 7

type SetMoveEffectFlags uint8

const (
	NoFlags       SetMoveEffectFlags = 0
	EffectPrimary SetMoveEffectFlags = 1 << 0
	EffectCertain SetMoveEffectFlags = 1 << 1
)

type FaintBlockStates uint8

const (
	FaintBlockFinalGambit FaintBlockStates = iota
	FaintBlockCheckTargetFainted // Exits if target is not fainted
	FaintBlockEndNeutralizingGas
	// Destiny Bond and Grudge are tested first, but Faint Target's script plays first
	FaintBlockTryDestinyBond
	FaintBlockTryGrudge
	FaintBlockFaintTarget
	FaintBlockDoDestinyBond
	FaintBlockDoGrudge
	FaintBlockCount
)

type SwitchInCases uint8

const (
	BSwitchNormal SwitchInCases = iota
	BSwitchHit                  // dragon tail, circle throw
	BSwitchRedCard
)

type StatusTrigger uint8

const (
	TriggerOnMove StatusTrigger = iota
	TriggerOnAbility
	TriggerOnProtect
)

type TriggerOnFieldStatus uint8

const (
	OnAny TriggerOnFieldStatus = iota
	OnTerrain
	OnWeather
)

type HealthUpdate uint8

const (
	PassiveHPUpdate HealthUpdate = iota
	MoveDamageHPUpdate
)