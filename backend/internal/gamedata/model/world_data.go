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

// =========================================================================
// Modelos de mundo (P08): Mapas, Layouts, Tilesets, Mapa Regional, Multichoice y Social
// =========================================================================

// MapConnection define una conexión cardinal entre dos mapas del overworld (PBH: struct MapConnection).
type MapConnection struct {
	Map       string `json:"map"`
	Offset    int32  `json:"offset"`
	Direction string `json:"direction"`
}

// ObjectEventTemplate define una plantilla estática de NPC/objeto en un mapa (PBH: struct ObjectEventTemplate).
type ObjectEventTemplate struct {
	LocalID           string `json:"local_id,omitempty"`
	Type              string `json:"type,omitempty"`
	GraphicsID        string `json:"graphics_id,omitempty"`
	X                 int16  `json:"x"`
	Y                 int16  `json:"y"`
	Elevation         uint8  `json:"elevation"`
	MovementType      string `json:"movement_type,omitempty"`
	MovementRangeX    uint8  `json:"movement_range_x,omitempty"`
	MovementRangeY    uint8  `json:"movement_range_y,omitempty"`
	TrainerType       string `json:"trainer_type,omitempty"`
	TrainerSightBerry string `json:"trainer_sight_or_berry_tree_id,omitempty"`
	Script            string `json:"script,omitempty"`
	Flag              string `json:"flag,omitempty"`
	TargetLocalID     string `json:"target_local_id,omitempty"`
	TargetMap         string `json:"target_map,omitempty"`
}

// WarpEvent define un punto de teletransporte/puerta en un mapa (PBH: struct WarpEvent).
type WarpEvent struct {
	WarpID     string `json:"warp_id,omitempty"`
	X          int16  `json:"x"`
	Y          int16  `json:"y"`
	Elevation  uint8  `json:"elevation"`
	DestMap    string `json:"dest_map"`
	DestWarpID string `json:"dest_warp_id"`
}

// CoordEvent define un disparador de script o cambio de clima al pisar (x, y) (PBH: struct CoordEvent).
type CoordEvent struct {
	Type      string `json:"type"`
	X         int16  `json:"x"`
	Y         int16  `json:"y"`
	Elevation uint8  `json:"elevation"`
	Var       string `json:"var,omitempty"`
	VarValue  string `json:"var_value,omitempty"`
	Script    string `json:"script,omitempty"`
	Weather   string `json:"weather,omitempty"`
}

// BgEvent define un letrero, objeto oculto o entrada de Base Secreta en un mapa (PBH: struct BgEvent).
type BgEvent struct {
	Type            string `json:"type"`
	X               int16  `json:"x"`
	Y               int16  `json:"y"`
	Elevation       uint8  `json:"elevation"`
	PlayerFacingDir string `json:"player_facing_dir,omitempty"`
	Script          string `json:"script,omitempty"`
	Item            string `json:"item,omitempty"`
	Flag            string `json:"flag,omitempty"`
	SecretBaseID    string `json:"secret_base_id,omitempty"`
}

// MapHeader define los metadatos autoritativos de servidor de un mapa (PBH: struct MapHeader).
type MapHeader struct {
	ID               string                `json:"id"`
	MapID            constants.MapID       `json:"map_id"`
	Group            uint8                 `json:"group"`
	Num              uint8                 `json:"num"`
	Name             string                `json:"name"`
	Layout           string                `json:"layout"`
	LayoutID         constants.LayoutID    `json:"layout_id"`
	Music            string                `json:"music,omitempty"`
	RegionMapSection string                `json:"region_map_section"`
	MapSecID         constants.MapSection  `json:"map_sec_id"`
	RequiresFlash    bool                  `json:"requires_flash,omitempty"`
	Weather          string                `json:"weather,omitempty"`
	MapType          string                `json:"map_type,omitempty"`
	AllowCycling     bool                  `json:"allow_cycling,omitempty"`
	AllowEscaping    bool                  `json:"allow_escaping,omitempty"`
	AllowRunning     bool                  `json:"allow_running,omitempty"`
	ShowMapName      bool                  `json:"show_map_name,omitempty"`
	BattleScene      string                `json:"battle_scene,omitempty"`
	Connections      []MapConnection       `json:"connections,omitempty"`
	ObjectEvents     []ObjectEventTemplate `json:"object_events,omitempty"`
	WarpEvents       []WarpEvent           `json:"warp_events,omitempty"`
	CoordEvents      []CoordEvent          `json:"coord_events,omitempty"`
	BgEvents         []BgEvent             `json:"bg_events,omitempty"`
}

// MapLayout almacena la rejilla lógica (borde + bloques uint16) de un diseño de mapa (PBH: struct MapLayout).
type MapLayout struct {
	ID               string             `json:"id"`
	LayoutID         constants.LayoutID `json:"layout_id"`
	Name             string             `json:"name"`
	Width            uint16             `json:"width"`
	Height           uint16             `json:"height"`
	BorderWidth      uint8              `json:"border_width"`
	BorderHeight     uint8              `json:"border_height"`
	PrimaryTileset   string             `json:"primary_tileset"`
	SecondaryTileset string             `json:"secondary_tileset"`
	Border           []uint16           `json:"border"`
	Blockdata        []uint16           `json:"blockdata"`
}

// Tileset almacena únicamente los atributos lógicos de metatile (behavior + layer) usados por el servidor
// (PBH: struct Tileset, omitiendo píxeles/paletas/metatiles.bin visuales del cliente).
type Tileset struct {
	Name               string   `json:"name"`
	IsSecondary        bool     `json:"is_secondary"`
	MetatileAttributes []uint16 `json:"metatile_attributes"`
}

// RegionMapSection describe una sección del mapa regional (PBH: struct RegionMapLocation).
type RegionMapSection struct {
	ID     string               `json:"id"`
	MapSec constants.MapSection `json:"map_sec"`
	Name   string               `json:"name,omitempty"`
	X      uint8                `json:"x"`
	Y      uint8                `json:"y"`
	Width  uint8                `json:"width"`
	Height uint8                `json:"height"`
}

// RegionMapData agrupa las secciones y la cuadrícula 15x28 de Hoenn (PBH: region_map_sections.json + region_map_layout.h).
type RegionMapData struct {
	Sections  []RegionMapSection       `json:"sections"`
	HoennGrid [][]constants.MapSection `json:"hoenn_grid"`
}

// MultichoiceList almacena una lista estática MULTI_* de opciones (PBH: src/data/script_menu.h).
type MultichoiceList struct {
	ID      string   `json:"id"`
	Options []string `json:"options"`
}

// EasyChatGroupData describe un grupo del vocabulario Easy Chat (PBH: src/data/easy_chat/easy_chat_groups.h).
type EasyChatGroupData struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	NumWords        int      `json:"num_words"`
	NumEnabledWords int      `json:"num_enabled_words"`
	Symbols         []string `json:"symbols,omitempty"`
	Words           []string `json:"words,omitempty"`
}

// LilycoveContestLady describe los valores de la Dama de los Concursos por categoría.
type LilycoveContestLady struct {
	Category     string `json:"category"`
	Species      string `json:"species"`
	MonName      string `json:"mon_name"`
	CategoryName string `json:"category_name"`
}

// LilycoveQuizQuestion describe una pregunta predefinida de la Dama de las Preguntas.
type LilycoveQuizQuestion struct {
	Question []string `json:"question"`
	Answer   string   `json:"answer"`
	Prize    string   `json:"prize"`
}

// LilycoveFavorRequest describe una petición predefinida de la Dama de los Favores.
type LilycoveFavorRequest struct {
	Request       string   `json:"request"`
	AcceptedItems []string `json:"accepted_items"`
	Prize         string   `json:"prize"`
}

// LilycoveLadyData agrupa las tablas estáticas de las 3 Damas de Calagua (PBH: src/data/lilycove_lady.h).
type LilycoveLadyData struct {
	Contest []LilycoveContestLady  `json:"contest"`
	Quizzes []LilycoveQuizQuestion `json:"quizzes"`
	Favors  []LilycoveFavorRequest `json:"favors"`
}

// MatchCallDirectoryEntry describe un contacto especial del PokéNav Match Call (PBH: src/pokenav_match_call_data.c).
type MatchCallDirectoryEntry struct {
	HeaderID string `json:"header_id"`
	Symbol   string `json:"symbol"`
	Type     string `json:"type"`
	MapSec   string `json:"map_sec"`
	Flag     string `json:"flag"`
	Name     string `json:"name,omitempty"`
	Desc     string `json:"desc,omitempty"`
}

// InGameTrade define un intercambio con un NPC dentro del juego
// (PBH: struct InGameTrade en src/trade.c y sIngameTrades en src/data/trade.h).
type InGameTrade struct {
	Nickname         string                                  `json:"nickname"`
	Species          constants.SpeciesID                     `json:"species"`
	IVs              [constants.NumStats]uint8               `json:"ivs"`
	AbilityNum       uint8                                   `json:"ability_num,omitempty"`
	OTID             uint32                                  `json:"ot_id"`
	Conditions       [constants.ContestCategoriesCount]uint8 `json:"conditions,omitempty"`
	Personality      uint32                                  `json:"personality,omitempty"`
	HeldItem         constants.Item                          `json:"held_item,omitempty"`
	MailNum          uint8                                   `json:"mail_num"`
	OTName           string                                  `json:"ot_name"`
	OTGender         constants.Gender                        `json:"ot_gender,omitempty"`
	Sheen            uint8                                   `json:"sheen,omitempty"`
	RequestedSpecies constants.SpeciesID                     `json:"requested_species"`
}

// InGameTradesCatalog agrupa los intercambios NPC y las plantillas de Carta adjuntas
// (PBH: sIngameTrades y sIngameTradeMail en src/data/trade.h).
type InGameTradesCatalog struct {
	Trades []InGameTrade                             `json:"trades,omitempty"`
	Mail   [][constants.MailWordsCount]constants.ECWord `json:"mail,omitempty"`
}
