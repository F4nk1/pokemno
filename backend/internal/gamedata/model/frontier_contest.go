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

// BattleFrontierTrainer define un entrenador de las instalaciones del Frente Batalla (PBH: struct BattleFrontierTrainer).
type BattleFrontierTrainer struct {
	FacilityClass constants.FacilityClass                              `json:"facility_class"`
	TrainerName   string                                               `json:"trainer_name"`
	SpeechBefore  [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_before,omitempty"`
	SpeechWin     [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_win,omitempty"`
	SpeechLose    [constants.EasyChatBattleWordsCount]constants.ECWord `json:"speech_lose,omitempty"`
	MonSet        []constants.FrontierMonID                            `json:"mon_set,omitempty"`
}
