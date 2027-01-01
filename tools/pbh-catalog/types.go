// Extractor del dominio types (PBH: src/data/types_info.h -> data/types/types.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"strings"
)

type typeInfoJSON struct {
	Name              string `json:"name"`
	Generic           string `json:"generic,omitempty"`
	ZMove             uint16 `json:"z_move,omitempty"`
	MaxMove           uint16 `json:"max_move,omitempty"`
	DamageCategory    uint8  `json:"damage_category,omitempty"`
	IsSpecialCaseType bool   `json:"is_special_case_type,omitempty"`
	IsHiddenPowerType bool   `json:"is_hidden_power_type,omitempty"`
}

func extractTypes(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/types_info.h"`)
	if err != nil {
		return nil, err
	}
	arr, err := parseArrayInitializer(unit.Body, "gTypesInfo")
	if err != nil {
		return nil, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint8]typeInfoJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("gTypesInfo[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return nil, fmt.Errorf("gTypesInfo[%d] expected brace initializer", id)
		}
		var info typeInfoJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "name":
				info.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "generic":
				info.Generic, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "zMove":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.ZMove = uint16(v)
			case "maxMove":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.MaxMove = uint16(v)
			case "damageCategory":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.DamageCategory = uint8(v)
			case "isSpecialCaseType":
				info.IsSpecialCaseType, err = evalBoolNode(field.Value, unit.Syms)
			case "isHiddenPowerType":
				info.IsHiddenPowerType, err = evalBoolNode(field.Value, unit.Syms)
			case "palette", "teraTypeRGBValue", "paletteTMHM", "useSecondTypeIconPalette":
				// Campos gráficos exclusivos de GBA / cliente (ver model/trainers.go TypeInfo)
				continue
			default:
				return nil, fmt.Errorf("gTypesInfo[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return nil, fmt.Errorf("gTypesInfo[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = info
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "types/types.json", Data: data}}, nil
}
