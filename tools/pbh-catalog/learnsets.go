// Extractor del dominio learnsets (level_up, egg_moves, tutor_moves, teachable_learnsets)
// replicando con fidelidad total las reglas de PBH (level_up_learnsets/gen_1..9.h,
// egg_moves.h, all_learnables.json, special_movesets.json, tms_hms.h y scripts de tutores).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type levelUpMoveJSON struct {
	Move  uint16 `json:"move"`
	Level uint16 `json:"level"`
}

var (
	reTutorSpecial   = regexp.MustCompile(`special ChooseMonForMoveTutor|chooseboxmon SELECT_PC_MON_MOVE_TUTOR`)
	reTutorMoveVar   = regexp.MustCompile(`setvar VAR_0x8005,\s*(MOVE_[A-Z0-9_]+)`)
	reTutorMoveMacro = regexp.MustCompile(`move_tutor\s+(MOVE_[A-Z0-9_]+)`)
	reTMHMMacro      = regexp.MustCompile(`F\((\w+)\)`)
)

func extractLearnsets(pbhDir string) ([]outputFile, error) {
	cat, err := parseAllSpeciesFromPBH(pbhDir)
	if err != nil {
		return nil, err
	}

	var outputs []outputFile

	// 1. Level-up learnsets (gen_1..9.h -> data/learnsets/level_up/gen_1..9.json + special.json)
	luFiles, err := extractLevelUpLearnsets(pbhDir, cat)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, luFiles...)

	// 2. Egg moves (egg_moves.h -> data/learnsets/egg_moves.json)
	eggFile, err := extractEggMoves(pbhDir, cat)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, eggFile)

	// 3. Tutor moves (scripts de overworld -> data/learnsets/tutor_moves.json)
	tutorNames, tutorFile, err := extractTutorMoves(pbhDir, cat.Syms)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, tutorFile)

	// 4. Teachable learnsets (all_learnables.json + special_movesets.json + tms_hms.h + tutores)
	teachFile, err := extractTeachableLearnsets(pbhDir, cat, tutorNames)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, teachFile)

	return outputs, nil
}

func extractLevelUpLearnsets(pbhDir string, cat *parsedSpeciesCatalog) ([]outputFile, error) {
	var body strings.Builder
	for gen := 1; gen <= 9; gen++ {
		fmt.Fprintf(&body, "#include \"src/data/pokemon/level_up_learnsets/gen_%d.h\"\n", gen)
	}
	unit, err := preprocessPBH(pbhDir, body.String())
	if err != nil {
		return nil, fmt.Errorf("preprocess level_up_learnsets: %w", err)
	}
	allArrs, err := parseAllArrays(unit.Body)
	if err != nil {
		return nil, err
	}

	luBySym := make(map[string][]levelUpMoveJSON, len(allArrs))
	for name, node := range allArrs {
		if !strings.HasSuffix(name, "LevelUpLearnset") {
			continue
		}
		var list []levelUpMoveJSON
		for _, elem := range node.Items {
			if !elem.Value.IsBrace {
				continue
			}
			var lum levelUpMoveJSON
			for _, f := range elem.Value.Items {
				p := strings.Join(f.FieldPath, ".")
				v, err := evalIntNode(f.Value, unit.Syms)
				if err != nil {
					return nil, fmt.Errorf("%s.%s: %w", name, p, err)
				}
				switch p {
				case "move":
					lum.Move = uint16(v)
				case "level":
					lum.Level = uint16(v)
				}
			}
			if lum.Move == 0xFFFF { // LEVEL_UP_MOVE_END
				break
			}
			list = append(list, lum)
		}
		luBySym[name] = list
	}

	buckets := make(map[int]map[uint16][]levelUpMoveJSON, 10)
	for g := 0; g <= 9; g++ {
		buckets[g] = make(map[uint16][]levelUpMoveJSON)
	}
	for spID, ref := range cat.Refs {
		if ref.LevelUpSymbol == "" || ref.LevelUpSymbol == "NULL" {
			continue
		}
		moves, ok := luBySym[ref.LevelUpSymbol]
		if !ok {
			return nil, fmt.Errorf("species %d: levelUpLearnset %q not found", spID, ref.LevelUpSymbol)
		}
		if len(moves) > 0 {
			buckets[ref.Gen][spID] = moves
		}
	}

	var outputs []outputFile
	if len(buckets[0]) > 0 {
		data, err := marshalDeterministic(buckets[0])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, outputFile{RelPath: "learnsets/level_up/special.json", Data: data})
	}
	for g := 1; g <= 9; g++ {
		if len(buckets[g]) == 0 {
			continue
		}
		data, err := marshalDeterministic(buckets[g])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, outputFile{
			RelPath: fmt.Sprintf("learnsets/level_up/gen_%d.json", g),
			Data:    data,
		})
	}
	return outputs, nil
}

func extractEggMoves(pbhDir string, cat *parsedSpeciesCatalog) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/pokemon/egg_moves.h"`)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess egg_moves.h: %w", err)
	}
	allArrs, err := parseAllArrays(unit.Body)
	if err != nil {
		return outputFile{}, err
	}

	eggBySym := make(map[string][]uint16, len(allArrs))
	for name, node := range allArrs {
		if !strings.HasSuffix(name, "EggMoveLearnset") {
			continue
		}
		var list []uint16
		for _, elem := range node.Items {
			v, err := evalIntNode(elem.Value, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("%s: %w", name, err)
			}
			if v == 0xFFFF { // MOVE_UNAVAILABLE
				break
			}
			list = append(list, uint16(v))
		}
		eggBySym[name] = list
	}

	bySpecies := make(map[uint16][]uint16)
	for spID, ref := range cat.Refs {
		if ref.EggMoveSymbol == "" || ref.EggMoveSymbol == "NULL" {
			continue
		}
		moves, ok := eggBySym[ref.EggMoveSymbol]
		if !ok {
			return outputFile{}, fmt.Errorf("species %d: eggMoveLearnset %q not found", spID, ref.EggMoveSymbol)
		}
		if len(moves) > 0 {
			bySpecies[spID] = moves
		}
	}

	data, err := marshalDeterministic(bySpecies)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "learnsets/egg_moves.json", Data: data}, nil
}

func extractTutorMoves(pbhDir string, syms map[string]int64) ([]string, outputFile, error) {
	// Regla exacta de PBH tools/learnset_helpers/make_tutors.py + extraTutors de special_movesets.json
	var incFiles []string
	glob1, err := filepath.Glob(filepath.Join(pbhDir, "data", "scripts", "*.inc"))
	if err != nil {
		return nil, outputFile{}, err
	}
	glob2, err := filepath.Glob(filepath.Join(pbhDir, "data", "maps", "*", "scripts.inc"))
	if err != nil {
		return nil, outputFile{}, err
	}
	incFiles = append(incFiles, glob1...)
	incFiles = append(incFiles, glob2...)
	sort.Strings(incFiles)

	seen := make(map[string]bool)
	for _, f := range incFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, outputFile{}, err
		}
		txt := string(raw)
		if !reTutorSpecial.MatchString(txt) {
			continue
		}
		for _, m := range reTutorMoveVar.FindAllStringSubmatch(txt, -1) {
			seen[m[1]] = true
		}
		for _, m := range reTutorMoveMacro.FindAllStringSubmatch(txt, -1) {
			seen[m[1]] = true
		}
	}

	// Incorporar extraTutors de special_movesets.json si existen
	sm, err := loadSpecialMovesets(pbhDir)
	if err != nil {
		return nil, outputFile{}, err
	}
	for _, m := range sm.ExtraTutors {
		seen[m] = true
	}

	tutorNames := make([]string, 0, len(seen))
	for name := range seen {
		tutorNames = append(tutorNames, name)
	}
	sort.Strings(tutorNames)

	tutorIDs := make([]uint16, 0, len(tutorNames))
	for _, name := range tutorNames {
		v, ok := syms[name]
		if !ok {
			return nil, outputFile{}, fmt.Errorf("tutor move %q not found in PBH MOVE_* symbols", name)
		}
		tutorIDs = append(tutorIDs, uint16(v))
	}

	data, err := marshalDeterministic(tutorIDs)
	if err != nil {
		return nil, outputFile{}, err
	}
	return tutorNames, outputFile{RelPath: "learnsets/tutor_moves.json", Data: data}, nil
}

type specialMovesetsDoc struct {
	UniversalMoves      []string `json:"universalMoves"`
	SignatureTeachables []string `json:"signatureTeachables"`
	ExtraTutors         []string `json:"extraTutors"`
}

func loadSpecialMovesets(pbhDir string) (specialMovesetsDoc, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "pokemon", "special_movesets.json"))
	if err != nil {
		return specialMovesetsDoc{}, err
	}
	var doc specialMovesetsDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return specialMovesetsDoc{}, err
	}
	return doc, nil
}

func extractTeachableLearnsets(pbhDir string, cat *parsedSpeciesCatalog, tutorNames []string) (outputFile, error) {
	// 1. Leer all_learnables.json
	rawLearn, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "pokemon", "all_learnables.json"))
	if err != nil {
		return outputFile{}, err
	}
	var allLearnables map[string][]string
	if err := json.Unmarshal(rawLearn, &allLearnables); err != nil {
		return outputFile{}, err
	}

	// 2. Leer special_movesets.json
	sm, err := loadSpecialMovesets(pbhDir)
	if err != nil {
		return outputFile{}, err
	}
	sigSet := make(map[string]bool, len(sm.SignatureTeachables))
	for _, m := range sm.SignatureTeachables {
		sigSet[m] = true
	}
	univSet := make(map[string]bool, len(sm.UniversalMoves))
	for _, m := range sm.UniversalMoves {
		univSet[m] = true
	}

	// 3. Leer TMs/HMs desde include/constants/tms_hms.h
	tmRaw, err := os.ReadFile(filepath.Join(pbhDir, "include", "constants", "tms_hms.h"))
	if err != nil {
		return outputFile{}, err
	}
	var tms []string
	for _, m := range reTMHMMacro.FindAllStringSubmatch(string(tmRaw), -1) {
		tms = append(tms, "MOVE_"+m[1])
	}

	// 4. Evaluar P_TM_LITERACY desde config/pokemon.h (en PBH es GEN_LATEST -> true)
	tmLiteracy := true
	if litUnit, err := preprocessPBH(pbhDir, `enum { __TM_LIT = (P_TM_LITERACY > GEN_6) ? 1 : 0 };`); err == nil {
		tmLiteracy = litUnit.Syms["__TM_LIT"] != 0
	}

	allTeachablesVal := uint8(cat.Syms["ALL_TEACHABLES"])
	tmIlliterateVal := uint8(cat.Syms["TM_ILLITERATE"])

	bySpecies := make(map[uint16][]uint16)
	for spID, ref := range cat.Refs {
		sym := ref.TeachableSymbol
		if sym == "" || sym == "NULL" || sym == "sNoneTeachableLearnset" {
			continue
		}
		if !strings.HasPrefix(sym, "s") || !strings.HasSuffix(sym, "TeachableLearnset") {
			return outputFile{}, fmt.Errorf("species %d: unexpected teachableLearnset symbol %q", spID, sym)
		}
		pascal := strings.TrimSuffix(strings.TrimPrefix(sym, "s"), "TeachableLearnset")
		speciesUpper := pascalToUpperSnake(pascal)

		var moveNames []string
		if ref.TeachingType == allTeachablesVal {
			for _, m := range tms {
				if !sigSet[m] {
					moveNames = append(moveNames, m)
				}
			}
			for _, m := range tutorNames {
				if !sigSet[m] {
					moveNames = append(moveNames, m)
				}
			}
		} else {
			baseList, ok := allLearnables[speciesUpper]
			if !ok {
				return outputFile{}, fmt.Errorf("species %d (%s -> %q): not found in all_learnables.json", spID, sym, speciesUpper)
			}
			learnSet := make(map[string]bool, len(baseList)+len(sm.UniversalMoves))
			for _, m := range baseList {
				if ref.TeachingType == tmIlliterateVal && !tmLiteracy && univSet[m] {
					continue
				}
				learnSet[m] = true
			}
			if ref.TeachingType != tmIlliterateVal {
				for _, m := range sm.UniversalMoves {
					learnSet[m] = true
				}
			}
			for _, m := range tms {
				if learnSet[m] {
					moveNames = append(moveNames, m)
				}
			}
			for _, m := range tutorNames {
				if learnSet[m] {
					moveNames = append(moveNames, m)
				}
			}
		}

		// Regla explícita de PBH make_teachables.py:114 para TERAPAGOS
		seenMove := make(map[string]bool, len(moveNames))
		var ids []uint16
		for _, m := range moveNames {
			if speciesUpper == "TERAPAGOS" && m == "MOVE_TERA_BLAST" {
				continue
			}
			if seenMove[m] {
				continue
			}
			seenMove[m] = true
			v, ok := cat.Syms[m]
			if !ok {
				return outputFile{}, fmt.Errorf("species %d: teachable move %q not found in MOVE_* symbols", spID, m)
			}
			ids = append(ids, uint16(v))
		}
		if len(ids) > 0 {
			bySpecies[spID] = ids
		}
	}

	data, err := marshalDeterministic(bySpecies)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "learnsets/teachable_learnsets.json", Data: data}, nil
}

// pascalToUpperSnake replica `re.sub(r"(?!^)([A-Z]+)", r"_\1", s).upper()` de PBH make_teachables.py.
func pascalToUpperSnake(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i > 0 && c >= 'A' && c <= 'Z' && !(s[i-1] >= 'A' && s[i-1] <= 'Z') {
			sb.WriteByte('_')
		}
		if c >= 'a' && c <= 'z' {
			c = c - 'a' + 'A'
		}
		sb.WriteByte(c)
	}
	return sb.String()
}
