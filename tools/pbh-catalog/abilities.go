// Extractor del dominio abilities (PBH: src/data/abilities.h -> data/abilities/abilities.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"strings"
)

type abilityInfoJSON struct {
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

func extractAbilities(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/abilities.h"`)
	if err != nil {
		return nil, err
	}
	arr, err := parseArrayInitializer(unit.Body, "gAbilitiesInfo")
	if err != nil {
		return nil, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint16]abilityInfoJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("gAbilitiesInfo[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return nil, fmt.Errorf("gAbilitiesInfo[%d] expected brace initializer", id)
		}
		var info abilityInfoJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "name":
				info.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "description":
				info.Description, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "aiRating":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.AIRating = int8(v)
			case "cantBeCopied":
				info.CantBeCopied, err = evalBoolNode(field.Value, unit.Syms)
			case "cantBeSwapped":
				info.CantBeSwapped, err = evalBoolNode(field.Value, unit.Syms)
			case "cantBeTraced":
				info.CantBeTraced, err = evalBoolNode(field.Value, unit.Syms)
			case "cantBeSuppressed":
				info.CantBeSuppressed, err = evalBoolNode(field.Value, unit.Syms)
			case "cantBeOverwritten":
				info.CantBeOverwritten, err = evalBoolNode(field.Value, unit.Syms)
			case "breakable":
				info.Breakable, err = evalBoolNode(field.Value, unit.Syms)
			case "failsOnImposter":
				info.FailsOnImposter, err = evalBoolNode(field.Value, unit.Syms)
			default:
				return nil, fmt.Errorf("gAbilitiesInfo[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return nil, fmt.Errorf("gAbilitiesInfo[%d].%s: %w", id, path, err)
			}
		}
		result[uint16(id)] = info
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "abilities/abilities.json", Data: data}}, nil
}
