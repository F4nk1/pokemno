// Extractor del dominio natures (PBH: src/pokemon.c gNaturesInfo -> data/natures/natures.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type natureInfoJSON struct {
	Name                    string   `json:"name"`
	StatUp                  uint8    `json:"stat_up"`
	StatDown                uint8    `json:"stat_down"`
	BattlePalacePercents    [4]uint8 `json:"battle_palace_percents,omitempty"`
	BattlePalaceFlavorText  uint8    `json:"battle_palace_flavor_text,omitempty"`
	BattlePalaceSmokescreen uint8    `json:"battle_palace_smokescreen,omitempty"`
	NatureGirlMessage       string   `json:"nature_girl_message,omitempty"`
}

func extractNatures(pbhDir string) ([]outputFile, error) {
	// Extraer únicamente el bloque `const struct NatureInfo gNaturesInfo[NUM_NATURES] = { ... };`
	// desde src/pokemon.c para preprocesarlo limpiamente sin arrastrar todo pokemon.c.
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "pokemon.c"))
	if err != nil {
		return nil, err
	}
	src := string(raw)
	start := strings.Index(src, "const struct NatureInfo gNaturesInfo")
	if start < 0 {
		return nil, fmt.Errorf("gNaturesInfo not found in src/pokemon.c")
	}
	snippet, err := extractBalancedDecl(src[start:])
	if err != nil {
		return nil, fmt.Errorf("gNaturesInfo slice: %w", err)
	}

	unit, err := preprocessPBH(pbhDir, snippet)
	if err != nil {
		return nil, err
	}
	arr, err := parseArrayInitializer(unit.Body, "gNaturesInfo")
	if err != nil {
		return nil, err
	}
	staticStrs := extractStaticStrings(unit.Body)
	result := make(map[uint8]natureInfoJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("gNaturesInfo[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return nil, fmt.Errorf("gNaturesInfo[%d] expected brace initializer", id)
		}
		var info natureInfoJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "name":
				info.Name, err = evalStringNode(field.Value, unit.Syms, staticStrs)
			case "statUp":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.StatUp = uint8(v)
			case "statDown":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.StatDown = uint8(v)
			case "battlePalacePercents":
				if !field.Value.IsBrace || len(field.Value.Items) != 4 {
					return nil, fmt.Errorf("gNaturesInfo[%d].battlePalacePercents: expected 4 elements", id)
				}
				for j, sub := range field.Value.Items {
					var v int64
					v, err = evalIntNode(sub.Value, unit.Syms)
					if err != nil {
						break
					}
					info.BattlePalacePercents[j] = uint8(v)
				}
			case "battlePalaceFlavorText":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.BattlePalaceFlavorText = uint8(v)
			case "battlePalaceSmokescreen":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				info.BattlePalaceSmokescreen = uint8(v)
			case "natureGirlMessage":
				info.NatureGirlMessage = evalIdentNode(field.Value)
			case "backAnim", "pokeBlockAnim":
				// Animaciones gráficas del cliente (ver model/species.go NatureInfo)
				continue
			default:
				return nil, fmt.Errorf("gNaturesInfo[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return nil, fmt.Errorf("gNaturesInfo[%d].%s: %w", id, path, err)
			}
		}
		result[uint8(id)] = info
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return nil, err
	}
	return []outputFile{{RelPath: "natures/natures.json", Data: data}}, nil
}

// extractBalancedDecl extrae una declaración C completa desde el inicio hasta el ';' tras cerrar '{...}'.
func extractBalancedDecl(s string) (string, error) {
	depth := 0
	sawBrace := false
	inStr := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		if c == '{' {
			depth++
			sawBrace = true
		} else if c == '}' {
			depth--
		} else if c == ';' && sawBrace && depth == 0 {
			return s[:i+1], nil
		}
	}
	return "", fmt.Errorf("unterminated declaration")
}
