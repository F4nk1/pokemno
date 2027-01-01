// Extractor del dominio contest (effects.json y opponents.json)
// (PBH: src/data/contest_moves.h, src/data/contest_opponents.h).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type contestEffectJSON struct {
	EffectType  uint8  `json:"effect_type"`
	Appeal      uint8  `json:"appeal"`
	Jam         uint8  `json:"jam"`
	Description string `json:"description,omitempty"`
	Function    string `json:"function,omitempty"`
}

type contestOpponentJSON struct {
	Species      uint16    `json:"species"`
	Nickname     string    `json:"nickname"`
	TrainerName  string    `json:"trainer_name"`
	TrainerGfxID uint8     `json:"trainer_gfx_id,omitempty"`
	AIFlags      uint32    `json:"ai_flags,omitempty"`
	WhichRank    uint8     `json:"which_rank,omitempty"`
	AIPoolCool   bool      `json:"ai_pool_cool,omitempty"`
	AIPoolBeauty bool      `json:"ai_pool_beauty,omitempty"`
	AIPoolCute   bool      `json:"ai_pool_cute,omitempty"`
	AIPoolSmart  bool      `json:"ai_pool_smart,omitempty"`
	AIPoolTough  bool      `json:"ai_pool_tough,omitempty"`
	Moves        [4]uint16 `json:"moves"`
	Cool         uint8     `json:"cool,omitempty"`
	Beauty       uint8     `json:"beauty,omitempty"`
	Cute         uint8     `json:"cute,omitempty"`
	Smart        uint8     `json:"smart,omitempty"`
	Tough        uint8     `json:"tough,omitempty"`
	Sheen        uint8     `json:"sheen,omitempty"`
	HighestRank  uint8     `json:"highest_rank,omitempty"`
	GameCleared  bool      `json:"game_cleared,omitempty"`
	IsShiny      bool      `json:"is_shiny,omitempty"`
	Personality  uint32    `json:"personality,omitempty"`
	OTID         uint32    `json:"ot_id,omitempty"`
	Filter       uint8     `json:"filter,omitempty"`
}

type contestWinnerDefaultJSON struct {
	Personality uint32 `json:"personality,omitempty"`
	OTID        uint32 `json:"ot_id,omitempty"`
	Species     uint16 `json:"species"`
	ContestCat  uint8  `json:"contest_category"`
	MonName     string `json:"mon_name"`
	TrainerName string `json:"trainer_name"`
	ContestRank uint8  `json:"contest_rank"`
	IsShiny     bool   `json:"is_shiny,omitempty"`
}

func extractContest(pbhDir string) ([]outputFile, error) {
	effOut, err := extractContestEffects(pbhDir)
	if err != nil {
		return nil, err
	}
	oppOut, winOut, err := extractContestOpponentsAndWinners(pbhDir)
	if err != nil {
		return nil, err
	}
	return []outputFile{effOut, oppOut, winOut}, nil
}

func extractContestEffects(pbhDir string) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/contest_moves.h"`)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess contest_moves.h: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gContestEffects")
	if err != nil {
		return outputFile{}, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint8]contestEffectJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gContestEffects[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return outputFile{}, fmt.Errorf("gContestEffects[%d] expected brace", id)
		}
		var eff contestEffectJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "effectType":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				eff.EffectType = uint8(v)
			case "appeal":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				eff.Appeal = uint8(v)
			case "jam":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				eff.Jam = uint8(v)
			case "description":
				eff.Description, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "function":
				eff.Function = evalIdentNode(field.Value)
			default:
				return outputFile{}, fmt.Errorf("gContestEffects[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, fmt.Errorf("gContestEffects[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = eff
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "contest/effects.json", Data: data}, nil
}

func extractContestOpponentsAndWinners(pbhDir string) (outputFile, outputFile, error) {
	evObjRaw, err := os.ReadFile(filepath.Join(pbhDir, "include", "constants", "event_objects.h"))
	if err != nil {
		return outputFile{}, outputFile{}, err
	}
	evObjSrc := strings.ReplaceAll(string(evObjRaw), `#include "constants/map_event_ids.h"`, "")
	body := `
#define GUARD_GLOBAL_H
#define GUARD_CONTEST_H
#undef GUARD_CONSTANTS_EVENT_OBJECTS_H
#define IS_FRLG 0
` + evObjSrc + `
enum {
    CONTEST_FILTER_NONE = 0,
    CONTEST_FILTER_NO_POSTGAME = 1,
    CONTEST_FILTER_ONLY_POSTGAME = 2,
};
#include "src/data/contest_opponents.h"
`
	unit, err := preprocessPBH(pbhDir, body)
	if err != nil {
		return outputFile{}, outputFile{}, fmt.Errorf("preprocess contest_opponents.h: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gContestOpponents")
	if err != nil {
		return outputFile{}, outputFile{}, err
	}
	staticStrs := extractStaticStrings(unit.Body)

	byIdx := make(map[int]contestOpponentJSON, len(arr.Items))
	var indices []int
	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, outputFile{}, fmt.Errorf("gContestOpponents[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return outputFile{}, outputFile{}, fmt.Errorf("gContestOpponents[%d] expected brace", id)
		}
		var opp contestOpponentJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "species":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Species = uint16(v)
			case "nickname":
				opp.Nickname, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "trainerName":
				opp.TrainerName, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "trainerGfxId":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.TrainerGfxID = uint8(v)
			case "aiFlags":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.AIFlags = uint32(v)
			case "whichRank":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.WhichRank = uint8(v)
			case "aiPool_Cool":
				opp.AIPoolCool, err = evalBoolNode(field.Value, unit.Syms)
			case "aiPool_Beauty":
				opp.AIPoolBeauty, err = evalBoolNode(field.Value, unit.Syms)
			case "aiPool_Cute":
				opp.AIPoolCute, err = evalBoolNode(field.Value, unit.Syms)
			case "aiPool_Smart":
				opp.AIPoolSmart, err = evalBoolNode(field.Value, unit.Syms)
			case "aiPool_Tough":
				opp.AIPoolTough, err = evalBoolNode(field.Value, unit.Syms)
			case "moves":
				if !field.Value.IsBrace || len(field.Value.Items) > 4 {
					return outputFile{}, outputFile{}, fmt.Errorf("gContestOpponents[%d].moves expected <=4", id)
				}
				for i, sub := range field.Value.Items {
					var v int64
					v, err = evalIntNode(sub.Value, unit.Syms)
					if err != nil {
						break
					}
					opp.Moves[i] = uint16(v)
				}
			case "cool":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Cool = uint8(v)
			case "beauty":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Beauty = uint8(v)
			case "cute":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Cute = uint8(v)
			case "smart":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Smart = uint8(v)
			case "tough":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Tough = uint8(v)
			case "sheen":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Sheen = uint8(v)
			case "highestRank":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.HighestRank = uint8(v)
			case "gameCleared":
				opp.GameCleared, err = evalBoolNode(field.Value, unit.Syms)
			case "isShiny":
				opp.IsShiny, err = evalBoolNode(field.Value, unit.Syms)
			case "personality":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Personality = uint32(v)
			case "otId":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.OTID = uint32(v)
			case "filter":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				opp.Filter = uint8(v)
			default:
				return outputFile{}, outputFile{}, fmt.Errorf("gContestOpponents[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, outputFile{}, fmt.Errorf("gContestOpponents[%d].%s: %w", id, path, err)
			}
		}
		if _, exists := byIdx[int(id)]; !exists {
			indices = append(indices, int(id))
		}
		byIdx[int(id)] = opp
	}

	sort.Ints(indices)
	outList := make([]contestOpponentJSON, 0, len(indices))
	for _, id := range indices {
		outList = append(outList, byIdx[id])
	}

	oppData, err := marshalDeterministic(outList)
	if err != nil {
		return outputFile{}, outputFile{}, err
	}

	// Extraer gDefaultContestWinners[] (8 cuadros iniciales de la Sala de Concursos)
	winArr, err := parseArrayInitializer(unit.Body, "gDefaultContestWinners")
	if err != nil {
		return outputFile{}, outputFile{}, fmt.Errorf("gDefaultContestWinners: %w", err)
	}
	winByIdx := make(map[int]contestWinnerDefaultJSON, len(winArr.Items))
	var winIndices []int
	for idx, item := range winArr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, outputFile{}, fmt.Errorf("gDefaultContestWinners[%d] index: %w", idx, err)
			}
		}
		var w contestWinnerDefaultJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "personality":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				w.Personality = uint32(v)
			case "trainerId":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				w.OTID = uint32(v)
			case "species":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				w.Species = uint16(v)
			case "contestCategory":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				w.ContestCat = uint8(v)
			case "monName":
				w.MonName, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "trainerName":
				w.TrainerName, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "contestRank":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				w.ContestRank = uint8(v)
			case "isShiny":
				w.IsShiny, err = evalBoolNode(field.Value, unit.Syms)
			default:
				return outputFile{}, outputFile{}, fmt.Errorf("gDefaultContestWinners[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, outputFile{}, fmt.Errorf("gDefaultContestWinners[%d].%s: %w", id, path, err)
			}
		}
		if _, exists := winByIdx[int(id)]; !exists {
			winIndices = append(winIndices, int(id))
		}
		winByIdx[int(id)] = w
	}
	sort.Ints(winIndices)
	winners := make([]contestWinnerDefaultJSON, 0, len(winIndices))
	for _, id := range winIndices {
		winners = append(winners, winByIdx[id])
	}
	winData, err := marshalDeterministic(winners)
	if err != nil {
		return outputFile{}, outputFile{}, err
	}

	return outputFile{RelPath: "contest/opponents.json", Data: oppData},
		outputFile{RelPath: "contest/default_winners.json", Data: winData},
		nil
}
