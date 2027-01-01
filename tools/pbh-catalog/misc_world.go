// Extractores de battle_environments y decorations
// (PBH: src/data/battle_environment.h -> data/battle_environments/battle_environments.json,
//       src/data/decoration/{description,header}.h -> data/decorations/decorations.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"strings"
)

type battleEnvironmentJSON struct {
	Name              string `json:"name"`
	NaturePower       uint16 `json:"nature_power"`
	SecretPowerEffect uint16 `json:"secret_power_effect"`
	CamouflageType    uint8  `json:"camouflage_type"`
}

type decorationJSON struct {
	ID          uint8  `json:"id"`
	Name        string `json:"name"`
	Permission  uint8  `json:"permission"`
	Shape       uint8  `json:"shape"`
	Category    uint8  `json:"category"`
	Price       uint16 `json:"price,omitempty"`
	Description string `json:"description,omitempty"`
}

func extractBattleEnvironments(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/battle_environment.h"`)
	if err != nil {
		return nil, fmt.Errorf("preprocess battle_environment.h: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gBattleEnvironmentInfo")
	if err != nil {
		return nil, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint8]battleEnvironmentJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("gBattleEnvironmentInfo[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return nil, fmt.Errorf("gBattleEnvironmentInfo[%d] expected brace", id)
		}
		var env battleEnvironmentJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "name":
				env.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "naturePower":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				env.NaturePower = uint16(v)
			case "secretPowerEffect":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				env.SecretPowerEffect = uint16(v)
			case "camouflageType":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				env.CamouflageType = uint8(v)
			case "secretPowerAnimation", "camouflageBlend", "entry", "background", "palette", "battleIntroSlide":
				// Campos visuales del cliente (ver model/world_data.go BattleEnvironmentInfo)
				continue
			default:
				return nil, fmt.Errorf("gBattleEnvironmentInfo[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return nil, fmt.Errorf("gBattleEnvironmentInfo[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = env
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "battle_environments/battle_environments.json", Data: data}}, nil
}

func extractDecorations(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `
#include "src/data/decoration/description.h"
#include "src/data/decoration/header.h"
`)
	if err != nil {
		return nil, fmt.Errorf("preprocess decoration headers: %w", err)
	}
	arr, err := parseArrayInitializer(unit.Body, "gDecorations")
	if err != nil {
		return nil, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint8]decorationJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("gDecorations[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return nil, fmt.Errorf("gDecorations[%d] expected brace", id)
		}
		var dec decorationJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "id":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				dec.ID = uint8(v)
			case "name":
				dec.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "permission":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				dec.Permission = uint8(v)
			case "shape":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				dec.Shape = uint8(v)
			case "category":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				dec.Category = uint8(v)
			case "price":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				dec.Price = uint16(v)
			case "description":
				dec.Description, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "tiles":
				// Gráficos exclusivos del cliente (ver model/world_data.go Decoration)
				continue
			default:
				return nil, fmt.Errorf("gDecorations[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return nil, fmt.Errorf("gDecorations[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = dec
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "decorations/decorations.json", Data: data}}, nil
}
