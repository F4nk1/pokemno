// Extractor de textos UTF-8 en español hacia data/i18n/es/*.json
// (PBH: src/strings.c, src/battle_message.c, src/data/contest_text_tables.h,
//       src/data/text/{ribbon_descriptions,gift_ribbon_descriptions,match_call_messages}.h,
//       data/text/*.inc ámbito Emerald excluyendo *_frlg.inc).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func extractI18nES(pbhDir string) ([]outputFile, error) {
	var outputs []outputFile

	// 1. UI general (src/strings.c + src/data/speaker_names.h)
	uiMap, err := extractCStringFile(pbhDir, "src/strings.c", `
#define GUARD_GLOBAL_H
#define GUARD_STRINGS_H
#define GUARD_BATTLE_PYRAMID_BAG_H
#define GUARD_ITEM_MENU_H
#define ALIGNED(n)
#define POKEMON_NAME_LENGTH 12
`)
	if err != nil {
		return nil, fmt.Errorf("i18n ui.json: %w", err)
	}
	if spNames, err := extractSpeakerNames(pbhDir); err != nil {
		return nil, fmt.Errorf("i18n speaker_names.h: %w", err)
	} else {
		for k, v := range spNames {
			uiMap[k] = v
		}
	}
	if data, err := marshalDeterministic(uiMap); err != nil {
		return nil, err
	} else {
		outputs = append(outputs, outputFile{RelPath: "i18n/es/ui.json", Data: data})
	}

	// 2. Mensajes de combate (src/battle_message.c — únicamente declaraciones de cadenas)
	battleMap, err := extractBattleStrings(pbhDir)
	if err != nil {
		return nil, fmt.Errorf("i18n battle.json: %w", err)
	}
	if data, err := marshalDeterministic(battleMap); err != nil {
		return nil, err
	} else {
		outputs = append(outputs, outputFile{RelPath: "i18n/es/battle.json", Data: data})
	}

	// 3. Textos de concursos (src/data/contest_text_tables.h)
	contestMap, err := extractContestTexts(pbhDir)
	if err != nil {
		return nil, fmt.Errorf("i18n contest.json: %w", err)
	}
	if data, err := marshalDeterministic(contestMap); err != nil {
		return nil, err
	} else {
		outputs = append(outputs, outputFile{RelPath: "i18n/es/contest.json", Data: data})
	}

	// 4. Cintas y Match Call (src/data/text/*.h)
	rmcMap := make(map[string]string)
	for _, rel := range []string{
		"src/data/text/ribbon_descriptions.h",
		"src/data/text/gift_ribbon_descriptions.h",
		"src/data/text/match_call_messages.h",
	} {
		part, err := extractCStringFile(pbhDir, rel, "")
		if err != nil {
			return nil, fmt.Errorf("i18n %s: %w", rel, err)
		}
		for k, v := range part {
			rmcMap[k] = v
		}
	}
	if data, err := marshalDeterministic(rmcMap); err != nil {
		return nil, err
	} else {
		outputs = append(outputs, outputFile{RelPath: "i18n/es/ribbons_match_call.json", Data: data})
	}

	// 5. Textos de overworld Emerald (data/text/*.inc excluyendo *_frlg.inc)
	owMap, err := extractIncTexts(pbhDir)
	if err != nil {
		return nil, fmt.Errorf("i18n overworld_text.json: %w", err)
	}
	if data, err := marshalDeterministic(owMap); err != nil {
		return nil, err
	} else {
		outputs = append(outputs, outputFile{RelPath: "i18n/es/overworld_text.json", Data: data})
	}

	return outputs, nil
}

// extractCStringFile preprocesa un archivo C/H de PBH y extrae todas las declaraciones
// `const u8 <name>[...] = "..." ... ;` (soportando dimensiones con expresiones dentro de `[...]`).
func extractCStringFile(pbhDir, relPath, extraDefines string) (map[string]string, error) {
	body := extraDefines + "\n#include \"" + relPath + "\"\n"
	unit, err := preprocessPBHNoBodyEnums(pbhDir, body)
	if err != nil {
		return nil, err
	}
	return extractAllCStrings(unit.Body), nil
}

// extractBattleStrings extrae TODAS las cadenas de src/battle_message.c:
// tanto las declaraciones `const u8 ...[...] = _(...)` como las 673 entradas de
// `gBattleStringsTable[STRINGID_*]` (conservando su clave simbólica `STRINGID_*`).
func extractBattleStrings(pbhDir string) (map[string]string, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "battle_message.c"))
	if err != nil {
		return nil, err
	}
	var sb strings.Builder
	sb.WriteString("#define ALIGNED(n)\n")
	sb.WriteString("#define POKEMON_NAME_LENGTH 12\n")
	for _, line := range strings.Split(string(raw), "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "#include") {
			continue
		}
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	unit, err := preprocessPBHNoBodyEnums(pbhDir, sb.String())
	if err != nil {
		return nil, err
	}
	out := extractAllCStrings(unit.Body)

	// Extraer todas las entradas de gBattleStringsTable[STRINGID_*]
	arr, err := parseArrayInitializer(unit.Body, "gBattleStringsTable")
	if err != nil {
		return nil, fmt.Errorf("gBattleStringsTable: %w", err)
	}
	for idx, item := range arr.Items {
		var key string
		if len(item.IndexTokens) == 1 && item.IndexTokens[0].kind == tokIdent {
			key = item.IndexTokens[0].val
		} else if len(item.IndexTokens) > 0 {
			if v, err := evalConstTokens(item.IndexTokens, unit.Syms); err == nil {
				key = fmt.Sprintf("STRINGID_%d", v)
			}
		} else {
			key = fmt.Sprintf("STRINGID_%d", idx)
		}
		if key == "" {
			continue
		}
		val, err := evalStringNode(item.Value, unit.Syms, out)
		if err != nil {
			return nil, fmt.Errorf("gBattleStringsTable[%s]: %w", key, err)
		}
		out[key] = val
	}
	return out, nil
}

// extractSpeakerNames extrae las entradas de src/data/speaker_names.h (gSpeakerNamesTable).
func extractSpeakerNames(pbhDir string) (map[string]string, error) {
	unit, err := preprocessPBHNoBodyEnums(pbhDir, `
#include "constants/speaker_names.h"
#include "src/data/speaker_names.h"
`)
	if err != nil {
		return nil, err
	}
	arr, err := parseArrayInitializer(unit.Body, "gSpeakerNamesTable")
	if err != nil {
		return nil, err
	}
	res := make(map[string]string, len(arr.Items))
	for idx, item := range arr.Items {
		key := fmt.Sprintf("SP_NAME_%d", idx)
		if len(item.IndexTokens) == 1 && item.IndexTokens[0].kind == tokIdent {
			key = item.IndexTokens[0].val
		}
		val, err := evalStringNode(item.Value, unit.Syms, res)
		if err != nil {
			return nil, fmt.Errorf("gSpeakerNamesTable[%s]: %w", key, err)
		}
		res[key] = val
	}
	return res, nil
}

func extractContestTexts(pbhDir string) (map[string]string, error) {
	body := `
#define GUARD_GLOBAL_H
#include "src/data/contest_text_tables.h"
`
	unit, err := preprocessPBH(pbhDir, body)
	if err != nil {
		return nil, err
	}
	out := extractAllCStrings(unit.Body)

	// Extraer también las entradas literales de sAppealResultTexts[] con clave "CONTEST_STRING_<id>"
	if arr, err := parseArrayInitializer(unit.Body, "sAppealResultTexts"); err == nil {
		for idx, item := range arr.Items {
			id := int64(idx)
			if len(item.IndexTokens) > 0 {
				if v, err := evalConstTokens(item.IndexTokens, unit.Syms); err == nil {
					id = v
				}
			}
			// Solo guardar si es literal compuesto (las referencias a gText_* ya viven en ui.json)
			toks := stripCasts(item.Value.Tokens)
			hasStr := false
			for _, t := range toks {
				if t.kind == tokString {
					hasStr = true
					break
				}
			}
			if !hasStr {
				continue
			}
			if s, err := evalStringNode(item.Value, unit.Syms, out); err == nil {
				out[fmt.Sprintf("CONTEST_APPEAL_RESULT_%d", id)] = s
			}
		}
	}
	return out, nil
}

// extractAllCStrings escanea `u8 <name>[...] = "..." ... ;` en código C preprocesado.
func extractAllCStrings(src string) map[string]string {
	toks := tokenizeC(src)
	res := make(map[string]string)
	for i := 0; i+4 < len(toks); i++ {
		if toks[i].kind == tokIdent && toks[i].val == "u8" &&
			toks[i+1].kind == tokIdent &&
			toks[i+2].val == "[" {
			name := toks[i+1].val
			j := i + 3
			depth := 1
			for j < len(toks) && depth > 0 {
				if toks[j].val == "[" {
					depth++
				} else if toks[j].val == "]" {
					depth--
				}
				j++
			}
			if j >= len(toks) || toks[j].val != "=" {
				continue
			}
			j++
			var sb strings.Builder
			hasStr := false
			valid := true
			for j < len(toks) && toks[j].val != ";" {
				if toks[j].kind == tokString {
					s, err := unquoteCString(toks[j].val)
					if err == nil {
						sb.WriteString(s)
						hasStr = true
					}
				} else if toks[j].val == "(" || toks[j].val == ")" ||
					(toks[j].kind == tokIdent && (toks[j].val == "const" || toks[j].val == "u8")) ||
					toks[j].val == "[" || toks[j].val == "]" {
					// Casts de COMPOUND_STRING si quedara alguno
				} else {
					// Declaración no puramente literal (p. ej. array numérico de bytes)
					valid = false
					break
				}
				j++
			}
			if valid && hasStr {
				res[name] = cleanPBHText(sb.String())
			}
			i = j
		}
	}
	return res
}

// extractIncTexts lee todos los data/text/*.inc de ámbito Emerald (excluyendo *_frlg.inc)
// y extrae cada etiqueta `<Label>:` / `<Label>::` seguida de directivas `.string "..."`.
func extractIncTexts(pbhDir string) (map[string]string, error) {
	files, err := filepath.Glob(filepath.Join(pbhDir, "data", "text", "*.inc"))
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	res := make(map[string]string)
	for _, f := range files {
		base := strings.ToLower(filepath.Base(f))
		if strings.Contains(base, "_frlg") {
			continue // Alcance FRLG excluido hasta evaluación futura
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var curLabel string
		var curBuf strings.Builder
		flush := func() {
			if curLabel != "" && curBuf.Len() > 0 {
				res[curLabel] = curBuf.String()
			}
			curLabel = ""
			curBuf.Reset()
		}

		for _, line := range strings.Split(string(raw), "\n") {
			trim := strings.TrimSpace(line)
			if trim == "" || strings.HasPrefix(trim, "@") || strings.HasPrefix(trim, "//") {
				continue
			}
			// Etiqueta: `Foo:` o `Foo::`
			if !strings.HasPrefix(trim, ".") && strings.HasSuffix(trim, ":") {
				flush()
				lbl := strings.TrimRight(trim, ":")
				if !strings.ContainsAny(lbl, " \t") {
					curLabel = lbl
				}
				continue
			}
			if curLabel != "" && strings.HasPrefix(trim, ".string") {
				rest := strings.TrimSpace(strings.TrimPrefix(trim, ".string"))
				q1 := strings.IndexByte(rest, '"')
				q2 := strings.LastIndexByte(rest, '"')
				if q1 >= 0 && q2 > q1 {
					if s, err := unquoteCString(rest[q1 : q2+1]); err == nil {
						// En ensamblador PBH el terminador de cadena es '$' al final
						s = strings.TrimSuffix(s, "$")
						curBuf.WriteString(s)
					}
				}
			}
		}
		flush()
	}
	return res, nil
}
