// PBH Ref: include/battle_message.h, src/battle_message.c:857-1465, include/battle_controllers.h:174-182
// Nota de portado ([mixto-grafico]): la presentación visual GBA (ventanas, fuentes, paletas, animaciones OAM)
// pertenece al cliente; aquí se definen los eventos estructurados emitidos al cliente y las tablas StringID
// indexadas por la VM de scripts y el motor de combate.
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// BallThrowResult codifica los resultados de sacudidas de Poké Ball (PBH: enum BALL_* en include/battle_controllers.h:174-182).
type BallThrowResult uint8

const (
	BallNoShakes BallThrowResult = iota
	Ball1Shake
	Ball2Shakes
	Ball3ShakesFail
	Ball3ShakesSuccess
)

// TextBuffKind identifica el tipo de contenido almacenado en gBattleTextBuff1..3 (PBH: B_BUFF_* en include/battle_message.h:90-100).
type TextBuffKind uint8

const (
	TextBuffString TextBuffKind = iota
	TextBuffNumber
	TextBuffMove
	TextBuffType
	TextBuffMonNickWithPrefix
	TextBuffStat
	TextBuffSpecies
	TextBuffMonNick
	TextBuffNegativeFlavor
	TextBuffAbility
	TextBuffItem
)

// TextBuffValue representa un argumento tipado para expansión de placeholders en el cliente
// (reemplaza los bytes crudos 0xFD...0xFF de gBattleTextBuff1..3).
type TextBuffValue struct {
	Kind      TextBuffKind
	IntValue  int32
	StringID  constants.StringID
	MoveID    constants.Move
	TypeID    constants.Type
	StatID    uint8
	SpeciesID constants.SpeciesID
	AbilityID constants.Ability
	ItemID    constants.Item
	BattlerID constants.BattlerID
	PartyIdx  uint8
	FlavorID  uint8
}

// BattleEventKind clasifica los eventos autoritativos emitidos por el servidor hacia los clientes.
type BattleEventKind uint8

const (
	EventString BattleEventKind = iota
	EventHPUpdate
	EventStatusUpdate
	EventMoveAnimation
	EventBattleAnimation
	EventSwitchIn
	EventReturnToBall
	EventFaint
	EventBallThrow
	EventStatChange
	EventAbilityPopup
	EventGimmickActivate
	EventTrainerSlide
	EventWeatherChange
	EventTerrainChange
	EventExpGain
	EventLevelUp
	EventBattleEnd
)

// BattleEvent es el DTO estructurado que el servidor emite en orden determinista hacia el cliente.
type BattleEvent struct {
	Kind       BattleEventKind
	Battler    constants.BattlerID
	Target     constants.BattlerID
	StringID   constants.StringID
	Move       constants.Move
	Ability    constants.Ability
	Item       constants.Item
	Status     constants.Status1
	Gimmick    Gimmick
	BallResult BallThrowResult
	Value      int32
	MaxValue   int32
	Buffs      [3]TextBuffValue
}

// EventSink recibe eventos emitidos durante el combate.
type EventSink interface {
	Emit(ev BattleEvent)
}

// SliceEventSink acumula eventos en memoria (útil para tests y lotes por turno WebSocket).
type SliceEventSink struct {
	Events []BattleEvent
}

// Emit añade ev al lote de eventos.
func (s *SliceEventSink) Emit(ev BattleEvent) {
	s.Events = append(s.Events, ev)
}

// Clear reinicia el lote manteniendo la capacidad del slice.
func (s *SliceEventSink) Clear() {
	s.Events = s.Events[:0]
}

// EmitEvent publica ev en s.Events si hay un sink configurado.
func (s *BattleState) EmitEvent(ev BattleEvent) {
	if s != nil && s.Events != nil {
		s.Events.Emit(ev)
	}
}

// StringTableID identifica cada tabla estática g*StringIds[] de src/battle_message.c:857-1465
// usada por printfromtable y MULTISTRING_CHOOSER en data/battle_scripts_{1,2}.s.
type StringTableID uint8

const (
	StrTableNone StringTableID = iota
	StrTableTrainerUsedItem
	StrTableZEffect
	StrTableMentalHerbCure
	StrTableStartingStatus
	StrTableTerrain
	StrTableTerrainPrevents
	StrTableHealingWish
	StrTableDmgHazards
	StrTableSwitchInAbility
	StrTableMiss
	StrTableNoEscape
	StrTableMoveWeatherChange
	StrTableAbilityWeatherChange
	StrTableWeatherEnds
	StrTableWeatherTurn
	StrTableSandStormHailDmg
	StrTableProtectLikeUsed
	StrTableReflectLightScreenSafeguard
	StrTableLeechSeed
	StrTableRestUsed
	StrTableUproarOverTurn
	StrTableWokeUp
	StrTableUproarAwake
	StrTableStatUp
	StrTableStatDown
	StrTableWrapped
	StrTableMistUsed
	StrTableFocusEnergyUsed
	StrTableTransformUsed
	StrTableSubstituteUsed
	StrTableGotPoisoned
	StrTableGotParalyzed
	StrTableFellAsleep
	StrTableGotBurned
	StrTableGotFrostbite
	StrTableFrostbiteHealed
	StrTableGotFrozen
	StrTableGotDefrosted
	StrTableKOFailed
	StrTableAttractUsed
	StrTableAbsorbDrain
	StrTableSportsUsed
	StrTablePartyStatusHeal
	StrTableFutureMoveUsed
	StrTableBallEscape
	StrTableWeatherStarts
	StrTableTerrainStarts
	StrTablePrimalWeatherBlocks
	StrTableInobedient
	StrTableSafariReaction
	StrTableSafariGetNear
	StrTableSafariPokeblockResult
	StrTableCureStatusBerryEffect
	StrTableItemSwap
	StrTableFlashFire
	StrTableCaughtMon
	StrTableRooms
	StrTableStatusConditions
	StrTableDamageNonTypesStart
	StrTableDamageNonTypesDmg
	StrTableDefogHazards
	StrTableSpinHazards
	StrTableZenMode
	StrTableBattlePalaceFlavor
)

// Tablas privadas encapsuladas (sin var exportados mutables) fieles a src/battle_message.c:857-1465.
var (
	strTableTrainerUsedItem = [...]constants.StringID{
		constants.StringIDPlayeruseditem,
		constants.StringIDTrainer1useditem,
	}
	strTableZEffect = [...]constants.StringID{
		constants.BMsgZResetStats: constants.StringIDZmoveresetsstats,
		constants.BMsgZAllStatsUp: constants.StringIDZmoveallstatsup,
		constants.BMsgZBoostCrits: constants.StringIDZmovezboostcrit,
		constants.BMsgZFollowMe:   constants.StringIDPkmncenterattention,
		constants.BMsgZRecoverHP:  constants.StringIDZmoverestorehp,
		constants.BMsgZStatUp:     constants.StringIDZmovestatup,
		constants.BMsgZHPTrap:     constants.StringIDZmovehptrap,
	}
	strTableMentalHerbCure = [...]constants.StringID{
		constants.BMsgMentalherbcureInfatuation: constants.StringIDAtkgotoverinfatuation,
		constants.BMsgMentalherbcureTaunt:       constants.StringIDBufferends,
		constants.BMsgMentalherbcureEncore:      constants.StringIDPkmnencoreended,
		constants.BMsgMentalherbcureTorment:     constants.StringIDTormentednomore,
		constants.BMsgMentalherbcureHealblock:   constants.StringIDHealblockednomore,
		constants.BMsgMentalherbcureDisable:     constants.StringIDPkmnmovedisablednomore,
	}
	strTableStartingStatus = [...]constants.StringID{
		constants.BMsgTerrainSetMisty:    constants.StringIDTerrainbecomesmisty,
		constants.BMsgTerrainSetElectric: constants.StringIDTerrainbecomeselectric,
		constants.BMsgTerrainSetPsychic:  constants.StringIDTerrainbecomespsychic,
		constants.BMsgTerrainSetGrassy:   constants.StringIDTerrainbecomesgrassy,
		constants.BMsgSetTrickRoom:       constants.StringIDDimensionsweretwisted,
		constants.BMsgSetMagicRoom:       constants.StringIDBizarrearenacreated,
		constants.BMsgSetWonderRoom:      constants.StringIDBizarreareacreated,
		constants.BMsgSetTailwind:        constants.StringIDTailwindblew,
		constants.BMsgSetRainbow:         constants.StringIDArainbowappearedonside,
		constants.BMsgSetSeaOfFire:       constants.StringIDSeaoffireenvelopedside,
		constants.BMsgSetSwamp:           constants.StringIDSwampenvelopedside,
		constants.BMsgSetSpikes:          constants.StringIDSpikesscattered,
		constants.BMsgSetPoisonSpikes:    constants.StringIDPoisonspikesscattered,
		constants.BMsgSetStickyWeb:       constants.StringIDStickywebused,
		constants.BMsgSetStealthRock:     constants.StringIDPointedstonesfloat,
		constants.BMsgSetSharpSteel:      constants.StringIDSharpsteelfloats,
	}
	strTableTerrain = [...]constants.StringID{
		constants.BMsgTerrainSetMisty:    constants.StringIDTerrainbecomesmisty,
		constants.BMsgTerrainSetElectric: constants.StringIDTerrainbecomeselectric,
		constants.BMsgTerrainSetPsychic:  constants.StringIDTerrainbecomespsychic,
		constants.BMsgTerrainSetGrassy:   constants.StringIDTerrainbecomesgrassy,
		constants.BMsgTerrainEndMisty:    constants.StringIDMistyterrainends,
		constants.BMsgTerrainEndElectric: constants.StringIDElectricterrainends,
		constants.BMsgTerrainEndPsychic:  constants.StringIDPsychicterrainends,
		constants.BMsgTerrainEndGrassy:   constants.StringIDGrassyterrainends,
	}
	strTableTerrainPrevents = [...]constants.StringID{
		constants.BMsgTerrainpreventsMisty:    constants.StringIDMistyterrainprevents,
		constants.BMsgTerrainpreventsElectric: constants.StringIDElectricterrainprevents,
		constants.BMsgTerrainpreventsPsychic:  constants.StringIDPsychicterrainprevents,
	}
	strTableHealingWish = [...]constants.StringID{
		constants.StringIDHealingwishcametrue,
		constants.StringIDLunardancecametrue,
	}
	strTableDmgHazards = [...]constants.StringID{
		constants.BMsgPkmnhurtbyspikes:   constants.StringIDPkmnhurtbyspikes,
		constants.BMsgStealthrockdmg:     constants.StringIDStealthrockdmg,
		constants.BMsgSharpsteeldmg:      constants.StringIDSharpsteeldmg,
		constants.BMsgPointedstonesfloat: constants.StringIDPointedstonesfloat,
		constants.BMsgSpikesscattered:    constants.StringIDSpikesscattered,
		constants.BMsgSharpsteelfloats:   constants.StringIDSharpsteelfloats,
	}
	strTableSwitchInAbility = [...]constants.StringID{
		constants.BMsgSwitchinMoldbreaker:     constants.StringIDMoldbreakerenters,
		constants.BMsgSwitchinTeravolt:        constants.StringIDTeravoltenters,
		constants.BMsgSwitchinTurboblaze:      constants.StringIDTurboblazeenters,
		constants.BMsgSwitchinSlowstart:       constants.StringIDSlowstartenters,
		constants.BMsgSwitchinUnnerve:         constants.StringIDUnnerveenters,
		constants.BMsgSwitchinAnticipation:    constants.StringIDAnticipationactivates,
		constants.BMsgSwitchinForewarn:        constants.StringIDForewarnactivates,
		constants.BMsgSwitchinPressure:        constants.StringIDPressureenters,
		constants.BMsgSwitchinDarkaura:        constants.StringIDDarkauraenters,
		constants.BMsgSwitchinFairyaura:       constants.StringIDFairyauraenters,
		constants.BMsgSwitchinAurabreak:       constants.StringIDAurabreakenters,
		constants.BMsgSwitchinComatose:        constants.StringIDComatoseenters,
		constants.BMsgSwitchinScreencleaner:   constants.StringIDScreencleanerenters,
		constants.BMsgSwitchinAsone:           constants.StringIDAsoneenters,
		constants.BMsgSwitchinCuriousMedicine: constants.StringIDCuriousmedicineenters,
		constants.BMsgSwitchinPastelVeil:      constants.StringIDPastelveilenters,
		constants.BMsgSwitchinNeutralizingGas: constants.StringIDNeutralizinggasenters,
	}
	strTableMiss = [...]constants.StringID{
		constants.BMsgMissed:     constants.StringIDAttackmissed,
		constants.BMsgProtected:  constants.StringIDPkmnprotecteditself,
		constants.BMsgAvoidedAtk: constants.StringIDPkmnavoidedattack,
	}
	strTableNoEscape = [...]constants.StringID{
		constants.BMsgCantEscape:         constants.StringIDCantescape,
		constants.BMsgDontLeaveBirch:     constants.StringIDDontleavebirch,
		constants.BMsgPreventsEscape:     constants.StringIDPreventsescape,
		constants.BMsgCantEscape2:        constants.StringIDCantescape2,
		constants.BMsgAttackerCantEscape: constants.StringIDAttackercantescape,
	}
	strTableMoveWeatherChange = [...]constants.StringID{
		constants.BMsgStartedRain:      constants.StringIDStartedtorain,
		constants.BMsgStartedDownpour:  constants.StringIDDownpourstarted,
		constants.BMsgWeatherFailed:    constants.StringIDButitfailed,
		constants.BMsgStartedSandstorm: constants.StringIDSandstormbrewed,
		constants.BMsgStartedSunlight:  constants.StringIDSunlightgotbright,
		constants.BMsgStartedHail:      constants.StringIDStartedhail,
		constants.BMsgStartedSnow:      constants.StringIDStartedsnow,
		constants.BMsgStartedFog:       constants.StringIDFogcreptup,
	}
	strTableAbilityWeatherChange = [...]constants.StringID{
		constants.BMsgStartedDrizzle:       constants.StringIDPkmnmadeitrain,
		constants.BMsgStartedSandStream:    constants.StringIDPkmnsxwhippedupsandstorm,
		constants.BMsgStartedDrought:       constants.StringIDPkmnsxintensifiedsun,
		constants.BMsgStartedHailWarning:   constants.StringIDSnowwarninghail,
		constants.BMsgStartedSnowWarning:   constants.StringIDSnowwarningsnow,
		constants.BMsgStartedDesolateLand:  constants.StringIDExtremelyharshsunlight,
		constants.BMsgStartedPrimordialSea: constants.StringIDHeavyrain,
		constants.BMsgStartedStrongWinds:   constants.StringIDMysteriousaircurrent,
	}
	strTableWeatherEnds = [...]constants.StringID{
		constants.BMsgWeatherEndRain:        constants.StringIDRainstopped,
		constants.BMsgWeatherEndSun:         constants.StringIDSunlightfaded,
		constants.BMsgWeatherEndSandstorm:   constants.StringIDSandstormsubsided,
		constants.BMsgWeatherEndHail:        constants.StringIDHailstopped,
		constants.BMsgWeatherEndSnow:        constants.StringIDSnowstopped,
		constants.BMsgWeatherEndFog:         constants.StringIDFoglifted,
		constants.BMsgWeatherEndStrongWinds: constants.StringIDStrongwindsdissipated,
	}
	strTableWeatherTurn = [...]constants.StringID{
		constants.BMsgWeatherTurnRain:        constants.StringIDRaincontinues,
		constants.BMsgWeatherTurnDownpour:    constants.StringIDDownpourcontinues,
		constants.BMsgWeatherTurnSun:         constants.StringIDSunlightstrong,
		constants.BMsgWeatherTurnSandstorm:   constants.StringIDSandstormrages,
		constants.BMsgWeatherTurnHail:        constants.StringIDHailcontinues,
		constants.BMsgWeatherTurnSnow:        constants.StringIDSnowcontinues,
		constants.BMsgWeatherTurnFog:         constants.StringIDFogisdeep,
		constants.BMsgWeatherTurnStrongWinds: constants.StringIDMysteriousaircurrentblowson,
	}
	strTableSandStormHailDmg = [...]constants.StringID{
		constants.BMsgSandstorm: constants.StringIDPkmnbuffetedbysandstorm,
		constants.BMsgHail:      constants.StringIDPkmnpeltedbyhail,
	}
	strTableProtectLikeUsed = [...]constants.StringID{
		constants.BMsgProtectedItself: constants.StringIDPkmnprotecteditself2,
		constants.BMsgBracedItself:    constants.StringIDPkmnbraceditself,
		constants.BMsgProtectedTeam:   constants.StringIDProtectedteam,
	}
	strTableReflectLightScreenSafeguard = [...]constants.StringID{
		constants.BMsgSideStatusFailed:     constants.StringIDButitfailed,
		constants.BMsgSetReflectSingle:     constants.StringIDPkmnraiseddef,
		constants.BMsgSetReflectDouble:     constants.StringIDPkmnraiseddef,
		constants.BMsgSetLightscreenSingle: constants.StringIDPkmnraisedspdef,
		constants.BMsgSetLightscreenDouble: constants.StringIDPkmnraisedspdef,
		constants.BMsgSetSafeguard:         constants.StringIDPkmncoveredbyveil,
	}
	strTableLeechSeed = [...]constants.StringID{
		constants.BMsgLeechSeedSet:   constants.StringIDPkmnseeded,
		constants.BMsgLeechSeedMiss:  constants.StringIDPkmnevadedattack,
		constants.BMsgLeechSeedFail:  constants.StringIDItdoesntaffect,
		constants.BMsgLeechSeedDrain: constants.StringIDPkmnsappedbyleechseed,
		constants.BMsgLeechSeedOoze:  constants.StringIDItsuckedliquidooze,
	}
	strTableRestUsed = [...]constants.StringID{
		constants.BMsgRest:         constants.StringIDPkmnwenttosleep,
		constants.BMsgRestStatused: constants.StringIDPkmnslepthealthy,
	}
	strTableUproarOverTurn = [...]constants.StringID{
		constants.BMsgUproarContinues: constants.StringIDPkmnmakinguproar,
		constants.BMsgUproarEnds:      constants.StringIDPkmncalmeddown,
	}
	strTableWokeUp = [...]constants.StringID{
		constants.BMsgWokeUp:       constants.StringIDPkmnwokeup,
		constants.BMsgWokeUpUproar: constants.StringIDPkmnwokeupinuproar,
	}
	strTableUproarAwake = [...]constants.StringID{
		constants.BMsgCantSleepUproar: constants.StringIDPkmncantsleepinuproar2,
		constants.BMsgUproarKeptAwake: constants.StringIDUproarkeptpkmnawake,
	}
	strTableStatUp = [...]constants.StringID{
		constants.BMsgAttackerStatChanged: constants.StringIDAttackersstatrose,
		constants.BMsgDefenderStatChanged: constants.StringIDDefendersstatrose,
		constants.BMsgStatWontChange:      constants.StringIDStatswontincrease,
		constants.BMsgStatChangeEmpty:     constants.StringIDEmptystring3,
		constants.BMsgStatChangedItem:     constants.StringIDUsingitemstatofpkmnrose,
		constants.BMsgUsedDireHit:         constants.StringIDPkmnusedxtogetpumped,
	}
	strTableStatDown = [...]constants.StringID{
		constants.BMsgAttackerStatChanged: constants.StringIDAttackersstatfell,
		constants.BMsgDefenderStatChanged: constants.StringIDDefendersstatfell,
		constants.BMsgStatWontChange:      constants.StringIDStatswontdecrease,
		constants.BMsgStatChangeEmpty:     constants.StringIDEmptystring3,
		constants.BMsgStatChangedItem:     constants.StringIDUsingitemstatofpkmnfell,
	}
	strTableWrapped = [...]constants.StringID{
		constants.BMsgWrappedBind:        constants.StringIDPkmnsqueezedbybind,
		constants.BMsgWrappedWrap:        constants.StringIDPkmnwrappedby,
		constants.BMsgWrappedFireSpin:    constants.StringIDPkmntrappedinvortex,
		constants.BMsgWrappedClamp:       constants.StringIDPkmnclamped,
		constants.BMsgWrappedWhirlpool:   constants.StringIDPkmntrappedinvortex,
		constants.BMsgWrappedSandTomb:    constants.StringIDPkmntrappedbysandtomb,
		constants.BMsgWrappedMagmaStorm:  constants.StringIDTrappedbyswirlingmagma,
		constants.BMsgWrappedInfestation: constants.StringIDInfestation,
		constants.BMsgWrappedSnapTrap:    constants.StringIDPkmninsnaptrap,
		constants.BMsgWrappedThunderCage: constants.StringIDThundercagetrapped,
	}
	strTableMistUsed = [...]constants.StringID{
		constants.BMsgSetMist:    constants.StringIDPkmnshroudedinmist,
		constants.BMsgMistFailed: constants.StringIDButitfailed,
	}
	strTableFocusEnergyUsed = [...]constants.StringID{
		constants.BMsgGettingPumped:     constants.StringIDPkmngettingpumped,
		constants.BMsgFocusEnergyFailed: constants.StringIDButitfailed,
	}
	strTableTransformUsed = [...]constants.StringID{
		constants.BMsgTransformed:     constants.StringIDPkmntransformedinto,
		constants.BMsgTransformFailed: constants.StringIDButitfailed,
	}
	strTableSubstituteUsed = [...]constants.StringID{
		constants.BMsgSetSubstitute:    constants.StringIDPkmnmadesubstitute,
		constants.BMsgSubstituteFailed: constants.StringIDTooweakforsubstitute,
	}
	strTableGotPoisoned = [...]constants.StringID{
		constants.BMsgStatused:          constants.StringIDPkmnwaspoisoned,
		constants.BMsgStatusedByAbility: constants.StringIDPkmnpoisonedby,
	}
	strTableGotParalyzed = [...]constants.StringID{
		constants.BMsgStatused:          constants.StringIDPkmnwasparalyzed,
		constants.BMsgStatusedByAbility: constants.StringIDPkmnwasparalyzedby,
	}
	strTableFellAsleep = [...]constants.StringID{
		constants.BMsgStatused:          constants.StringIDPkmnfellasleep,
		constants.BMsgStatusedByAbility: constants.StringIDPkmnmadesleep,
	}
	strTableGotBurned = [...]constants.StringID{
		constants.BMsgStatused:          constants.StringIDPkmnwasburned,
		constants.BMsgStatusedByAbility: constants.StringIDPkmnburnedby,
	}
	strTableGotFrostbite = [...]constants.StringID{
		constants.BMsgStatused:          constants.StringIDPkmngotfrostbite,
		constants.BMsgStatusedByAbility: constants.StringIDPkmngotfrostbite,
	}
	strTableFrostbiteHealed = [...]constants.StringID{
		constants.BMsgFrostbiteHealed:       constants.StringIDPkmnfrostbitehealed,
		constants.BMsgFrostbiteHealedByMove: constants.StringIDPkmnfrostbitehealedby,
	}
	strTableGotFrozen = [...]constants.StringID{
		constants.BMsgStatused:          constants.StringIDPkmnwasfrozen,
		constants.BMsgStatusedByAbility: constants.StringIDPkmnfrozenby,
	}
	strTableGotDefrosted = [...]constants.StringID{
		constants.BMsgDefrosted:       constants.StringIDPkmnwasdefrosted,
		constants.BMsgDefrostedByMove: constants.StringIDPkmnwasdefrostedby,
	}
	strTableKOFailed = [...]constants.StringID{
		constants.BMsgKOMiss:       constants.StringIDAttackmissed,
		constants.BMsgKOUnaffected: constants.StringIDPkmnunaffected,
	}
	strTableAttractUsed = [...]constants.StringID{
		constants.BMsgStatused:          constants.StringIDPkmnfellinlove,
		constants.BMsgStatusedByAbility: constants.StringIDPkmnsxinfatuatedy,
	}
	strTableAbsorbDrain = [...]constants.StringID{
		constants.BMsgAbsorb:     constants.StringIDPkmnenergydrained,
		constants.BMsgAbsorbOoze: constants.StringIDItsuckedliquidooze,
	}
	strTableSportsUsed = [...]constants.StringID{
		constants.BMsgWeakenElectric: constants.StringIDElectricityweakened,
		constants.BMsgWeakenFire:     constants.StringIDFireweakened,
	}
	strTablePartyStatusHeal = [...]constants.StringID{
		constants.BMsgBell:                   constants.StringIDBellchimed,
		constants.BMsgBellSoundproofAttacker: constants.StringIDBellchimed,
		constants.BMsgBellSoundproofPartner:  constants.StringIDBellchimed,
		constants.BMsgBellBothSoundproof:     constants.StringIDBellchimed,
		constants.BMsgSoothingAroma:          constants.StringIDSoothingaroma,
	}
	strTableFutureMoveUsed = [...]constants.StringID{
		constants.BMsgFutureSight: constants.StringIDPkmnforesawattack,
		constants.BMsgDoomDesire:  constants.StringIDPkmnchosexasdestiny,
	}
	strTableBallEscape = [...]constants.StringID{
		BallNoShakes:    constants.StringIDPkmnbrokefree,
		Ball1Shake:      constants.StringIDItappearedcaught,
		Ball2Shakes:     constants.StringIDAarghalmosthadit,
		Ball3ShakesFail: constants.StringIDShootsoclose,
	}
	strTableTerrainStarts = [...]constants.StringID{
		constants.BMsgTerrainSetMisty:    constants.StringIDMistswirlsaround,
		constants.BMsgTerrainSetElectric: constants.StringIDElectriccurrentisrunning,
		constants.BMsgTerrainSetPsychic:  constants.StringIDSeemsweird,
		constants.BMsgTerrainSetGrassy:   constants.StringIDIscoveredwithgrass,
	}
	strTablePrimalWeatherBlocks = [...]constants.StringID{
		constants.BMsgPrimalWeatherFizzledByRain:   constants.StringIDMovefizzledoutintheheavyrain,
		constants.BMsgPrimalWeatherEvaporatedInSun: constants.StringIDMoveevaporatedintheharshsunlight,
	}
	strTableInobedient = [...]constants.StringID{
		constants.BMsgLoafing:          constants.StringIDPkmnloafing,
		constants.BMsgWontObey:         constants.StringIDPkmnwontobey,
		constants.BMsgTurnedAway:       constants.StringIDPkmnturnedaway,
		constants.BMsgPretendNotNotice: constants.StringIDPkmnpretendnotnotice,
		constants.BMsgIncapableOfPower: constants.StringIDPkmnincapableofpower,
	}
	strTableSafariReaction = [...]constants.StringID{
		constants.BMsgMonWatching: constants.StringIDPkmnwatchingcarefully,
		constants.BMsgMonAngry:    constants.StringIDPkmnangry,
		constants.BMsgMonEating:   constants.StringIDPkmneating,
	}
	strTableSafariGetNear = [...]constants.StringID{
		constants.BMsgCreptCloser:   constants.StringIDCreptcloser,
		constants.BMsgCantGetCloser: constants.StringIDCantgetcloser,
	}
	strTableSafariPokeblockResult = [...]constants.StringID{
		constants.BMsgMonCurious:    constants.StringIDPkmncuriousaboutx,
		constants.BMsgMonEnthralled: constants.StringIDPkmnenthralledbyx,
		constants.BMsgMonIgnored:    constants.StringIDPkmnignoredx,
	}
	strTableCureStatusBerryEffect = [...]constants.StringID{
		constants.BMsgCuredParalysis:   constants.StringIDPkmnsitemcuredparalysis,
		constants.BMsgCuredPoison:      constants.StringIDPkmnsitemcuredpoison,
		constants.BMsgCuredBurn:        constants.StringIDPkmnsitemhealedburn,
		constants.BMsgCuredFreeeze:     constants.StringIDPkmnsitemdefrostedit,
		constants.BMsgCuredFrostbite:   constants.StringIDPkmnsitemhealedfrostbite,
		constants.BMsgCuredSleep:       constants.StringIDPkmnsitemwokeit,
		constants.BMsgCuredProblem:     constants.StringIDPkmnsitemcuredproblem,
		constants.BMsgNormalizedStatus: constants.StringIDPkmnsitemnormalizedstatus,
	}
	strTableItemSwap = [...]constants.StringID{
		constants.BMsgItemSwapTaken: constants.StringIDPkmnobtainedx,
		constants.BMsgItemSwapGiven: constants.StringIDPkmnobtainedx2,
		constants.BMsgItemSwapBoth:  constants.StringIDPkmnobtainedxyobtainedz,
	}
	strTableFlashFire = [...]constants.StringID{
		constants.BMsgFlashFireBoost:   constants.StringIDPkmnraisedfirepowerwith,
		constants.BMsgFlashFireNoBoost: constants.StringIDPkmnsxmadeyineffective,
	}
	strTableCaughtMon = [...]constants.StringID{
		constants.BMsgSentSomeonesPC:   constants.StringIDPkmntransferredsomeonespc,
		constants.BMsgSentLanettesPC:   constants.StringIDPkmntransferredlanettespc,
		constants.BMsgSomeonesBoxFull:  constants.StringIDPkmnboxsomeonespcfull,
		constants.BMsgLanettesBoxFull:  constants.StringIDPkmnboxlanettespcfull,
		constants.BMsgSwappedIntoParty: constants.StringIDPkmnsenttopcaftercatch,
	}
	strTableRooms = [...]constants.StringID{
		constants.StringIDPkmntwisteddimensions,
		constants.StringIDTrickroomends,
		constants.StringIDSwapsdefandspdefofallpokemon,
		constants.StringIDWonderroomends,
		constants.StringIDHelditemsloseeffects,
		constants.StringIDMagicroomends,
		constants.StringIDEmptystring3,
	}
	strTableStatusConditions = [...]constants.StringID{
		constants.StringIDPkmnwaspoisoned,
		constants.StringIDPkmnbadlypoisoned,
		constants.StringIDPkmnwasburned,
		constants.StringIDPkmnwasparalyzed,
		constants.StringIDPkmnfellasleep,
		constants.StringIDPkmngotfrostbite,
	}
	strTableDamageNonTypesStart = [...]constants.StringID{
		constants.BMsgTrappedWithVines:  constants.StringIDTeamtrappedwithvines,
		constants.BMsgCaughtInVortex:    constants.StringIDTeamcaughtinvortex,
		constants.BMsgSurroundedByFire:  constants.StringIDTeamsurroundedbyfire,
		constants.BMsgSurroundedByRocks: constants.StringIDTeamsurroundedbyrocks,
	}
	strTableDamageNonTypesDmg = [...]constants.StringID{
		constants.BMsgHurtByVines:       constants.StringIDPkmnhurtbyvines,
		constants.BMsgHurtByVortex:      constants.StringIDPkmnhurtbyvortex,
		constants.BMsgBurningUp:         constants.StringIDPkmnburningup,
		constants.BMsgHurtByRocksThrown: constants.StringIDPkmnhurtbyrocksthrown,
	}
	strTableDefogHazards = [...]constants.StringID{
		constants.HazardsSpikes:      constants.StringIDSpikesdisappearedfromteam,
		constants.HazardsStickyWeb:   constants.StringIDStickywebdisappearedfromteam,
		constants.HazardsToxicSpikes: constants.StringIDToxicspikesdisappearedfromteam,
		constants.HazardsStealthRock: constants.StringIDStealthrockdisappearedfromteam,
		constants.HazardsSteelsurge:  constants.StringIDSharpsteeldisappearedfromteam,
	}
	strTableSpinHazards = [...]constants.StringID{
		constants.HazardsSpikes:      constants.StringIDPkmnblewawayspikes,
		constants.HazardsStickyWeb:   constants.StringIDPkmnblewawaystickyweb,
		constants.HazardsToxicSpikes: constants.StringIDPkmnblewawaytoxicspikes,
		constants.HazardsStealthRock: constants.StringIDPkmnblewawaystealthrock,
		constants.HazardsSteelsurge:  constants.StringIDPkmnblewawaysharpsteel,
	}
	strTableZenMode = [...]constants.StringID{
		constants.BMsgZenModeTriggered: constants.StringIDZenmodetriggered,
		constants.BMsgZenModeEnded:     constants.StringIDZenmodeended,
	}
	strTableBattlePalaceFlavor = [...]constants.StringID{
		constants.BMsgGlintInEye:   constants.StringIDGlintappearsineye,
		constants.BMsgGettingInPos: constants.StringIDPkmngettingintoposition,
		constants.BMsgGrowlDeeply:  constants.StringIDPkmnbegangrowlingdeeply,
		constants.BMsgEagerForMore: constants.StringIDPkmneagerformore,
	}
)

func lookupSlice(tbl []constants.StringID, idx uint8) constants.StringID {
	if int(idx) < len(tbl) {
		return tbl[idx]
	}
	return constants.StringIDEmptystring3
}

// LookupWeatherStartsStringID resuelve gWeatherStartsStringIds[weather] respetando B_OVERWORLD_SNOW
// (PBH: gWeatherStartsStringIds en src/battle_message.c:1199-1217).
func LookupWeatherStartsStringID(w constants.Weather, cfg config.BattleConfig) constants.StringID {
	switch w {
	case constants.WeatherSnow:
		if cfg.OverworldSnow >= constants.Gen9 {
			return constants.StringIDItissnowing
		}
		return constants.StringIDItishailing
	case constants.WeatherFogHorizontal, constants.WeatherFogDiagonal:
		return constants.StringIDFogisdeep
	case constants.WeatherSandstorm:
		return constants.StringIDSandstormisraging
	case constants.WeatherDrought:
		return constants.StringIDSunlightisharsh
	default:
		return constants.StringIDItisraining
	}
}

// LookupStringID resuelve el StringID de una tabla estática de battle_message.c por índice (PBH: printfromtable).
func LookupStringID(tableID StringTableID, idx uint8, cfg config.BattleConfig) constants.StringID {
	switch tableID {
	case StrTableTrainerUsedItem:
		return lookupSlice(strTableTrainerUsedItem[:], idx)
	case StrTableZEffect:
		return lookupSlice(strTableZEffect[:], idx)
	case StrTableMentalHerbCure:
		return lookupSlice(strTableMentalHerbCure[:], idx)
	case StrTableStartingStatus:
		return lookupSlice(strTableStartingStatus[:], idx)
	case StrTableTerrain:
		return lookupSlice(strTableTerrain[:], idx)
	case StrTableTerrainPrevents:
		return lookupSlice(strTableTerrainPrevents[:], idx)
	case StrTableHealingWish:
		return lookupSlice(strTableHealingWish[:], idx)
	case StrTableDmgHazards:
		return lookupSlice(strTableDmgHazards[:], idx)
	case StrTableSwitchInAbility:
		return lookupSlice(strTableSwitchInAbility[:], idx)
	case StrTableMiss:
		return lookupSlice(strTableMiss[:], idx)
	case StrTableNoEscape:
		return lookupSlice(strTableNoEscape[:], idx)
	case StrTableMoveWeatherChange:
		return lookupSlice(strTableMoveWeatherChange[:], idx)
	case StrTableAbilityWeatherChange:
		return lookupSlice(strTableAbilityWeatherChange[:], idx)
	case StrTableWeatherEnds:
		return lookupSlice(strTableWeatherEnds[:], idx)
	case StrTableWeatherTurn:
		return lookupSlice(strTableWeatherTurn[:], idx)
	case StrTableSandStormHailDmg:
		return lookupSlice(strTableSandStormHailDmg[:], idx)
	case StrTableProtectLikeUsed:
		return lookupSlice(strTableProtectLikeUsed[:], idx)
	case StrTableReflectLightScreenSafeguard:
		return lookupSlice(strTableReflectLightScreenSafeguard[:], idx)
	case StrTableLeechSeed:
		return lookupSlice(strTableLeechSeed[:], idx)
	case StrTableRestUsed:
		return lookupSlice(strTableRestUsed[:], idx)
	case StrTableUproarOverTurn:
		return lookupSlice(strTableUproarOverTurn[:], idx)
	case StrTableWokeUp:
		return lookupSlice(strTableWokeUp[:], idx)
	case StrTableUproarAwake:
		return lookupSlice(strTableUproarAwake[:], idx)
	case StrTableStatUp:
		return lookupSlice(strTableStatUp[:], idx)
	case StrTableStatDown:
		return lookupSlice(strTableStatDown[:], idx)
	case StrTableWrapped:
		return lookupSlice(strTableWrapped[:], idx)
	case StrTableMistUsed:
		return lookupSlice(strTableMistUsed[:], idx)
	case StrTableFocusEnergyUsed:
		return lookupSlice(strTableFocusEnergyUsed[:], idx)
	case StrTableTransformUsed:
		return lookupSlice(strTableTransformUsed[:], idx)
	case StrTableSubstituteUsed:
		return lookupSlice(strTableSubstituteUsed[:], idx)
	case StrTableGotPoisoned:
		return lookupSlice(strTableGotPoisoned[:], idx)
	case StrTableGotParalyzed:
		return lookupSlice(strTableGotParalyzed[:], idx)
	case StrTableFellAsleep:
		return lookupSlice(strTableFellAsleep[:], idx)
	case StrTableGotBurned:
		return lookupSlice(strTableGotBurned[:], idx)
	case StrTableGotFrostbite:
		return lookupSlice(strTableGotFrostbite[:], idx)
	case StrTableFrostbiteHealed:
		return lookupSlice(strTableFrostbiteHealed[:], idx)
	case StrTableGotFrozen:
		return lookupSlice(strTableGotFrozen[:], idx)
	case StrTableGotDefrosted:
		return lookupSlice(strTableGotDefrosted[:], idx)
	case StrTableKOFailed:
		return lookupSlice(strTableKOFailed[:], idx)
	case StrTableAttractUsed:
		return lookupSlice(strTableAttractUsed[:], idx)
	case StrTableAbsorbDrain:
		return lookupSlice(strTableAbsorbDrain[:], idx)
	case StrTableSportsUsed:
		return lookupSlice(strTableSportsUsed[:], idx)
	case StrTablePartyStatusHeal:
		return lookupSlice(strTablePartyStatusHeal[:], idx)
	case StrTableFutureMoveUsed:
		return lookupSlice(strTableFutureMoveUsed[:], idx)
	case StrTableBallEscape:
		return lookupSlice(strTableBallEscape[:], idx)
	case StrTableWeatherStarts:
		return LookupWeatherStartsStringID(constants.Weather(idx), cfg)
	case StrTableTerrainStarts:
		return lookupSlice(strTableTerrainStarts[:], idx)
	case StrTablePrimalWeatherBlocks:
		return lookupSlice(strTablePrimalWeatherBlocks[:], idx)
	case StrTableInobedient:
		return lookupSlice(strTableInobedient[:], idx)
	case StrTableSafariReaction:
		return lookupSlice(strTableSafariReaction[:], idx)
	case StrTableSafariGetNear:
		return lookupSlice(strTableSafariGetNear[:], idx)
	case StrTableSafariPokeblockResult:
		return lookupSlice(strTableSafariPokeblockResult[:], idx)
	case StrTableCureStatusBerryEffect:
		return lookupSlice(strTableCureStatusBerryEffect[:], idx)
	case StrTableItemSwap:
		return lookupSlice(strTableItemSwap[:], idx)
	case StrTableFlashFire:
		return lookupSlice(strTableFlashFire[:], idx)
	case StrTableCaughtMon:
		return lookupSlice(strTableCaughtMon[:], idx)
	case StrTableRooms:
		return lookupSlice(strTableRooms[:], idx)
	case StrTableStatusConditions:
		return lookupSlice(strTableStatusConditions[:], idx)
	case StrTableDamageNonTypesStart:
		return lookupSlice(strTableDamageNonTypesStart[:], idx)
	case StrTableDamageNonTypesDmg:
		return lookupSlice(strTableDamageNonTypesDmg[:], idx)
	case StrTableDefogHazards:
		return lookupSlice(strTableDefogHazards[:], idx)
	case StrTableSpinHazards:
		return lookupSlice(strTableSpinHazards[:], idx)
	case StrTableZenMode:
		return lookupSlice(strTableZenMode[:], idx)
	case StrTableBattlePalaceFlavor:
		return lookupSlice(strTableBattlePalaceFlavor[:], idx)
	default:
		return constants.StringIDEmptystring3
	}
}
