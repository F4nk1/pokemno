// PBH Ref: include/item.h, include/global.berry.h, include/battle_hold_effects.h, src/data/apricorns.h

package model

import "github.com/F4nk1/pokemno/backend/internal/constants"

// ItemSortType clasifica los objetos para el ordenamiento de la mochila (PBH: enum ItemSortType en include/item.h).
type ItemSortType uint8

const (
	ItemTypeUncategorized ItemSortType = iota
	ItemTypeFieldUse
	ItemTypeLevelUpItem
	ItemTypeHealthRecovery
	ItemTypeStatusRecovery
	ItemTypePPRecovery
	ItemTypeNatureMint
	ItemTypeStatBoostDrink
	ItemTypeStatBoostFeather
	ItemTypeStatBoostMochi
	ItemTypeBattleItem
	ItemTypeFlute
	ItemTypeXItem
	ItemTypeAuxItem
	ItemTypeEvolutionStone
	ItemTypeEvolutionItem
	ItemTypeSpecialHeldItem
	ItemTypeMegaStone
	ItemTypeZCrystal
	ItemTypeTeraShard
	ItemTypeHeldItem
	ItemTypeTypeBoostHeldItem
	ItemTypeContestHeldItem
	ItemTypeEVBoostHeldItem
	ItemTypeGem
	ItemTypePlate
	ItemTypeMemory
	ItemTypeDrive
	ItemTypeIncense
	ItemTypeNectar
	ItemTypeGrowth
	ItemTypeShard
	ItemTypeSellable
	ItemTypeRelic
	ItemTypeFossil
	ItemTypeMail
)

// ItemInfo define los metadatos de gameplay de un objeto (PBH: struct ItemInfo en include/item.h).
// Nota de portado: iconPic e iconPalette son gráficos del cliente y se omiten aquí.
// fieldUseFunc se representa como identificador simbólico del manejador de campo.
type ItemInfo struct {
	Price           uint32               `json:"price,omitempty"`
	SecondaryID     uint16               `json:"secondary_id,omitempty"`
	FieldUseFunc    string               `json:"field_use_func,omitempty"`
	Description     string               `json:"description,omitempty"`
	Effect          string               `json:"effect,omitempty"`
	Name            string               `json:"name"`
	PluralName      string               `json:"plural_name,omitempty"`
	HoldEffect      constants.HoldEffect `json:"hold_effect,omitempty"`
	HoldEffectParam uint8                `json:"hold_effect_param,omitempty"`
	Importance      uint8                `json:"importance,omitempty"`
	NotConsumed     bool                 `json:"not_consumed,omitempty"`
	Pocket          constants.Pocket     `json:"pocket,omitempty"`
	SortType        ItemSortType         `json:"sort_type,omitempty"`
	Type            constants.ItemType   `json:"type,omitempty"`
	BattleUsage     uint8                `json:"battle_usage,omitempty"`
	FlingPower      uint8                `json:"fling_power,omitempty"`
}

// TmHmIndexKey relaciona un objeto MT/MO con el movimiento que enseña (PBH: struct TmHmIndexKey).
type TmHmIndexKey struct {
	ItemID constants.Item `json:"item_id"`
	MoveID constants.Move `json:"move_id"`
}

// HoldEffectInfo define las ventanas de activación de un efecto de objeto equipado (PBH: struct HoldEffectInfo).
type HoldEffectInfo struct {
	OnSwitchIn         bool `json:"on_switch_in,omitempty"`
	MirrorHerb         bool `json:"mirror_herb,omitempty"`
	WhiteHerb          bool `json:"white_herb,omitempty"`
	WhiteHerbEndTurn   bool `json:"white_herb_end_turn,omitempty"`
	OnStatusChange     bool `json:"on_status_change,omitempty"`
	OnHPThreshold      bool `json:"on_hp_threshold,omitempty"`
	KeeMarangaBerry    bool `json:"kee_maranga_berry,omitempty"`
	MentalHerb         bool `json:"mental_herb,omitempty"`
	OnTargetAfterHit   bool `json:"on_target_after_hit,omitempty"`
	OnAttackerAfterHit bool `json:"on_attacker_after_hit,omitempty"`
	LifeOrbShellBell   bool `json:"life_orb_shell_bell,omitempty"`
	Leftovers          bool `json:"leftovers,omitempty"`
	Orbs               bool `json:"orbs,omitempty"`
	OnEffect           bool `json:"on_effect,omitempty"`
	OnFling            bool `json:"on_fling,omitempty"`
	BoosterEnergy      bool `json:"booster_energy,omitempty"`
}

// Constantes de bayas (PBH: include/global.berry.h).
const (
	BerryNameLength      = 6
	BerryItemEffectCount = 18
)

// BerryInfo define los datos botánicos y de sabor de una baya (PBH: struct Berry en include/global.berry.h).
type BerryInfo struct {
	Name           string                  `json:"name"`
	Firmness       constants.BerryFirmness `json:"firmness,omitempty"`
	Color          constants.BerryColor    `json:"color,omitempty"`
	Size           uint16                  `json:"size,omitempty"`
	WeedsBonus     uint8                   `json:"weeds_bonus,omitempty"`
	PestsBonus     uint8                   `json:"pests_bonus,omitempty"`
	MaxYield       uint8                   `json:"max_yield,omitempty"`
	MinYield       uint8                   `json:"min_yield,omitempty"`
	WaterBonus     uint8                   `json:"water_bonus,omitempty"`
	Description1   string                  `json:"description_1,omitempty"`
	Description2   string                  `json:"description_2,omitempty"`
	GrowthDuration uint8                   `json:"growth_duration,omitempty"`
	Spicy          uint8                   `json:"spicy,omitempty"`
	Dry            uint8                   `json:"dry,omitempty"`
	Sweet          uint8                   `json:"sweet,omitempty"`
	Bitter         uint8                   `json:"bitter,omitempty"`
	Sour           uint8                   `json:"sour,omitempty"`
	Smoothness     uint8                   `json:"smoothness,omitempty"`
	DrainRate      uint8                   `json:"drain_rate,omitempty"`
}

// ApricornTree define la configuración de un árbol de bonguris (PBH: struct ApricornTree en src/data/apricorns.h).
type ApricornTree struct {
	Minimum      uint8                  `json:"minimum"`
	Maximum      uint8                  `json:"maximum"`
	ApricornType constants.ApricornType `json:"apricorn_type"`
}
