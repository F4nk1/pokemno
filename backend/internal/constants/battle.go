// PBH Ref: include/constants/battle.h

package constants

/*
- A battler may be in one of four positions on the field. The first bit determines
- what side the battler is on, either the player's side or the opponent's side.
- The second bit determines what flank the battler is on, either the left or right.
- Note that the opponent's flanks are drawn corresponding to their perspective, so
- their right mon appears on the left, and their left mon appears on the right.
- The battler ID is usually the same as the position, except in the case of link battles.
 *
-   + ------------------------- +
-   |           Opponent's side |
-   |            Right    Left  |
-   |              3       1    |
-   |                           |
-   | Player's side             |
-   |  Left   Right             |
-   |   0       2               |
-   ----------------------------+
-   |                           |
-   |                           |
-   +---------------------------+
*/

type BattlerPosition uint8

const (
	BPositionPlayerLeft    BattlerPosition = 0
	BPositionOpponentLeft  BattlerPosition = 1
	BPositionPlayerRight   BattlerPosition = 2
	BPositionOpponentRight BattlerPosition = 3
	MaxPositionCount       BattlerPosition = 4
	BPositionAbsent        BattlerPosition = 0xFF
)

type BattlerID uint8

const (
	BBattler0        BattlerID = 0
	BBattler1        BattlerID = 1
	BBattler2        BattlerID = 2
	BBattler3        BattlerID = 3
	MaxBattlersCount BattlerID = 4
)

type BattleTrainer uint8

const (
	BTrainer0         BattleTrainer = 0
	BTrainer1         BattleTrainer = 1
	BTrainer2         BattleTrainer = 2
	BTrainer3         BattleTrainer = 3
	MaxBattleTrainers BattleTrainer = 4
)

const (
	BFlankLeft  = 0
	BFlankRight = 1

	BitSide  = 1
	BitFlank = 2
)

// These helpers can be used with either battler ID or positions to get the partner or the opposite mon.
func BattleOpposite(id BattlerID) BattlerID { return id ^ BitSide }
func BattlePartner(id BattlerID) BattlerID  { return id ^ BitFlank }

// Left and right are determined by how they're referred to in tests and everywhere else.
// Left is battlers 0 and 1, right 2 and 3; if you assume the battler referencing them is south,
// left is to the northeast and right to the northwest.
func LeftFoe(battler BattlerID) BattlerID  { return BattleOpposite(battler) & BitSide }
func RightFoe(battler BattlerID) BattlerID { return (BattleOpposite(battler) & BitSide) | BitFlank }

type BattleSide uint8

const (
	BSidePlayer    BattleSide = 0
	BSideOpponent  BattleSide = 1
	NumBattleSides BattleSide = 2
)

// BattleType representa los flags de tipo de combate (BATTLE_TYPE_*).
type BattleType uint32

const (
	BattleTypeDouble           BattleType = 1 << 0
	BattleTypeLink             BattleType = 1 << 1
	BattleTypeIsMaster         BattleType = 1 << 2 // In not-link battles, it's always set.
	BattleTypeTrainer          BattleType = 1 << 3
	BattleTypeFirstBattle      BattleType = 1 << 4
	BattleTypeLinkInBattle     BattleType = 1 << 5 // Set on battle entry, cleared on exit. Checked rarely
	BattleTypeMulti            BattleType = 1 << 6
	BattleTypeSafari           BattleType = 1 << 7
	BattleTypeBattleTower      BattleType = 1 << 8
	BattleTypeCatchTutorial    BattleType = 1 << 9
	BattleTypeRoamer           BattleType = 1 << 10
	BattleTypeEReaderTrainer   BattleType = 1 << 11
	BattleTypeRaid             BattleType = 1 << 12
	BattleTypeLegendary        BattleType = 1 << 13
	BattleType14               BattleType = 1 << 14
	BattleTypeTwoOpponents     BattleType = 1 << 15
	BattleTypeDome             BattleType = 1 << 16
	BattleTypePalace           BattleType = 1 << 17
	BattleTypeArena            BattleType = 1 << 18
	BattleTypeFactory          BattleType = 1 << 19
	BattleTypePike             BattleType = 1 << 20
	BattleTypePyramid          BattleType = 1 << 21
	BattleTypeIngamePartner    BattleType = 1 << 22
	BattleTypeTowerLinkMulti   BattleType = 1 << 23
	BattleTypeRecorded         BattleType = 1 << 24
	BattleTypeRecordedLink     BattleType = 1 << 25
	BattleTypeTrainerHill      BattleType = 1 << 26
	BattleTypeTrainerTower     BattleType = BattleTypeTrainerHill
	BattleTypeSecretBase       BattleType = 1 << 27
	BattleTypeGhost            BattleType = 1 << 28
	BattleTypePokedude         BattleType = 1 << 29
	BattleType30               BattleType = 1 << 30
	BattleTypeRecordedIsMaster BattleType = 1 << 31

	BattleTypeFrontier          = BattleTypeBattleTower | BattleTypeDome | BattleTypePalace | BattleTypeArena | BattleTypeFactory | BattleTypePike | BattleTypePyramid
	BattleTypeFrontierNoPyramid = BattleTypeBattleTower | BattleTypeDome | BattleTypePalace | BattleTypeArena | BattleTypeFactory | BattleTypePike
	BattleTypeRecordedInvalid   = BattleTypeLink | BattleTypeSafari | BattleTypeFirstBattle |
		BattleTypeCatchTutorial | BattleTypeRoamer | BattleTypeEReaderTrainer |
		BattleTypeLegendary | BattleTypeRecorded | BattleTypeTrainerHill | BattleTypeSecretBase

	BattleTypeHasAI              = BattleTypeTrainer | BattleTypeFirstBattle | BattleTypeSafari | BattleTypeRoamer | BattleTypeIngamePartner
	BattleTypeMoreThanTwoBattler = BattleTypeDouble | BattleTypeMulti | BattleTypeIngamePartner | BattleTypeTwoOpponents
	BattleTypePlayerHasPartner   = BattleTypeMulti | BattleTypeIngamePartner | BattleTypeTowerLinkMulti

	// Multibattle test composite flags
	BattleMultiTest    = BattleTypeIsMaster | BattleTypeTrainer | BattleTypeIngamePartner | BattleTypeMulti | BattleTypeTwoOpponents
	BattleTwoVsOneTest = BattleTypeIsMaster | BattleTypeTrainer | BattleTypeIngamePartner | BattleTypeMulti
)

// Equivalentes puros sin estado global a las macros WILD_DOUBLE_BATTLE,
// RECORDED_WILD_BATTLE y BATTLE_TWO_VS_ONE_OPPONENT.
func IsWildDoubleBattle(flags BattleType) bool {
	return flags&BattleTypeDouble != 0 && flags&(BattleTypeLink|BattleTypeTrainer) == 0
}

func IsRecordedWildBattle(flags BattleType) bool {
	return flags&BattleTypeRecorded != 0 && flags&(BattleTypeTrainer|BattleTypeFrontier) == 0
}

func IsBattleTwoVsOneOpponent(flags BattleType, opponentB uint16) bool {
	return flags&BattleTypeIngamePartner != 0 && opponentB == 0xFFFF
}

const (
	RivalBattleHealAfter = 1
	RivalBattleTutorial  = 3
)

// BattleOutcome representa el resultado de un combate (B_OUTCOME_*).
type BattleOutcome uint8

const (
	BOutcomeWon              BattleOutcome = 1
	BOutcomeLost             BattleOutcome = 2
	BOutcomeDrew             BattleOutcome = 3
	BOutcomeRan              BattleOutcome = 4
	BOutcomePlayerTeleported BattleOutcome = 5
	BOutcomeMonFled          BattleOutcome = 6
	BOutcomeCaught           BattleOutcome = 7
	BOutcomeNoSafariBalls    BattleOutcome = 8
	BOutcomeForfeited        BattleOutcome = 9
	BOutcomeMonTeleported    BattleOutcome = 10
	BOutcomeLinkBattleRan    BattleOutcome = 1 << 7 // 128
)

// Status1 representa condiciones de estado no volátiles (STATUS1_*).
// Permanecen fuera de combate y al cambiar de Pokémon.
type Status1 uint32

const (
	Status1None         Status1 = 0
	Status1Sleep        Status1 = (1 << 0) | (1 << 1) | (1 << 2) // First 3 bits (Number of turns to sleep)
	Status1Poison       Status1 = 1 << 3
	Status1Burn         Status1 = 1 << 4
	Status1Freeze       Status1 = 1 << 5
	Status1Paralysis    Status1 = 1 << 6
	Status1ToxicPoison  Status1 = 1 << 7
	Status1ToxicCounter Status1 = (1 << 8) | (1 << 9) | (1 << 10) | (1 << 11)
	Status1Frostbite    Status1 = 1 << 12

	Status1PsnAny        = Status1Poison | Status1ToxicPoison
	Status1Any           = Status1Sleep | Status1Poison | Status1Burn | Status1Freeze | Status1Paralysis | Status1ToxicPoison | Status1Frostbite
	Status1CanMove       = Status1Poison | Status1Burn | Status1Paralysis | Status1ToxicPoison | Status1Frostbite
	Status1Incapacitated = Status1Sleep | Status1Freeze
	Status1IcyAny        = Status1Freeze | Status1Frostbite
	Status1Damaging      = Status1PsnAny | Status1Burn | Status1Frostbite
)

func Status1SleepTurn(num uint32) Status1 { return Status1(num << 0) }
func Status1ToxicTurn(num uint32) Status1 { return Status1(num << 8) }

// VolatileFlags representa flags asociados a cada estado volátil.
type VolatileFlags uint32

const (
	VBatonPassable VolatileFlags = 1 << 0
)

// Volatile expande VOLATILE_DEFINITIONS de include/constants/battle.h.
// Estos estados se eliminan al salir del combate o cambiar de Pokémon.
type Volatile uint16

const (
	VolatileNone Volatile = iota
	VolatileConfusion
	VolatileFlinched
	VolatileUproar
	VolatileTorment
	VolatileBide
	VolatileRampageTurns
	VolatileMultipleTurns
	VolatileWrapped
	VolatileWrappedBy
	VolatileWrappedMove
	VolatilePowder
	VolatileUnused
	VolatileInfatuation
	VolatileDefenseCurl
	VolatileTransformed
	VolatileRage
	VolatileSubstitute
	VolatileDestinyBond
	VolatileEscapePrevention
	VolatileNightmare
	VolatileCursed
	VolatileForesight
	VolatileDragonCheer
	VolatileFocusEnergy
	VolatileBonusCritStages
	VolatileSemiInvulnerable
	VolatileElectrified
	VolatileMudSport
	VolatileWaterSport
	VolatileInfiniteConfusion
	VolatileSaltCure
	VolatileSyrupBomb
	VolatileStickySyrupedBy
	VolatileGlaiveRush
	VolatileLeechSeed
	VolatileLockOn
	VolatilePerishSong
	VolatileMinimize
	VolatileChargeTimer
	VolatileRoot
	VolatileYawn
	VolatileImprison
	VolatileGrudge
	VolatileGastroAcid
	VolatileEmbargo
	VolatileSmackDown
	VolatileTelekinesis
	VolatileMiracleEye
	VolatileMagnetRise
	VolatileHealBlock
	VolatileAquaRing
	VolatileLaserFocus
	VolatilePowerTrick
	VolatileNoRetreat
	VolatileVesselOfRuin
	VolatileSwordOfRuin
	VolatileTabletsOfRuin
	VolatileBeadsOfRuin
	VolatileIsTransformedMonShiny
	VolatileTransformedMonPID
	VolatileTransformedMonSpecies
	VolatileDisabledMove
	VolatileEncoredMove
	VolatileProtectUses
	VolatileStockpileCounter
	VolatileStockpileDef
	VolatileStockpileSpDef
	VolatileStockpileBeforeDef
	VolatileStockpileBeforeSpDef
	VolatileSubstituteHP
	VolatileEncoredMovePos
	VolatileDisableTimer
	VolatileEncoreTimer
	VolatilePerishSongTimer
	VolatileRolloutTimer
	VolatileFuryCutterCounter
	VolatileMetronomeItemCounter
	VolatileBattlerPreventingEscape
	VolatileBattlerWithSureHit
	VolatileMimickedMoves
	VolatileRechargeTimer
	VolatileAutotomizeCount
	VolatileSlowStartTimer
	VolatileEmbargoTimer
	VolatileMagnetRiseTimer
	VolatileTelekinesisTimer
	VolatileHealBlockTimer
	VolatileTauntTimer
	VolatileTormentTimer
	VolatileLaserFocusTimer
	VolatileThroatChopTimer
	VolatileWrapTurns
	VolatileSyrupBombTimer
	VolatileUsedMoves
	VolatileTruantCounter
	VolatileTruantSwitchInHack
	VolatileTarShot
	VolatileOctolock
	VolatileCudChew
	VolatileWeatherAbilityDone
	VolatileTerrainAbilityDone
	VolatileSyrupBombIsShiny
	VolatileUsedProteanLibero
	VolatileFlashFireBoosted
	VolatileBoosterEnergyActivated
	VolatileOverwrittenAbility
	VolatileRoostActive
	VolatileUnburdenActive
	VolatileNeutralizingGas
	VolatileUnnerveActivated
	VolatileEndured
	VolatileTryEjectPack
	VolatileOctolockedBy
	VolatileParadoxBoostedStat
	VolatileUnableToUseMove
	VolatileActivateDancer
)

// VolatileBatonPassable preserva la etiqueta V_BATON_PASSABLE de VOLATILE_DEFINITIONS.
var VolatileBatonPassable = map[Volatile]bool{
	VolatileConfusion:         true,
	VolatileSubstitute:        true,
	VolatileEscapePrevention:  true,
	VolatileCursed:            true,
	VolatileDragonCheer:       true,
	VolatileFocusEnergy:       true,
	VolatileMudSport:          true,
	VolatileWaterSport:        true,
	VolatileInfiniteConfusion: true,
	VolatileLeechSeed:         true,
	VolatileLockOn:            true,
	VolatilePerishSong:        true,
	VolatileRoot:              true,
	VolatileGastroAcid:        true,
	VolatileEmbargo:           true,
	VolatileTelekinesis:       true,
	VolatileMagnetRise:        true,
	VolatileHealBlock:         true,
	VolatileAquaRing:          true,
	VolatilePowerTrick:        true,
	VolatileNoRetreat:         true,
}

func InfatuatedWith(battler BattlerID) uint8 { return uint8(battler) + 1 }
func LeechSeededBy(battler BattlerID) uint8  { return uint8(battler) + 1 }

type SemiInvulnerableState uint8

const (
	StateNone SemiInvulnerableState = iota
	StateUnderground
	StateUnderwater
	StateOnAir
	StatePhantomForce
	StateSkyDrop
	StateCommander
	SemiInvulnerableCount
)

type SemiInvulnerableExclusion uint8

const (
	CheckAll SemiInvulnerableExclusion = iota
	ExcludeCommander
)

// HitMarker representa los flags HITMARKER_*.
type HitMarker uint32

const (
	HitMarkerNoAnimations     HitMarker = 1 << 7 // set from battleSceneOff. Never changed during battle
	HitMarkerUnused8          HitMarker = 1 << 8
	HitMarkerUnused9          HitMarker = 1 << 9
	HitMarkerUnused10         HitMarker = 1 << 10
	HitMarkerUnused11         HitMarker = 1 << 11
	HitMarkerUnused12         HitMarker = 1 << 12
	HitMarkerUnused13         HitMarker = 1 << 13
	HitMarkerUnused14         HitMarker = 1 << 14
	HitMarkerRun              HitMarker = 1 << 15
	HitMarkerUnused16         HitMarker = 1 << 16
	HitMarkerDisableAnimation HitMarker = 1 << 17 // disable animations during battle scripts, e.g. for Bug Bite
	HitMarkerUnused18         HitMarker = 1 << 18
	HitMarkerUnused19         HitMarker = 1 << 19
	HitMarkerUnused20         HitMarker = 1 << 20
	HitMarkerUnused21         HitMarker = 1 << 21
	HitMarkerPlayerFainted    HitMarker = 1 << 22
	HitMarkerUnused23         HitMarker = 1 << 23
	HitMarkerUnused24         HitMarker = 1 << 24
	HitMarkerUnused25         HitMarker = 1 << 25
	HitMarkerUnused26         HitMarker = 1 << 26
	HitMarkerUnused27         HitMarker = 1 << 27
)

// HitMarkerFainted usa los bits 28, 29, 30 y 31 según el battler.
func HitMarkerFainted(battler BattlerID) HitMarker { return 1 << (uint32(battler) + 28) }

// SideStatus representa estados por lado del campo (SIDE_STATUS_*).
type SideStatus uint16

const (
	SideStatusReflect        SideStatus = 1 << 0
	SideStatusLightScreen    SideStatus = 1 << 1
	SideStatusSafeguard      SideStatus = 1 << 2
	SideStatusMist           SideStatus = 1 << 3
	SideStatusTailwind       SideStatus = 1 << 4
	SideStatusAuroraVeil     SideStatus = 1 << 5
	SideStatusLuckyChant     SideStatus = 1 << 6
	SideStatusDamageNonTypes SideStatus = 1 << 7
	SideStatusRainbow        SideStatus = 1 << 8
	SideStatusSeaOfFire      SideStatus = 1 << 9
	SideStatusSwamp          SideStatus = 1 << 10

	SideStatusScreenAny = SideStatusReflect | SideStatusLightScreen | SideStatusAuroraVeil
	SideStatusPledgeAny = SideStatusRainbow | SideStatusSeaOfFire | SideStatusSwamp
	SideStatusGoodFog   = SideStatusScreenAny | SideStatusSafeguard | SideStatusMist
	SideStatusGoodCourt = SideStatusGoodFog | SideStatusTailwind | SideStatusLuckyChant | SideStatusRainbow
	SideStatusBadCourt  = SideStatusDamageNonTypes | SideStatusSeaOfFire | SideStatusSwamp
)

type Hazards uint8

const (
	HazardsNone Hazards = iota
	HazardsSpikes
	HazardsStickyWeb
	HazardsToxicSpikes
	HazardsStealthRock
	HazardsSteelsurge
	HazardsMaxCount
)

// TypeSideHazard se usa para hazards de entrada con daño elemental.
// TypeRock y TypeSteel se definen en include/constants/pokemon.h.
type TypeSideHazard uint8

const (
	TypeSideHazardPointedStones = TypeSideHazard(TypeRock)
	TypeSideHazardSharpSteel    = TypeSideHazard(TypeSteel)
)

// FieldStatus representa estados que afectan todo el campo (STATUS_FIELD_*).
type FieldStatus uint16

const (
	StatusFieldMagicRoom       FieldStatus = 1 << 0
	StatusFieldTrickRoom       FieldStatus = 1 << 1
	StatusFieldWonderRoom      FieldStatus = 1 << 2
	StatusFieldMudSport        FieldStatus = 1 << 3
	StatusFieldWaterSport      FieldStatus = 1 << 4
	StatusFieldGravity         FieldStatus = 1 << 5
	StatusFieldGrassyTerrain   FieldStatus = 1 << 6
	StatusFieldMistyTerrain    FieldStatus = 1 << 7
	StatusFieldElectricTerrain FieldStatus = 1 << 8
	StatusFieldPsychicTerrain  FieldStatus = 1 << 9
	StatusFieldIonDeluge       FieldStatus = 1 << 10
	StatusFieldFairyLock       FieldStatus = 1 << 11

	StatusFieldTerrainAny = StatusFieldGrassyTerrain | StatusFieldMistyTerrain | StatusFieldElectricTerrain | StatusFieldPsychicTerrain
)

// MoveResult describe los flags de resultado de un movimiento (MOVE_RESULT_*).
type MoveResult uint16

const (
	MoveResultMissed              MoveResult = 1 << 0
	MoveResultSuperEffective      MoveResult = 1 << 1
	MoveResultNotVeryEffective    MoveResult = 1 << 2
	MoveResultDoesntAffectFoe     MoveResult = 1 << 3
	MoveResultOneHitKO            MoveResult = 1 << 4
	MoveResultOneHitKONoAffect    MoveResult = 1 << 5
	MoveResultOneHitKOSturdy      MoveResult = 1 << 6
	MoveResultFailed              MoveResult = 1 << 7
	MoveResultFoeEndured          MoveResult = 1 << 8
	MoveResultFoeHungOn           MoveResult = 1 << 9
	MoveResultSturdied            MoveResult = 1 << 10
	MoveResultFoeEnduredAffection MoveResult = 1 << 11

	MoveResultAvoidedAttack = MoveResultMissed | MoveResultFailed
	MoveResultNoEffect      = MoveResultMissed | MoveResultFailed | MoveResultDoesntAffectFoe
)

type BattleWeather uint8

const (
	BattleWeatherRain BattleWeather = iota
	BattleWeatherRainPrimal
	BattleWeatherRainDownpour
	BattleWeatherSun
	BattleWeatherSunPrimal
	BattleWeatherSandstorm
	BattleWeatherHail
	BattleWeatherSnow
	BattleWeatherFog
	BattleWeatherStrongWinds
	BattleWeatherCount
)

// BattleWeatherFlag representa máscaras de clima en combate (B_WEATHER_*).
type BattleWeatherFlag uint16

const (
	BWeatherNone         BattleWeatherFlag = 0
	BWeatherRainNormal   BattleWeatherFlag = 1 << BattleWeatherRain
	BWeatherRainPrimal   BattleWeatherFlag = 1 << BattleWeatherRainPrimal
	BWeatherRainDownpour BattleWeatherFlag = 1 << BattleWeatherRainDownpour // unused
	BWeatherRain                           = BWeatherRainNormal | BWeatherRainPrimal | BWeatherRainDownpour
	BWeatherSunNormal    BattleWeatherFlag = 1 << BattleWeatherSun
	BWeatherSunPrimal    BattleWeatherFlag = 1 << BattleWeatherSunPrimal
	BWeatherSun                            = BWeatherSunNormal | BWeatherSunPrimal
	BWeatherSandstorm    BattleWeatherFlag = 1 << BattleWeatherSandstorm
	BWeatherHail         BattleWeatherFlag = 1 << BattleWeatherHail
	BWeatherSnow         BattleWeatherFlag = 1 << BattleWeatherSnow
	BWeatherFog          BattleWeatherFlag = 1 << BattleWeatherFog
	BWeatherStrongWinds  BattleWeatherFlag = 1 << BattleWeatherStrongWinds

	BWeatherDamagingAny = BWeatherHail | BWeatherSandstorm
	BWeatherIcyAny      = BWeatherHail | BWeatherSnow
	BWeatherLowLight    = BWeatherFog | BWeatherIcyAny | BWeatherRain | BWeatherSandstorm
	BWeatherPrimalAny   = BWeatherRainPrimal | BWeatherSunPrimal | BWeatherStrongWinds
	BWeatherAny         = BWeatherRain | BWeatherSandstorm | BWeatherSun | BWeatherIcyAny | BWeatherStrongWinds | BWeatherFog
)

// MoveEffect representa los efectos secundarios/adicionales de movimientos (MOVE_EFFECT_*).
// Explicit numbers until frostbite because those shouldn't be shifted.
type MoveEffect uint8

const (
	MoveEffectNone          MoveEffect = 0
	MoveEffectSleep         MoveEffect = 1
	MoveEffectPoison        MoveEffect = 2
	MoveEffectBurn          MoveEffect = 3
	MoveEffectFreeze        MoveEffect = 4
	MoveEffectParalysis     MoveEffect = 5
	MoveEffectToxic         MoveEffect = 6
	MoveEffectFrostbite     MoveEffect = 7
	MoveEffectConfusion     MoveEffect = iota
	MoveEffectFlinch
	MoveEffectTriAttack
	MoveEffectUproar
	MoveEffectPayday
	MoveEffectWrap
	MoveEffectAtkPlus1
	MoveEffectDefPlus1
	MoveEffectSpdPlus1
	MoveEffectSpAtkPlus1
	MoveEffectSpDefPlus1
	MoveEffectAccPlus1
	MoveEffectEvsPlus1
	MoveEffectAtkMinus1
	MoveEffectDefMinus1
	MoveEffectSpdMinus1
	MoveEffectSpAtkMinus1
	MoveEffectSpDefMinus1
	MoveEffectAccMinus1
	MoveEffectEvsMinus1
	MoveEffectRemoveArgType
	MoveEffectRecharge
	MoveEffectRage
	MoveEffectPreventEscape
	MoveEffectNightmare
	MoveEffectGlaiveRush
	MoveEffectAllStatsUp
	MoveEffectRemoveStatus
	MoveEffectAtkDefDown
	MoveEffectAtkPlus2
	MoveEffectDefPlus2
	MoveEffectSpdPlus2
	MoveEffectSpAtkPlus2
	MoveEffectSpDefPlus2
	MoveEffectAccPlus2
	MoveEffectEvsPlus2
	MoveEffectAtkMinus2
	MoveEffectDefMinus2
	MoveEffectSpdMinus2
	MoveEffectSpAtkMinus2
	MoveEffectSpDefMinus2
	MoveEffectAccMinus2
	MoveEffectEvsMinus2
	MoveEffectScaleShot
	MoveEffectThrash
	MoveEffectDefSpDefDown
	MoveEffectClearSmog
	MoveEffectFlameBurst
	MoveEffectFeint
	MoveEffectVCreate
	MoveEffectHappyHour
	MoveEffectCoreEnforcer
	MoveEffectThroatChop
	MoveEffectIncinerate
	MoveEffectBugBite
	MoveEffectRecoilHP25
	MoveEffectTrapBoth
	MoveEffectRound
	MoveEffectDireClaw
	MoveEffectSyrupBomb
	MoveEffectFloralHealing
	MoveEffectSecretPower
	MoveEffectPsychicNoise
	MoveEffectTeraBlast
	MoveEffectOrderUp
	MoveEffectIonDeluge
	MoveEffectHaze
	MoveEffectLeechSeed
	MoveEffectReflect
	MoveEffectLightScreen
	MoveEffectSaltCure
	MoveEffectEerieSpell

	// Max move effects happen earlier in the execution chain.
	MoveEffectRaiseTeamAttack
	MoveEffectRaiseTeamDefense
	MoveEffectRaiseTeamSpeed
	MoveEffectRaiseTeamSpAtk
	MoveEffectRaiseTeamSpDef
	MoveEffectLowerAttackSide
	MoveEffectLowerDefenseSide
	MoveEffectLowerSpeedSide
	MoveEffectLowerSpAtkSide
	MoveEffectLowerSpDefSide
	MoveEffectSun
	MoveEffectRain
	MoveEffectSandstorm
	MoveEffectHail
	MoveEffectMistyTerrain
	MoveEffectGrassyTerrain
	MoveEffectElectricTerrain
	MoveEffectPsychicTerrain
	MoveEffectVineLash
	MoveEffectWildfire
	MoveEffectCannonade
	MoveEffectEffectSporeSide
	MoveEffectParalyzeSide
	MoveEffectConfusePayDaySide
	MoveEffectCritPlusSide
	MoveEffectPreventEscapeSide
	MoveEffectAuroraVeil
	MoveEffectInfatuateSide
	MoveEffectRecycleBerries
	MoveEffectPoisonSide
	MoveEffectDefog
	MoveEffectPoisonParalyzeSide
	MoveEffectHealTeam
	MoveEffectSpite
	MoveEffectGravity
	MoveEffectVolcalith
	MoveEffectSandblastSide
	MoveEffectYawnFoe
	MoveEffectLowerEvasivenessSide
	MoveEffectAromatherapy
	MoveEffectConfuseSide
	MoveEffectSteelsurge   // Steel type rocks
	MoveEffectStealthRock  // Max Move rocks
	MoveEffectTormentSide
	MoveEffectLowerSpeed2Side
	MoveEffectFireSpinSide
	MoveEffectFixedPower
	// Max move effects end.

	// Move effects that happen before the move hits. Set in SetPreAttackMoveEffect.
	MoveEffectBreakScreen
	MoveEffectStealStats
	MoveEffectBeatUpMessage // Handles the message printing for gen2, 3 and 4

	NumMoveEffects
)

// MoveEffectFreezeOrFrostbite reemplaza la macro condicional `#if B_USE_FROSTBITE == TRUE`
// sin acoplar package constants (P01) a package config (P02).
func MoveEffectFreezeOrFrostbite(useFrostbite bool) MoveEffect {
	if useFrostbite {
		return MoveEffectFrostbite
	}
	return MoveEffectFreeze
}

type BattleEnvironments uint8

const (
	BattleEnvironmentGrass BattleEnvironments = iota
	BattleEnvironmentLongGrass
	BattleEnvironmentSand
	BattleEnvironmentUnderwater
	BattleEnvironmentWater
	BattleEnvironmentPond
	BattleEnvironmentMountain
	BattleEnvironmentCave
	BattleEnvironmentBuilding
	BattleEnvironmentPlain
	BattleEnvironmentFrontier
	BattleEnvironmentGym
	BattleEnvironmentLeader
	BattleEnvironmentMagma
	BattleEnvironmentAqua
	BattleEnvironmentSidney
	BattleEnvironmentPhoebe
	BattleEnvironmentGlacia
	BattleEnvironmentDrake
	BattleEnvironmentChampion
	BattleEnvironmentGroudon
	BattleEnvironmentKyogre
	BattleEnvironmentRayquaza
	// New battle environments are used for Secret Power and Nature Power but not fully implemented.
	BattleEnvironmentSoaring
	BattleEnvironmentSkyPillar
	BattleEnvironmentBurialGround
	BattleEnvironmentPuddle
	BattleEnvironmentMarsh
	BattleEnvironmentSwamp
	BattleEnvironmentSnow
	BattleEnvironmentIce
	BattleEnvironmentVolcano
	BattleEnvironmentDistortionWorld
	BattleEnvironmentSpace
	BattleEnvironmentUltraSpace
	BattleEnvironmentCount
)

// Helpers que reemplazan B_WAIT_TIME_* evitando depender de package config (P02).
func BWaitTimeLong(multiplier int) int     { return multiplier * 4 }
func BWaitTimeMed(multiplier int) int      { return multiplier * 3 }
func BWaitTimeShort(multiplier int) int    { return multiplier * 2 }
func BWaitTimeShortest(multiplier int) int { return multiplier }

const (
	FleeItem    = 1
	FleeAbility = 2

	// Return value for IsRunningFromBattleImpossible.
	BattleRunSuccess   = 0
	BattleRunForbidden = 1
	BattleRunFailure   = 2

	BWinTypeNormal        = 0
	BWinTypeArena         = 1
	BWinTypeKantoTutorial = 2
)

// Window IDs (referencia de UI/protocolo de mensajes de combate).
const (
	BWinMsg              = 0
	BWinActionPrompt     = 1 // "What will {x} do?"
	BWinActionMenu       = 2 // "Fight/Pokémon/Bag/Run" menu
	BWinMoveName1        = 3 // Top left
	BWinMoveName2        = 4 // Top right
	BWinMoveName3        = 5 // Bottom left
	BWinMoveName4        = 6 // Bottom right
	BWinPP               = 7
	BWinDummy            = 8
	BWinPPRemaining      = 9
	BWinMoveType         = 10
	BWinSwitchPrompt     = 11 // "Switch which?"
	BWinYesNo            = 12
	BWinLevelUpBox       = 13
	BWinLevelUpBanner    = 14
	BWinVSPlayer         = 15
	BWinVSOpponent       = 16
	BWinVSMultiPlayer1   = 17
	BWinVSMultiPlayer2   = 18
	BWinVSMultiPlayer3   = 19
	BWinVSMultiPlayer4   = 20
	BWinVSOutcomeDraw    = 21
	BWinVSOutcomeLeft    = 22
	BWinVSOutcomeRight   = 23
	BWinMoveDescription  = 24
	BWinOakOldMan        = 25

	// Duplicate ID values for windows that Battle Arena uses differently.
	ArenaWinPlayerName    = 15
	ArenaWinVS            = 16
	ArenaWinOpponentName  = 17
	ArenaWinMind          = 18
	ArenaWinSkill         = 19
	ArenaWinBody          = 20
	ArenaWinJudgmentTitle = 21
	ArenaWinJudgmentText  = 22

	// Flag for BattlePutTextOnWindow. Never set.
	BWinCopyToVRAM = 1 << 7

	// Indicator for the party summary bar to display an empty slot.
	HPEmptySlot = 0xFFFF
)

type MoveTarget uint8

const (
	TargetNone MoveTarget = iota
	TargetSelected
	TargetSmart // Like target select but can also smartly redirect to partner. Works only with strikeCount > 1 moves
	TargetDepends
	TargetOpponent
	TargetRandom
	TargetBoth
	TargetUser
	TargetAlly
	TargetUserAndAlly
	TargetUserOrAlly // Acupressure
	TargetFoesAndAlly
	TargetField          // Moves that target the field, e.g. Rain Dance
	TargetOpponentsField // Targets all other battlers and self, e.g. Teatime
	TargetAllBattlers
)

// Constants for Parental Bond
const (
	ParentalBond1stHit = 2
	ParentalBond2ndHit = 1
	ParentalBondOff    = 0
)

// Constants for Torment
const PermanentTorment = 0xF

type FaintedActions uint8

const (
	FaintedActionsNoMonsToSwitch FaintedActions = iota
	FaintedActionsGiveExp
	FaintedActionsSetAbsentFlags
	FaintedActionsWaitState
	FaintedActionsHandleFaintedMon
	FaintedActionsHandleNextBattler
	FaintedActionsMaxCase
)

// StartingStatus expande STARTING_STATUS_DEFINITIONS de include/constants/battle.h.
type StartingStatus uint8

const (
	StartingStatusElectricTerrain StartingStatus = iota
	StartingStatusElectricTerrainTemporary
	StartingStatusMistyTerrain
	StartingStatusMistyTerrainTemporary
	StartingStatusGrassyTerrain
	StartingStatusGrassyTerrainTemporary
	StartingStatusPsychicTerrain
	StartingStatusPsychicTerrainTemporary
	StartingStatusTrickRoom
	StartingStatusTrickRoomTemporary
	StartingStatusMagicRoom
	StartingStatusMagicRoomTemporary
	StartingStatusWonderRoom
	StartingStatusWonderRoomTemporary
	StartingStatusTailwindPlayer
	StartingStatusTailwindPlayerTemporary
	StartingStatusTailwindOpponent
	StartingStatusTailwindOpponentTemporary
	StartingStatusRainbowPlayer
	StartingStatusRainbowPlayerTemporary
	StartingStatusRainbowOpponent
	StartingStatusRainbowOpponentTemporary
	StartingStatusSeaOfFirePlayer
	StartingStatusSeaOfFirePlayerTemporary
	StartingStatusSeaOfFireOpponent
	StartingStatusSeaOfFireOpponentTemporary
	StartingStatusSwampPlayer
	StartingStatusSwampPlayerTemporary
	StartingStatusSwampOpponent
	StartingStatusSwampOpponentTemporary
	// Hazards
	StartingStatusSpikesPlayerL1
	StartingStatusSpikesPlayerL2
	StartingStatusSpikesPlayerL3
	StartingStatusSpikesOpponentL1
	StartingStatusSpikesOpponentL2
	StartingStatusSpikesOpponentL3
	StartingStatusToxicSpikesPlayerL1
	StartingStatusToxicSpikesPlayerL2
	StartingStatusToxicSpikesOpponentL1
	StartingStatusToxicSpikesOpponentL2
	StartingStatusStickyWebPlayer
	StartingStatusStickyWebOpponent
	StartingStatusStealthRockPlayer
	StartingStatusStealthRockOpponent
	StartingStatusSharpSteelPlayer
	StartingStatusSharpSteelOpponent
)

type SlideMsgStates uint8

const (
	PrintSlideMessage SlideMsgStates = iota
	RestoreBattlerSlideControl
)

type MonState uint8

const (
	MonInBattle MonState = iota
	MonOutsideBattle
)

type CalcDamageState uint8

const (
	CanDamage CalcDamageState = iota
	WillFail
	CheckAccuracy
)

type SubmoveState uint8

const (
	SubmoveNoEffect SubmoveState = iota
	SubmoveSuccess
	SubmoveFailure
)