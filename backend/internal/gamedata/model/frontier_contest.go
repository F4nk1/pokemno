// PBH Ref: include/contest_effect.h, include/contest.h, include/battle_frontier.h

package model

import "github.com/F4nk1/pokemno/backend/internal/constants"

// ContestFilter controla la disponibilidad de un oponente de concurso según progreso (PBH: CONTEST_FILTER_*).
type ContestFilter uint8

const (
	ContestFilterNone ContestFilter = iota
	ContestFilterNoPostgame
	ContestFilterOnlyPostgame
)

// ConditionChange indica cambios en la condición (estrellas) durante exhibiciones (PBH: CONDITION_*).
type ConditionChange uint8

const (
	ConditionNoChange ConditionChange = iota
	ConditionGain
	ConditionLose
)

// ContestEffectInfo define los parámetros de un efecto de movimiento en concursos (PBH: struct ContestEffect).
type ContestEffectInfo struct {
	EffectType  constants.ContestEffectType `json:"effect_type"`
	Appeal      uint8                       `json:"appeal"`
	Jam         uint8                       `json:"jam"`
	Description string                      `json:"description,omitempty"`
	Function    string                      `json:"function,omitempty"`
}

// ContestOpponent define un oponente NPC de concurso (PBH: struct ContestPokemon en include/contest.h).
type ContestOpponent struct {
	Species      constants.SpeciesID                   `json:"species"`
	Nickname     string                                `json:"nickname"`
	TrainerName  string                                `json:"trainer_name"`
	TrainerGfxID uint8                                 `json:"trainer_gfx_id,omitempty"`
	AIFlags      constants.ContestAIFlag               `json:"ai_flags,omitempty"`
	WhichRank    constants.ContestRank                 `json:"which_rank,omitempty"`
	AIPoolCool   bool                                  `json:"ai_pool_cool,omitempty"`
	AIPoolBeauty bool                                  `json:"ai_pool_beauty,omitempty"`
	AIPoolCute   bool                                  `json:"ai_pool_cute,omitempty"`
	AIPoolSmart  bool                                  `json:"ai_pool_smart,omitempty"`
	AIPoolTough  bool                                  `json:"ai_pool_tough,omitempty"`
	Moves        [constants.MaxMonMoves]constants.Move `json:"moves"`
	Cool         uint8                                 `json:"cool,omitempty"`
	Beauty       uint8                                 `json:"beauty,omitempty"`
	Cute         uint8                                 `json:"cute,omitempty"`
	Smart        uint8                                 `json:"smart,omitempty"`
	Tough        uint8                                 `json:"tough,omitempty"`
	Sheen        uint8                                 `json:"sheen,omitempty"`
	HighestRank  constants.ContestRank                 `json:"highest_rank,omitempty"`
	GameCleared  bool                                  `json:"game_cleared,omitempty"`
	IsShiny      bool                                  `json:"is_shiny,omitempty"`
	Personality  uint32                                `json:"personality,omitempty"`
	OTID         uint32                                `json:"ot_id,omitempty"`
	Filter       ContestFilter                         `json:"filter,omitempty"`
}

// ContestWinnerDefault define un cuadro ganador inicial por defecto de la Sala de Concursos
// (PBH: gDefaultContestWinners en src/data/contest_opponents.h:144-219).
type ContestWinnerDefault struct {
	Personality uint32                    `json:"personality,omitempty"`
	OTID        uint32                    `json:"ot_id,omitempty"`
	Species     constants.SpeciesID       `json:"species"`
	ContestCat  constants.ContestCategory `json:"contest_category"`
	MonName     string                    `json:"mon_name"`
	TrainerName string                    `json:"trainer_name"`
	ContestRank constants.ContestRank     `json:"contest_rank"`
	IsShiny     bool                      `json:"is_shiny,omitempty"`
}

// BattleFrontierTrainer define un entrenador de las instalaciones del Frente Batalla (PBH: struct BattleFrontierTrainer).
type BattleFrontierTrainer struct {
	FacilityClass constants.FacilityClass                              `json:"facility_class"`
	TrainerName   string                                               `json:"trainer_name"`
	SpeechBefore  [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_before,omitempty"`
	SpeechWin     [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_win,omitempty"`
	SpeechLose    [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_lose,omitempty"`
	MonSet        []constants.FrontierMonID                            `json:"mon_set,omitempty"`
}

// ApprenticeTrainer define uno de los 16 aprendices de la Torre Batalla
// (PBH: struct ApprenticeTrainer en include/apprentice.h y src/data/battle_frontier/apprentice.h).
type ApprenticeTrainer struct {
	ID            uint8                                                 `json:"id"`
	Names         [constants.NumLanguages - 1]string                    `json:"names"` // JP, EN, FR, IT, DE, ES
	OTID          uint16                                                `json:"ot_id"`
	FacilityClass constants.FacilityClass                               `json:"facility_class"`
	Species       [constants.ApprenticeSpeciesCount]constants.SpeciesID `json:"species"`
	SpeechLost    [constants.EasyChatBattleWordsCount]constants.ECWord  `json:"speech_lost,omitempty"`
}

// BattleTentCatalog agrupa los entrenadores y sets de Pokémon de las 3 Tiendas Batalla
// (PBH: src/data/battle_frontier/battle_tent.h).
type BattleTentCatalog struct {
	SlateportTrainers  []BattleFrontierTrainer `json:"slateport_trainers,omitempty"`
	SlateportMons      []TrainerMon            `json:"slateport_mons,omitempty"`
	VerdanturfTrainers []BattleFrontierTrainer `json:"verdanturf_trainers,omitempty"`
	VerdanturfMons     []TrainerMon            `json:"verdanturf_mons,omitempty"`
	FallarborTrainers  []BattleFrontierTrainer `json:"fallarbor_trainers,omitempty"`
	FallarborMons      []TrainerMon            `json:"fallarbor_mons,omitempty"`
}

// PyramidWildMon define una entrada de Pokémon salvaje en la Pirámide Batalla
// (PBH: struct PyramidWildMon en src/battle_pyramid.c y battle_pyramid_*_wild_mons.h).
type PyramidWildMon struct {
	Species    constants.SpeciesID                   `json:"species"`
	Level      uint8                                 `json:"lvl"`
	AbilityNum uint8                                 `json:"ability_num"` // 0xFF = ABILITY_RANDOM
	Moves      [constants.MaxMonMoves]constants.Move `json:"moves"`
}

// BattlePyramidRequirement modela los requisitos temáticos por ronda cuando
// BATTLE_PYRAMID_RANDOM_ENCOUNTERS está habilitado (PBH: battle_pyramid_wild_requirements.h).
type BattlePyramidRequirement struct {
	Type      constants.Type      `json:"type"`
	Moves     []constants.Move    `json:"moves,omitempty"`
	Abilities []constants.Ability `json:"abilities,omitempty"`
	EvoItems  []constants.Item    `json:"evo_items,omitempty"`
}

// PyramidWildCatalog agrupa las 20 rondas Lv50, 20 rondas Nivel Libre y 20 requisitos aleatorios
// de la Pirámide Batalla (PBH: battle_pyramid_*_wild_mons.h + battle_pyramid_wild_requirements.h).
type PyramidWildCatalog struct {
	Level50Rounds   [][]PyramidWildMon         `json:"level_50_rounds,omitempty"`
	OpenLevelRounds [][]PyramidWildMon         `json:"open_level_rounds,omitempty"`
	Requirements    []BattlePyramidRequirement `json:"requirements,omitempty"`
}

// TrainerHillMon modela un Pokémon de entrenador de Colina Desafío (PBH: struct BattleTowerPokemon en trainer_hill.h).
type TrainerHillMon struct {
	Species     constants.SpeciesID                   `json:"species"`
	HeldItem    constants.Item                        `json:"held_item,omitempty"`
	Moves       [constants.MaxMonMoves]constants.Move `json:"moves"`
	Level       uint8                                 `json:"level,omitempty"`
	PPBonuses   uint8                                 `json:"pp_bonuses,omitempty"`
	EVs         [constants.NumStats]uint8             `json:"evs,omitempty"`
	OTID        uint32                                `json:"ot_id,omitempty"`
	IVs         [constants.NumStats]uint8             `json:"ivs,omitempty"`
	AbilityNum  uint8                                 `json:"ability_num,omitempty"`
	Personality uint32                                `json:"personality,omitempty"`
	Nickname    string                                `json:"nickname,omitempty"`
	Friendship  uint8                                 `json:"friendship,omitempty"`
}

// TrainerHillTrainer modela un entrenador de Colina Desafío (PBH: struct TrainerHillTrainer en include/trainer_hill.h).
type TrainerHillTrainer struct {
	Name          string                                               `json:"name"`
	FacilityClass constants.FacilityClass                              `json:"facility_class"`
	SpeechBefore  [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_before,omitempty"`
	SpeechWin     [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_win,omitempty"`
	SpeechLose    [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_lose,omitempty"`
	SpeechAfter   [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_after,omitempty"`
	Mons          [constants.PartySize]TrainerHillMon                  `json:"mons"`
}

// TrainerHillFloorMap modela la rejilla, colisiones y entrenadores de un piso de Colina Desafío
// (PBH: struct TrainerHillFloorMap en include/trainer_hill.h).
type TrainerHillFloorMap struct {
	MetatileData      []uint8  `json:"metatile_data,omitempty"`
	CollisionData     []uint16 `json:"collision_data,omitempty"`
	TrainerCoords     [2]uint8 `json:"trainer_coords"`
	TrainerDirections uint8    `json:"trainer_directions"`
	TrainerRanges     uint8    `json:"trainer_ranges"`
}

// TrainerHillFloor modela un piso completo de Colina Desafío (PBH: struct TrainerHillFloor).
type TrainerHillFloor struct {
	TrainerNum1 uint8                 `json:"trainer_num_1"`
	TrainerNum2 uint8                 `json:"trainer_num_2"`
	Trainers    [2]TrainerHillTrainer `json:"trainers"`
	Map         TrainerHillFloorMap   `json:"map"`
}

// TrainerHillModeData agrupa el desafío y los 4 pisos de un modo de Colina Desafío
// (Normal, Variety, Unique, Expert; PBH: src/data/battle_frontier/trainer_hill.h).
type TrainerHillModeData struct {
	Mode        constants.TrainerHillMode `json:"mode"`
	NumTrainers uint8                     `json:"num_trainers"`
	NumFloors   uint8                     `json:"num_floors"`
	Checksum    uint32                    `json:"checksum"`
	Floors      []TrainerHillFloor        `json:"floors"`
}

// FrontierExchangeCornerCatalog agrupa los 4 listados del Rincón de Canje por PB
// (PBH: src/data/battle_frontier/battle_frontier_exchange_corner.h).
type FrontierExchangeCornerCatalog struct {
	Decor1    []constants.DecorationID `json:"decor_1,omitempty"`
	Decor2    []constants.DecorationID `json:"decor_2,omitempty"`
	Vitamins  []constants.Item         `json:"vitamins,omitempty"`
	HoldItems []constants.Item         `json:"hold_items,omitempty"`
}
