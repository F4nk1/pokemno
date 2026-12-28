// PBH Ref: include/data.h, include/constants/battle.h (STARTING_STATUS_DEFINITIONS)

package model

import "github.com/F4nk1/pokemno/backend/internal/constants"

// MaxTrainerItems es el número máximo de objetos que un entrenador NPC puede usar en combate (PBH: MAX_TRAINER_ITEMS).
const MaxTrainerItems = 4

// TrainerBattleType indica el formato de combate de un entrenador (PBH: enum TrainerBattleType).
type TrainerBattleType uint8

const (
	TrainerBattleTypeSingles TrainerBattleType = iota
	TrainerBattleTypeDoubles
)

// TrainerPartyIVs empaqueta los 6 IVs de un Pokémon de entrenador en un uint32 de 5 bits por stat.
// Replica exactamente la macro TRAINER_PARTY_IVS(hp, atk, def, speed, spatk, spdef) de include/data.h.
func TrainerPartyIVs(hp, atk, def, speed, spatk, spdef uint8) uint32 {
	return uint32(hp&0x1F) |
		(uint32(atk&0x1F) << 5) |
		(uint32(def&0x1F) << 10) |
		(uint32(speed&0x1F) << 15) |
		(uint32(spatk&0x1F) << 20) |
		(uint32(spdef&0x1F) << 25)
}

// TrainerPartyEVs construye el arreglo de EVs en el orden interno de PBH: {hp, atk, def, spatk, spdef, speed}.
// Replica exactamente la macro TRAINER_PARTY_EVS(hp, atk, def, speed, spatk, spdef) de include/data.h.
func TrainerPartyEVs(hp, atk, def, speed, spatk, spdef uint8) [constants.NumStats]uint8 {
	return [constants.NumStats]uint8{hp, atk, def, spatk, spdef, speed}
}

// TrainerMon define un Pokémon perteneciente a un entrenador NPC o a Battle Frontier (PBH: struct TrainerMon).
type TrainerMon struct {
	Nickname         string                                `json:"nickname,omitempty"`
	EV               [constants.NumStats]uint8             `json:"ev,omitempty"`
	IV               uint32                                `json:"iv,omitempty"`
	Moves            [constants.MaxMonMoves]constants.Move `json:"moves,omitempty"`
	Species          constants.SpeciesID                   `json:"species"`
	HeldItem         constants.Item                        `json:"held_item,omitempty"`
	Ability          constants.Ability                     `json:"ability,omitempty"`
	Level            uint8                                 `json:"lvl"`
	Ball             constants.PokeBall                    `json:"ball,omitempty"`
	Friendship       uint8                                 `json:"friendship,omitempty"`
	Nature           constants.Nature                      `json:"nature,omitempty"`
	Gender           constants.TrainerMonGender            `json:"gender,omitempty"`
	IsShiny          bool                                  `json:"is_shiny,omitempty"`
	TeraType         constants.Type                        `json:"tera_type,omitempty"`
	GigantamaxFactor bool                                  `json:"gigantamax_factor,omitempty"`
	ShouldUseDynamax bool                                  `json:"should_use_dynamax,omitempty"`
	DynamaxLevel     uint8                                 `json:"dynamax_level,omitempty"`
	Tags             uint32                                `json:"tags,omitempty"`
}

// StartingStatuses replica todos los campos generados por STARTING_STATUS_DEFINITIONS en include/data.h.
type StartingStatuses struct {
	ElectricTerrain            bool `json:"electric_terrain,omitempty"`
	ElectricTerrainTemporary   bool `json:"electric_terrain_temporary,omitempty"`
	MistyTerrain               bool `json:"misty_terrain,omitempty"`
	MistyTerrainTemporary      bool `json:"misty_terrain_temporary,omitempty"`
	GrassyTerrain              bool `json:"grassy_terrain,omitempty"`
	GrassyTerrainTemporary     bool `json:"grassy_terrain_temporary,omitempty"`
	PsychicTerrain             bool `json:"psychic_terrain,omitempty"`
	PsychicTerrainTemporary    bool `json:"psychic_terrain_temporary,omitempty"`
	TrickRoom                  bool `json:"trick_room,omitempty"`
	TrickRoomTemporary         bool `json:"trick_room_temporary,omitempty"`
	MagicRoom                  bool `json:"magic_room,omitempty"`
	MagicRoomTemporary         bool `json:"magic_room_temporary,omitempty"`
	WonderRoom                 bool `json:"wonder_room,omitempty"`
	WonderRoomTemporary        bool `json:"wonder_room_temporary,omitempty"`
	TailwindPlayer             bool `json:"tailwind_player,omitempty"`
	TailwindPlayerTemporary    bool `json:"tailwind_player_temporary,omitempty"`
	TailwindOpponent           bool `json:"tailwind_opponent,omitempty"`
	TailwindOpponentTemporary  bool `json:"tailwind_opponent_temporary,omitempty"`
	RainbowPlayer              bool `json:"rainbow_player,omitempty"`
	RainbowPlayerTemporary     bool `json:"rainbow_player_temporary,omitempty"`
	RainbowOpponent            bool `json:"rainbow_opponent,omitempty"`
	RainbowOpponentTemporary   bool `json:"rainbow_opponent_temporary,omitempty"`
	SeaOfFirePlayer            bool `json:"sea_of_fire_player,omitempty"`
	SeaOfFirePlayerTemporary   bool `json:"sea_of_fire_player_temporary,omitempty"`
	SeaOfFireOpponent          bool `json:"sea_of_fire_opponent,omitempty"`
	SeaOfFireOpponentTemporary bool `json:"sea_of_fire_opponent_temporary,omitempty"`
	SwampPlayer                bool `json:"swamp_player,omitempty"`
	SwampPlayerTemporary       bool `json:"swamp_player_temporary,omitempty"`
	SwampOpponent              bool `json:"swamp_opponent,omitempty"`
	SwampOpponentTemporary     bool `json:"swamp_opponent_temporary,omitempty"`
	// Hazards
	SpikesPlayerL1        bool `json:"spikes_player_l1,omitempty"`
	SpikesPlayerL2        bool `json:"spikes_player_l2,omitempty"`
	SpikesPlayerL3        bool `json:"spikes_player_l3,omitempty"`
	SpikesOpponentL1      bool `json:"spikes_opponent_l1,omitempty"`
	SpikesOpponentL2      bool `json:"spikes_opponent_l2,omitempty"`
	SpikesOpponentL3      bool `json:"spikes_opponent_l3,omitempty"`
	ToxicSpikesPlayerL1   bool `json:"toxic_spikes_player_l1,omitempty"`
	ToxicSpikesPlayerL2   bool `json:"toxic_spikes_player_l2,omitempty"`
	ToxicSpikesOpponentL1 bool `json:"toxic_spikes_opponent_l1,omitempty"`
	ToxicSpikesOpponentL2 bool `json:"toxic_spikes_opponent_l2,omitempty"`
	StickyWebPlayer       bool `json:"sticky_web_player,omitempty"`
	StickyWebOpponent     bool `json:"sticky_web_opponent,omitempty"`
	StealthRockPlayer     bool `json:"stealth_rock_player,omitempty"`
	StealthRockOpponent   bool `json:"stealth_rock_opponent,omitempty"`
	SharpSteelPlayer      bool `json:"sharp_steel_player,omitempty"`
	SharpSteelOpponent    bool `json:"sharp_steel_opponent,omitempty"`
}

// Has informa si el StartingStatus indicado está activo en esta configuración.
func (s StartingStatuses) Has(status constants.StartingStatus) bool {
	switch status {
	case constants.StartingStatusElectricTerrain:
		return s.ElectricTerrain
	case constants.StartingStatusElectricTerrainTemporary:
		return s.ElectricTerrainTemporary
	case constants.StartingStatusMistyTerrain:
		return s.MistyTerrain
	case constants.StartingStatusMistyTerrainTemporary:
		return s.MistyTerrainTemporary
	case constants.StartingStatusGrassyTerrain:
		return s.GrassyTerrain
	case constants.StartingStatusGrassyTerrainTemporary:
		return s.GrassyTerrainTemporary
	case constants.StartingStatusPsychicTerrain:
		return s.PsychicTerrain
	case constants.StartingStatusPsychicTerrainTemporary:
		return s.PsychicTerrainTemporary
	case constants.StartingStatusTrickRoom:
		return s.TrickRoom
	case constants.StartingStatusTrickRoomTemporary:
		return s.TrickRoomTemporary
	case constants.StartingStatusMagicRoom:
		return s.MagicRoom
	case constants.StartingStatusMagicRoomTemporary:
		return s.MagicRoomTemporary
	case constants.StartingStatusWonderRoom:
		return s.WonderRoom
	case constants.StartingStatusWonderRoomTemporary:
		return s.WonderRoomTemporary
	case constants.StartingStatusTailwindPlayer:
		return s.TailwindPlayer
	case constants.StartingStatusTailwindPlayerTemporary:
		return s.TailwindPlayerTemporary
	case constants.StartingStatusTailwindOpponent:
		return s.TailwindOpponent
	case constants.StartingStatusTailwindOpponentTemporary:
		return s.TailwindOpponentTemporary
	case constants.StartingStatusRainbowPlayer:
		return s.RainbowPlayer
	case constants.StartingStatusRainbowPlayerTemporary:
		return s.RainbowPlayerTemporary
	case constants.StartingStatusRainbowOpponent:
		return s.RainbowOpponent
	case constants.StartingStatusRainbowOpponentTemporary:
		return s.RainbowOpponentTemporary
	case constants.StartingStatusSeaOfFirePlayer:
		return s.SeaOfFirePlayer
	case constants.StartingStatusSeaOfFirePlayerTemporary:
		return s.SeaOfFirePlayerTemporary
	case constants.StartingStatusSeaOfFireOpponent:
		return s.SeaOfFireOpponent
	case constants.StartingStatusSeaOfFireOpponentTemporary:
		return s.SeaOfFireOpponentTemporary
	case constants.StartingStatusSwampPlayer:
		return s.SwampPlayer
	case constants.StartingStatusSwampPlayerTemporary:
		return s.SwampPlayerTemporary
	case constants.StartingStatusSwampOpponent:
		return s.SwampOpponent
	case constants.StartingStatusSwampOpponentTemporary:
		return s.SwampOpponentTemporary
	case constants.StartingStatusSpikesPlayerL1:
		return s.SpikesPlayerL1
	case constants.StartingStatusSpikesPlayerL2:
		return s.SpikesPlayerL2
	case constants.StartingStatusSpikesPlayerL3:
		return s.SpikesPlayerL3
	case constants.StartingStatusSpikesOpponentL1:
		return s.SpikesOpponentL1
	case constants.StartingStatusSpikesOpponentL2:
		return s.SpikesOpponentL2
	case constants.StartingStatusSpikesOpponentL3:
		return s.SpikesOpponentL3
	case constants.StartingStatusToxicSpikesPlayerL1:
		return s.ToxicSpikesPlayerL1
	case constants.StartingStatusToxicSpikesPlayerL2:
		return s.ToxicSpikesPlayerL2
	case constants.StartingStatusToxicSpikesOpponentL1:
		return s.ToxicSpikesOpponentL1
	case constants.StartingStatusToxicSpikesOpponentL2:
		return s.ToxicSpikesOpponentL2
	case constants.StartingStatusStickyWebPlayer:
		return s.StickyWebPlayer
	case constants.StartingStatusStickyWebOpponent:
		return s.StickyWebOpponent
	case constants.StartingStatusStealthRockPlayer:
		return s.StealthRockPlayer
	case constants.StartingStatusStealthRockOpponent:
		return s.StealthRockOpponent
	case constants.StartingStatusSharpSteelPlayer:
		return s.SharpSteelPlayer
	case constants.StartingStatusSharpSteelOpponent:
		return s.SharpSteelOpponent
	default:
		return false
	}
}

// Trainer define un entrenador NPC o compañero de combate (PBH: struct Trainer).
type Trainer struct {
	AIFlags         constants.AIFlag                `json:"ai_flags,omitempty"`
	Party           []TrainerMon                    `json:"party,omitempty"`
	Items           [MaxTrainerItems]constants.Item `json:"items,omitempty"`
	StartingStatus  StartingStatuses                `json:"starting_status,omitempty"`
	TrainerClass    constants.TrainerClassID        `json:"trainer_class,omitempty"`
	EncounterMusic  constants.TrainerEncounterMusic `json:"encounter_music,omitempty"`
	Gender          constants.TrainerGender         `json:"gender,omitempty"`
	TrainerPic      constants.TrainerPicID          `json:"trainer_pic,omitempty"`
	TrainerName     string                          `json:"trainer_name,omitempty"`
	BattleType      TrainerBattleType               `json:"battle_type,omitempty"`
	MugshotColor    uint8                           `json:"mugshot_color,omitempty"`
	PartySize       uint8                           `json:"party_size,omitempty"`
	PoolSize        uint8                           `json:"pool_size,omitempty"`
	PoolRuleIndex   uint8                           `json:"pool_rule_index,omitempty"`
	PoolPickIndex   uint8                           `json:"pool_pick_index,omitempty"`
	PoolPruneIndex  uint8                           `json:"pool_prune_index,omitempty"`
	OverrideTrainer constants.TrainerID             `json:"override_trainer,omitempty"`
	TrainerBackPic  constants.TrainerPicID          `json:"trainer_back_pic,omitempty"`
}

// TrainerClass define la clase de entrenador, su multiplicador de premio y su Poké Ball por defecto (PBH: struct TrainerClass).
type TrainerClass struct {
	Name  string             `json:"name"`
	Money uint8              `json:"money"`
	Ball  constants.PokeBall `json:"ball,omitempty"`
}

// TypeInfo define los metadatos de gameplay de un tipo elemental (PBH: struct TypeInfo).
// Nota de portado: los campos gráficos de GBA (palette, teraTypeRGBValue, useSecondTypeIconPalette, paletteTMHM)
// corresponden exclusivamente al cliente visual y no se replican en el backend.
type TypeInfo struct {
	Name              string                   `json:"name"`
	Generic           string                   `json:"generic,omitempty"`
	ZMove             constants.Move           `json:"z_move,omitempty"`
	MaxMove           constants.Move           `json:"max_move,omitempty"`
	DamageCategory    constants.DamageCategory `json:"damage_category,omitempty"`
	IsSpecialCaseType bool                     `json:"is_special_case_type,omitempty"`
	IsHiddenPowerType bool                     `json:"is_hidden_power_type,omitempty"`
}

// FollowerMsgInfo define un mensaje individual de Pokémon acompañante y su script opcional (PBH: struct FollowerMsgInfo).
type FollowerMsgInfo struct {
	Text   string `json:"text"`
	Script string `json:"script,omitempty"`
}

// FollowerMessagePool agrupa mensajes de Pokémon acompañante para un estado anímico (PBH: struct FollowerMessagePool).
type FollowerMessagePool struct {
	Messages []FollowerMsgInfo `json:"messages"`
	Script   string            `json:"script,omitempty"`
}
