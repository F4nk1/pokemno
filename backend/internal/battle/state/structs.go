// PBH Ref: include/battle.h, include/battle_main.h, include/battle_util.h, include/battle_gimmick.h, include/battle_setup.h, include/trainer_slide.h, include/global.berry.h
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// BattleAction identifica la acción elegida por un combatiente en el turno (PBH: B_ACTION_* en include/battle.h:39-57).
type BattleAction uint8

const (
	BActionUseMove              BattleAction = 0
	BActionUseItem              BattleAction = 1
	BActionSwitch               BattleAction = 2
	BActionRun                  BattleAction = 3
	BActionSafariWatchCarefully BattleAction = 4
	BActionSafariBall           BattleAction = 5
	BActionSafariPokeblock      BattleAction = 6
	BActionSafariGoNear         BattleAction = 7
	BActionSafariRun            BattleAction = 8
	BActionWallyThrow           BattleAction = 9
	BActionExecScript           BattleAction = 10
	BActionTryFinish            BattleAction = 11
	BActionFinished             BattleAction = 12
	BActionCancelPartner        BattleAction = 12 // al elegir acción
	BActionNothingFainted       BattleAction = 13 // al elegir acción
	BActionUnk14                BattleAction = 14
	BActionDebug                BattleAction = 20
	BActionThrowBall            BattleAction = 21 // botón R para lanzar última Ball
	BActionNone                 BattleAction = 0xFF
)

// Constantes auxiliares de include/battle.h.
const (
	AIHistoryMoveCount            = 3
	BattleScriptsStackCapacity    = 8
	BattleCallbacksStackCapacity  = 8
	SavedBattlerStackCapacity     = 5
	DynamicTypeMask               = (1 << 6) - 1
	FDynamicTypeIgnorePhysicality = 1 << 6
	FDynamicTypeSet               = 1 << 7
	StatBuffNegative              = 0x80
	RematchesCount                = 5
	DmgRollPercentLo              = 85
	DmgRollPercentHi              = 100
	CriticalHitBlocked            = -1
	CriticalHitAlways             = -2
	SkyDropNoTarget               = 0xFF
	SkyDropReleasedTarget         = 0xFE
	ActiveGimmickPartySize        = constants.PartySize
	BattleBufferLinkSize          = 0x1000
)

// Gimmick identifica las mecánicas especiales activables en combate (PBH: enum Gimmick en include/battle_gimmick.h:4-12).
type Gimmick uint8

const (
	GimmickNone Gimmick = iota
	GimmickMega
	GimmickUltraBurst
	GimmickZMove
	GimmickDynamax
	GimmickTera
	GimmicksCount
)

// BattleIntroState define los 20 estados de la fase de introducción del combate (PBH: enum BattleIntroStates en include/battle_main.h:28-50).
type BattleIntroState uint8

const (
	BattleIntroStateGetMonData BattleIntroState = iota
	BattleIntroStateLoopBattlerData
	BattleIntroStatePrepareBGSlide
	BattleIntroStateWaitForBGSlide
	BattleIntroStateDrawSprites
	BattleIntroStateDrawPartySummary
	BattleIntroStateWaitForPartySummary
	BattleIntroStateIntroText
	BattleIntroStateWaitForIntroText
	BattleIntroStateTrainerSendOutText
	BattleIntroStateWaitForTrainerSendOutText
	BattleIntroStateTrainer1SendOutAnim
	BattleIntroStateTrainer2SendOutAnim
	BattleIntroStateWaitForTrainer2SendOutAnim
	BattleIntroStateWaitForWildBattleText
	BattleIntroStatePrintPlayerSendOutText
	BattleIntroStateWaitForPlayerSendOutText
	BattleIntroStatePrintPlayer1SendOutText
	BattleIntroStatePrintPlayer2SendOutText
	BattleIntroStateSetDexAndBattleVars
)

// FirstTurnEventsState define los 11 estados previos al primer turno (PBH: enum FirstTurnEventsStates en include/battle_main.h:52-65).
type FirstTurnEventsState uint8

const (
	FirstTurnEventsStart FirstTurnEventsState = iota
	FirstTurnEventsOverworldWeather
	FirstTurnEventsTerrain
	FirstTurnEventsStartingStatus
	FirstTurnEventsTotemBoost
	FirstTurnSwitchInEvents
	FirstTurnFaintedBattlers
	FirstTurnEventsTrainerSlideA
	FirstTurnEventsTrainerSlideB
	FirstTurnEventsTrainerSlidePartner
	FirstTurnEventsEnd
)

// MoveLimitation es la máscara de restricciones para CheckMoveLimitations (PBH: MOVE_LIMITATION_* en include/battle_util.h:7-24).
type MoveLimitation uint16

const (
	MoveLimitationZeroMove     MoveLimitation = 1 << 0
	MoveLimitationPP           MoveLimitation = 1 << 1
	MoveLimitationDisabled     MoveLimitation = 1 << 2
	MoveLimitationTormented    MoveLimitation = 1 << 3
	MoveLimitationTaunt        MoveLimitation = 1 << 4
	MoveLimitationImprison     MoveLimitation = 1 << 5
	MoveLimitationEncore       MoveLimitation = 1 << 6
	MoveLimitationChoiceItem   MoveLimitation = 1 << 7
	MoveLimitationAssaultVest  MoveLimitation = 1 << 8
	MoveLimitationGravity      MoveLimitation = 1 << 9
	MoveLimitationHealBlock    MoveLimitation = 1 << 10
	MoveLimitationBelch        MoveLimitation = 1 << 11
	MoveLimitationThroatChop   MoveLimitation = 1 << 12
	MoveLimitationStuffCheeks  MoveLimitation = 1 << 13
	MoveLimitationCantUseTwice MoveLimitation = 1 << 14
	MoveLimitationPlaceholder  MoveLimitation = 1 << 15
	MoveLimitationsAll         MoveLimitation = 0xFFFF
)

// ResultOption controla si una comprobación dispara scripts o solo consulta (PBH: enum ResultOption en include/battle_util.h:27-32).
type ResultOption uint8

const (
	ResultCheckTrigger ResultOption = iota
	ResultAICheck
	ResultRunScript
)

// FieldEffectCase selecciona el tipo de efecto de campo inicial (PBH: enum FieldEffectCases en include/battle_util.h:34-39).
type FieldEffectCase uint8

const (
	FieldEffectTrainerStatuses FieldEffectCase = iota
	FieldEffectOverworldTerrain
	FieldEffectOverworldWeather
)

// AbilityEffect identifica el momento de disparo en AbilityBattleEffects (PBH: enum AbilityEffect en include/battle_util.h:41-64).
type AbilityEffect uint8

const (
	AbilityEffectEndTurn AbilityEffect = iota
	AbilityEffectMoveEndAttacker
	AbilityEffectColorChange // Color Change / Berserk / Anger Shell
	AbilityEffectMoveEnd
	AbilityEffectImmunity
	AbilityEffectSynchronize
	AbilityEffectAtkSynchronize
	AbilityEffectFormChangeOnHit
	AbilityEffectMoveEndOther
	AbilityEffectMoveEndFoesFainted // Moxie / Battle Bond / Magician
	AbilityEffectTeraShift
	AbilityEffectNeutralizingGas
	AbilityEffectUnnerve
	AbilityEffectOnSwitchIn
	AbilityEffectSwitchInFormChange
	AbilityEffectCommander // Commander / Hospitality / Costar
	AbilityEffectOnWeather
	AbilityEffectOnTerrain
	AbilityEffectOpportunist
)

// ItemEffect clasifica el resultado de ItemBattleEffects (PBH: enum ItemEffect en include/battle_util.h:66-74).
type ItemEffect uint8

const (
	ItemNoEffect ItemEffect = iota
	ItemStatusChange
	ItemEffectOther
	ItemPPChange
	ItemHPChange
	ItemStatsChange
)

// ImmunityHealStatusOutcome clasifica el estado curado por habilidad inmune (PBH: enum ImmunityHealStatusOutcome en include/battle_util.h:93-100).
type ImmunityHealStatusOutcome uint8

const (
	ImmunityNoEffect ImmunityHealStatusOutcome = iota
	ImmunityStatusCleared
	ImmunityConfusionCleared
	ImmunityInfatuationCleared
	ImmunityTauntCleared
)

// SleepClauseBlock indica si Sleep Clause bloquea el sueño (PBH: enum SleepClauseBlock en include/battle_util.h:145-149).
type SleepClauseBlock uint8

const (
	NotBlockedBySleepClause SleepClauseBlock = iota
	BlockedBySleepClause
)

// SkyDropState selecciona el contexto de evaluación de Caída Libre (PBH: enum SkyDropState en include/battle_util.h:151-159).
type SkyDropState uint8

const (
	SkyDropIgnore SkyDropState = iota
	SkyDropAttackCancelerCheck
	SkyDropGravityOnAirborne
	SkyDropCancelMultiTurnMoves
	SkyDropStatusYawn
	SkyDropStatusFreezeSleep
)

// EjectPackTiming identifica el momento de evaluación de Mochila Escape (PBH: enum EjectPackTiming en include/battle_util.h:164-169).
type EjectPackTiming uint8

const (
	EjectPackStartOfTurn EjectPackTiming = iota
	EjectPackEndTurn
	EjectPackOther
)

// TypePower describe tipo, potencia y efecto para Natural Gift / Fling (PBH: struct TypePower en include/battle_util.h:86-91).
type TypePower struct {
	Type   constants.Type
	Power  uint8
	Effect uint16
}

// ProtectStruct almacena los flags y daños por turno de un combatiente (PBH: struct ProtectStruct en include/battle.h:62-104).
type ProtectStruct struct {
	Protected             uint8 // 7 bits (126 opciones de protección)
	NoValidMoves          bool
	BounceMove            bool
	StealMove             bool
	ChargingTurn          bool
	FleeType              uint8 // 0: Normal, 1: FLEE_ITEM, 2: FLEE_ABILITY
	LaggingTail           bool
	PalaceUnableToUseMove bool
	StatRaised            bool
	UsedCustapBerry       bool // también Garra Rápida
	DisableEjectPack      bool
	PranksterElevated     bool
	QuickDraw             bool
	Quash                 bool
	ShellTrap             bool
	EatMirrorHerb         bool
	ActivateOpportunist   uint8 // 2: copiar, 1: copiado, 0: nada
	UsedAllySwitch        bool
	LashOutAffected       bool
	AssuranceDoubled      bool
	ForcedSwitch          bool
	MyceliumMight         bool
	SurvivedOHKO          bool
	HelpingHand           uint8 // 3 bits
	RevengeDoubled        uint8 // 4 bits
	PhysicalDmg           uint16
	SpecialDmg            uint16
	PhysicalBattlerID     constants.BattlerID
	SpecialBattlerID      constants.BattlerID
	LastHitBySpecialMove  bool
}

// SpecialStatus almacena banderas de acción limpiadas al iniciar HandleAction_ActionFinished (PBH: struct SpecialStatus en include/battle.h:107-136).
type SpecialStatus struct {
	ChangedStatsBattlerID  constants.BattlerID
	StatLowered            bool
	AbilityRedirected      bool
	FaintedHasReplacement  bool
	AfterYou               bool
	DamagedByAttack        bool
	DancerUsedMove         bool
	CriticalHit            bool
	InstructedChosenTarget constants.BattlerID
	NeutralizingGasRemoved bool
	BerryReduced           bool
	MindBlownRecoil        bool
	GemParam               uint8 // 7 bits
	GemBoost               bool
	ParentalBondState      uint8 // 2 bits
	MultiHitOn             bool
	DistortedTypeMatchups  bool
	TeraShellAbilityDone   bool
	DancerOriginalTarget   constants.BattlerID
}

// SideTimer almacena los temporizadores y trampas de cada bando (PBH: struct SideTimer en include/battle.h:138-163).
type SideTimer struct {
	ReflectTimer         uint16
	LightScreenTimer     uint16
	MistTimer            uint16
	SafeguardTimer       uint16
	SpikesAmount         uint8 // 0..3
	ToxicSpikesAmount    uint8 // 0..2
	StickyWebBattlerID   constants.BattlerID
	StickyWebBattlerSide constants.BattleSide
	AuroraVeilTimer      uint16
	TailwindTimer        uint16
	LuckyChantTimer      uint16
	// Campos debajo de este punto NO se intercambian con Court Change
	FollowMeTimer       uint8
	FollowMeTarget      constants.BattlerID
	FollowMePowder      bool // Rage Powder (no afecta tipo Planta)
	RetaliateTimer      uint8
	DamageNonTypesTimer uint16
	DamageNonTypesType  constants.Type
	RainbowTimer        uint16
	SeaOfFireTimer      uint16
	SwampTimer          uint16
}

// FieldTimer almacena los temporizadores globales del campo (PBH: struct FieldTimer en include/battle.h:165-175).
type FieldTimer struct {
	MudSportTimer   uint16
	WaterSportTimer uint16
	WonderRoomTimer uint16
	MagicRoomTimer  uint16
	TrickRoomTimer  uint16
	TerrainTimer    uint16
	GravityTimer    uint16
	FairyLockTimer  uint16
}

// BattleScriptsStack mantiene la pila de retorno de hasta 8 instrucciones de script (PBH: struct BattleScriptsStack).
type BattleScriptsStack struct {
	Ptr  [BattleScriptsStackCapacity]ScriptCursor
	Size uint8
}

// BattleCallbacksStack mantiene la pila de hasta 8 callbacks de fase del motor (PBH: struct BattleCallbacksStack).
type BattleCallbacksStack struct {
	Func [BattleCallbacksStackCapacity]func()
	Size uint8
}

// StatsArray guarda las estadísticas previas a subir de nivel (PBH: struct StatsArray en include/battle.h:277-282).
type StatsArray struct {
	Stats              [constants.NumStats]uint16
	Level              uint16
	LearnMultipleMoves bool
}

// BattleResults resume métricas y capturas del combate (PBH: struct BattleResults en include/battle.h:295-320).
type BattleResults struct {
	PlayerFaintCounter    uint8
	OpponentFaintCounter  uint8
	PlayerSwitchesCounter uint8
	NumHealingItemsUsed   uint8
	NumRevivesUsed        uint8
	PlayerMonWasDamaged   bool
	CaughtMonBall         uint8
	ShinyWildMon          bool
	PlayerMon1Species     constants.SpeciesID
	PlayerMon1Name        string
	BattleTurnCounter     uint8
	PlayerMon2Name        string
	PokeblockThrows       uint8
	LastOpponentSpecies   constants.SpeciesID
	LastUsedMovePlayer    constants.Move
	LastUsedMoveOpponent  constants.Move
	PlayerMon2Species     constants.SpeciesID
	CaughtMonSpecies      constants.SpeciesID
	CaughtMonNick         string
	CatchAttempts         [constants.PokeBallCount]uint8
}

// BattleEnigmaBerry contiene los efectos de Baya Enigma de un combatiente (PBH: struct BattleEnigmaBerry en include/global.berry.h:64-70).
type BattleEnigmaBerry struct {
	Name            string
	HoldEffect      constants.HoldEffect
	ItemEffect      [model.BerryItemEffectCount]uint8
	HoldEffectParam uint8
}

// IllusionState identifica el estado de la habilidad Ilusión (PBH: enum IllusionState en include/battle.h:406-411).
type IllusionState uint8

const (
	IllusionNotSet IllusionState = iota
	IllusionOff
	IllusionOn
)

// Illusion rastrea el Pokémon suplantado por Ilusión (PBH: struct Illusion en include/battle.h:413-417).
type Illusion struct {
	State IllusionState
	Mon   *entity.Pokemon
}

// ZMoveData mantiene el estado de Movimientos Z en combate (PBH: struct ZMoveData en include/battle.h:419-426).
type ZMoveData struct {
	Viable          bool
	HealReplacement uint8 // bitfield 6 bits
	PossibleZMoves  [constants.MaxBattlersCount]uint8
	BaseMoves       [constants.MaxBattlersCount]constants.Move
}

// DynamaxData mantiene el estado de Dynamax/Gigantamax en combate (PBH: struct DynamaxData en include/battle.h:428-433).
type DynamaxData struct {
	DynamaxTurns     [constants.MaxBattlersCount]uint16
	BaseMoves        [constants.MaxBattlersCount]constants.Move
	LastUsedBaseMove constants.Move
}

// BattleGimmickData rastrea los gimmicks disponibles/activados sin sprites GBA (PBH: struct BattleGimmickData en include/battle.h:435-444).
type BattleGimmickData struct {
	UsableGimmick [constants.MaxBattlersCount]Gimmick
	ToActivate    uint8 // bitfield por battler
	ActiveGimmick [constants.NumBattleSides][constants.PartySize]Gimmick
	Activated     [constants.MaxBattlersCount][GimmicksCount]bool
}

// LostItem registra objetos consumidos o robados por miembro de equipo (PBH: struct LostItem en include/battle.h:446-450).
type LostItem struct {
	OriginalItem constants.Item
	Stolen       bool
}

// Wish almacena un Deseo pendiente en una posición de combate (PBH: struct Wish en include/battle.h:457-461).
type Wish struct {
	Counter uint16
	PartyID uint8
}

// FutureSight almacena Premonición / Deseo Oculto pendiente (PBH: struct FutureSight en include/battle.h:463-469).
type FutureSight struct {
	Move         constants.Move
	Counter      uint16
	BattlerIndex constants.BattlerID
	PartyIndex   uint8
}

// BattlerState agrupa banderas por posición de combatiente (PBH: struct BattlerState en include/battle.h:471-502).
type BattlerState struct {
	TargetsDone                [constants.MaxBattlersCount]uint8
	CommandingDondozo          bool
	FocusPunchBattlers         bool
	MultipleSwitchInBattlers   bool
	AlreadyStatusedMoveAttempt bool
	ActiveAbilityPopUps        bool
	ForcedSwitch               bool
	StoredHealingWish          bool
	StoredLunarDance           bool
	UsedEjectItem              bool
	SleepClauseEffectExempt    bool
	UsedMicleBerry             bool
	PursuitTarget              bool
	StompingTantrumTimer       uint8 // 0..2
	CanPickupItem              bool
	AteBoost                   bool
	WasAboveHalfHP             bool
	CommanderSpecies           constants.SpeciesID
	SelectionScriptFinished    bool
	LastMoveTarget             constants.BattlerID
	HPOnSwitchout              uint16
	SwitchIn                   bool
	Fainted                    bool
	IsFirstTurn                uint8 // 0..2
}

// PartyState persiste eventos por miembro del equipo durante todo el combate (PBH: struct PartyState en include/battle.h:504-518).
type PartyState struct {
	IntrepidSwordBoost   bool
	DauntlessShieldBoost bool
	AteBerry             bool
	BattleBondBoost      bool
	TransformZeroToHero  bool
	SupersweetSyrup      bool
	TimesGotHit          uint8 // 0..31
	ChangedSpecies       constants.SpeciesID
	SentOut              bool
	IsKnockedOff         bool
	UsedHeldItem         constants.Item
}

// EventStates mantiene los cursores de todas las máquinas de estado del combate (PBH: struct EventStates en include/battle.h:520-537).
type EventStates struct {
	EndTurn              constants.EndTurnResolutionOrder
	EndTurnBlock         uint8
	EndTurnBattler       constants.BattlerID
	ArenaTurn            uint8
	BattlerSide          constants.BattleSide
	MoveEndBattler       constants.BattlerID
	BeforeFirstTurn      FirstTurnEventsState
	FaintedAction        constants.FaintedActions
	FaintedActionBattler constants.BattlerID
	AtkCanceler          constants.CancelerState
	AtkCancelerBattler   constants.BattlerID
	BattleIntro          BattleIntroState
	SwitchIn             constants.SwitchInEvents
	BattlerSwitchIn      uint8
	MoveEndBlock         uint8
}

// MessageStatus rastrea qué diálogos de entrenador se inicializaron o mostraron (PBH: struct MessageStatus en include/trainer_slide.h:7-11).
type MessageStatus struct {
	MessageInitialized [constants.MaxBattlersCount][constants.TrainerSlideArraySize]uint8
	MessagePlayed      [constants.MaxBattlersCount][constants.TrainerSlideArraySize]uint8
}

// QueuedStatBoost acumula cambios de estadísticas diferidos (PBH: struct QueuedStatBoost en include/battle.h:927-931).
type QueuedStatBoost struct {
	Stats       uint8
	StatChanges [constants.NumBattleStats - 1]int8
}

// BattleContext encapsula el contexto de un cálculo de daño o efectividad (PBH: struct BattleContext en include/battle_util.h:104-134).
type BattleContext struct {
	BattlerAtk                constants.BattlerID
	BattlerDef                constants.BattlerID
	FixedBasePower            uint8
	Weather                   constants.BattleWeatherFlag
	FieldStatuses             constants.FieldStatus
	Move                      constants.Move
	ChosenMove                constants.Move
	MoveType                  constants.Type
	TypeEffectivenessModifier mathutil.UQ4_12
	AbilityAtk                constants.Ability
	AbilityDef                constants.Ability
	HoldEffectAtk             constants.HoldEffect
	HoldEffectDef             constants.HoldEffect
	IsCrit                    bool
	RandomFactor              bool
	UpdateFlags               bool
	IsAnticipation            bool
	IsSelfInflicted           bool
	AICalc                    bool
	AICheckBerryModifier      bool
	AirBalloonBlocked         bool
	AbilityBlocked            bool
	RunScript                 bool
}

// BattleCalcValues agrupa habilidades y efectos de objeto precalculados para el motor de daño (PBH: struct BattleCalcValues).
type BattleCalcValues struct {
	BattlerAtk  constants.BattlerID
	BattlerDef  constants.BattlerID
	Move        constants.Move
	Abilities   [constants.MaxBattlersCount]constants.Ability
	HoldEffects [constants.MaxBattlersCount]constants.HoldEffect
}

// TrainerBattleParameter almacena los parámetros de un combate contra entrenadores (PBH: TrainerBattleParameter en include/battle_setup.h:19-40).
type TrainerBattleParameter struct {
	IsDoubleBattle   bool
	IsRematch        bool
	PlayMusicA       bool
	PlayMusicB       bool
	Mode             uint8
	ObjEventLocalIDA uint8
	OpponentA        constants.TrainerID
	IntroTextA       string
	DefeatTextA      string
	ObjEventLocalIDB uint8
	OpponentB        constants.TrainerID
	IntroTextB       string
	DefeatTextB      string
	VictoryText      string
	CannotBattleText string
	RivalBattleFlags uint8
}

// BattleStruct es el estado maestro por combate limpiado al inicio de cada batalla
// (PBH: struct BattleStruct en include/battle.h:540-709, omitiendo campos de sprites/UI GBA).
type BattleStruct struct {
	BattlerState                  [constants.MaxBattlersCount]BattlerState
	PartyState                    [constants.NumBattleSides][constants.PartySize]PartyState
	EventState                    EventStates
	FutureSight                   [constants.MaxBattlersCount]FutureSight
	Wish                          [constants.MaxBattlersCount]Wish
	MoveTarget                    [constants.MaxBattlersCount]uint16
	ExpShareExpValue              uint32
	ExpValue                      uint32
	WeatherDuration               uint8
	ExpGettersOrder               [constants.PartySize]uint8
	ExpGetterMonID                uint8
	ExpOrderID                    uint8
	ExpGetterBattlerID            constants.BattlerID
	TeamGotExpMsgPrinted          bool
	GivenExpMons                  uint8
	ExpSentInMons                 uint8
	WildVictorySong               uint8
	DynamicMoveType               uint8 // usa DynamicTypeMask | FDynamicTypeSet | FDynamicTypeIgnorePhysicality
	BattlerPreventingSwitchout    constants.BattlerID
	MoneyMultiplier               uint8
	MoneyMultiplierItem           bool
	MoneyMultiplierMove           bool
	SavedTurnActionNumber         uint8
	ScriptPartyIdx                uint8
	BattlerPartyIndexes           [constants.MaxBattlersCount]uint8
	MonToSwitchIntoID             [constants.MaxBattlersCount]uint8
	BattlerPartyOrders            [constants.MaxBattlersCount][constants.PartySize / 2]uint8
	RunTries                      uint8
	CaughtMonNick                 string
	SafariGoNearCounter           uint8
	SafariPkblThrowCounter        uint8
	SafariEscapeFactor            uint8
	SafariCatchFactor             uint8
	ChosenMovePositions           [constants.MaxBattlersCount]uint8
	StateIDAfterSelScript         [constants.MaxBattlersCount]uint8
	PrevSelectedPartySlot         uint8
	StringMoveType                constants.Type
	PalaceFlags                   uint8
	WallyBattleState              uint8
	WallyMovesState               uint8
	LastTakenMove                 [constants.MaxBattlersCount]constants.Move
	SavedBattleTypeFlags          constants.BattleType
	AbilityPreventingSwitchout    constants.Ability
	HPScale                       uint8
	SynchronizeMoveEffect         constants.MoveEffect
	AnyMonHasTransformed          bool
	SleepClauseNotBlocked         bool
	IsSkyBattle                   bool
	UnableToUseMove               bool
	TriAttackBurn                 bool
	SavedCallback                 func()
	ChosenItem                    [constants.MaxBattlersCount]constants.Item
	ChoicedMove                   [constants.MaxBattlersCount]constants.Move
	SwitchInBattlerCounter        uint8
	LastTakenMoveFrom             [constants.MaxBattlersCount][constants.MaxBattlersCount]constants.Move
	FriskedAbility                bool
	FickleBeamBoosted             bool
	PoisonPuppeteerConfusion      bool
	ToxicChainPriority            bool
	BattlersSorted                bool
	AIMonToSwitchIntoID           [constants.MaxBattlersCount]uint8
	ArenaMindPoints               [constants.NumBattleSides]int8
	ArenaSkillPoints              [constants.NumBattleSides]int8
	ArenaStartHP                  [constants.NumBattleSides]uint16
	ArenaLostPlayerMons           uint8
	ArenaLostOpponentMons         uint8
	MagnitudeBasePower            uint8
	PresentBasePower              uint8
	SavedBattlerTarget            [SavedBattlerStackCapacity]constants.BattlerID
	SavedBattlerAttacker          [SavedBattlerStackCapacity]constants.BattlerID
	SavedTargetCount              uint8
	SavedAttackerCount            uint8
	ZMove                         ZMoveData
	Dynamax                       DynamaxData
	Gimmick                       BattleGimmickData
	TrainerSlideMsg               string
	StolenStats                   [constants.NumBattleStats]uint8
	TracedAbility                 [constants.MaxBattlersCount]constants.Ability
	Illusion                      [constants.MaxBattlersCount]Illusion
	SoulheartBattlerID            constants.BattlerID
	FriskedBattler                constants.BattlerID
	QuickClawBattlerID            constants.BattlerID
	ItemLost                      [constants.NumBattleSides][constants.PartySize]LostItem
	BlunderPolicy                 bool
	SwapDamageCategory            bool
	BouncedMoveIsUsed             bool
	SnatchedMoveIsUsed            bool
	ThrowingPokeBall              bool
	SkyDropTargets                [constants.MaxBattlersCount]uint8
	BeatUpSpecies                 [constants.PartySize]uint16
	AttackerBeforeBounce          constants.BattlerID
	BeatUpSlot                    uint8
	PledgeMove                    bool
	EffectsBeforeUsingMoveDone    bool
	ItemPartyIndex                [constants.MaxBattlersCount]uint8
	ItemMoveIndex                 [constants.MaxBattlersCount]uint8
	SupremeOverlordCounter        [constants.MaxBattlersCount]uint8
	ShellSideArmCategory          [constants.MaxBattlersCount][constants.MaxBattlersCount]constants.DamageCategory
	SpeedTieBreaks                uint8 // 0..MaxBattlersCount!-1 (0..23)
	CategoryOverride              constants.DamageCategory
	StellarBoostFlags             [constants.NumBattleSides]uint32
	MonCausingSleepClause         [constants.NumBattleSides]uint8
	OpponentMonCanTera            uint16 // 6 bits
	OpponentMonCanDynamax         uint16 // 6 bits
	AdditionalEffectsCounter      uint8
	PursuitStoredSwitch           uint8
	BattlerExpReward              int32
	PrevTurnSpecies               [constants.MaxBattlersCount]constants.SpeciesID
	PassiveHPUpdate               [constants.MaxBattlersCount]int16
	MoveDamage                    [constants.MaxBattlersCount]int16
	MoveResultFlags               [constants.MaxBattlersCount]constants.MoveResult
	NoResultString                [constants.MaxBattlersCount]constants.CalcDamageState
	DoneDoublesSpreadHit          bool
	CalculatedDamageDone          bool
	CalculatedSpreadMoveAccuracy  bool
	PrintedStrongWindsWeakenedAtk bool
	NumSpreadTargets              uint8
	MoldBreakerActive             bool
	SlideMessageStatus            MessageStatus
	HazardsQueue                  [constants.NumBattleSides][constants.HazardsMaxCount]constants.Hazards
	NumHazards                    [constants.NumBattleSides]uint8
	HazardsCounter                uint8
	SubmoveAnnouncement           constants.SubmoveState
	TryDestinyBond                bool
	TryGrudge                     bool
	FlingItem                     constants.Item
	IncrementEchoedVoice          bool
	EchoedVoiceCounter            uint8
	PreAttackEffectHappened       bool
	MagicCoatActive               bool
	MagicBounceActive             bool
	MoveBouncer                   constants.BattlerID
}

// BattleScripting es el scratchpad de la VM de scripts de batalla
// (PBH: struct BattleScripting en include/battle.h:797-839, omitiendo campos de ventanas GBA).
type BattleScripting struct {
	BideDmg                  int32
	MultihitCount            uint8
	ExpOnCatch               bool
	AnimArg1                 uint8
	AnimArg2                 uint8
	SavedStringID            constants.StringID
	MoveEndState             uint8
	SavedStatChanger         uint8
	ShiftSwitched            bool
	Battler                  constants.BattlerID
	AnimTurn                 uint8
	AnimTargetsHit           uint8
	StatChanger              uint8
	StatAnimPlayed           bool
	GetExpState              uint8
	BattleStyle              uint8
	DrawLvlUpBoxState        uint8
	LearnMoveState           uint8
	SavedBattler             constants.BattlerID
	LevelUpHP                uint8
	MultiplayerID            uint8
	SpecialTrainerBattleType uint8
	MonCaught                bool
	SavedDmg                 int32
	MoveEffect               constants.MoveEffect
	IllusionNickHack         bool
	FixedPopup               bool
	AbilityOverwrite         constants.Ability
	SwitchCase               uint8
	OverrideBerryReqs        bool
	StickyWebStatDrop        bool
}
