// PBH Ref: include/pokemon.h, src/data/pokemon/experience_tables.h

package model

import "github.com/F4nk1/pokemno/backend/internal/constants"

// EvolutionParam define una condición adicional requerida para una evolución (PBH: struct EvolutionParam).
type EvolutionParam struct {
	Condition constants.EvolutionCondition `json:"condition"`
	Arg1      uint16                       `json:"arg1,omitempty"`
	Arg2      uint16                       `json:"arg2,omitempty"`
	Arg3      uint16                       `json:"arg3,omitempty"`
}

// Evolution define una regla de evolución de una especie (PBH: struct Evolution).
type Evolution struct {
	Method        constants.EvolutionMethod `json:"method"`
	Param         uint16                    `json:"param,omitempty"`
	TargetSpecies constants.SpeciesID       `json:"target_species"`
	Params        []EvolutionParam          `json:"params,omitempty"`
}

// LevelUpMove define un movimiento aprendido al alcanzar un nivel (PBH: struct LevelUpMove).
type LevelUpMove struct {
	Move  constants.Move `json:"move"`
	Level uint16         `json:"level"`
}

// FormChange define una transición entre formas de una especie (PBH: struct FormChange).
type FormChange struct {
	Method        constants.FormChange `json:"method"`
	TargetSpecies constants.SpeciesID  `json:"target_species"`
	Param1        uint16               `json:"param1,omitempty"`
	Param2        uint16               `json:"param2,omitempty"`
	Param3        uint16               `json:"param3,omitempty"`
	Param4        uint16               `json:"param4,omitempty"`
}

// FormChangeContext encapsula los datos evaluados al disparar un cambio de forma (PBH: struct FormChangeContext).
type FormChangeContext struct {
	Method               constants.FormChange                  `json:"method"`
	CurrentSpecies       constants.SpeciesID                   `json:"current_species"`
	PartyItemUsed        constants.Item                        `json:"party_item_used,omitempty"`
	MultichoiceSelection uint16                                `json:"multichoice_selection,omitempty"`
	HeldItem             constants.Item                        `json:"held_item,omitempty"`
	Ability              constants.Ability                     `json:"ability,omitempty"`
	LearnedMove          constants.Move                        `json:"learned_move,omitempty"`
	Status               uint32                                `json:"status,omitempty"`
	Moves                [constants.MaxMonMoves]constants.Move `json:"moves,omitempty"`
	HP                   uint16                                `json:"hp,omitempty"`
	MaxHP                uint16                                `json:"max_hp,omitempty"`
	GmaxFactor           bool                                  `json:"gmax_factor,omitempty"`
	TeraType             constants.Type                        `json:"tera_type,omitempty"`
	Level                uint8                                 `json:"level,omitempty"`
}

// SpeciesInfo define todos los datos de gameplay, Pokédex, flags y learnsets de una especie (PBH: struct SpeciesInfo).
// Nota de portado: los punteros/offsets gráficos de GBA (frontPic, backPic, palettes, iconSprite,
// footprint, animaciones, sombras de sprite, overworldData/palettes y cryId de audio) son propiedad
// exclusiva del cliente LibGDX y se excluyen del modelo de servidor.
type SpeciesInfo struct {
	BaseHP             uint8                                        `json:"base_hp"`
	BaseAttack         uint8                                        `json:"base_attack"`
	BaseDefense        uint8                                        `json:"base_defense"`
	BaseSpeed          uint8                                        `json:"base_speed"`
	BaseSpAttack       uint8                                        `json:"base_sp_attack"`
	BaseSpDefense      uint8                                        `json:"base_sp_defense"`
	Types              [2]constants.Type                            `json:"types"`
	CatchRate          uint8                                        `json:"catch_rate"`
	ForceTeraType      constants.Type                               `json:"force_tera_type,omitempty"`
	ExpYield           uint16                                       `json:"exp_yield"`
	EVYieldHP          uint8                                        `json:"ev_yield_hp,omitempty"`
	EVYieldAttack      uint8                                        `json:"ev_yield_attack,omitempty"`
	EVYieldDefense     uint8                                        `json:"ev_yield_defense,omitempty"`
	EVYieldSpeed       uint8                                        `json:"ev_yield_speed,omitempty"`
	EVYieldSpAttack    uint8                                        `json:"ev_yield_sp_attack,omitempty"`
	EVYieldSpDefense   uint8                                        `json:"ev_yield_sp_defense,omitempty"`
	ItemCommon         constants.Item                               `json:"item_common,omitempty"`
	ItemRare           constants.Item                               `json:"item_rare,omitempty"`
	GenderRatio        uint8                                        `json:"gender_ratio"`
	EggCycles          uint8                                        `json:"egg_cycles"`
	Friendship         uint8                                        `json:"friendship"`
	GrowthRate         constants.GrowthRate                         `json:"growth_rate"`
	EggGroups          [2]constants.EggGroup                        `json:"egg_groups"`
	Abilities          [constants.NumAbilitySlots]constants.Ability `json:"abilities"`
	SafariZoneFleeRate uint8                                        `json:"safari_zone_flee_rate,omitempty"`

	// Pokédex data
	CategoryName string                     `json:"category_name,omitempty"`
	SpeciesName  string                     `json:"species_name"`
	NatDexNum    constants.NationalDexOrder `json:"nat_dex_num,omitempty"`
	Height       uint16                     `json:"height,omitempty"` // en decímetros
	Weight       uint16                     `json:"weight,omitempty"` // en hectogramos
	Description  string                     `json:"description,omitempty"`
	BodyColor    constants.BodyColor        `json:"body_color,omitempty"`

	PokemonJumpType   constants.PokemonJumpType `json:"pokemon_jump_type,omitempty"`
	EnemyMonElevation uint8                     `json:"enemy_mon_elevation,omitempty"`

	// Flags
	IsRestrictedLegendary bool                   `json:"is_restricted_legendary,omitempty"`
	IsSubLegendary        bool                   `json:"is_sub_legendary,omitempty"`
	IsMythical            bool                   `json:"is_mythical,omitempty"`
	IsUltraBeast          bool                   `json:"is_ultra_beast,omitempty"`
	IsParadox             bool                   `json:"is_paradox,omitempty"`
	IsTotem               bool                   `json:"is_totem,omitempty"`
	IsMegaEvolution       bool                   `json:"is_mega_evolution,omitempty"`
	IsPrimalReversion     bool                   `json:"is_primal_reversion,omitempty"`
	IsUltraBurst          bool                   `json:"is_ultra_burst,omitempty"`
	IsGigantamax          bool                   `json:"is_gigantamax,omitempty"`
	IsTeraForm            bool                   `json:"is_tera_form,omitempty"`
	IsAlolanForm          bool                   `json:"is_alolan_form,omitempty"`
	IsGalarianForm        bool                   `json:"is_galarian_form,omitempty"`
	IsHisuianForm         bool                   `json:"is_hisuian_form,omitempty"`
	IsPaldeanForm         bool                   `json:"is_paldean_form,omitempty"`
	CannotBeTraded        bool                   `json:"cannot_be_traded,omitempty"`
	PerfectIVCount        uint8                  `json:"perfect_iv_count,omitempty"`
	DexForceRequired      bool                   `json:"dex_force_required,omitempty"`
	TeachingType          constants.TeachingType `json:"teaching_type,omitempty"`
	IsFrontierBanned      bool                   `json:"is_frontier_banned,omitempty"`
	IsSkyBattleBanned     bool                   `json:"is_sky_battle_banned,omitempty"`
	EggID                 constants.EggID        `json:"egg_id,omitempty"`

	// Move & Evolution Data
	LevelUpLearnset   []LevelUpMove         `json:"level_up_learnset,omitempty"`
	TeachableLearnset []constants.Move      `json:"teachable_learnset,omitempty"`
	EggMoveLearnset   []constants.Move      `json:"egg_move_learnset,omitempty"`
	Evolutions        []Evolution           `json:"evolutions,omitempty"`
	FormSpeciesIDs    []constants.SpeciesID `json:"form_species_ids,omitempty"`
	FormChangeTable   []FormChange          `json:"form_change_table,omitempty"`
}

// AbilityInfo define los metadatos y reglas de interacción de una habilidad (PBH: struct AbilityInfo).
type AbilityInfo struct {
	Name              string `json:"name"`
	Description       string `json:"description,omitempty"`
	AIRating          int8   `json:"ai_rating,omitempty"`
	CantBeCopied      bool   `json:"cant_be_copied,omitempty"`
	CantBeSwapped     bool   `json:"cant_be_swapped,omitempty"`
	CantBeTraced      bool   `json:"cant_be_traced,omitempty"`
	CantBeSuppressed  bool   `json:"cant_be_suppressed,omitempty"`
	CantBeOverwritten bool   `json:"cant_be_overwritten,omitempty"`
	Breakable         bool   `json:"breakable,omitempty"`
	FailsOnImposter   bool   `json:"fails_on_imposter,omitempty"`
}

// Preferencia de objetivo en Battle Palace (PBH: include/pokemon.h).
const (
	PalaceTargetStronger uint8 = 0
	PalaceTargetWeaker   uint8 = 1
	PalaceTargetRandom   uint8 = 2
)

// NatureInfo define los modificadores y parámetros de combate de una naturaleza (PBH: struct NatureInfo).
// Nota de portado: los campos de animación gráfica (backAnim, pokeBlockAnim) son del cliente y se omiten aquí.
type NatureInfo struct {
	Name                    string         `json:"name"`
	StatUp                  constants.Stat `json:"stat_up"`
	StatDown                constants.Stat `json:"stat_down"`
	BattlePalacePercents    [4]uint8       `json:"battle_palace_percents,omitempty"`
	BattlePalaceFlavorText  uint8          `json:"battle_palace_flavor_text,omitempty"`
	BattlePalaceSmokescreen uint8          `json:"battle_palace_smokescreen,omitempty"`
	NatureGirlMessage       string         `json:"nature_girl_message,omitempty"`
}

// FusionExtraMoveHandling define cómo se manejan movimientos extra al fusionar especies (PBH: enum FusionExtraMoveHandling).
type FusionExtraMoveHandling uint8

const (
	ForgetExtraMoves FusionExtraMoveHandling = iota
	SwapExtraMovesKyuremWhite
	SwapExtraMovesKyuremBlack
)

// Fusion define una regla de fusión entre dos especies (PBH: struct Fusion).
type Fusion struct {
	FusionStorageIndex uint16                  `json:"fusion_storage_index"`
	ItemID             constants.Item          `json:"item_id"`
	TargetSpecies1     constants.SpeciesID     `json:"target_species_1"`
	TargetSpecies2     constants.SpeciesID     `json:"target_species_2"`
	FusingIntoMon      constants.SpeciesID     `json:"fusing_into_mon"`
	FusionMove         constants.Move          `json:"fusion_move,omitempty"`
	ExtraMoveHandling  FusionExtraMoveHandling `json:"extra_move_handling,omitempty"`
}

// MoveSwapPair representa un par {movimientoBase, movimientoFusionado} para intercambio
// al fusionar/desfusionar Kyurem (PBH: src/data/pokemon/form_change_table_pointers.h:41-52).
type MoveSwapPair [2]constants.Move

// DefaultKyuremWhiteSwapMoveTable devuelve la tabla de intercambio de movimientos de Kyurem Blanco
// (PBH: gKyuremWhiteSwapMoveTable en src/data/pokemon/form_change_table_pointers.h:41-45).
func DefaultKyuremWhiteSwapMoveTable() []MoveSwapPair {
	return []MoveSwapPair{
		{constants.MoveScaryFace, constants.MoveFusionFlare},
		{constants.MoveGlaciate, constants.MoveIceBurn},
	}
}

// DefaultKyuremBlackSwapMoveTable devuelve la tabla de intercambio de movimientos de Kyurem Negro
// (PBH: gKyuremBlackSwapMoveTable en src/data/pokemon/form_change_table_pointers.h:48-52).
func DefaultKyuremBlackSwapMoveTable() []MoveSwapPair {
	return []MoveSwapPair{
		{constants.MoveScaryFace, constants.MoveFusionBolt},
		{constants.MoveGlaciate, constants.MoveFreezeShock},
	}
}

// ExperienceTable almacena la experiencia acumulada requerida para cada nivel 0..MaxLevel.
type ExperienceTable [constants.MaxLevel + 1]uint32

// CalcExperienceForLevel calcula la experiencia acumulada exacta para un nivel y curva de crecimiento,
// replicando con aritmética entera idéntica las macros de src/data/pokemon/experience_tables.h.
func CalcExperienceForLevel(rate constants.GrowthRate, level uint8) uint32 {
	if level == 0 {
		return 0
	}
	if level == 1 {
		return 1
	}
	n := int64(level)
	sq := n * n
	cube := sq * n

	switch rate {
	case constants.GrowthMediumFast:
		return uint32(cube)
	case constants.GrowthErratic:
		if n <= 50 {
			return uint32((100 - n) * cube / 50)
		}
		if n <= 68 {
			return uint32((150 - n) * cube / 100)
		}
		if n <= 98 {
			return uint32(((1911 - 10*n) / 3) * cube / 500)
		}
		return uint32((160 - n) * cube / 100)
	case constants.GrowthFluctuating:
		if n <= 15 {
			return uint32(((n+1)/3 + 24) * cube / 50)
		}
		if n <= 36 {
			return uint32((n + 14) * cube / 50)
		}
		return uint32(((n / 2) + 32) * cube / 50)
	case constants.GrowthMediumSlow:
		return uint32((6*cube)/5 - (15 * sq) + (100 * n) - 140)
	case constants.GrowthFast:
		return uint32((4 * cube) / 5)
	case constants.GrowthSlow:
		return uint32((5 * cube) / 4)
	default:
		return 0
	}
}

// DefaultExperienceTables genera la tabla completa de curvas de experiencia (PBH: gExperienceTables).
func DefaultExperienceTables() map[constants.GrowthRate]ExperienceTable {
	rates := []constants.GrowthRate{
		constants.GrowthMediumFast,
		constants.GrowthErratic,
		constants.GrowthFluctuating,
		constants.GrowthMediumSlow,
		constants.GrowthFast,
		constants.GrowthSlow,
	}
	tables := make(map[constants.GrowthRate]ExperienceTable, len(rates))
	for _, rate := range rates {
		var tbl ExperienceTable
		for lvl := 0; lvl <= constants.MaxLevel; lvl++ {
			tbl[lvl] = CalcExperienceForLevel(rate, uint8(lvl))
		}
		tables[rate] = tbl
	}
	return tables
}
