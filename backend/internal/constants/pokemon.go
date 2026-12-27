// PBH Ref: include/constants/pokemon.h
package constants

// Type identifica los tipos elementales de Pokémon y movimientos.
type Type uint8

const (
	TypeNone Type = iota
	TypeNormal
	TypeFighting
	TypeFlying
	TypePoison
	TypeGround
	TypeRock
	TypeBug
	TypeGhost
	TypeSteel
	TypeMystery
	TypeFire
	TypeWater
	TypeGrass
	TypeElectric
	TypePsychic
	TypeIce
	TypeDragon
	TypeDark
	TypeFairy
	TypeStellar
	NumberOfMonTypes
)

// EggGroup identifica los grupos huevo de crianza.
type EggGroup uint8

const (
	EggGroupNone EggGroup = iota
	EggGroupMonster
	EggGroupWater1
	EggGroupBug
	EggGroupFlying
	EggGroupField
	EggGroupFairy
	EggGroupGrass
	EggGroupHumanLike
	EggGroupWater3
	EggGroupMineral
	EggGroupAmorphous
	EggGroupWater2
	EggGroupDitto
	EggGroupDragon
	EggGroupNoEggsDiscovered
)

const EggGroupsPerMon = 2

// Nature identifica las 25 naturalezas de Pokémon y los sentinels de generación.
type Nature uint8

const (
	NatureHardy   Nature = iota // Neutral
	NatureLonely                // +Atk -Def
	NatureBrave                 // +Atk -Speed
	NatureAdamant               // +Atk -SpAtk
	NatureNaughty               // +Atk -SpDef
	NatureBold                  // +Def -Atk
	NatureDocile                // Neutral
	NatureRelaxed               // +Def -Speed
	NatureImpish                // +Def -SpAtk
	NatureLax                   // +Def -SpDef
	NatureTimid                 // +Speed -Atk
	NatureHasty                 // +Speed -Def
	NatureSerious               // Neutral
	NatureJolly                 // +Speed -SpAtk
	NatureNaive                 // +Speed -SpDef
	NatureModest                // +SpAtk -Atk
	NatureMild                  // +SpAtk -Def
	NatureQuiet                 // +SpAtk -Speed
	NatureBashful               // Neutral
	NatureRash                  // +SpAtk -SpDef
	NatureCalm                  // +SpDef -Atk
	NatureGentle                // +SpDef -Def
	NatureSassy                 // +SpDef -Speed
	NatureCareful               // +SpDef -SpAtk
	NatureQuirky                // Neutral
	NumNatures
)

const (
	NatureRandom         = NumNatures
	NatureMaySynchronize = NumNatures + 1
)

// Stat identifica las estadísticas base y de combate de un Pokémon.
type Stat uint8

const (
	StatHP Stat = iota
	StatAtk
	StatDef
	StatSpeed
	StatSpAtk
	StatSpDef
	StatAcc     // Only in battles.
	StatEvasion // Only in battles.
)

const (
	NumStats       = StatAcc
	NumNatureStats = NumStats - 1 // excludes HP
	NumBattleStats = NumStats + 2 // includes Accuracy and Evasion
)

// Rangos de etapas de stat y probabilidad base shiny.
const (
	MinStatStage     = 0
	DefaultStatStage = 6
	MaxStatStage     = 12

	// Actual probability is ShinyOdds/65536.
	ShinyOdds = 8
)

// Ribbon identifica las cintas usadas por TV y PokéNav.
type Ribbon uint8

const (
	ChampionRibbon Ribbon = iota
	CoolRibbonNormal
	CoolRibbonSuper
	CoolRibbonHyper
	CoolRibbonMaster
	BeautyRibbonNormal
	BeautyRibbonSuper
	BeautyRibbonHyper
	BeautyRibbonMaster
	CuteRibbonNormal
	CuteRibbonSuper
	CuteRibbonHyper
	CuteRibbonMaster
	SmartRibbonNormal
	SmartRibbonSuper
	SmartRibbonHyper
	SmartRibbonMaster
	ToughRibbonNormal
	ToughRibbonSuper
	ToughRibbonHyper
	ToughRibbonMaster
	WinningRibbon
	VictoryRibbon
	ArtistRibbon
	EffortRibbon
	MarineRibbon
	LandRibbon
	SkyRibbon
	CountryRibbon
	NationalRibbon
	EarthRibbon
	WorldRibbon
)

const (
	FirstGiftRibbon = MarineRibbon
	LastGiftRibbon  = WorldRibbon
	NumGiftRibbons  = 1 + LastGiftRibbon - FirstGiftRibbon

	// The above gift ribbons (Marine - World) are special distribution ribbons that
	// correspond to 1 bit each in the Pokémon struct. In Gen 3 they're used to get an
	// index into giftRibbons in the save block (0-64, 0 is 'no ribbon').
	MaxGiftRibbon = 64
)

// Niveles límite de Pokémon y Dynamax.
const (
	MinLevel        = 1
	MaxLevel        = 100
	MaxDynamaxLevel = 10
)

// OTIDMethod indica cómo se asigna el OT ID al generar un Pokémon.
type OTIDMethod uint8

const (
	OTIDPlayerID OTIDMethod = iota
	OTIDPreset
	OTIDRandomNoShiny
)

// MonGiveResult indica el destino al entregar un Pokémon al jugador.
type MonGiveResult uint8

const (
	MonGivenToParty MonGiveResult = iota
	MonGivenToPC
	MonCantGive
)

// PlayerUsableMonsStatus indica cuántos Pokémon utilizables tiene el jugador para combate doble.
type PlayerUsableMonsStatus uint8

const (
	PlayerHasTwoUsableMons PlayerUsableMonsStatus = iota
	PlayerHasOneMon
	PlayerHasOneUsableMon
)

// Sentinels y máscaras de aprendizaje de movimientos por nivel.
const (
	MonAlreadyKnowsMove uint16 = 0xFFFE
	MonHasMaxMoves      uint16 = 0xFFFF

	LevelUpMoveID  uint16 = 0x01FF
	LevelUpMoveLv  uint16 = 0xFE00
	LevelUpMoveEnd uint16 = 0xFFFF

	MaxLevelUpMoves = 20
)

// MonGender representa el género/ratio de género de un Pokémon.
type MonGender uint8

const (
	MonMale       MonGender = 0x00
	MonFemale     MonGender = 0xFE
	MonGenderless MonGender = 0xFF
)

// MonGenderPolicy controla la generación de género (aleatorio o sujeto a Gran Encanto).
type MonGenderPolicy uint8

const (
	MonGenderRandom       MonGenderPolicy = 0x01
	MonGenderMayCuteCharm MonGenderPolicy = 0x02
)

// FriendshipEvent identifica los eventos que ajustan la amistad en AdjustFriendship.
type FriendshipEvent uint8

const (
	FriendshipEventGrowLevel    FriendshipEvent = iota
	FriendshipEventVitamin                      // unused, handled by PokemonUseItemEffects
	FriendshipEventBattleItem                   // unused, handled by PokemonUseItemEffects
	FriendshipEventLeagueBattle
	FriendshipEventLearnTMHM
	FriendshipEventWalking
	FriendshipEventFaintSmall
	FriendshipEventFaintFieldPsn
	FriendshipEventFaintLarge // If opponent was >= 30 levels higher. See AdjustFriendshipOnBattleFaint
	FriendshipEventMassage
)

// FriendshipTier representa los rangos de amistad devueltos por GetLeadMonFriendshipScore.
type FriendshipTier uint8

const (
	FriendshipNone FriendshipTier = iota
	Friendship1To49
	Friendship50To99
	Friendship100To149
	Friendship150To199
	Friendship200To254
	FriendshipMax
)

// AffectionHearts representa los niveles de afecto derivados de la amistad (GetBattlerAffectionHearts).
type AffectionHearts uint8

const (
	AffectionNoHearts    AffectionHearts = iota // 0-79 friendship
	AffectionOneHeart                           // 80-129 friendship
	AffectionTwoHearts                          // 130-179 friendship
	AffectionThreeHearts                        // 180-219 friendship
	AffectionFourHearts                         // 220-254 friendship
	AffectionFiveHearts                         // Max friendship
)

// StandardFriendship devuelve la amistad base estándar según P_UPDATED_FRIENDSHIP (Gen >= 8 -> 50, si no 70).
func StandardFriendship(updatedFriendshipGen uint8) uint8 {
	if updatedFriendshipGen >= 8 {
		return 50
	}
	return 70
}

// Límites de amistad, brillo, condición, IVs y EVs.
const (
	MaxFriendship = 255
	MaxSheen      = 255
	MaxCondition  = 255

	MaxPerStatIVs = 31
	MaxIVMask     = 31
	UseRandomIVs  = MaxPerStatIVs + 1
	MaxTotalEVs   = 510
)

// MaxPerStatEVs devuelve el tope de EVs por stat según P_EV_CAP (Gen >= 6 -> 252, si no 255).
func MaxPerStatEVs(evCapGen uint8) uint8 {
	if evCapGen >= 6 {
		return 252
	}
	return 255
}

// EVItemRaiseLimit devuelve el tope de EVs alcanzable con vitaminas según I_VITAMIN_EV_CAP y P_EV_CAP.
func EVItemRaiseLimit(vitaminEVCapGen, evCapGen uint8) uint8 {
	if vitaminEVCapGen >= 8 {
		return MaxPerStatEVs(evCapGen)
	}
	return 100
}

// DamageCategory identifica la categoría de daño de un movimiento.
type DamageCategory uint8

const (
	DamageCategoryPhysical DamageCategory = iota
	DamageCategorySpecial
	DamageCategoryStatus
)

// GrowthRate identifica la curva de experiencia de una especie.
type GrowthRate uint8

const (
	GrowthMediumFast GrowthRate = iota
	GrowthErratic
	GrowthFluctuating
	GrowthMediumSlow
	GrowthFast
	GrowthSlow
)

// BodyColor identifica el color corporal usado en búsquedas de Pokédex.
type BodyColor uint8

const (
	BodyColorRed BodyColor = iota
	BodyColorBlue
	BodyColorYellow
	BodyColorGreen
	BodyColorBlack
	BodyColorBrown
	BodyColorPurple
	BodyColorGray
	BodyColorWhite
	BodyColorPink
)

// EvolutionsEnd marca el final de un arreglo de evoluciones.
const EvolutionsEnd uint16 = 0xFFFF

// EvolutionCondition identifica las condiciones adicionales de evolución.
type EvolutionCondition uint8

const (
	// Gen 2
	IfGender        EvolutionCondition = iota // The Pokémon is of specific gender.
	IfTime                                    // It is currently the specific time of day.
	IfNotTime                                 // It is NOT currently the specific time of day.
	IfMinFriendship                           // The Pokémon has the defined amount of Friendship.
	IfAtkGtDef                                // The Pokémon's Attack is greater than its Defense stat.
	IfAtkEqDef                                // The Pokémon's Attack is equal to its Defense stat.
	IfAtkLtDef                                // The Pokémon's Attack is lower than its Defense stat.
	IfHoldItem                                // The Pokémon is holding a specific item.
	// Gen 3
	IfPIDUpperModulo10Gt // The Pokémon's upper personality value's modulo by 10 is greater than the defined value.
	IfPIDUpperModulo10Eq // The Pokémon's upper personality value's modulo by 10 is equal to the defined value.
	IfPIDUpperModulo10Lt // The Pokémon's upper personality value's modulo by 10 is lower or equal than the defined value.
	IfMinBeauty          // The Pokémon has the defined amount of Beauty.
	IfMinCoolness        // The Pokémon has the defined amount of Coolness.
	IfMinSmartness       // The Pokémon has the defined amount of Smartness. (aka Cleverness in Gen6+)
	IfMinToughness       // The Pokémon has the defined amount of Toughness.
	IfMinCuteness        // The Pokémon has the defined amount of Cuteness.
	// Gen 4
	IfSpeciesInParty // The party contains a Pokémon of the specified species.
	IfInMap          // The player is currently in the specific map.
	IfInMapsec       // The player is currently in the specific map sector.
	IfKnowsMove      // The Pokémon knows specific move.
	// Gen 5
	IfTradePartnerSpecies // The Pokémon is traded for a specific species.
	// Gen 6
	IfTypeInParty   // The party contains a Pokémon of the specified type.
	IfWeather       // It is currently the specific weather in the current map.
	IfKnowsMoveType // The Pokémon knows a move with a specific type.
	// Gen 8
	IfNature          // The Pokémon has a specific nature.
	IfAmpedNature     // Hardy, Brave, Adamant, Naughty, Docile, Impish, Lax, Hasty, Jolly, Naive, Rash, Sassy, or Quirky.
	IfLowKeyNature    // Lonely, Bold, Relaxed, Timid, Serious, Modest, Mild, Quiet, Bashful, Calm, Gentle, or Careful.
	IfRecoilDamageGe  // The Pokémon suffered at least certain amount of non-fainting recoil damage.
	IfCurrentDamageGe // The Pokémon has the specified difference of HP from its Max HP.
	IfCriticalHitsGe  // The Pokémon performed the specified number of critical hits in one battle at least.
	IfUsedMoveXTimes  // The Pokémon has used a move for at least X amount of times.
	// Gen 9
	IfDefeatXWithItems  // The Pokémon defeated X amount of Pokémon of the specified species that are holding the specified item.
	IfPIDModulo100Gt    // The Pokémon's personality value's modulo by 100 is greater than the defined value.
	IfPIDModulo100Eq    // The Pokémon's personality value's modulo by 100 is equal to the defined value.
	IfPIDModulo100Lt    // The Pokémon's personality value's modulo by 100 is lower than the defined value.
	IfMinOverworldSteps // The Player has taken a specific amount of steps in the overworld with the Pokémon following them or in the first slot of the party.
	IfBagItemCount      // The Player has the specific amount of an item in the bag. It then removes those items.
	IfRegion            // The Player is in the specific region.
	IfNotRegion         // The Player is NOT in the specific region.
	ConditionsEnd
)

// EvolutionMethod identifica el disparador principal de una evolución.
type EvolutionMethod uint8

const (
	EvoNone            EvolutionMethod = iota // Not an actual evolution, used to generate offspring that can't evolve into the specified species, like regional forms.
	EvoLevel                                  // Pokémon reaches the specified level
	EvoTrade                                  // Pokémon is traded
	EvoItem                                   // specified item is used on Pokémon
	EvoSplitFromEvo                           // A clone is generated and evolved when another evolution happens
	EvoScriptTrigger                          // Player interacts with an overworld trigger
	EvoLevelBattleOnly                        // Pokémon reaches the specified level, in battle only
	EvoBattleEnd                              // Battle ends, doesn't need to level up
	EvoSpin                                   // The player spins in the overworld
)

// EvolutionMode identifica el contexto de evaluación de evolución.
type EvolutionMode uint8

const (
	EvoModeNormal EvolutionMode = iota
	EvoModeTrade
	EvoModeItemUse
	EvoModeItemCheck // If an Everstone is being held, still want to show that the stone *could* be used on that Pokémon to evolve
	EvoModeBattleSpecial
	EvoModeOverworldSpecial
	EvoModeScriptTrigger
	EvoModeBattleOnly // This mode is only used in battles to support Tandemaus' unique requirement
)

// EvoState distingue entre verificar si una evolución es posible o ejecutarla (para consumo de objetos).
type EvoState uint8

const (
	CheckEvo EvoState = iota
	DoEvo
)

// PokemonJumpType clasifica la elegibilidad y velocidad de una especie en el minijuego Pokémon Jump.
type PokemonJumpType uint8

const (
	PkmnJumpTypeNone PokemonJumpType = iota // Not allowed in Pokémon Jump
	PkmnJumpTypeNormal
	PkmnJumpTypeFast
	PkmnJumpTypeSlow
)

// EvoSpinDirection identifica el giro del jugador en el overworld para evoluciones (Alcremie).
type EvoSpinDirection uint8

const (
	SpinCWShort  EvoSpinDirection = iota // Player spins clockwise
	SpinCWLong                           // Player spins clockwise
	SpinCCWShort                         // Player spins counter-clockwise
	SpinCCWLong                          // Player spins counter-clockwise
	SpinEither                           // Player spins either clockwise or counter-clockwise
)

// ShinyMode controla si un Pokémon generado es shiny, aleatorio o nunca shiny.
type ShinyMode uint8

const (
	ShinyModeAlways ShinyMode = iota
	ShinyModeRandom
	ShinyModeNever
)

// BattleAliveMode indica el filtro de battlers vivos a consultar.
type BattleAliveMode uint8

const (
	BattleAliveExceptBattler BattleAliveMode = iota
	BattleAliveExceptBattlerSide
	BattleAliveSide
)

// Slots de habilidades de una especie.
const (
	NumNormalAbilitySlots = 2
	NumHiddenAbilitySlots = 1
	NumAbilitySlots       = NumNormalAbilitySlots + NumHiddenAbilitySlots

	// Used as a signal for givemon to generate a default ability by personality.
	NumAbilityPersonality uint8 = 0xFF
)

// LegendaryPerfectIVCount devuelve la cantidad de IVs perfectos (31) garantizados en legendarios
// según P_LEGENDARY_PERFECT_IVS (Gen >= 6 -> 3, si no 0).
func LegendaryPerfectIVCount(legendaryPerfectIVsGen uint8) uint8 {
	if legendaryPerfectIVsGen >= 6 {
		return 3
	}
	return 0
}