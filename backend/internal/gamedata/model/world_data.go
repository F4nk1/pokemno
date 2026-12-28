// PBH Ref: include/wild_encounter.h, include/heal_location.h, include/decoration.h,
//          include/battle_environment.h, include/trainer_pools.h

package model

import "github.com/F4nk1/pokemno/backend/internal/constants"

// WildHeaderNone indica ausencia de encabezado de encuentros salvajes para un mapa (PBH: HEADER_NONE).
const WildHeaderNone uint16 = 0xFFFF

// WildPokemonArea clasifica los tipos de terreno donde ocurren encuentros salvajes (PBH: enum WildPokemonArea).
type WildPokemonArea uint8

const (
	WildAreaLand WildPokemonArea = iota
	WildAreaWater
	WildAreaRocks
	WildAreaFishing
	WildAreaTree
	WildAreaHidden
)

// WildPokemon define una entrada de encuentro salvaje (PBH: struct WildPokemon).
type WildPokemon struct {
	MinLevel uint8               `json:"min_level"`
	MaxLevel uint8               `json:"max_level"`
	Species  constants.SpeciesID `json:"species"`
}

// WildPokemonInfo agrupa la tasa de encuentro y la lista de especies posibles (PBH: struct WildPokemonInfo).
type WildPokemonInfo struct {
	EncounterRate uint8         `json:"encounter_rate"`
	WildPokemon   []WildPokemon `json:"wild_pokemon"`
}

// WildEncounterTypes agrupa todas las tablas de encuentro de un mapa para una franja horaria (PBH: struct WildEncounterTypes).
type WildEncounterTypes struct {
	LandMonsInfo      *WildPokemonInfo `json:"land_mons_info,omitempty"`
	WaterMonsInfo     *WildPokemonInfo `json:"water_mons_info,omitempty"`
	RockSmashMonsInfo *WildPokemonInfo `json:"rock_smash_mons_info,omitempty"`
	FishingMonsInfo   *WildPokemonInfo `json:"fishing_mons_info,omitempty"`
	HeadbuttMonsInfo  *WildPokemonInfo `json:"headbutt_mons_info,omitempty"`
	HiddenMonsInfo    *WildPokemonInfo `json:"hidden_mons_info,omitempty"`
}

// WildPokemonHeader asocia un mapa a sus tablas de encuentro por TimeOfDay (PBH: struct WildPokemonHeader).
type WildPokemonHeader struct {
	MapGroup       uint8                                         `json:"map_group"`
	MapNum         uint8                                         `json:"map_num"`
	EncounterTypes [constants.TimesOfDayCount]WildEncounterTypes `json:"encounter_types"`
}

// HealLocation define un punto de curación / reaparición (PBH: struct HealLocation y src/data/heal_locations.json).
type HealLocation struct {
	ID         string `json:"id,omitempty"`
	Map        string `json:"map,omitempty"`
	MapGroup   int8   `json:"map_group,omitempty"`
	MapNum     int8   `json:"map_num,omitempty"`
	X          uint16 `json:"x"`
	Y          uint16 `json:"y"`
	RespawnMap string `json:"respawn_map,omitempty"`
	RespawnNPC string `json:"respawn_npc,omitempty"`
	RespawnX   uint16 `json:"respawn_x,omitempty"`
	RespawnY   uint16 `json:"respawn_y,omitempty"`
}

// DecorationPermission describe permisos de colisión y colocación de decoraciones (PBH: enum DecorationPermission).
type DecorationPermission uint8

const (
	DecorPermSolidFloor DecorationPermission = iota
	DecorPermPassFloor
	DecorPermBehindFloor
	DecorPermNAWall
	DecorPermSprite
)

// DecorationShape describe las dimensiones en tiles de una decoración (PBH: enum DecorationShape).
type DecorationShape uint8

const (
	DecorShape1x1 DecorationShape = iota
	DecorShape2x1
	DecorShape3x1 // unused
	DecorShape4x2
	DecorShape2x2
	DecorShape1x2
	DecorShape1x3 // unused
	DecorShape2x4
	DecorShape3x3
	DecorShape3x2
)

// DecorationCategory agrupa las decoraciones en categorías (PBH: enum DecorationCategory).
type DecorationCategory uint8

const (
	DecorCatDesk DecorationCategory = iota
	DecorCatChair
	DecorCatPlant
	DecorCatOrnament
	DecorCatMat
	DecorCatPoster
	DecorCatDoll
	DecorCatCushion
	DecorCatCount
)

// Decoration define los metadatos de gameplay de una decoración (PBH: struct Decoration en include/decoration.h).
// Nota de portado: el arreglo gráfico tiles pertenece exclusivamente al cliente y se omite aquí.
type Decoration struct {
	ID          constants.DecorationID `json:"id"`
	Name        string                 `json:"name"`
	Permission  DecorationPermission   `json:"permission"`
	Shape       DecorationShape        `json:"shape"`
	Category    DecorationCategory     `json:"category"`
	Price       uint16                 `json:"price,omitempty"`
	Description string                 `json:"description,omitempty"`
}

// BattleEnvironmentInfo define los datos de gameplay de un entorno de combate (PBH: struct BattleEnvironment).
// Nota de portado: los campos gráficos GBA (secretPowerAnimation, camouflageBlend, entry, background,
// palette, battleIntroSlide) son visuales y corresponden al cliente.
type BattleEnvironmentInfo struct {
	Name              string               `json:"name"`
	NaturePower       constants.Move       `json:"nature_power"`
	SecretPowerEffect constants.MoveEffect `json:"secret_power_effect"`
	CamouflageType    constants.Type       `json:"camouflage_type"`
}

// Constantes y enums para Trainer Party Pools (PBH: include/trainer_pools.h).
const (
	PoolSlotDisabled         uint8 = 0xFF
	PoolMemberCountUnlimited uint8 = 0
	PoolMemberCountNone      uint8 = 0xFF
)

// PoolRuleset identifica conjuntos predefinidos de reglas de pool de entrenadores (PBH: enum PoolRulesets).
type PoolRuleset uint8

const (
	PoolRulesetBasic PoolRuleset = iota
	PoolRulesetDoubles
	PoolRulesetWeatherSingles
	PoolRulesetWeatherDoubles
	PoolRulesetSupportDoubles
)

// PoolPickFunction identifica la estrategia de selección de pool (PBH: enum PoolPickFunctions).
type PoolPickFunction uint8

const (
	PoolPickDefault PoolPickFunction = iota
	PoolPickLowest
)

// PoolPruneOption identifica la opción de poda de pool (PBH: enum PoolPruneOptions).
type PoolPruneOption uint8

const (
	PoolPruneNone PoolPruneOption = iota
	PoolPruneTest
	PoolPruneRandomTag
)

// PoolTag identifica las etiquetas de rol de un Pokémon en un pool de entrenador (PBH: enum PoolTags).
type PoolTag uint8

const (
	PoolTagLead          PoolTag = 0
	PoolTagAce           PoolTag = 1
	PoolTagWeatherSetter PoolTag = 2
	PoolTagWeatherAbuser PoolTag = 3
	PoolTagSupport       PoolTag = 4
	PoolTag6             PoolTag = 5
	PoolTag7             PoolTag = 6
	PoolTag8             PoolTag = 7
	PoolNumTags                  = 8
)

// Máscaras de bits de etiquetas de pool (PBH: MON_POOL_TAG_*).
const (
	MonPoolTagLead          uint32 = 1 << PoolTagLead
	MonPoolTagAce           uint32 = 1 << PoolTagAce
	MonPoolTagWeatherSetter uint32 = 1 << PoolTagWeatherSetter
	MonPoolTagWeatherAbuser uint32 = 1 << PoolTagWeatherAbuser
	MonPoolTagSupport       uint32 = 1 << PoolTagSupport
	MonPoolTag6             uint32 = 1 << PoolTag6
	MonPoolTag7             uint32 = 1 << PoolTag7
	MonPoolTag8             uint32 = 1 << PoolTag8
)

// PoolRules define las cláusulas y cupos por etiqueta para construir el equipo de un entrenador (PBH: struct PoolRules).
type PoolRules struct {
	SpeciesClause        bool               `json:"species_clause,omitempty"`
	ExcludeForms         bool               `json:"exclude_forms,omitempty"`
	ItemClause           bool               `json:"item_clause,omitempty"`
	ItemClauseExclusions bool               `json:"item_clause_exclusions,omitempty"`
	MegaStoneClause      bool               `json:"mega_stone_clause,omitempty"`
	ZCrystalClause       bool               `json:"z_crystal_clause,omitempty"`
	TagMaxMembers        [PoolNumTags]uint8 `json:"tag_max_members,omitempty"`
	TagRequired          [PoolNumTags]bool  `json:"tag_required,omitempty"`
}
