// Herramienta determinista de extracción y validación (--check / --out) de los 10 headers
// de src/data/battle_frontier/ desde Pokeemerald-Base-Hispana (PBH) hacia el árbol JSON
// <out>/frontier/*.json consumido por backend/internal/gamedata/loader.
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func main() {
	pbhDir := flag.String("pbh", "/home/f4nk1/Projects/Pokeemerald-Base-Hispana", "Ruta raíz del repositorio local de PBH")
	outDir := flag.String("out", "", "Directorio raíz data/ opcional donde escribir frontier/*.json")
	checkOnly := flag.Bool("check", false, "Valida determinísticamente la extracción de los 10 headers sin escribir archivos")
	flag.Parse()

	syms, err := loadPBHSymbols(*pbhDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error cargando símbolos PBH: %v\n", err)
		os.Exit(1)
	}

	bundle, stats, err := extractFrontierBundle(*pbhDir, syms)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error extrayendo datos de Battle Frontier: %v\n", err)
		os.Exit(1)
	}

	files, hashHex, err := serializeBundle(bundle)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error serializando bundle: %v\n", err)
		os.Exit(1)
	}

	if *outDir != "" && !*checkOnly {
		frontierDir := filepath.Join(*outDir, "frontier")
		if err := os.MkdirAll(frontierDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error creando %s: %v\n", frontierDir, err)
			os.Exit(1)
		}
		for name, raw := range files {
			dst := filepath.Join(frontierDir, name)
			if err := os.WriteFile(dst, raw, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "error escribiendo %s: %v\n", dst, err)
				os.Exit(1)
			}
		}
	}

	mode := "OK"
	if *checkOnly {
		mode = "OK (--check)"
	}
	fmt.Printf("%s: %d frontier_mons, %d frontier_trainers, %d apprentices, tents(%d/%d/%d trainers, %d/%d/%d mons), pyramid(%d/%d rounds, %d reqs), trainer_hill(%d modos/%d pisos), exchange(%d/%d/%d/%d) sha256=%s\n",
		mode,
		stats.frontierMons, stats.frontierTrainers, stats.apprentices,
		stats.slateportTrainers, stats.verdanturfTrainers, stats.fallarborTrainers,
		stats.slateportMons, stats.verdanturfMons, stats.fallarborMons,
		stats.pyramidLv50Rounds, stats.pyramidOpenRounds, stats.pyramidReqs,
		stats.hillModes, stats.hillFloors,
		stats.exDecor1, stats.exDecor2, stats.exVitamins, stats.exHoldItems,
		hashHex[:12],
	)
}

type extractStats struct {
	frontierMons       int
	frontierTrainers   int
	apprentices        int
	slateportTrainers  int
	verdanturfTrainers int
	fallarborTrainers  int
	slateportMons      int
	verdanturfMons     int
	fallarborMons      int
	pyramidLv50Rounds  int
	pyramidOpenRounds  int
	pyramidReqs        int
	hillModes          int
	hillFloors         int
	exDecor1           int
	exDecor2           int
	exVitamins         int
	exHoldItems        int
}

// --- Estructuras JSON espejo de backend/internal/gamedata/model/frontier_contest.go y trainers.go ---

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

type frontierTrainerJSON struct {
	FacilityClass uint8     `json:"facility_class"`
	TrainerName   string    `json:"trainer_name"`
	SpeechBefore  [6]uint16 `json:"speech_before,omitempty"`
	SpeechWin     [6]uint16 `json:"speech_win,omitempty"`
	SpeechLose    [6]uint16 `json:"speech_lose,omitempty"`
	MonSet        []uint16  `json:"mon_set,omitempty"`
}

type apprenticeTrainerJSON struct {
	ID            uint8      `json:"id"`
	Names         [6]string  `json:"names"`
	OTID          uint16     `json:"ot_id"`
	FacilityClass uint8      `json:"facility_class"`
	Species       [10]uint16 `json:"species"`
	SpeechLost    [6]uint16  `json:"speech_lost,omitempty"`
}

type battleTentCatalogJSON struct {
	SlateportTrainers  []frontierTrainerJSON `json:"slateport_trainers,omitempty"`
	SlateportMons      []trainerMonJSON      `json:"slateport_mons,omitempty"`
	VerdanturfTrainers []frontierTrainerJSON `json:"verdanturf_trainers,omitempty"`
	VerdanturfMons     []trainerMonJSON      `json:"verdanturf_mons,omitempty"`
	FallarborTrainers  []frontierTrainerJSON `json:"fallarbor_trainers,omitempty"`
	FallarborMons      []trainerMonJSON      `json:"fallarbor_mons,omitempty"`
}

type pyramidWildMonJSON struct {
	Species    uint16    `json:"species"`
	Level      uint8     `json:"lvl"`
	AbilityNum uint8     `json:"ability_num"`
	Moves      [4]uint16 `json:"moves"`
}

type pyramidRequirementJSON struct {
	Type      uint8    `json:"type"`
	Moves     []uint16 `json:"moves,omitempty"`
	Abilities []uint16 `json:"abilities,omitempty"`
	EvoItems  []uint16 `json:"evo_items,omitempty"`
}

type pyramidWildCatalogJSON struct {
	Level50Rounds   [][]pyramidWildMonJSON   `json:"level_50_rounds,omitempty"`
	OpenLevelRounds [][]pyramidWildMonJSON   `json:"open_level_rounds,omitempty"`
	Requirements    []pyramidRequirementJSON `json:"requirements,omitempty"`
}

type trainerHillMonJSON struct {
	Species     uint16    `json:"species"`
	HeldItem    uint16    `json:"held_item,omitempty"`
	Moves       [4]uint16 `json:"moves"`
	Level       uint8     `json:"level,omitempty"`
	PPBonuses   uint8     `json:"pp_bonuses,omitempty"`
	EVs         [6]uint8  `json:"evs,omitempty"`
	OTID        uint32    `json:"ot_id,omitempty"`
	IVs         [6]uint8  `json:"ivs,omitempty"`
	AbilityNum  uint8     `json:"ability_num,omitempty"`
	Personality uint32    `json:"personality,omitempty"`
	Nickname    string    `json:"nickname,omitempty"`
	Friendship  uint8     `json:"friendship,omitempty"`
}

type trainerHillTrainerJSON struct {
	Name          string                `json:"name"`
	FacilityClass uint8                 `json:"facility_class"`
	SpeechBefore  [6]uint16             `json:"speech_before,omitempty"`
	SpeechWin     [6]uint16             `json:"speech_win,omitempty"`
	SpeechLose    [6]uint16             `json:"speech_lose,omitempty"`
	SpeechAfter   [6]uint16             `json:"speech_after,omitempty"`
	Mons          [6]trainerHillMonJSON `json:"mons"`
}

type trainerHillFloorMapJSON struct {
	MetatileData      []uint8  `json:"metatile_data,omitempty"`
	CollisionData     []uint16 `json:"collision_data,omitempty"`
	TrainerCoords     [2]uint8 `json:"trainer_coords"`
	TrainerDirections uint8    `json:"trainer_directions"`
	TrainerRanges     uint8    `json:"trainer_ranges"`
}

type trainerHillFloorJSON struct {
	TrainerNum1 uint8                     `json:"trainer_num_1"`
	TrainerNum2 uint8                     `json:"trainer_num_2"`
	Trainers    [2]trainerHillTrainerJSON `json:"trainers"`
	Map         trainerHillFloorMapJSON   `json:"map"`
}

type trainerHillModeJSON struct {
	Mode        uint8                  `json:"mode"`
	NumTrainers uint8                  `json:"num_trainers"`
	NumFloors   uint8                  `json:"num_floors"`
	Checksum    uint32                 `json:"checksum"`
	Floors      []trainerHillFloorJSON `json:"floors"`
}

type exchangeCornerJSON struct {
	Decor1    []uint8  `json:"decor_1,omitempty"`
	Decor2    []uint8  `json:"decor_2,omitempty"`
	Vitamins  []uint16 `json:"vitamins,omitempty"`
	HoldItems []uint16 `json:"hold_items,omitempty"`
}

type frontierBundle struct {
	Mons           map[uint16]trainerMonJSON
	Trainers       map[uint16]frontierTrainerJSON
	Apprentices    []apprenticeTrainerJSON
	BattleTents    battleTentCatalogJSON
	PyramidWild    pyramidWildCatalogJSON
	TrainerHill    []trainerHillModeJSON
	ExchangeCorner exchangeCornerJSON
}

func serializeBundle(b *frontierBundle) (map[string][]byte, string, error) {
	items := map[string]any{
		"mons.json":              b.Mons,
		"trainers.json":          b.Trainers,
		"apprentices.json":       b.Apprentices,
		"battle_tents.json":      b.BattleTents,
		"pyramid_wild_mons.json": b.PyramidWild,
		"trainer_hill.json":      b.TrainerHill,
		"exchange_corner.json":   b.ExchangeCorner,
	}
	names := make([]string, 0, len(items))
	for k := range items {
		names = append(names, k)
	}
	sort.Strings(names)

	out := make(map[string][]byte, len(items))
	h := sha256.New()
	for _, name := range names {
		raw, err := json.MarshalIndent(items[name], "", "  ")
		if err != nil {
			return nil, "", fmt.Errorf("marshal %s: %w", name, err)
		}
		raw = append(raw, '\n')
		out[name] = raw
		h.Write([]byte(name))
		h.Write(raw)
	}
	return out, hex.EncodeToString(h.Sum(nil)), nil
}

// =========================================================================
// Cargador de símbolos C desde include/constants/ de PBH
// =========================================================================

type symTable map[string]int64

func loadPBHSymbols(pbhDir string) (symTable, error) {
	syms := symTable{
		"FALSE":             0,
		"TRUE":              1,
		"ABILITY_RANDOM":    0xFF,
		"MAX_FRIENDSHIP":    255,
		"ITEM_LIST_END":     0xFFFF,
		"EC_EMPTY_WORD":     0xFFFF,
		"TRAINER_HILL_OTID": 0x10000000,
	}

	// Orden topológico para resolver dependencias entre constantes de PBH.
	headers := []string{
		"include/constants/global.h",
		"include/constants/pokemon.h",
		"include/constants/species.h",
		"include/constants/moves.h",
		"include/constants/abilities.h",
		"include/constants/items.h",
		"include/constants/item.h",
		"include/constants/pokeball.h",
		"include/constants/decorations.h",
		"include/constants/trainers.h",
		"include/constants/easy_chat.h",
		"include/constants/battle_frontier.h",
		"include/constants/battle_frontier_mons.h",
		"include/constants/battle_frontier_trainers.h",
		"include/constants/battle_tent.h",
		"include/constants/battle_tent_mons.h",
		"include/constants/battle_tent_trainers.h",
		"include/constants/battle_pyramid.h",
		"include/constants/trainer_hill.h",
		"include/constants/apprentice.h",
	}

	for _, rel := range headers {
		raw, err := os.ReadFile(filepath.Join(pbhDir, rel))
		if err != nil {
			return nil, fmt.Errorf("leer %s: %w", rel, err)
		}
		parseCHeaderSymbols(string(raw), syms)
	}
	return syms, nil
}

var (
	reLineComment  = regexp.MustCompile(`//[^\n]*`)
	reBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	reDefine       = regexp.MustCompile(`^\s*#\s*define\s+([A-Za-z_][A-Za-z0-9_]*)\s+(.+)$`)
	reEnumBlock    = regexp.MustCompile(`(?s)\benum\b[^{;]*\{([^}]*)\}`)
	reIdent        = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
)

func stripComments(src string) string {
	s := reBlockComment.ReplaceAllString(src, " ")
	s = reLineComment.ReplaceAllString(s, "")
	return s
}

func joinContinuedLines(src string) string {
	return strings.ReplaceAll(src, "\\\n", " ")
}

func parseCHeaderSymbols(src string, syms symTable) {
	cleaned := joinContinuedLines(stripComments(src))

	// 1. Enums
	for _, m := range reEnumBlock.FindAllStringSubmatch(cleaned, -1) {
		body := m[1]
		var cur int64 = 0
		for _, entry := range strings.Split(body, ",") {
			entry = strings.TrimSpace(entry)
			if entry == "" || strings.HasPrefix(entry, "#") {
				continue
			}
			// Filtrar líneas preprocesador incrustadas dentro de enums
			lines := strings.Split(entry, "\n")
			var kept []string
			for _, ln := range lines {
				t := strings.TrimSpace(ln)
				if t == "" || strings.HasPrefix(t, "#") {
					continue
				}
				kept = append(kept, t)
			}
			entry = strings.TrimSpace(strings.Join(kept, " "))
			if entry == "" {
				continue
			}
			if eq := strings.IndexByte(entry, '='); eq >= 0 {
				name := strings.TrimSpace(entry[:eq])
				expr := strings.TrimSpace(entry[eq+1:])
				if val, ok := evalExpr(expr, syms); ok {
					cur = val
					syms[name] = cur
					cur++
				}
			} else {
				fields := strings.Fields(entry)
				if len(fields) > 0 && reIdent.MatchString(fields[0]) {
					syms[fields[0]] = cur
					cur++
				}
			}
		}
	}

	// 2. #define (dos pasadas para referencias hacia adelante simples)
	lines := strings.Split(cleaned, "\n")
	for pass := 0; pass < 2; pass++ {
		for _, ln := range lines {
			m := reDefine.FindStringSubmatch(ln)
			if m == nil {
				continue
			}
			name := m[1]
			expr := strings.TrimSpace(m[2])
			// Omitir macros con argumentos (ya excluidas por el espacio tras name) y strings
			if strings.Contains(expr, "\"") || strings.Contains(expr, "{") {
				continue
			}
			if val, ok := evalExpr(expr, syms); ok {
				syms[name] = val
			}
		}
	}
}

func evalExpr(expr string, syms symTable) (int64, bool) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, false
	}

	// Macros Easy Chat / Helper conocidas
	if val, handled, ok := evalKnownMacro(expr, syms); handled {
		return val, ok
	}

	// Evaluador de expresiones aritméticas enteras (+, -, *, /, <<, >>, |, &, ~, paréntesis)
	p := &exprParser{s: expr, syms: syms}
	v, ok := p.parseBitOr()
	if !ok {
		return 0, false
	}
	p.skipWS()
	if p.pos != len(p.s) {
		return 0, false
	}
	return v, true
}

func evalKnownMacro(expr string, syms symTable) (int64, bool, bool) {
	lp := strings.IndexByte(expr, '(')
	if lp <= 0 || !strings.HasSuffix(expr, ")") {
		return 0, false, false
	}
	macro := strings.TrimSpace(expr[:lp])
	if !reIdent.MatchString(macro) || reIdent.FindString(macro) != macro {
		return 0, false, false
	}
	inner := expr[lp+1 : len(expr)-1]
	args := splitTopLevel(inner, ',')

	switch macro {
	case "EC_WORD":
		if len(args) == 2 {
			g, ok1 := evalExpr(args[0], syms)
			i, ok2 := evalExpr(args[1], syms)
			if ok1 && ok2 {
				maskBits := syms["EC_MASK_BITS"]
				if maskBits == 0 {
					maskBits = 9
				}
				return (g << uint(maskBits)) | i, true, true
			}
		}
		return 0, true, false
	case "EC_MOVE":
		if len(args) == 1 {
			mName := "MOVE_" + strings.TrimSpace(args[0])
			if mv, ok := syms[mName]; ok {
				return (syms["EC_GROUP_MOVE_1"] << 9) | mv, true, true
			}
		}
		return 0, true, false
	case "EC_MOVE2":
		if len(args) == 1 {
			mName := "MOVE_" + strings.TrimSpace(args[0])
			if mv, ok := syms[mName]; ok {
				return (syms["EC_GROUP_MOVE_2"] << 9) | mv, true, true
			}
		}
		return 0, true, false
	case "EC_POKEMON":
		if len(args) == 1 {
			spName := "SPECIES_" + strings.TrimSpace(args[0])
			if sp, ok := syms[spName]; ok {
				return (syms["EC_GROUP_POKEMON"] << 9) | sp, true, true
			}
		}
		return 0, true, false
	case "EC_POKEMON_NATIONAL":
		if len(args) == 1 {
			spName := "SPECIES_" + strings.TrimSpace(args[0])
			if sp, ok := syms[spName]; ok {
				return (syms["EC_GROUP_POKEMON_NATIONAL"] << 9) | sp, true, true
			}
		}
		return 0, true, false
	case "COORDS_XY":
		if len(args) == 2 {
			x, ok1 := evalExpr(args[0], syms)
			y, ok2 := evalExpr(args[1], syms)
			if ok1 && ok2 {
				return (y << 4) | x, true, true
			}
		}
		return 0, true, false
	case "TRAINER_DIRS":
		if len(args) == 2 {
			a, ok1 := evalExpr(args[0], syms)
			b, ok2 := evalExpr(args[1], syms)
			if ok1 && ok2 {
				return ((a - 1) << 4) | (b - 1), true, true
			}
		}
		return 0, true, false
	case "TRAINER_RANGE":
		if len(args) == 2 {
			a, ok1 := evalExpr(args[0], syms)
			b, ok2 := evalExpr(args[1], syms)
			if ok1 && ok2 {
				return (a << 4) | b, true, true
			}
		}
		return 0, true, false
	case "EC_WORD_IDX":
		if len(args) == 1 {
			v, ok := evalExpr(args[0], syms)
			return v & 0x1FF, true, ok
		}
		return 0, true, false
	}
	return 0, false, false
}

type exprParser struct {
	s    string
	pos  int
	syms symTable
}

func (p *exprParser) skipWS() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t' || p.s[p.pos] == '\r' || p.s[p.pos] == '\n') {
		p.pos++
	}
}

func (p *exprParser) parseBitOr() (int64, bool) {
	v, ok := p.parseBitAnd()
	if !ok {
		return 0, false
	}
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '|' && (p.pos+1 >= len(p.s) || p.s[p.pos+1] != '|') {
			p.pos++
			r, ok := p.parseBitAnd()
			if !ok {
				return 0, false
			}
			v |= r
		} else {
			break
		}
	}
	return v, true
}

func (p *exprParser) parseBitAnd() (int64, bool) {
	v, ok := p.parseShift()
	if !ok {
		return 0, false
	}
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '&' && (p.pos+1 >= len(p.s) || p.s[p.pos+1] != '&') {
			p.pos++
			r, ok := p.parseShift()
			if !ok {
				return 0, false
			}
			v &= r
		} else {
			break
		}
	}
	return v, true
}

func (p *exprParser) parseShift() (int64, bool) {
	v, ok := p.parseAddSub()
	if !ok {
		return 0, false
	}
	for {
		p.skipWS()
		if p.pos+1 < len(p.s) && p.s[p.pos:p.pos+2] == "<<" {
			p.pos += 2
			r, ok := p.parseAddSub()
			if !ok {
				return 0, false
			}
			v <<= uint(r)
		} else if p.pos+1 < len(p.s) && p.s[p.pos:p.pos+2] == ">>" {
			p.pos += 2
			r, ok := p.parseAddSub()
			if !ok {
				return 0, false
			}
			v >>= uint(r)
		} else {
			break
		}
	}
	return v, true
}

func (p *exprParser) parseAddSub() (int64, bool) {
	v, ok := p.parseMulDiv()
	if !ok {
		return 0, false
	}
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '+' {
			p.pos++
			r, ok := p.parseMulDiv()
			if !ok {
				return 0, false
			}
			v += r
		} else if p.pos < len(p.s) && p.s[p.pos] == '-' {
			p.pos++
			r, ok := p.parseMulDiv()
			if !ok {
				return 0, false
			}
			v -= r
		} else {
			break
		}
	}
	return v, true
}

func (p *exprParser) parseMulDiv() (int64, bool) {
	v, ok := p.parseUnary()
	if !ok {
		return 0, false
	}
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '*' {
			p.pos++
			r, ok := p.parseUnary()
			if !ok {
				return 0, false
			}
			v *= r
		} else if p.pos < len(p.s) && p.s[p.pos] == '/' {
			p.pos++
			r, ok := p.parseUnary()
			if !ok || r == 0 {
				return 0, false
			}
			v /= r
		} else {
			break
		}
	}
	return v, true
}

func (p *exprParser) parseUnary() (int64, bool) {
	p.skipWS()
	if p.pos >= len(p.s) {
		return 0, false
	}
	switch p.s[p.pos] {
	case '+':
		p.pos++
		return p.parseUnary()
	case '-':
		p.pos++
		v, ok := p.parseUnary()
		return -v, ok
	case '~':
		p.pos++
		v, ok := p.parseUnary()
		return ^v, ok
	case '(':
		// Saltar casts C simples como (u16), (u32), (s32)
		saved := p.pos
		p.pos++
		p.skipWS()
		start := p.pos
		for p.pos < len(p.s) && (isIdentChar(p.s[p.pos]) || p.s[p.pos] == ' ') {
			p.pos++
		}
		if p.pos < len(p.s) && p.s[p.pos] == ')' {
			typeName := strings.TrimSpace(p.s[start:p.pos])
			if isCTypeCast(typeName) {
				p.pos++
				return p.parseUnary()
			}
		}
		p.pos = saved + 1
		v, ok := p.parseBitOr()
		if !ok {
			return 0, false
		}
		p.skipWS()
		if p.pos >= len(p.s) || p.s[p.pos] != ')' {
			return 0, false
		}
		p.pos++
		return v, true
	}

	// Número
	if p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
		start := p.pos
		for p.pos < len(p.s) && (isIdentChar(p.s[p.pos])) {
			p.pos++
		}
		tok := strings.TrimRight(p.s[start:p.pos], "uUlL")
		v, err := strconv.ParseInt(tok, 0, 64)
		if err != nil {
			uv, err2 := strconv.ParseUint(tok, 0, 64)
			if err2 != nil {
				return 0, false
			}
			return int64(uv), true
		}
		return v, true
	}

	// Identificador o macro
	if isIdentStart(p.s[p.pos]) {
		start := p.pos
		for p.pos < len(p.s) && isIdentChar(p.s[p.pos]) {
			p.pos++
		}
		name := p.s[start:p.pos]
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '(' {
			end := findMatchingParen(p.s, p.pos)
			if end < 0 {
				return 0, false
			}
			call := p.s[start : end+1]
			p.pos = end + 1
			val, handled, ok := evalKnownMacro(call, p.syms)
			if handled {
				return val, ok
			}
			return 0, false
		}
		v, ok := p.syms[name]
		return v, ok
	}

	return 0, false
}

func isCTypeCast(s string) bool {
	switch s {
	case "u8", "u16", "u32", "s8", "s16", "s32", "int", "unsigned":
		return true
	}
	return false
}

func isIdentStart(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || b == '_'
}

func isIdentChar(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}

func findMatchingBrace(s string, openIdx int) int {
	depth := 0
	inStr := false
	for i := openIdx; i < len(s); i++ {
		if inStr {
			if s[i] == '\\' {
				i++
				continue
			}
			if s[i] == '"' {
				inStr = false
			}
			continue
		}
		switch s[i] {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func findMatchingParen(s string, openIdx int) int {
	depth := 0
	inStr := false
	for i := openIdx; i < len(s); i++ {
		if inStr {
			if s[i] == '\\' {
				i++
				continue
			}
			if s[i] == '"' {
				inStr = false
			}
			continue
		}
		switch s[i] {
		case '"':
			inStr = true
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func splitTopLevel(s string, sep byte) []string {
	var out []string
	depthBrace, depthParen, depthBracket := 0, 0, 0
	inStr := false
	start := 0
	for i := 0; i < len(s); i++ {
		if inStr {
			if s[i] == '\\' {
				i++
				continue
			}
			if s[i] == '"' {
				inStr = false
			}
			continue
		}
		switch s[i] {
		case '"':
			inStr = true
		case '{':
			depthBrace++
		case '}':
			depthBrace--
		case '(':
			depthParen++
		case ')':
			depthParen--
		case '[':
			depthBracket++
		case ']':
			depthBracket--
		default:
			if s[i] == sep && depthBrace == 0 && depthParen == 0 && depthBracket == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	tail := strings.TrimSpace(s[start:])
	if tail != "" {
		out = append(out, tail)
	}
	return out
}

func extractCArrayBody(src, anchor string) (string, error) {
	idx := strings.Index(src, anchor)
	if idx < 0 {
		return "", fmt.Errorf("no se encontró %q", anchor)
	}
	brace := strings.IndexByte(src[idx:], '{')
	if brace < 0 {
		return "", fmt.Errorf("sin '{' para %q", anchor)
	}
	open := idx + brace
	closeIdx := findMatchingBrace(src, open)
	if closeIdx < 0 {
		return "", fmt.Errorf("sin '}' para %q", anchor)
	}
	return src[open+1 : closeIdx], nil
}

func parseCString(expr string) string {
	expr = strings.TrimSpace(expr)
	// Quitar wrapper _("...") o __("...")
	for _, pref := range []string{"__(", "_("} {
		if strings.HasPrefix(expr, pref) && strings.HasSuffix(expr, ")") {
			expr = strings.TrimSpace(expr[len(pref) : len(expr)-1])
		}
	}
	// Concatenar literales adyacentes "..." "..."
	var sb strings.Builder
	for i := 0; i < len(expr); i++ {
		if expr[i] == '"' {
			i++
			for i < len(expr) && expr[i] != '"' {
				if expr[i] == '\\' && i+1 < len(expr) {
					i++
					switch expr[i] {
					case 'n':
						sb.WriteByte('\n')
					case '"':
						sb.WriteByte('"')
					case '\\':
						sb.WriteByte('\\')
					default:
						sb.WriteByte(expr[i])
					}
				} else {
					sb.WriteByte(expr[i])
				}
				i++
			}
		}
	}
	return sb.String()
}

func parseStructFields(body string) map[string]string {
	fields := make(map[string]string)
	for _, item := range splitTopLevel(body, ',') {
		item = strings.TrimSpace(item)
		if !strings.HasPrefix(item, ".") {
			continue
		}
		eq := strings.IndexByte(item, '=')
		if eq < 0 {
			continue
		}
		key := strings.TrimSpace(item[1:eq])
		val := strings.TrimSpace(item[eq+1:])
		fields[key] = val
	}
	return fields
}

func parseIndexedBlock(entry string, syms symTable) (int, bool, string) {
	entry = strings.TrimSpace(entry)
	if strings.HasPrefix(entry, "[") {
		rb := strings.IndexByte(entry, ']')
		if rb > 0 {
			idxExpr := strings.TrimSpace(entry[1:rb])
			rest := strings.TrimSpace(entry[rb+1:])
			rest = strings.TrimPrefix(rest, "=")
			rest = strings.TrimSpace(rest)
			if v, ok := evalExpr(idxExpr, syms); ok {
				return int(v), true, rest
			}
		}
	}
	return 0, false, entry
}

func unwrapBraces(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		return s[1 : len(s)-1]
	}
	return s
}

func mustEval(expr string, syms symTable, ctx string) (int64, error) {
	v, ok := evalExpr(expr, syms)
	if !ok {
		return 0, fmt.Errorf("símbolo no resuelto en %s: %q", ctx, expr)
	}
	return v, nil
}

// =========================================================================
// Extractores específicos para cada archivo de src/data/battle_frontier/
// =========================================================================

func extractFrontierBundle(pbhDir string, syms symTable) (*frontierBundle, extractStats, error) {
	b := &frontierBundle{
		Mons:     make(map[uint16]trainerMonJSON),
		Trainers: make(map[uint16]frontierTrainerJSON),
	}
	var st extractStats

	// 1. battle_frontier_mons.h
	if err := parseFrontierMons(filepath.Join(pbhDir, "src/data/battle_frontier/battle_frontier_mons.h"), syms, b.Mons); err != nil {
		return nil, st, err
	}
	st.frontierMons = len(b.Mons)

	// 2. battle_frontier_trainer_mons.h + battle_frontier_trainers.h
	monSets, paramMacros, err := parseFrontierTrainerMonMacros(filepath.Join(pbhDir, "src/data/battle_frontier/battle_frontier_trainer_mons.h"), syms)
	if err != nil {
		return nil, st, err
	}
	if err := parseFrontierTrainers(filepath.Join(pbhDir, "src/data/battle_frontier/battle_frontier_trainers.h"), syms, monSets, paramMacros, b.Trainers); err != nil {
		return nil, st, err
	}
	st.frontierTrainers = len(b.Trainers)

	// 3. apprentice.h
	apps, err := parseApprentices(filepath.Join(pbhDir, "src/data/battle_frontier/apprentice.h"), syms)
	if err != nil {
		return nil, st, err
	}
	b.Apprentices = apps
	st.apprentices = len(apps)

	// 4. battle_tent.h
	tents, err := parseBattleTents(filepath.Join(pbhDir, "src/data/battle_frontier/battle_tent.h"), syms)
	if err != nil {
		return nil, st, err
	}
	b.BattleTents = tents
	st.slateportTrainers = len(tents.SlateportTrainers)
	st.verdanturfTrainers = len(tents.VerdanturfTrainers)
	st.fallarborTrainers = len(tents.FallarborTrainers)
	st.slateportMons = len(tents.SlateportMons)
	st.verdanturfMons = len(tents.VerdanturfMons)
	st.fallarborMons = len(tents.FallarborMons)

	// 5. battle_pyramid_*
	pyr, err := parsePyramidWildCatalog(pbhDir, syms)
	if err != nil {
		return nil, st, err
	}
	b.PyramidWild = pyr
	st.pyramidLv50Rounds = len(pyr.Level50Rounds)
	st.pyramidOpenRounds = len(pyr.OpenLevelRounds)
	st.pyramidReqs = len(pyr.Requirements)

	// 6. trainer_hill.h + graphics/trainer_hill/*.bin
	hill, err := parseTrainerHill(pbhDir, syms)
	if err != nil {
		return nil, st, err
	}
	b.TrainerHill = hill
	st.hillModes = len(hill)
	for _, m := range hill {
		st.hillFloors += len(m.Floors)
	}

	// 7. battle_frontier_exchange_corner.h
	ex, err := parseExchangeCorner(filepath.Join(pbhDir, "src/data/battle_frontier/battle_frontier_exchange_corner.h"), syms)
	if err != nil {
		return nil, st, err
	}
	b.ExchangeCorner = ex
	st.exDecor1 = len(ex.Decor1)
	st.exDecor2 = len(ex.Decor2)
	st.exVitamins = len(ex.Vitamins)
	st.exHoldItems = len(ex.HoldItems)

	return b, st, nil
}

func parseTrainerMonStruct(body string, syms symTable, ctx string) (trainerMonJSON, error) {
	var m trainerMonJSON
	fields := parseStructFields(unwrapBraces(body))
	if v, ok := fields["species"]; ok {
		id, err := mustEval(v, syms, ctx+".species")
		if err != nil {
			return m, err
		}
		m.Species = uint16(id)
	}
	if v, ok := fields["heldItem"]; ok {
		id, err := mustEval(v, syms, ctx+".heldItem")
		if err != nil {
			return m, err
		}
		m.HeldItem = uint16(id)
	}
	if v, ok := fields["ability"]; ok {
		id, err := mustEval(v, syms, ctx+".ability")
		if err != nil {
			return m, err
		}
		m.Ability = uint16(id)
	}
	if v, ok := fields["nature"]; ok {
		id, err := mustEval(v, syms, ctx+".nature")
		if err != nil {
			return m, err
		}
		m.Nature = uint8(id)
	}
	if v, ok := fields["ball"]; ok {
		id, err := mustEval(v, syms, ctx+".ball")
		if err != nil {
			return m, err
		}
		m.Ball = uint8(id)
	}
	if v, ok := fields["lvl"]; ok {
		id, err := mustEval(v, syms, ctx+".lvl")
		if err != nil {
			return m, err
		}
		m.Level = uint8(id)
	}
	if v, ok := fields["friendship"]; ok {
		id, err := mustEval(v, syms, ctx+".friendship")
		if err != nil {
			return m, err
		}
		m.Friendship = uint8(id)
	}
	if v, ok := fields["gender"]; ok {
		id, err := mustEval(v, syms, ctx+".gender")
		if err != nil {
			return m, err
		}
		m.Gender = uint8(id)
	}
	if v, ok := fields["isShiny"]; ok {
		id, err := mustEval(v, syms, ctx+".isShiny")
		if err != nil {
			return m, err
		}
		m.IsShiny = id != 0
	}
	if v, ok := fields["moves"]; ok {
		mvs := splitTopLevel(unwrapBraces(v), ',')
		for i := 0; i < len(mvs) && i < 4; i++ {
			id, err := mustEval(mvs[i], syms, ctx+".moves")
			if err != nil {
				return m, err
			}
			m.Moves[i] = uint16(id)
		}
	}
	if v, ok := fields["ev"]; ok {
		// TRAINER_PARTY_EVS(hp, atk, def, spd, spatk, spdef)
		if lp := strings.IndexByte(v, '('); lp >= 0 && strings.HasSuffix(v, ")") {
			evs := splitTopLevel(v[lp+1:len(v)-1], ',')
			for i := 0; i < len(evs) && i < 6; i++ {
				val, err := mustEval(evs[i], syms, ctx+".ev")
				if err != nil {
					return m, err
				}
				m.EV[i] = uint8(val)
			}
		}
	}
	return m, nil
}

func parseFrontierMons(path string, syms symTable, dst map[uint16]trainerMonJSON) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	body, err := extractCArrayBody(stripComments(string(raw)), "gBattleFrontierMons[")
	if err != nil {
		return err
	}
	nextIdx := 0
	for _, entry := range splitTopLevel(body, ',') {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		idx, hasIdx, rest := parseIndexedBlock(entry, syms)
		if hasIdx {
			nextIdx = idx
		}
		mon, err := parseTrainerMonStruct(rest, syms, fmt.Sprintf("gBattleFrontierMons[%d]", nextIdx))
		if err != nil {
			return err
		}
		dst[uint16(nextIdx)] = mon
		nextIdx++
	}
	return nil
}

var reParamDefine = regexp.MustCompile(`^\s*#\s*define\s+([A-Za-z_][A-Za-z0-9_]*)\(([^)]*)\)\s+(.+)$`)

type paramMacro struct {
	params []string
	body   string
}

func (pm paramMacro) expand(args []string) string {
	out := pm.body
	for i, p := range pm.params {
		if i >= len(args) {
			break
		}
		arg := strings.TrimSpace(args[i])
		// Token pasting: ##param and param##
		out = strings.ReplaceAll(out, "##"+p+"##", arg)
		out = strings.ReplaceAll(out, "##"+p, arg)
		out = strings.ReplaceAll(out, p+"##", arg)
		// Standalone identifier substitution
		reWord := regexp.MustCompile(`\b` + regexp.QuoteMeta(p) + `\b`)
		out = reWord.ReplaceAllString(out, arg)
	}
	return strings.ReplaceAll(out, "##", "")
}

func parseFrontierTrainerMonMacros(path string, syms symTable) (map[string][]uint16, map[string]paramMacro, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	cleaned := joinContinuedLines(stripComments(string(raw)))
	rawTokens := make(map[string][]string)
	pMacros := make(map[string]paramMacro)
	for _, ln := range strings.Split(cleaned, "\n") {
		if pm := reParamDefine.FindStringSubmatch(ln); pm != nil {
			var params []string
			for _, p := range strings.Split(pm[2], ",") {
				p = strings.TrimSpace(p)
				if p != "" {
					params = append(params, p)
				}
			}
			pMacros[pm[1]] = paramMacro{params: params, body: pm[3]}
			continue
		}
		m := reDefine.FindStringSubmatch(ln)
		if m == nil {
			continue
		}
		name := m[1]
		var toks []string
		for _, tok := range strings.Split(m[2], ",") {
			tok = strings.TrimSpace(tok)
			if tok != "" {
				toks = append(toks, tok)
			}
		}
		rawTokens[name] = toks
	}

	out := make(map[string][]uint16, len(rawTokens))
	visiting := make(map[string]bool)
	var resolve func(name string) ([]uint16, error)
	resolve = func(name string) ([]uint16, error) {
		if ids, ok := out[name]; ok {
			return ids, nil
		}
		if visiting[name] {
			return nil, fmt.Errorf("ciclo de macros en %s", name)
		}
		visiting[name] = true
		defer delete(visiting, name)

		var ids []uint16
		for _, tok := range rawTokens[name] {
			if _, isMacro := rawTokens[tok]; isMacro {
				sub, err := resolve(tok)
				if err != nil {
					return nil, err
				}
				ids = append(ids, sub...)
				continue
			}
			v, err := mustEval(tok, syms, name)
			if err != nil {
				return nil, err
			}
			if v < 0 || v == 0xFFFF {
				continue
			}
			ids = append(ids, uint16(v))
		}
		out[name] = ids
		return ids, nil
	}

	for name := range rawTokens {
		if _, err := resolve(name); err != nil {
			return nil, nil, err
		}
	}
	return out, pMacros, nil
}

func parseSpeech6(expr string, syms symTable, ctx string) ([6]uint16, error) {
	var out [6]uint16
	for i := range out {
		out[i] = 0xFFFF
	}
	items := splitTopLevel(unwrapBraces(expr), ',')
	for i := 0; i < len(items) && i < 6; i++ {
		v, err := mustEval(items[i], syms, ctx)
		if err != nil {
			return out, err
		}
		out[i] = uint16(v)
	}
	return out, nil
}

func parseFrontierTrainerStruct(body string, syms symTable, monSets map[string][]uint16, pMacros map[string]paramMacro, ctx string) (frontierTrainerJSON, error) {
	var tr frontierTrainerJSON
	fields := parseStructFields(unwrapBraces(body))
	if v, ok := fields["facilityClass"]; ok {
		id, err := mustEval(v, syms, ctx+".facilityClass")
		if err != nil {
			return tr, err
		}
		tr.FacilityClass = uint8(id)
	}
	if v, ok := fields["trainerName"]; ok {
		tr.TrainerName = parseCString(v)
	}
	if v, ok := fields["speechBefore"]; ok {
		sp, err := parseSpeech6(v, syms, ctx+".speechBefore")
		if err != nil {
			return tr, err
		}
		tr.SpeechBefore = sp
	}
	if v, ok := fields["speechWin"]; ok {
		sp, err := parseSpeech6(v, syms, ctx+".speechWin")
		if err != nil {
			return tr, err
		}
		tr.SpeechWin = sp
	}
	if v, ok := fields["speechLose"]; ok {
		sp, err := parseSpeech6(v, syms, ctx+".speechLose")
		if err != nil {
			return tr, err
		}
		tr.SpeechLose = sp
	}
	if v, ok := fields["monSet"]; ok {
		v = strings.TrimSpace(v)
		// (const u16[]){MACRO_NAME} o nombre de arreglo (p. ej. gSlateportBattleTentTrainerMons_Jolie)
		if lb := strings.IndexByte(v, '{'); lb >= 0 {
			inner := strings.TrimSpace(unwrapBraces(v[lb:]))
			for _, tok := range splitTopLevel(inner, ',') {
				tok = strings.TrimSpace(tok)
				if tok == "" {
					continue
				}
				if set, ok := monSets[tok]; ok {
					tr.MonSet = append(tr.MonSet, set...)
					continue
				}
				if lp := strings.IndexByte(tok, '('); lp > 0 && strings.HasSuffix(tok, ")") {
					mName := strings.TrimSpace(tok[:lp])
					if pm, ok := pMacros[mName]; ok {
						expanded := pm.expand(splitTopLevel(tok[lp+1:len(tok)-1], ','))
						for _, etok := range splitTopLevel(expanded, ',') {
							etok = strings.TrimSpace(etok)
							if etok == "" {
								continue
							}
							if set, ok := monSets[etok]; ok {
								tr.MonSet = append(tr.MonSet, set...)
								continue
							}
							val, err := mustEval(etok, syms, ctx+".monSet")
							if err != nil {
								return tr, err
							}
							if val >= 0 && val != 0xFFFF {
								tr.MonSet = append(tr.MonSet, uint16(val))
							}
						}
						continue
					}
				}
				val, err := mustEval(tok, syms, ctx+".monSet")
				if err != nil {
					return tr, err
				}
				if val >= 0 && val != 0xFFFF {
					tr.MonSet = append(tr.MonSet, uint16(val))
				}
			}
		} else if set, ok := monSets[v]; ok {
			tr.MonSet = append([]uint16(nil), set...)
		} else {
			return tr, fmt.Errorf("monSet no encontrado en %s: %q", ctx, v)
		}
	}
	return tr, nil
}

func parseFrontierTrainers(path string, syms symTable, monSets map[string][]uint16, pMacros map[string]paramMacro, dst map[uint16]frontierTrainerJSON) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	body, err := extractCArrayBody(stripComments(string(raw)), "gBattleFrontierTrainers[")
	if err != nil {
		return err
	}
	nextIdx := 0
	for _, entry := range splitTopLevel(body, ',') {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		idx, hasIdx, rest := parseIndexedBlock(entry, syms)
		if hasIdx {
			nextIdx = idx
		}
		tr, err := parseFrontierTrainerStruct(rest, syms, monSets, pMacros, fmt.Sprintf("gBattleFrontierTrainers[%d]", nextIdx))
		if err != nil {
			return err
		}
		dst[uint16(nextIdx)] = tr
		nextIdx++
	}
	return nil
}

func parseApprentices(path string, syms symTable) ([]apprenticeTrainerJSON, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	body, err := extractCArrayBody(stripComments(string(raw)), "gApprentices[")
	if err != nil {
		return nil, err
	}
	var out []apprenticeTrainerJSON
	for idx, entry := range splitTopLevel(body, ',') {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		fields := parseStructFields(unwrapBraces(entry))
		var a apprenticeTrainerJSON
		ctx := fmt.Sprintf("gApprentices[%d]", idx)
		if v, ok := fields["id"]; ok {
			id, err := mustEval(v, syms, ctx+".id")
			if err != nil {
				return nil, err
			}
			a.ID = uint8(id)
		}
		if v, ok := fields["otId"]; ok {
			id, err := mustEval(v, syms, ctx+".otId")
			if err != nil {
				return nil, err
			}
			a.OTID = uint16(id)
		}
		if v, ok := fields["facilityClass"]; ok {
			id, err := mustEval(v, syms, ctx+".facilityClass")
			if err != nil {
				return nil, err
			}
			a.FacilityClass = uint8(id)
		}
		if v, ok := fields["name"]; ok {
			names := splitTopLevel(unwrapBraces(v), ',')
			for i := 0; i < len(names) && i < 6; i++ {
				a.Names[i] = parseCString(names[i])
			}
		}
		if v, ok := fields["species"]; ok {
			sps := splitTopLevel(unwrapBraces(v), ',')
			for i := 0; i < len(sps) && i < 10; i++ {
				sp, err := mustEval(sps[i], syms, ctx+".species")
				if err != nil {
					return nil, err
				}
				a.Species[i] = uint16(sp)
			}
		}
		if v, ok := fields["speechLost"]; ok {
			sp, err := parseSpeech6(v, syms, ctx+".speechLost")
			if err != nil {
				return nil, err
			}
			a.SpeechLost = sp
		}
		out = append(out, a)
	}
	return out, nil
}

var reTentMonSet = regexp.MustCompile(`const\s+u16\s+(g[A-Za-z0-9_]+TrainerMons_[A-Za-z0-9_]+)\[\]\s*=\s*\{([^}]*)\}`)

func parseBattleTents(path string, syms symTable) (battleTentCatalogJSON, error) {
	var cat battleTentCatalogJSON
	raw, err := os.ReadFile(path)
	if err != nil {
		return cat, err
	}
	cleaned := stripComments(string(raw))

	monSets := make(map[string][]uint16)
	for _, m := range reTentMonSet.FindAllStringSubmatch(cleaned, -1) {
		name := m[1]
		var ids []uint16
		for _, tok := range splitTopLevel(m[2], ',') {
			v, err := mustEval(tok, syms, name)
			if err != nil {
				return cat, err
			}
			if v >= 0 && v != 0xFFFF {
				ids = append(ids, uint16(v))
			}
		}
		monSets[name] = ids
	}

	parseTrainersSlice := func(anchor string) ([]frontierTrainerJSON, error) {
		body, err := extractCArrayBody(cleaned, anchor)
		if err != nil {
			return nil, err
		}
		m := make(map[int]frontierTrainerJSON)
		maxIdx := -1
		nextIdx := 0
		for _, entry := range splitTopLevel(body, ',') {
			if strings.TrimSpace(entry) == "" {
				continue
			}
			idx, hasIdx, rest := parseIndexedBlock(entry, syms)
			if hasIdx {
				nextIdx = idx
			}
			tr, err := parseFrontierTrainerStruct(rest, syms, monSets, nil, fmt.Sprintf("%s[%d]", anchor, nextIdx))
			if err != nil {
				return nil, err
			}
			m[nextIdx] = tr
			if nextIdx > maxIdx {
				maxIdx = nextIdx
			}
			nextIdx++
		}
		out := make([]frontierTrainerJSON, maxIdx+1)
		for k, v := range m {
			out[k] = v
		}
		return out, nil
	}

	parseMonsSlice := func(anchor string) ([]trainerMonJSON, error) {
		body, err := extractCArrayBody(cleaned, anchor)
		if err != nil {
			return nil, err
		}
		m := make(map[int]trainerMonJSON)
		maxIdx := -1
		nextIdx := 0
		for _, entry := range splitTopLevel(body, ',') {
			if strings.TrimSpace(entry) == "" {
				continue
			}
			idx, hasIdx, rest := parseIndexedBlock(entry, syms)
			if hasIdx {
				nextIdx = idx
			}
			mon, err := parseTrainerMonStruct(rest, syms, fmt.Sprintf("%s[%d]", anchor, nextIdx))
			if err != nil {
				return nil, err
			}
			m[nextIdx] = mon
			if nextIdx > maxIdx {
				maxIdx = nextIdx
			}
			nextIdx++
		}
		out := make([]trainerMonJSON, maxIdx+1)
		for k, v := range m {
			out[k] = v
		}
		return out, nil
	}

	if cat.SlateportTrainers, err = parseTrainersSlice("gSlateportBattleTentTrainers["); err != nil {
		return cat, err
	}
	if cat.SlateportMons, err = parseMonsSlice("gSlateportBattleTentMons["); err != nil {
		return cat, err
	}
	if cat.VerdanturfTrainers, err = parseTrainersSlice("gVerdanturfBattleTentTrainers["); err != nil {
		return cat, err
	}
	if cat.VerdanturfMons, err = parseMonsSlice("gVerdanturfBattleTentMons["); err != nil {
		return cat, err
	}
	if cat.FallarborTrainers, err = parseTrainersSlice("gFallarborBattleTentTrainers["); err != nil {
		return cat, err
	}
	if cat.FallarborMons, err = parseMonsSlice("gFallarborBattleTentMons["); err != nil {
		return cat, err
	}
	return cat, nil
}

func parsePyramidWildRounds(path, prefix string, syms symTable) ([][]pyramidWildMonJSON, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cleaned := stripComments(string(raw))
	var rounds [][]pyramidWildMonJSON
	for r := 1; r <= 20; r++ {
		anchor := fmt.Sprintf("%s_Round%d[]", prefix, r)
		body, err := extractCArrayBody(cleaned, anchor)
		if err != nil {
			return nil, err
		}
		var list []pyramidWildMonJSON
		for idx, entry := range splitTopLevel(body, ',') {
			if strings.TrimSpace(entry) == "" {
				continue
			}
			fields := parseStructFields(unwrapBraces(entry))
			var wm pyramidWildMonJSON
			ctx := fmt.Sprintf("%s[%d]", anchor, idx)
			if v, ok := fields["species"]; ok {
				val, err := mustEval(v, syms, ctx+".species")
				if err != nil {
					return nil, err
				}
				wm.Species = uint16(val)
			}
			if v, ok := fields["lvl"]; ok {
				val, err := mustEval(v, syms, ctx+".lvl")
				if err != nil {
					return nil, err
				}
				wm.Level = uint8(val)
			}
			if v, ok := fields["abilityNum"]; ok {
				val, err := mustEval(v, syms, ctx+".abilityNum")
				if err != nil {
					return nil, err
				}
				wm.AbilityNum = uint8(val)
			}
			if v, ok := fields["moves"]; ok {
				mvs := splitTopLevel(unwrapBraces(v), ',')
				for i := 0; i < len(mvs) && i < 4; i++ {
					val, err := mustEval(mvs[i], syms, ctx+".moves")
					if err != nil {
						return nil, err
					}
					wm.Moves[i] = uint16(val)
				}
			}
			list = append(list, wm)
		}
		rounds = append(rounds, list)
	}
	return rounds, nil
}

var reStaticU16Array = regexp.MustCompile(`static\s+const\s+u16\s+(s[A-Za-z0-9_]+)\[\]\s*=\s*\{([^}]*)\}`)

func parsePyramidWildCatalog(pbhDir string, syms symTable) (pyramidWildCatalogJSON, error) {
	var cat pyramidWildCatalogJSON
	var err error
	if cat.Level50Rounds, err = parsePyramidWildRounds(
		filepath.Join(pbhDir, "src/data/battle_frontier/battle_pyramid_level_50_wild_mons.h"),
		"sLevel50WildMons", syms,
	); err != nil {
		return cat, err
	}
	if cat.OpenLevelRounds, err = parsePyramidWildRounds(
		filepath.Join(pbhDir, "src/data/battle_frontier/battle_pyramid_open_level_wild_mons.h"),
		"sOpenLevelWildMons", syms,
	); err != nil {
		return cat, err
	}

	reqPath := filepath.Join(pbhDir, "src/data/battle_frontier/battle_pyramid_wild_requirements.h")
	raw, err := os.ReadFile(reqPath)
	if err != nil {
		return cat, err
	}
	cleaned := stripComments(string(raw))

	u16Arrays := make(map[string][]uint16)
	for _, m := range reStaticU16Array.FindAllStringSubmatch(cleaned, -1) {
		var vals []uint16
		for _, tok := range splitTopLevel(m[2], ',') {
			v, err := mustEval(tok, syms, m[1])
			if err != nil {
				return cat, err
			}
			vals = append(vals, uint16(v))
		}
		u16Arrays[m[1]] = vals
	}

	body, err := extractCArrayBody(cleaned, "sBattlePyramidRequirementsByRound[]")
	if err != nil {
		return cat, err
	}
	for idx, entry := range splitTopLevel(body, ',') {
		if strings.TrimSpace(entry) == "" {
			continue
		}
		_, _, rest := parseIndexedBlock(entry, syms)
		fields := parseStructFields(unwrapBraces(rest))
		var req pyramidRequirementJSON
		ctx := fmt.Sprintf("sBattlePyramidRequirementsByRound[%d]", idx)
		if v, ok := fields["type"]; ok {
			val, err := mustEval(v, syms, ctx+".type")
			if err != nil {
				return cat, err
			}
			req.Type = uint8(val)
		}
		if v, ok := fields["moves"]; ok {
			req.Moves = append([]uint16(nil), u16Arrays[strings.TrimSpace(v)]...)
		}
		if v, ok := fields["evoItems"]; ok {
			req.EvoItems = append([]uint16(nil), u16Arrays[strings.TrimSpace(v)]...)
		}
		if v, ok := fields["abilities"]; ok {
			for _, tok := range splitTopLevel(unwrapBraces(v), ',') {
				val, err := mustEval(tok, syms, ctx+".abilities")
				if err != nil {
					return cat, err
				}
				if val != 0 {
					req.Abilities = append(req.Abilities, uint16(val))
				}
			}
		}
		cat.Requirements = append(cat.Requirements, req)
	}
	return cat, nil
}

func parseTrainerHill(pbhDir string, syms symTable) ([]trainerHillModeJSON, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src/data/battle_frontier/trainer_hill.h"))
	if err != nil {
		return nil, err
	}
	cleaned := stripComments(string(raw))

	modes := []struct {
		modeID uint8
		suffix string
	}{
		{0, "Normal"},
		{1, "Variety"},
		{2, "Unique"},
		{3, "Expert"},
	}

	var out []trainerHillModeJSON
	for _, mc := range modes {
		chBody, err := extractCArrayBody(cleaned, "sChallenge_"+mc.suffix)
		if err != nil {
			return nil, err
		}
		chFields := parseStructFields(chBody)
		numTrainers, err := mustEval(chFields["numTrainers"], syms, "sChallenge_"+mc.suffix+".numTrainers")
		if err != nil {
			return nil, err
		}
		numFloors, err := mustEval(chFields["numFloors"], syms, "sChallenge_"+mc.suffix+".numFloors")
		if err != nil {
			return nil, err
		}
		checksum, err := mustEval(chFields["checksum"], syms, "sChallenge_"+mc.suffix+".checksum")
		if err != nil {
			return nil, err
		}

		flBody, err := extractCArrayBody(cleaned, "sFloors_"+mc.suffix)
		if err != nil {
			return nil, err
		}
		var floors []trainerHillFloorJSON
		for flIdx, flEntry := range splitTopLevel(flBody, ',') {
			if strings.TrimSpace(flEntry) == "" {
				continue
			}
			_, _, flRest := parseIndexedBlock(flEntry, syms)
			flFields := parseStructFields(unwrapBraces(flRest))
			var fl trainerHillFloorJSON
			flCtx := fmt.Sprintf("sFloors_%s[%d]", mc.suffix, flIdx)

			if v, ok := flFields["trainerNum1"]; ok {
				n, err := mustEval(v, syms, flCtx+".trainerNum1")
				if err != nil {
					return nil, err
				}
				fl.TrainerNum1 = uint8(n)
			}
			if v, ok := flFields["trainerNum2"]; ok {
				n, err := mustEval(v, syms, flCtx+".trainerNum2")
				if err != nil {
					return nil, err
				}
				fl.TrainerNum2 = uint8(n)
			}
			if v, ok := flFields["trainers"]; ok {
				for tIdx, tEntry := range splitTopLevel(unwrapBraces(v), ',') {
					if tIdx >= 2 || strings.TrimSpace(tEntry) == "" {
						continue
					}
					_, _, tRest := parseIndexedBlock(tEntry, syms)
					tr, err := parseTrainerHillTrainer(tRest, syms, fmt.Sprintf("%s.trainers[%d]", flCtx, tIdx))
					if err != nil {
						return nil, err
					}
					fl.Trainers[tIdx] = tr
				}
			}
			if v, ok := flFields["map"]; ok {
				m, err := parseTrainerHillMap(pbhDir, v, syms, flCtx+".map")
				if err != nil {
					return nil, err
				}
				fl.Map = m
			}
			floors = append(floors, fl)
		}

		out = append(out, trainerHillModeJSON{
			Mode:        mc.modeID,
			NumTrainers: uint8(numTrainers),
			NumFloors:   uint8(numFloors),
			Checksum:    uint32(checksum),
			Floors:      floors,
		})
	}
	return out, nil
}

func parseTrainerHillTrainer(body string, syms symTable, ctx string) (trainerHillTrainerJSON, error) {
	var tr trainerHillTrainerJSON
	fields := parseStructFields(unwrapBraces(body))
	if v, ok := fields["name"]; ok {
		tr.Name = parseCString(v)
	}
	if v, ok := fields["facilityClass"]; ok {
		id, err := mustEval(v, syms, ctx+".facilityClass")
		if err != nil {
			return tr, err
		}
		tr.FacilityClass = uint8(id)
	}
	var err error
	if v, ok := fields["speechBefore"]; ok {
		if tr.SpeechBefore, err = parseSpeech6(v, syms, ctx+".speechBefore"); err != nil {
			return tr, err
		}
	}
	if v, ok := fields["speechWin"]; ok {
		if tr.SpeechWin, err = parseSpeech6(v, syms, ctx+".speechWin"); err != nil {
			return tr, err
		}
	}
	if v, ok := fields["speechLose"]; ok {
		if tr.SpeechLose, err = parseSpeech6(v, syms, ctx+".speechLose"); err != nil {
			return tr, err
		}
	}
	if v, ok := fields["speechAfter"]; ok {
		if tr.SpeechAfter, err = parseSpeech6(v, syms, ctx+".speechAfter"); err != nil {
			return tr, err
		}
	}
	if v, ok := fields["mons"]; ok {
		for mIdx, mEntry := range splitTopLevel(unwrapBraces(v), ',') {
			if mIdx >= 6 || strings.TrimSpace(mEntry) == "" {
				continue
			}
			_, _, mRest := parseIndexedBlock(mEntry, syms)
			mon, err := parseTrainerHillMon(mRest, syms, fmt.Sprintf("%s.mons[%d]", ctx, mIdx))
			if err != nil {
				return tr, err
			}
			tr.Mons[mIdx] = mon
		}
	}
	return tr, nil
}

func parseTrainerHillMon(body string, syms symTable, ctx string) (trainerHillMonJSON, error) {
	var m trainerHillMonJSON
	fields := parseStructFields(unwrapBraces(body))
	evalField := func(name string) (int64, bool, error) {
		v, ok := fields[name]
		if !ok {
			return 0, false, nil
		}
		val, err := mustEval(v, syms, ctx+"."+name)
		return val, true, err
	}
	if val, ok, err := evalField("species"); err != nil {
		return m, err
	} else if ok {
		m.Species = uint16(val)
	}
	if val, ok, err := evalField("heldItem"); err != nil {
		return m, err
	} else if ok {
		m.HeldItem = uint16(val)
	}
	if v, ok := fields["moves"]; ok {
		for i, tok := range splitTopLevel(unwrapBraces(v), ',') {
			if i >= 4 {
				break
			}
			val, err := mustEval(tok, syms, ctx+".moves")
			if err != nil {
				return m, err
			}
			m.Moves[i] = uint16(val)
		}
	}
	if val, ok, err := evalField("level"); err != nil {
		return m, err
	} else if ok {
		m.Level = uint8(val)
	}
	if val, ok, err := evalField("ppBonuses"); err != nil {
		return m, err
	} else if ok {
		m.PPBonuses = uint8(val)
	}
	evNames := [6]string{"hpEV", "attackEV", "defenseEV", "speedEV", "spAttackEV", "spDefenseEV"}
	for i, fn := range evNames {
		if val, ok, err := evalField(fn); err != nil {
			return m, err
		} else if ok {
			m.EVs[i] = uint8(val)
		}
	}
	ivNames := [6]string{"hpIV", "attackIV", "defenseIV", "speedIV", "spAttackIV", "spDefenseIV"}
	for i, fn := range ivNames {
		if val, ok, err := evalField(fn); err != nil {
			return m, err
		} else if ok {
			m.IVs[i] = uint8(val)
		}
	}
	if val, ok, err := evalField("otId"); err != nil {
		return m, err
	} else if ok {
		m.OTID = uint32(val)
	}
	if val, ok, err := evalField("abilityNum"); err != nil {
		return m, err
	} else if ok {
		m.AbilityNum = uint8(val)
	}
	if val, ok, err := evalField("personality"); err != nil {
		return m, err
	} else if ok {
		m.Personality = uint32(val)
	}
	if val, ok, err := evalField("friendship"); err != nil {
		return m, err
	} else if ok {
		m.Friendship = uint8(val)
	}
	if v, ok := fields["nickname"]; ok {
		m.Nickname = parseCString(v)
	}
	return m, nil
}

func parseTrainerHillMap(pbhDir, body string, syms symTable, ctx string) (trainerHillFloorMapJSON, error) {
	var fm trainerHillFloorMapJSON
	fields := parseStructFields(unwrapBraces(body))
	if v, ok := fields["metatileData"]; ok {
		rel := parseCString(v)
		if rel != "" {
			raw, err := os.ReadFile(filepath.Join(pbhDir, rel))
			if err != nil {
				return fm, fmt.Errorf("%s.metatileData: %w", ctx, err)
			}
			fm.MetatileData = raw
		}
	}
	if v, ok := fields["collisionData"]; ok {
		rel := parseCString(v)
		if rel != "" {
			raw, err := os.ReadFile(filepath.Join(pbhDir, rel))
			if err != nil {
				return fm, fmt.Errorf("%s.collisionData: %w", ctx, err)
			}
			fm.CollisionData = make([]uint16, len(raw)/2)
			for i := range fm.CollisionData {
				fm.CollisionData[i] = binary.LittleEndian.Uint16(raw[i*2 : i*2+2])
			}
		}
	}
	if v, ok := fields["trainerCoords"]; ok {
		coords := splitTopLevel(unwrapBraces(v), ',')
		for i := 0; i < len(coords) && i < 2; i++ {
			val, err := mustEval(coords[i], syms, ctx+".trainerCoords")
			if err != nil {
				return fm, err
			}
			fm.TrainerCoords[i] = uint8(val)
		}
	}
	if v, ok := fields["trainerDirections"]; ok {
		val, err := mustEval(v, syms, ctx+".trainerDirections")
		if err != nil {
			return fm, err
		}
		fm.TrainerDirections = uint8(val)
	}
	if v, ok := fields["trainerRanges"]; ok {
		val, err := mustEval(v, syms, ctx+".trainerRanges")
		if err != nil {
			return fm, err
		}
		fm.TrainerRanges = uint8(val)
	}
	return fm, nil
}

func parseExchangeCorner(path string, syms symTable) (exchangeCornerJSON, error) {
	var ex exchangeCornerJSON
	raw, err := os.ReadFile(path)
	if err != nil {
		return ex, err
	}
	cleaned := stripComments(string(raw))

	readU16List := func(anchor string) ([]uint16, error) {
		body, err := extractCArrayBody(cleaned, anchor)
		if err != nil {
			return nil, err
		}
		var out []uint16
		for _, tok := range splitTopLevel(body, ',') {
			v, err := mustEval(tok, syms, anchor)
			if err != nil {
				return nil, err
			}
			if v == 0xFFFF {
				break
			}
			out = append(out, uint16(v))
		}
		return out, nil
	}

	d1, err := readU16List("sFrontierExchangeCorner_Decor1[]")
	if err != nil {
		return ex, err
	}
	for _, v := range d1 {
		ex.Decor1 = append(ex.Decor1, uint8(v))
	}
	d2, err := readU16List("sFrontierExchangeCorner_Decor2[]")
	if err != nil {
		return ex, err
	}
	for _, v := range d2 {
		ex.Decor2 = append(ex.Decor2, uint8(v))
	}
	if ex.Vitamins, err = readU16List("sFrontierExchangeCorner_Vitamins[]"); err != nil {
		return ex, err
	}
	if ex.HoldItems, err = readU16List("sFrontierExchangeCorner_HoldItems[]"); err != nil {
		return ex, err
	}
	return ex, nil
}
