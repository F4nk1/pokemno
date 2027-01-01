// Extractor del dominio trainers (trainer_classes, trainers, battle_partners, pool_rules)
// (PBH: src/battle_main.c gTrainerClasses, src/data/trainers.party,
//       src/data/battle_partners.party vía tools/trainerproc, src/data/battle_pool_rules.h).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type trainerClassJSON struct {
	Name  string `json:"name"`
	Money uint8  `json:"money"`
	Ball  uint8  `json:"ball,omitempty"`
}

type trainerMonJSON struct {
	Nickname         string    `json:"nickname,omitempty"`
	EV               [6]uint8  `json:"ev,omitempty"`
	IV               uint32    `json:"iv,omitempty"`
	Moves            [4]uint16 `json:"moves,omitempty"`
	Species          uint16    `json:"species"`
	HeldItem         uint16    `json:"held_item,omitempty"`
	Ability          uint16    `json:"ability,omitempty"`
	Level            uint8     `json:"lvl"`
	Ball             uint8     `json:"ball,omitempty"`
	Friendship       uint8     `json:"friendship,omitempty"`
	Nature           uint8     `json:"nature,omitempty"`
	Gender           uint8     `json:"gender,omitempty"`
	IsShiny          bool      `json:"is_shiny,omitempty"`
	TeraType         uint8     `json:"tera_type,omitempty"`
	GigantamaxFactor bool      `json:"gigantamax_factor,omitempty"`
	ShouldUseDynamax bool      `json:"should_use_dynamax,omitempty"`
	DynamaxLevel     uint8     `json:"dynamax_level,omitempty"`
	Tags             uint32    `json:"tags,omitempty"`
}

type startingStatusesJSON struct {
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
	SpikesPlayerL1             bool `json:"spikes_player_l1,omitempty"`
	SpikesPlayerL2             bool `json:"spikes_player_l2,omitempty"`
	SpikesPlayerL3             bool `json:"spikes_player_l3,omitempty"`
	SpikesOpponentL1           bool `json:"spikes_opponent_l1,omitempty"`
	SpikesOpponentL2           bool `json:"spikes_opponent_l2,omitempty"`
	SpikesOpponentL3           bool `json:"spikes_opponent_l3,omitempty"`
	ToxicSpikesPlayerL1        bool `json:"toxic_spikes_player_l1,omitempty"`
	ToxicSpikesPlayerL2        bool `json:"toxic_spikes_player_l2,omitempty"`
	ToxicSpikesOpponentL1      bool `json:"toxic_spikes_opponent_l1,omitempty"`
	ToxicSpikesOpponentL2      bool `json:"toxic_spikes_opponent_l2,omitempty"`
	StickyWebPlayer            bool `json:"sticky_web_player,omitempty"`
	StickyWebOpponent          bool `json:"sticky_web_opponent,omitempty"`
	StealthRockPlayer          bool `json:"stealth_rock_player,omitempty"`
	StealthRockOpponent        bool `json:"stealth_rock_opponent,omitempty"`
	SharpSteelPlayer           bool `json:"sharp_steel_player,omitempty"`
	SharpSteelOpponent         bool `json:"sharp_steel_opponent,omitempty"`
}

type trainerJSON struct {
	AIFlags         uint64               `json:"ai_flags,omitempty"`
	Party           []trainerMonJSON     `json:"party,omitempty"`
	Items           [4]uint16            `json:"items,omitempty"`
	StartingStatus  startingStatusesJSON `json:"starting_status,omitzero"`
	TrainerClass    uint8                `json:"trainer_class,omitempty"`
	EncounterMusic  uint8                `json:"encounter_music,omitempty"`
	Gender          uint8                `json:"gender,omitempty"`
	TrainerPic      uint8                `json:"trainer_pic,omitempty"`
	TrainerName     string               `json:"trainer_name,omitempty"`
	BattleType      uint8                `json:"battle_type,omitempty"`
	MugshotColor    uint8                `json:"mugshot_color,omitempty"`
	PartySize       uint8                `json:"party_size,omitempty"`
	PoolSize        uint8                `json:"pool_size,omitempty"`
	PoolRuleIndex   uint8                `json:"pool_rule_index,omitempty"`
	PoolPickIndex   uint8                `json:"pool_pick_index,omitempty"`
	PoolPruneIndex  uint8                `json:"pool_prune_index,omitempty"`
	OverrideTrainer uint16               `json:"override_trainer,omitempty"`
	TrainerBackPic  uint8                `json:"trainer_back_pic,omitempty"`
}

type poolRulesJSON struct {
	SpeciesClause        bool     `json:"species_clause,omitempty"`
	ExcludeForms         bool     `json:"exclude_forms,omitempty"`
	ItemClause           bool     `json:"item_clause,omitempty"`
	ItemClauseExclusions bool     `json:"item_clause_exclusions,omitempty"`
	MegaStoneClause      bool     `json:"mega_stone_clause,omitempty"`
	ZCrystalClause       bool     `json:"z_crystal_clause,omitempty"`
	TagMaxMembers        [8]uint8 `json:"tag_max_members,omitempty"`
	TagRequired          [8]bool  `json:"tag_required,omitempty"`
}

func extractTrainers(pbhDir string) ([]outputFile, error) {
	tcOut, err := extractTrainerClasses(pbhDir)
	if err != nil {
		return nil, err
	}
	prOut, err := extractPoolRules(pbhDir)
	if err != nil {
		return nil, err
	}

	// Compilar PBH tools/trainerproc/main.c en directorio temporal para procesar .party con fidelidad 100%
	tmpDir, err := os.MkdirTemp("", "pbh-trainerproc-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	tpBin := filepath.Join(tmpDir, "trainerproc")
	buildCmd := exec.Command("gcc", "-O2", filepath.Join(pbhDir, "tools", "trainerproc", "main.c"), "-o", tpBin)
	if out, err := buildCmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build trainerproc: %w\n%s", err, string(out))
	}

	trainersOut, err := extractPartyFile(pbhDir, tpBin, tmpDir, "src/data/trainers.party", "trainers/trainers.json")
	if err != nil {
		return nil, err
	}
	partnersOut, err := extractPartyFile(pbhDir, tpBin, tmpDir, "src/data/battle_partners.party", "trainers/battle_partners.json")
	if err != nil {
		return nil, err
	}

	return []outputFile{tcOut, prOut, trainersOut, partnersOut}, nil
}

func extractTrainerClasses(pbhDir string) (outputFile, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "battle_main.c"))
	if err != nil {
		return outputFile{}, err
	}
	src := string(raw)
	start := strings.Index(src, "const struct TrainerClass gTrainerClasses")
	if start < 0 {
		return outputFile{}, fmt.Errorf("gTrainerClasses not found in src/battle_main.c")
	}
	decl, err := extractBalancedDecl(src[start:])
	if err != nil {
		return outputFile{}, fmt.Errorf("gTrainerClasses slice: %w", err)
	}

	unit, err := preprocessPBH(pbhDir, decl)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess gTrainerClasses: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gTrainerClasses")
	if err != nil {
		return outputFile{}, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint8]trainerClassJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gTrainerClasses[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return outputFile{}, fmt.Errorf("gTrainerClasses[%d] expected brace", id)
		}
		var tc trainerClassJSON
		for i, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			if path == "" {
				// Inicializador posicional: { _("NAME"), money, ball }
				switch i {
				case 0:
					path = "name"
				case 1:
					path = "money"
				case 2:
					path = "ball"
				}
			}
			switch path {
			case "name":
				tc.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "money":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tc.Money = uint8(v)
			case "ball":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				tc.Ball = uint8(v)
			default:
				return outputFile{}, fmt.Errorf("gTrainerClasses[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, fmt.Errorf("gTrainerClasses[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = tc
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "trainers/trainer_classes.json", Data: data}, nil
}

func extractPoolRules(pbhDir string) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/battle_pool_rules.h"`)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess battle_pool_rules.h: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gPoolRulesetsList")
	if err != nil {
		return outputFile{}, err
	}
	result := make(map[uint8]poolRulesJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gPoolRulesetsList[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return outputFile{}, fmt.Errorf("gPoolRulesetsList[%d] expected brace", id)
		}
		var pr poolRulesJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "speciesClause":
				pr.SpeciesClause, err = evalBoolNode(field.Value, unit.Syms)
			case "excludeForms":
				pr.ExcludeForms, err = evalBoolNode(field.Value, unit.Syms)
			case "itemClause":
				pr.ItemClause, err = evalBoolNode(field.Value, unit.Syms)
			case "itemClauseExclusions":
				pr.ItemClauseExclusions, err = evalBoolNode(field.Value, unit.Syms)
			case "megaStoneClause":
				pr.MegaStoneClause, err = evalBoolNode(field.Value, unit.Syms)
			case "zCrystalClause":
				pr.ZCrystalClause, err = evalBoolNode(field.Value, unit.Syms)
			case "tagMaxMembers":
				var tagIdx, v int64
				tagIdx, err = evalConstTokens(field.FieldIndex, unit.Syms)
				if err == nil {
					v, err = evalIntNode(field.Value, unit.Syms)
				}
				if err == nil && tagIdx >= 0 && tagIdx < 8 {
					pr.TagMaxMembers[tagIdx] = uint8(v)
				}
			case "tagRequired":
				var tagIdx int64
				var b bool
				tagIdx, err = evalConstTokens(field.FieldIndex, unit.Syms)
				if err == nil {
					b, err = evalBoolNode(field.Value, unit.Syms)
				}
				if err == nil && tagIdx >= 0 && tagIdx < 8 {
					pr.TagRequired[tagIdx] = b
				}
			default:
				return outputFile{}, fmt.Errorf("gPoolRulesetsList[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, fmt.Errorf("gPoolRulesetsList[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = pr
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "trainers/pool_rules.json", Data: data}, nil
}

func extractPartyFile(pbhDir, tpBin, tmpDir, partyRel, outRel string) (outputFile, error) {
	srcPath := filepath.Join(pbhDir, filepath.FromSlash(partyRel))
	srcFile, err := os.Open(srcPath)
	if err != nil {
		return outputFile{}, err
	}
	defer srcFile.Close()

	// 1. cpp -I<pbh>/include -traditional-cpp - < src.party
	cppCmd := exec.Command("cpp", "-I", filepath.Join(pbhDir, "include"), "-traditional-cpp", "-")
	cppCmd.Stdin = srcFile
	var cppOut, cppErr bytes.Buffer
	cppCmd.Stdout = &cppOut
	cppCmd.Stderr = &cppErr
	if err := cppCmd.Run(); err != nil {
		return outputFile{}, fmt.Errorf("cpp %s: %w\n%s", partyRel, err, cppErr.String())
	}

	// 2. trainerproc -o out.h -i src.party -
	outH := filepath.Join(tmpDir, filepath.Base(partyRel)+".h")
	tpCmd := exec.Command(tpBin, "-o", outH, "-i", srcPath, "-")
	tpCmd.Stdin = &cppOut
	if out, err := tpCmd.CombinedOutput(); err != nil {
		return outputFile{}, fmt.Errorf("trainerproc %s: %w\n%s", partyRel, err, string(out))
	}

	genH, err := os.ReadFile(outH)
	if err != nil {
		return outputFile{}, err
	}

	// 3. Envolver en array 2D y preprocesar con gcc -E -P
	wrapped := "const struct Trainer gExtractedTrainers[][2048] = {\n" + string(genH) + "\n};\n"
	unit, err := preprocessPBH(pbhDir, wrapped)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess %s: %w", partyRel, err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gExtractedTrainers")
	if err != nil {
		return outputFile{}, err
	}
	staticStrs := extractStaticStrings(unit.Body)

	result := make(map[uint8]map[uint16]trainerJSON)
	for idx, item := range arr.Items {
		if len(item.IndexTokens) == 0 || len(item.Index2Tokens) == 0 {
			return outputFile{}, fmt.Errorf("%s[%d]: expected 2D index [diff][id]", partyRel, idx)
		}
		diff, err := evalConstTokens(item.IndexTokens, unit.Syms)
		if err != nil {
			return outputFile{}, fmt.Errorf("%s[%d] diff: %w", partyRel, idx, err)
		}
		id, err := evalConstTokens(item.Index2Tokens, unit.Syms)
		if err != nil {
			return outputFile{}, fmt.Errorf("%s[%d] id: %w", partyRel, idx, err)
		}
		tr, err := parseTrainerEntry(id, item.Value, unit.Syms, staticStrs)
		if err != nil {
			return outputFile{}, fmt.Errorf("%s[diff=%d,id=%d]: %w", partyRel, diff, id, err)
		}
		dKey := uint8(diff)
		if result[dKey] == nil {
			result[dKey] = make(map[uint16]trainerJSON)
		}
		result[dKey][uint16(id)] = tr
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: outRel, Data: data}, nil
}

func parseTrainerEntry(id int64, node initNode, syms map[string]int64, staticStrs map[string]string) (trainerJSON, error) {
	var tr trainerJSON
	var err error
	if !node.IsBrace {
		return tr, fmt.Errorf("expected brace")
	}
	for _, field := range node.Items {
		path := strings.Join(field.FieldPath, ".")
		switch path {
		case "aiFlags":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.AIFlags = uint64(v)
		case "party":
			tr.Party, err = parseTrainerParty(field.Value, syms, staticStrs)
		case "items":
			if !field.Value.IsBrace || len(field.Value.Items) > 4 {
				return tr, fmt.Errorf("items expected <=4 elements")
			}
			for i, it := range field.Value.Items {
				var v int64
				v, err = evalIntNode(it.Value, syms)
				if err != nil {
					break
				}
				tr.Items[i] = uint16(v)
			}
		case "startingStatus":
			tr.StartingStatus, err = parseStartingStatus(field.Value, syms)
		case "trainerClass":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.TrainerClass = uint8(v)
		case "encounterMusic":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.EncounterMusic = uint8(v)
		case "gender":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.Gender = uint8(v)
		case "trainerPic":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.TrainerPic = uint8(v)
		case "trainerName":
			tr.TrainerName, err = evalStringNode(field.Value, syms, staticStrs)
		case "battleType":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.BattleType = uint8(v)
		case "mugshotColor":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.MugshotColor = uint8(v)
		case "partySize":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.PartySize = uint8(v)
		case "poolSize":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.PoolSize = uint8(v)
		case "poolRuleIndex":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.PoolRuleIndex = uint8(v)
		case "poolPickIndex":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.PoolPickIndex = uint8(v)
		case "poolPruneIndex":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.PoolPruneIndex = uint8(v)
		case "overrideTrainer":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.OverrideTrainer = uint16(v)
		case "trainerBackPic":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			tr.TrainerBackPic = uint8(v)
		default:
			return tr, fmt.Errorf("campo desconocido %q", path)
		}
		if err != nil {
			return tr, fmt.Errorf(".%s: %w", path, err)
		}
	}
	return tr, nil
}

func parseTrainerParty(node initNode, syms map[string]int64, staticStrs map[string]string) ([]trainerMonJSON, error) {
	if !node.IsBrace {
		return nil, fmt.Errorf("party expected brace")
	}
	var out []trainerMonJSON
	for _, elem := range node.Items {
		if !elem.Value.IsBrace {
			continue
		}
		var mon trainerMonJSON
		var err error
		for _, field := range elem.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "nickname":
				mon.Nickname, err = evalStringNode(field.Value, syms, staticStrs)
			case "ev":
				if !field.Value.IsBrace || len(field.Value.Items) != 6 {
					return nil, fmt.Errorf("ev expected 6 elements")
				}
				for i, sub := range field.Value.Items {
					var v int64
					v, err = evalIntNode(sub.Value, syms)
					if err != nil {
						break
					}
					mon.EV[i] = uint8(v)
				}
			case "iv":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.IV = uint32(v)
			case "moves":
				if !field.Value.IsBrace || len(field.Value.Items) > 4 {
					return nil, fmt.Errorf("moves expected <=4 elements")
				}
				for i, sub := range field.Value.Items {
					var v int64
					v, err = evalIntNode(sub.Value, syms)
					if err != nil {
						break
					}
					mon.Moves[i] = uint16(v)
				}
			case "species":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Species = uint16(v)
			case "heldItem":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.HeldItem = uint16(v)
			case "ability":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Ability = uint16(v)
			case "lvl":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Level = uint8(v)
			case "ball":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Ball = uint8(v)
			case "friendship":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Friendship = uint8(v)
			case "nature":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Nature = uint8(v)
			case "gender":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Gender = uint8(v)
			case "isShiny":
				mon.IsShiny, err = evalBoolNode(field.Value, syms)
			case "teraType":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.TeraType = uint8(v)
			case "gigantamaxFactor":
				mon.GigantamaxFactor, err = evalBoolNode(field.Value, syms)
			case "shouldUseDynamax":
				mon.ShouldUseDynamax, err = evalBoolNode(field.Value, syms)
			case "dynamaxLevel":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.DynamaxLevel = uint8(v)
			case "tags":
				var v int64
				v, err = evalIntNode(field.Value, syms)
				mon.Tags = uint32(v)
			default:
				return nil, fmt.Errorf("TrainerMon campo desconocido %q", path)
			}
			if err != nil {
				return nil, fmt.Errorf("TrainerMon.%s: %w", path, err)
			}
		}
		out = append(out, mon)
	}
	return out, nil
}

func parseStartingStatus(node initNode, syms map[string]int64) (startingStatusesJSON, error) {
	var s startingStatusesJSON
	if !node.IsBrace {
		return s, fmt.Errorf("startingStatus expected brace")
	}
	for _, f := range node.Items {
		path := strings.Join(f.FieldPath, ".")
		b, err := evalBoolNode(f.Value, syms)
		if err != nil {
			return s, err
		}
		switch path {
		case "electricTerrain":
			s.ElectricTerrain = b
		case "electricTerrainTemporary":
			s.ElectricTerrainTemporary = b
		case "mistyTerrain":
			s.MistyTerrain = b
		case "mistyTerrainTemporary":
			s.MistyTerrainTemporary = b
		case "grassyTerrain":
			s.GrassyTerrain = b
		case "grassyTerrainTemporary":
			s.GrassyTerrainTemporary = b
		case "psychicTerrain":
			s.PsychicTerrain = b
		case "psychicTerrainTemporary":
			s.PsychicTerrainTemporary = b
		case "trickRoom":
			s.TrickRoom = b
		case "trickRoomTemporary":
			s.TrickRoomTemporary = b
		case "magicRoom":
			s.MagicRoom = b
		case "magicRoomTemporary":
			s.MagicRoomTemporary = b
		case "wonderRoom":
			s.WonderRoom = b
		case "wonderRoomTemporary":
			s.WonderRoomTemporary = b
		case "tailwindPlayer":
			s.TailwindPlayer = b
		case "tailwindPlayerTemporary":
			s.TailwindPlayerTemporary = b
		case "tailwindOpponent":
			s.TailwindOpponent = b
		case "tailwindOpponentTemporary":
			s.TailwindOpponentTemporary = b
		case "rainbowPlayer":
			s.RainbowPlayer = b
		case "rainbowPlayerTemporary":
			s.RainbowPlayerTemporary = b
		case "rainbowOpponent":
			s.RainbowOpponent = b
		case "rainbowOpponentTemporary":
			s.RainbowOpponentTemporary = b
		case "seaOfFirePlayer":
			s.SeaOfFirePlayer = b
		case "seaOfFirePlayerTemporary":
			s.SeaOfFirePlayerTemporary = b
		case "seaOfFireOpponent":
			s.SeaOfFireOpponent = b
		case "seaOfFireOpponentTemporary":
			s.SeaOfFireOpponentTemporary = b
		case "swampPlayer":
			s.SwampPlayer = b
		case "swampPlayerTemporary":
			s.SwampPlayerTemporary = b
		case "swampOpponent":
			s.SwampOpponent = b
		case "swampOpponentTemporary":
			s.SwampOpponentTemporary = b
		case "spikesPlayerL1":
			s.SpikesPlayerL1 = b
		case "spikesPlayerL2":
			s.SpikesPlayerL2 = b
		case "spikesPlayerL3":
			s.SpikesPlayerL3 = b
		case "spikesOpponentL1":
			s.SpikesOpponentL1 = b
		case "spikesOpponentL2":
			s.SpikesOpponentL2 = b
		case "spikesOpponentL3":
			s.SpikesOpponentL3 = b
		case "toxicSpikesPlayerL1":
			s.ToxicSpikesPlayerL1 = b
		case "toxicSpikesPlayerL2":
			s.ToxicSpikesPlayerL2 = b
		case "toxicSpikesOpponentL1":
			s.ToxicSpikesOpponentL1 = b
		case "toxicSpikesOpponentL2":
			s.ToxicSpikesOpponentL2 = b
		case "stickyWebPlayer":
			s.StickyWebPlayer = b
		case "stickyWebOpponent":
			s.StickyWebOpponent = b
		case "stealthRockPlayer":
			s.StealthRockPlayer = b
		case "stealthRockOpponent":
			s.StealthRockOpponent = b
		case "sharpSteelPlayer":
			s.SharpSteelPlayer = b
		case "sharpSteelOpponent":
			s.SharpSteelOpponent = b
		default:
			return s, fmt.Errorf("unknown startingStatus field %q", path)
		}
	}
	return s, nil
}
