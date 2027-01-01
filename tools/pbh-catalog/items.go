// Extractor del dominio items (items por bolsillo, berries, hold_effects, apricorn_trees)
// (PBH: src/data/items.h, src/berry.c, src/data/hold_effects.h, src/data/apricorns.h).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type itemInfoJSON struct {
	Price           uint32 `json:"price,omitempty"`
	SecondaryID     uint16 `json:"secondary_id,omitempty"`
	FieldUseFunc    string `json:"field_use_func,omitempty"`
	Description     string `json:"description,omitempty"`
	Effect          string `json:"effect,omitempty"`
	Name            string `json:"name"`
	PluralName      string `json:"plural_name,omitempty"`
	HoldEffect      uint8  `json:"hold_effect,omitempty"`
	HoldEffectParam uint8  `json:"hold_effect_param,omitempty"`
	Importance      uint8  `json:"importance,omitempty"`
	NotConsumed     bool   `json:"not_consumed,omitempty"`
	Pocket          uint8  `json:"pocket,omitempty"`
	SortType        uint8  `json:"sort_type,omitempty"`
	Type            uint8  `json:"type,omitempty"`
	BattleUsage     uint8  `json:"battle_usage,omitempty"`
	FlingPower      uint8  `json:"fling_power,omitempty"`
}

type holdEffectInfoJSON struct {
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

type berryInfoJSON struct {
	Name           string `json:"name"`
	Firmness       uint8  `json:"firmness,omitempty"`
	Color          uint8  `json:"color,omitempty"`
	Size           uint16 `json:"size,omitempty"`
	WeedsBonus     uint8  `json:"weeds_bonus,omitempty"`
	PestsBonus     uint8  `json:"pests_bonus,omitempty"`
	MaxYield       uint8  `json:"max_yield,omitempty"`
	MinYield       uint8  `json:"min_yield,omitempty"`
	WaterBonus     uint8  `json:"water_bonus,omitempty"`
	Description1   string `json:"description_1,omitempty"`
	Description2   string `json:"description_2,omitempty"`
	GrowthDuration uint8  `json:"growth_duration,omitempty"`
	Spicy          uint8  `json:"spicy,omitempty"`
	Dry            uint8  `json:"dry,omitempty"`
	Sweet          uint8  `json:"sweet,omitempty"`
	Bitter         uint8  `json:"bitter,omitempty"`
	Sour           uint8  `json:"sour,omitempty"`
	Smoothness     uint8  `json:"smoothness,omitempty"`
	DrainRate      uint8  `json:"drain_rate,omitempty"`
}

type apricornTreeJSON struct {
	Minimum      uint8 `json:"minimum"`
	Maximum      uint8 `json:"maximum"`
	ApricornType uint8 `json:"apricorn_type"`
}

func extractItems(pbhDir string) ([]outputFile, error) {
	var outputs []outputFile

	itemFiles, err := extractItemsInfo(pbhDir)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, itemFiles...)

	berriesOut, err := extractBerries(pbhDir)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, berriesOut)

	heOut, err := extractHoldEffects(pbhDir)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, heOut)

	aprOut, err := extractApricornTrees(pbhDir)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, aprOut)

	ieOut, err := extractItemEffects(pbhDir)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, ieOut)

	return outputs, nil
}

func extractItemsInfo(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/items.h"`)
	if err != nil {
		return nil, fmt.Errorf("preprocess items.h: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gItemsInfo")
	if err != nil {
		return nil, err
	}
	staticStrs := extractStaticStrings(unit.Body)

	pocketNames := map[uint8]string{
		0: "items/pocket_items.json",
		1: "items/pocket_pokeballs.json",
		2: "items/pocket_tm_hm.json",
		3: "items/pocket_berries.json",
		4: "items/pocket_key_items.json",
	}
	buckets := make(map[string]map[uint16]itemInfoJSON)
	for _, fn := range pocketNames {
		buckets[fn] = make(map[uint16]itemInfoJSON)
	}
	buckets["items/pocket_other.json"] = make(map[uint16]itemInfoJSON)

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("gItemsInfo[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return nil, fmt.Errorf("gItemsInfo[%d] expected brace", id)
		}
		var info itemInfoJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "price":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.Price = uint32(v)
			case "secondaryId":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.SecondaryID = uint16(v)
			case "fieldUseFunc":
				sym := evalIdentNode(field.Value)
				if sym != "" && sym != "NULL" {
					info.FieldUseFunc = sym
				}
			case "description":
				info.Description, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "effect":
				sym := evalIdentNode(field.Value)
				if sym != "" && sym != "NULL" {
					info.Effect = sym
				}
			case "name":
				info.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "pluralName":
				info.PluralName, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "holdEffect":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.HoldEffect = uint8(v)
			case "holdEffectParam":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.HoldEffectParam = uint8(v)
			case "importance":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.Importance = uint8(v)
			case "notConsumed":
				info.NotConsumed, err = evalBoolNode(field.Value, unit.Syms)
			case "pocket":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.Pocket = uint8(v)
			case "sortType":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.SortType = uint8(v)
			case "type":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.Type = uint8(v)
			case "battleUsage":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.BattleUsage = uint8(v)
			case "flingPower":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.FlingPower = uint8(v)
			case "iconPic", "iconPalette":
				// Gráficos exclusivos del cliente (ver model/items.go ItemInfo)
				continue
			default:
				return nil, fmt.Errorf("gItemsInfo[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return nil, fmt.Errorf("gItemsInfo[%d].%s: %w", id, path, err)
			}
		}

		dest, ok := pocketNames[info.Pocket]
		if !ok {
			dest = "items/pocket_other.json"
		}
		buckets[dest][uint16(id)] = info
	}

	var outputs []outputFile
	for _, fn := range []string{
		"items/pocket_items.json",
		"items/pocket_pokeballs.json",
		"items/pocket_tm_hm.json",
		"items/pocket_berries.json",
		"items/pocket_key_items.json",
		"items/pocket_other.json",
	} {
		if len(buckets[fn]) == 0 {
			continue
		}
		data, err := marshalDeterministic(buckets[fn])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, outputFile{RelPath: fn, Data: data})
	}
	return outputs, nil
}

func extractBerries(pbhDir string) (outputFile, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "berry.c"))
	if err != nil {
		return outputFile{}, err
	}
	src := string(raw)
	start := strings.Index(src, "#define GROWTH_DURATION")
	if start < 0 {
		start = strings.Index(src, "const struct Berry gBerries")
	}
	if start < 0 {
		return outputFile{}, fmt.Errorf("gBerries not found in src/berry.c")
	}
	declStart := strings.Index(src[start:], "const struct Berry gBerries")
	if declStart < 0 {
		return outputFile{}, fmt.Errorf("gBerries declaration not found")
	}
	macroHeader := src[start : start+declStart]
	decl, err := extractBalancedDecl(src[start+declStart:])
	if err != nil {
		return outputFile{}, fmt.Errorf("gBerries slice: %w", err)
	}

	unit, err := preprocessPBH(pbhDir, macroHeader+"\n"+decl)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess gBerries: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gBerries")
	if err != nil {
		return outputFile{}, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint8]berryInfoJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gBerries[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return outputFile{}, fmt.Errorf("gBerries[%d] expected brace", id)
		}
		var b berryInfoJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "name":
				b.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "firmness":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Firmness = uint8(v)
			case "color":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Color = uint8(v)
			case "size":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Size = uint16(v)
			case "weedsBonus":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.WeedsBonus = uint8(v)
			case "pestsBonus":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.PestsBonus = uint8(v)
			case "maxYield":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.MaxYield = uint8(v)
			case "minYield":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.MinYield = uint8(v)
			case "waterBonus":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.WaterBonus = uint8(v)
			case "description1":
				b.Description1, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "description2":
				b.Description2, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "growthDuration":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.GrowthDuration = uint8(v)
			case "spicy":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Spicy = uint8(v)
			case "dry":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Dry = uint8(v)
			case "sweet":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Sweet = uint8(v)
			case "bitter":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Bitter = uint8(v)
			case "sour":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Sour = uint8(v)
			case "smoothness":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.Smoothness = uint8(v)
			case "drainRate":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				b.DrainRate = uint8(v)
			default:
				return outputFile{}, fmt.Errorf("gBerries[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, fmt.Errorf("gBerries[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = b
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "items/berries.json", Data: data}, nil
}

func extractHoldEffects(pbhDir string) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/hold_effects.h"`)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess hold_effects.h: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gHoldEffectsInfo")
	if err != nil {
		return outputFile{}, err
	}
	result := make(map[uint8]holdEffectInfoJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gHoldEffectsInfo[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return outputFile{}, fmt.Errorf("gHoldEffectsInfo[%d] expected brace", id)
		}
		var he holdEffectInfoJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "onSwitchIn":
				he.OnSwitchIn, err = evalBoolNode(field.Value, unit.Syms)
			case "mirrorHerb":
				he.MirrorHerb, err = evalBoolNode(field.Value, unit.Syms)
			case "whiteHerb":
				he.WhiteHerb, err = evalBoolNode(field.Value, unit.Syms)
			case "whiteHerbEndTurn":
				he.WhiteHerbEndTurn, err = evalBoolNode(field.Value, unit.Syms)
			case "onStatusChange":
				he.OnStatusChange, err = evalBoolNode(field.Value, unit.Syms)
			case "onHpThreshold":
				he.OnHPThreshold, err = evalBoolNode(field.Value, unit.Syms)
			case "keeMarangaBerry":
				he.KeeMarangaBerry, err = evalBoolNode(field.Value, unit.Syms)
			case "mentalHerb":
				he.MentalHerb, err = evalBoolNode(field.Value, unit.Syms)
			case "onTargetAfterHit":
				he.OnTargetAfterHit, err = evalBoolNode(field.Value, unit.Syms)
			case "onAttackerAfterHit":
				he.OnAttackerAfterHit, err = evalBoolNode(field.Value, unit.Syms)
			case "lifeOrbShellBell":
				he.LifeOrbShellBell, err = evalBoolNode(field.Value, unit.Syms)
			case "leftovers":
				he.Leftovers, err = evalBoolNode(field.Value, unit.Syms)
			case "orbs":
				he.Orbs, err = evalBoolNode(field.Value, unit.Syms)
			case "onEffect":
				he.OnEffect, err = evalBoolNode(field.Value, unit.Syms)
			case "onFling":
				he.OnFling, err = evalBoolNode(field.Value, unit.Syms)
			case "boosterEnergy":
				he.BoosterEnergy, err = evalBoolNode(field.Value, unit.Syms)
			default:
				return outputFile{}, fmt.Errorf("gHoldEffectsInfo[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, fmt.Errorf("gHoldEffectsInfo[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = he
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "items/hold_effects.json", Data: data}, nil
}

func extractApricornTrees(pbhDir string) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/apricorns.h"`)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess apricorns.h: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gApricornTrees")
	if err != nil {
		return outputFile{}, err
	}
	result := make(map[uint16]apricornTreeJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gApricornTrees[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			continue
		}
		var tree apricornTreeJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			v, err := evalIntNode(field.Value, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gApricornTrees[%d].%s: %w", id, path, err)
			}
			switch path {
			case "minimum":
				tree.Minimum = uint8(v)
			case "maximum":
				tree.Maximum = uint8(v)
			case "apricornType":
				tree.ApricornType = uint8(v)
			default:
				return outputFile{}, fmt.Errorf("gApricornTrees[%d]: campo desconocido %q", id, path)
			}
		}
		result[uint16(id)] = tree
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "items/apricorn_trees.json", Data: data}, nil
}

// extractItemEffects extrae todos los vectores de bytes `const u8 gItemEffect_*[N] = { ... };`
// desde PBH src/data/pokemon/item_effects.h hacia data/items/item_effects.json.
func extractItemEffects(pbhDir string) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/pokemon/item_effects.h"`)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess item_effects.h: %w", err)
	}
	toks := tokenizeC(unit.Body)
	result := make(map[string][]uint16)

	for i := 0; i+4 < len(toks); i++ {
		if toks[i].kind == tokIdent && toks[i].val == "u8" &&
			toks[i+1].kind == tokIdent && strings.HasPrefix(toks[i+1].val, "gItemEffect_") &&
			toks[i+2].val == "[" {
			name := toks[i+1].val
			j := i + 3
			dimStart := j
			depth := 1
			for j < len(toks) && depth > 0 {
				if toks[j].val == "[" {
					depth++
				} else if toks[j].val == "]" {
					depth--
				}
				if depth > 0 {
					j++
				}
			}
			dimToks := toks[dimStart:j]
			if j < len(toks) && toks[j].val == "]" {
				j++
			}
			if j >= len(toks) || toks[j].val != "=" {
				continue
			}
			j++
			node, nextPos, err := parseInitNode(toks, j)
			if err != nil {
				return outputFile{}, fmt.Errorf("item_effects %s: %w", name, err)
			}
			if !node.IsBrace {
				i = nextPos - 1
				continue
			}

			size := int64(0)
			if len(dimToks) > 0 {
				size, err = evalConstTokens(dimToks, unit.Syms)
				if err != nil {
					return outputFile{}, fmt.Errorf("item_effects %s dim: %w", name, err)
				}
			}
			vals := make(map[int]uint16)
			maxIdx := int(size) - 1
			curIdx := 0
			for _, elem := range node.Items {
				idx := curIdx
				if len(elem.IndexTokens) > 0 {
					v, err := evalConstTokens(elem.IndexTokens, unit.Syms)
					if err != nil {
						return outputFile{}, fmt.Errorf("item_effects %s index: %w", name, err)
					}
					idx = int(v)
				}
				val, err := evalIntNode(elem.Value, unit.Syms)
				if err != nil {
					return outputFile{}, fmt.Errorf("item_effects %s[%d]: %w", name, idx, err)
				}
				vals[idx] = uint16(uint8(val))
				if idx > maxIdx {
					maxIdx = idx
				}
				curIdx = idx + 1
			}
			arr := make([]uint16, maxIdx+1)
			for idx, v := range vals {
				if idx >= 0 && idx < len(arr) {
					arr[idx] = v
				}
			}
			result[name] = arr
			i = nextPos - 1
		}
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "items/item_effects.json", Data: data}, nil
}
