// Preprocesador C (gcc -E -P), lector de enums PBH y evaluador de expresiones constantes.
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

const beginMarker = "__PBH_CATALOG_BEGIN__"

// basePrelude incluye únicamente headers de configuración y constantes de PBH
// necesarios para resolver todos los #if, macros y enums sin depender de headers generados de ROM.
const basePrelude = `
#define GUARD_CONSTANTS_MAPS_H
#define GUARD_CONSTANTS_REGION_MAP_SECTIONS_H
#define GUARD_CONSTANTS_HEAL_LOCATIONS_H
#define GUARD_CONSTANTS_MAP_EVENT_IDS_H
#define GUARD_CONSTANTS_LAYOUTS_H
#define GUARD_BATTLE_DYNAMAX_H
#define GUARD_BATTLE_ANIM_SCRIPTS_H
#define GUARD_BATTLE_SCRIPTS_H
#define GUARD_BATTLE_H
#define GUARD_BATTLE_MAIN_H
#define GUARD_CONSTANTS_EVENT_OBJECTS_H
#define GUARD_CONSTANTS_EVENT_OBJECT_MOVEMENT_H
#define TRUE 1
#define FALSE 0
#define NULL 0
#define RGB(r, g, b) 0
#define RGB_WHITE 0
#define PALACE_TARGET_STRONGER 0
#define PALACE_TARGET_WEAKER 1
#define PALACE_TARGET_RANDOM 2
#define FORM_SPECIES_END 0xFFFF
#define LEVEL_UP_MOVE_END 0xFFFF
#define MOVE_UNAVAILABLE 0xFFFF
#define POOL_SLOT_DISABLED 0xFF
#define POOL_MEMBER_COUNT_UNLIMITED 0
#define POOL_MEMBER_COUNT_NONE 0xFF
#define min(a, b) ((a) < (b) ? (a) : (b))
#define max(a, b) ((a) > (b) ? (a) : (b))
#define TRAINER_PARTY_IVS(hp, atk, def, speed, spatk, spdef) ((hp) | ((atk) << 5) | ((def) << 10) | ((speed) << 15) | ((spatk) << 20) | ((spdef) << 25))
#define TRAINER_PARTY_EVS(hp, atk, def, speed, spatk, spdef) { hp, atk, def, spatk, spdef, speed }
#include "constants/global.h"
#include "constants/expansion.h"
#include "config/general.h"
#include "config/battle.h"
#include "config/contest.h"
#include "config/pokemon.h"
#include "config/species_enabled.h"
#include "config/item.h"
#include "config/overworld.h"
#include "config/tutoriales.h"
#include "constants/pokemon.h"
#include "constants/pokedex.h"
#include "constants/battle.h"
#include "constants/battle_ai.h"
#include "constants/moves.h"
#include "constants/abilities.h"
#include "constants/battle_move_effects.h"
#include "constants/battle_script_commands.h"
#include "constants/battle_string_ids.h"
#include "constants/battle_factory.h"
#include "constants/battle_z_move_effects.h"
#include "constants/hold_effects.h"
#include "constants/contest.h"
#include "constants/items.h"
#include "constants/item.h"
#include "constants/item_effects.h"
#include "constants/berry.h"
#include "constants/apricorn_tree.h"
#include "constants/pokeball.h"
#include "constants/species.h"
#include "constants/form_change_types.h"
#include "constants/egg_ids.h"
#include "constants/teaching_types.h"
#include "constants/decorations.h"
#include "constants/trainers.h"
#include "constants/opponents.h"
#include "constants/battle_partner.h"
#include "constants/difficulty.h"
#include "constants/weather.h"
#include "constants/rtc.h"
#include "constants/regions.h"
#include "constants/vars.h"
#include "constants/flags.h"
#undef COMPOUND_STRING
#undef COMPOUND_STRING_SIZE_LIMIT
#define _(s) s
#define COMPOUND_STRING(s) s
#define COMPOUND_STRING_SIZE_LIMIT(s, n) s
#define ADDITIONAL_EFFECTS(...) { __VA_ARGS__ }
#define PALACE_STYLE(a, b, c, d) { a, b, c, d }

enum ItemSortType {
    ITEM_TYPE_UNCATEGORIZED,
    ITEM_TYPE_FIELD_USE,
    ITEM_TYPE_LEVEL_UP_ITEM,
    ITEM_TYPE_HEALTH_RECOVERY,
    ITEM_TYPE_STATUS_RECOVERY,
    ITEM_TYPE_PP_RECOVERY,
    ITEM_TYPE_NATURE_MINT,
    ITEM_TYPE_STAT_BOOST_DRINK,
    ITEM_TYPE_STAT_BOOST_FEATHER,
    ITEM_TYPE_STAT_BOOST_MOCHI,
    ITEM_TYPE_BATTLE_ITEM,
    ITEM_TYPE_FLUTE,
    ITEM_TYPE_X_ITEM,
    ITEM_TYPE_AUX_ITEM,
    ITEM_TYPE_EVOLUTION_STONE,
    ITEM_TYPE_EVOLUTION_ITEM,
    ITEM_TYPE_SPECIAL_HELD_ITEM,
    ITEM_TYPE_MEGA_STONE,
    ITEM_TYPE_Z_CRYSTAL,
    ITEM_TYPE_TERA_SHARD,
    ITEM_TYPE_HELD_ITEM,
    ITEM_TYPE_TYPE_BOOST_HELD_ITEM,
    ITEM_TYPE_CONTEST_HELD_ITEM,
    ITEM_TYPE_EV_BOOST_HELD_ITEM,
    ITEM_TYPE_GEM,
    ITEM_TYPE_PLATE,
    ITEM_TYPE_MEMORY,
    ITEM_TYPE_DRIVE,
    ITEM_TYPE_INCENSE,
    ITEM_TYPE_NECTAR,
    ITEM_TYPE_GROWTH,
    ITEM_TYPE_SHARD,
    ITEM_TYPE_SELLABLE,
    ITEM_TYPE_RELIC,
    ITEM_TYPE_FOSSIL,
    ITEM_TYPE_MAIL,
};

enum TrainerBattleType {
    TRAINER_BATTLE_TYPE_SINGLES,
    TRAINER_BATTLE_TYPE_DOUBLES,
};

enum MugshotColor {
    MUGSHOT_COLOR_NONE,
    MUGSHOT_COLOR_PURPLE,
    MUGSHOT_COLOR_GREEN,
    MUGSHOT_COLOR_PINK,
    MUGSHOT_COLOR_BLUE,
    MUGSHOT_COLOR_YELLOW,
    MUGSHOT_COLOR_COUNT,
};

enum PoolRulesets {
    POOL_RULESET_BASIC,
    POOL_RULESET_DOUBLES,
    POOL_RULESET_WEATHER_SINGLES,
    POOL_RULESET_WEATHER_DOUBLES,
    POOL_RULESET_SUPPORT_DOUBLES,
};

enum PoolPickFunctions {
    POOL_PICK_DEFAULT,
    POOL_PICK_LOWEST,
};

enum PoolPruneOptions {
    POOL_PRUNE_NONE,
    POOL_PRUNE_TEST,
    POOL_PRUNE_RANDOM_TAG,
};

enum PoolTags {
    POOL_TAG_LEAD = 0,
    POOL_TAG_ACE = 1,
    POOL_TAG_WEATHER_SETTER = 2,
    POOL_TAG_WEATHER_ABUSER = 3,
    POOL_TAG_SUPPORT = 4,
    POOL_TAG_TAG6 = 5,
    POOL_TAG_TAG7 = 6,
    POOL_TAG_TAG8 = 7,
    POOL_NUM_TAGS = 8,
};

#define MON_POOL_TAG_LEAD           (1 << POOL_TAG_LEAD)
#define MON_POOL_TAG_ACE            (1 << POOL_TAG_ACE)
#define MON_POOL_TAG_WEATHER_SETTER (1 << POOL_TAG_WEATHER_SETTER)
#define MON_POOL_TAG_WEATHER_ABUSER (1 << POOL_TAG_WEATHER_ABUSER)
#define MON_POOL_TAG_SUPPORT        (1 << POOL_TAG_SUPPORT)
#define MON_POOL_TAG_TAG6           (1 << POOL_TAG_TAG6)
#define MON_POOL_TAG_TAG7           (1 << POOL_TAG_TAG7)
#define MON_POOL_TAG_TAG8           (1 << POOL_TAG_TAG8)

enum DecorationPermission {
    DECORPERM_SOLID_FLOOR,
    DECORPERM_PASS_FLOOR,
    DECORPERM_BEHIND_FLOOR,
    DECORPERM_NA_WALL,
    DECORPERM_SPRITE,
};

enum DecorationShape {
    DECORSHAPE_1x1,
    DECORSHAPE_2x1,
    DECORSHAPE_3x1,
    DECORSHAPE_4x2,
    DECORSHAPE_2x2,
    DECORSHAPE_1x2,
    DECORSHAPE_1x3,
    DECORSHAPE_2x4,
    DECORSHAPE_3x3,
    DECORSHAPE_3x2,
};

enum DecorationCategory {
    DECORCAT_DESK,
    DECORCAT_CHAIR,
    DECORCAT_PLANT,
    DECORCAT_ORNAMENT,
    DECORCAT_MAT,
    DECORCAT_POSTER,
    DECORCAT_DOLL,
    DECORCAT_CUSHION,
    DECORCAT_COUNT,
};

enum FusionExtraMoveHandling {
    FORGET_EXTRA_MOVES,
    SWAP_EXTRA_MOVES_KYUREM_WHITE,
    SWAP_EXTRA_MOVES_KYUREM_BLACK,
};

enum ProtectMethod {
    PROTECT_NONE,
    PROTECT_NORMAL,
    PROTECT_SPIKY_SHIELD,
    PROTECT_KINGS_SHIELD,
    PROTECT_BANEFUL_BUNKER,
    PROTECT_BURNING_BULWARK,
    PROTECT_OBSTRUCT,
    PROTECT_SILK_TRAP,
    PROTECT_MAX_GUARD,
    PROTECT_WIDE_GUARD,
    PROTECT_QUICK_GUARD,
    PROTECT_CRAFTY_SHIELD,
    PROTECT_MAT_BLOCK,
};

enum TerrainGroundCheck {
    GROUND_CHECK_NONE,
    GROUND_CHECK_USER,
    GROUND_CHECK_TARGET,
};
`

type preprocessedUnit struct {
	Syms map[string]int64
	Body string
}

// preprocessHeader preprocesa un header/fragmento C contra PBH y devuelve la tabla de símbolos
// de todos los enums resueltos junto con el cuerpo preprocesado tras beginMarker.
func preprocessPBH(pbhDir string, extraBody string) (*preprocessedUnit, error) {
	return preprocessPBHOpts(pbhDir, extraBody, true)
}

func preprocessPBHNoBodyEnums(pbhDir string, extraBody string) (*preprocessedUnit, error) {
	return preprocessPBHOpts(pbhDir, extraBody, false)
}

func preprocessPBHOpts(pbhDir string, extraBody string, parseBodyEnums bool) (*preprocessedUnit, error) {
	input := basePrelude + "\nint " + beginMarker + " = 0;\n" + extraBody + "\n"
	cmd := exec.Command(
		"gcc", "-E", "-P", "-x", "c", "-",
		"-I"+filepath.Join(pbhDir, "include"),
		"-I"+filepath.Join(pbhDir, "include", "gba"),
		"-I"+filepath.Join(pbhDir, "src"),
		"-I"+filepath.Join(pbhDir, "src", "data", "pokemon"),
		"-I"+pbhDir,
	)
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("gcc -E failed: %w\n%s", err, stderr.String())
	}

	full := stdout.String()
	idx := strings.Index(full, beginMarker)
	if idx < 0 {
		return nil, fmt.Errorf("begin marker not found in preprocessed output")
	}
	preludeOut := full[:idx]
	bodyOut := full[idx:]
	// Avanzar tras el ';' de `int __PBH_CATALOG_BEGIN__ = 0;`
	if semi := strings.IndexByte(bodyOut, ';'); semi >= 0 {
		bodyOut = bodyOut[semi+1:]
	}

	syms := make(map[string]int64, 12288)
	if err := loadWorldSymbols(pbhDir, syms); err != nil {
		return nil, fmt.Errorf("load world symbols: %w", err)
	}
	if err := loadSpeciesDefineSymbols(pbhDir, syms); err != nil {
		return nil, fmt.Errorf("load species symbols: %w", err)
	}
	if err := parseEnums(preludeOut, syms); err != nil {
		return nil, fmt.Errorf("parse prelude enums: %w", err)
	}
	if parseBodyEnums {
		if err := parseEnums(bodyOut, syms); err != nil {
			return nil, fmt.Errorf("parse body enums: %w", err)
		}
	}
	return &preprocessedUnit{Syms: syms, Body: bodyOut}, nil
}

// loadWorldSymbols carga los IDs canónicos MAP_* y MAPSEC_* directamente desde PBH
// (idéntico a map_groups_gen.go y region_map_sections_gen.go).
func loadWorldSymbols(pbhDir string, syms map[string]int64) error {
	// 1. MAPSEC_* desde src/data/region_map/region_map_sections.json
	secRaw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "region_map", "region_map_sections.json"))
	if err != nil {
		return err
	}
	var secDoc struct {
		MapSections []struct {
			ID string `json:"id"`
		} `json:"map_sections"`
	}
	if err := json.Unmarshal(secRaw, &secDoc); err != nil {
		return err
	}
	for i, s := range secDoc.MapSections {
		if s.ID != "" {
			syms[s.ID] = int64(i)
		}
	}

	// 2. MAP_* desde data/maps/map_groups.json + data/maps/<MapName>/map.json
	mgRaw, err := os.ReadFile(filepath.Join(pbhDir, "data", "maps", "map_groups.json"))
	if err != nil {
		return err
	}
	var mgMap map[string]json.RawMessage
	if err := json.Unmarshal(mgRaw, &mgMap); err != nil {
		return err
	}
	var groupOrder []string
	if err := json.Unmarshal(mgMap["group_order"], &groupOrder); err != nil {
		return err
	}
	for gIdx, gName := range groupOrder {
		var maps []string
		if err := json.Unmarshal(mgMap[gName], &maps); err != nil {
			continue
		}
		for mIdx, mapDirName := range maps {
			mapID := int64(mIdx | (gIdx << 8))
			mpRaw, err := os.ReadFile(filepath.Join(pbhDir, "data", "maps", mapDirName, "map.json"))
			if err != nil {
				continue
			}
			var mp struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal(mpRaw, &mp); err == nil && mp.ID != "" {
				syms[mp.ID] = mapID
			}
		}
	}
	return nil
}

// loadSpeciesDefineSymbols carga los #define SPECIES_* de include/constants/species.h en syms
// (necesario para resolver nombres simbólicos en JSON de PBH como wild_encounters.json).
func loadSpeciesDefineSymbols(pbhDir string, syms map[string]int64) error {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "include", "constants", "species.h"))
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = line[:idx]
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "#define" || !strings.HasPrefix(fields[1], "SPECIES_") {
			continue
		}
		name := fields[1]
		exprToks := tokenizeC(strings.Join(fields[2:], " "))
		if val, err := evalConstTokens(exprToks, syms); err == nil {
			syms[name] = val
		}
	}
	return nil
}
// y llena syms con sus valores enteros exactos.
func parseEnums(src string, syms map[string]int64) error {
	toks := tokenizeC(src)
	i := 0
	for i < len(toks) {
		if toks[i].kind == tokIdent && toks[i].val == "enum" {
			i++
			// Saltar posibles __attribute__((...)) y nombre del enum
			for i < len(toks) && toks[i].val != "{" && toks[i].val != ";" {
				if toks[i].val == "(" {
					depth := 1
					i++
					for i < len(toks) && depth > 0 {
						if toks[i].val == "(" {
							depth++
						} else if toks[i].val == ")" {
							depth--
						}
						i++
					}
					continue
				}
				i++
			}
			if i >= len(toks) || toks[i].val != "{" {
				continue
			}
			i++ // '{'
			var nextVal int64
			for i < len(toks) && toks[i].val != "}" {
				if toks[i].kind != tokIdent {
					i++
					continue
				}
				name := toks[i].val
				i++
				if i < len(toks) && toks[i].val == "=" {
					i++
					start := i
					depth := 0
					for i < len(toks) {
						v := toks[i].val
						if v == "(" || v == "{" || v == "[" {
							depth++
						} else if v == ")" || v == "]" {
							depth--
						} else if v == "}" && depth == 0 {
							break
						} else if v == "," && depth == 0 {
							break
						}
						i++
					}
					val, err := evalConstTokens(toks[start:i], syms)
					if err != nil {
						return fmt.Errorf("enum %s: %w", name, err)
					}
					nextVal = val
				}
				syms[name] = nextVal
				nextVal++
				if i < len(toks) && toks[i].val == "," {
					i++
				}
			}
			if i < len(toks) && toks[i].val == "}" {
				i++
			}
			continue
		}
		i++
	}
	return nil
}

// --- Tokenizador C ligero y evaluador de expresiones constantes ---

type tokKind uint8

const (
	tokEOF tokKind = iota
	tokIdent
	tokNumber
	tokString
	tokPunct
)

type cToken struct {
	kind tokKind
	val  string
}

func tokenizeC(src string) []cToken {
	var out []cToken
	n := len(src)
	i := 0
	for i < n {
		c := src[i]
		if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' || c == '\v' {
			i++
			continue
		}
		// Comentarios por si quedó alguno
		if c == '/' && i+1 < n && src[i+1] == '/' {
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i += 2
			continue
		}
		// Literal de cadena C
		if c == '"' {
			start := i
			i++
			for i < n && src[i] != '"' {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				i++
			}
			if i < n {
				i++
			}
			out = append(out, cToken{kind: tokString, val: src[start:i]})
			continue
		}
		// Literal de carácter
		if c == '\'' {
			start := i
			i++
			for i < n && src[i] != '\'' {
				if src[i] == '\\' && i+1 < n {
					i += 2
					continue
				}
				i++
			}
			if i < n {
				i++
			}
			out = append(out, cToken{kind: tokNumber, val: src[start:i]})
			continue
		}
		// Identificador
		if c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			start := i
			i++
			for i < n && (src[i] == '_' || (src[i] >= 'a' && src[i] <= 'z') || (src[i] >= 'A' && src[i] <= 'Z') || (src[i] >= '0' && src[i] <= '9')) {
				i++
			}
			out = append(out, cToken{kind: tokIdent, val: src[start:i]})
			continue
		}
		// Número (decimal, flotante simple como 12.5, hex, octal, sufijos u/U/l/L)
		if c >= '0' && c <= '9' {
			start := i
			i++
			for i < n && (unicode.IsLetter(rune(src[i])) || unicode.IsDigit(rune(src[i])) || src[i] == '_' || src[i] == '.') {
				i++
			}
			out = append(out, cToken{kind: tokNumber, val: src[start:i]})
			continue
		}
		// Operadores de 2 caracteres
		if i+1 < n {
			two := src[i : i+2]
			switch two {
			case "==", "!=", "<=", ">=", "<<", ">>", "&&", "||", "->":
				out = append(out, cToken{kind: tokPunct, val: two})
				i += 2
				continue
			}
		}
		out = append(out, cToken{kind: tokPunct, val: src[i : i+1]})
		i++
	}
	return out
}

type exprParser struct {
	toks []cToken
	pos  int
	syms map[string]int64
}

func evalConstTokens(toks []cToken, syms map[string]int64) (int64, error) {
	if len(toks) == 0 {
		return 0, fmt.Errorf("empty expression")
	}
	for _, t := range toks {
		if t.kind == tokNumber && strings.ContainsRune(t.val, '.') {
			f, err := evalFloatTokens(toks, syms)
			if err != nil {
				return 0, err
			}
			return int64(f), nil
		}
	}
	p := &exprParser{toks: toks, syms: syms}
	v, err := p.parseTernary()
	if err != nil {
		return 0, err
	}
	if p.pos != len(p.toks) {
		return 0, fmt.Errorf("unexpected trailing token %q in expression", p.toks[p.pos].val)
	}
	return v, nil
}

// evalFloatTokens evalúa expresiones constantes con literales flotantes (p. ej. PERCENT_FEMALE(12.5)).
func evalFloatTokens(toks []cToken, syms map[string]int64) (float64, error) {
	p := &floatExprParser{toks: toks, syms: syms}
	v, err := p.parseTernary()
	if err != nil {
		return 0, err
	}
	if p.pos != len(p.toks) {
		return 0, fmt.Errorf("unexpected trailing token %q in float expression", p.toks[p.pos].val)
	}
	return v, nil
}

type floatExprParser struct {
	toks []cToken
	pos  int
	syms map[string]int64
}

func (p *floatExprParser) peek() cToken {
	if p.pos >= len(p.toks) {
		return cToken{kind: tokEOF}
	}
	return p.toks[p.pos]
}

func (p *floatExprParser) next() cToken {
	t := p.peek()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *floatExprParser) parseTernary() (float64, error) {
	cond, err := p.parseRel()
	if err != nil {
		return 0, err
	}
	if p.peek().val == "?" {
		p.next()
		tv, err := p.parseTernary()
		if err != nil {
			return 0, err
		}
		if p.peek().val != ":" {
			return 0, fmt.Errorf("expected ':' in float ternary")
		}
		p.next()
		fv, err := p.parseTernary()
		if err != nil {
			return 0, err
		}
		if cond != 0 {
			return tv, nil
		}
		return fv, nil
	}
	return cond, nil
}

func (p *floatExprParser) parseRel() (float64, error) {
	v, err := p.parseAdd()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "<" || p.peek().val == "<=" || p.peek().val == ">" || p.peek().val == ">=" {
		op := p.next().val
		r, err := p.parseAdd()
		if err != nil {
			return 0, err
		}
		var ok bool
		switch op {
		case "<":
			ok = v < r
		case "<=":
			ok = v <= r
		case ">":
			ok = v > r
		case ">=":
			ok = v >= r
		}
		if ok {
			v = 1
		} else {
			v = 0
		}
	}
	return v, nil
}

func (p *floatExprParser) parseAdd() (float64, error) {
	v, err := p.parseMul()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "+" || p.peek().val == "-" {
		op := p.next().val
		r, err := p.parseMul()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			v += r
		} else {
			v -= r
		}
	}
	return v, nil
}

func (p *floatExprParser) parseMul() (float64, error) {
	v, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "*" || p.peek().val == "/" {
		op := p.next().val
		r, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if op == "*" {
			v *= r
		} else {
			if r == 0 {
				return 0, fmt.Errorf("float division by zero")
			}
			v /= r
		}
	}
	return v, nil
}

func (p *floatExprParser) parseUnary() (float64, error) {
	switch p.peek().val {
	case "+":
		p.next()
		return p.parseUnary()
	case "-":
		p.next()
		v, err := p.parseUnary()
		return -v, err
	case "(":
		p.next()
		v, err := p.parseTernary()
		if err != nil {
			return 0, err
		}
		if p.peek().val != ")" {
			return 0, fmt.Errorf("expected ')' in float expr")
		}
		p.next()
		return v, nil
	}
	t := p.next()
	switch t.kind {
	case tokNumber:
		s := strings.TrimRight(t.val, "fFlLuU")
		if strings.ContainsRune(s, '.') {
			return strconv.ParseFloat(s, 64)
		}
		iv, err := parseCIntLiteral(t.val)
		return float64(iv), err
	case tokIdent:
		if v, ok := p.syms[t.val]; ok {
			return float64(v), nil
		}
		return 0, fmt.Errorf("unknown identifier %q in float expr", t.val)
	default:
		return 0, fmt.Errorf("unexpected token %q in float expr", t.val)
	}
}

func (p *exprParser) peek() cToken {
	if p.pos >= len(p.toks) {
		return cToken{kind: tokEOF}
	}
	return p.toks[p.pos]
}

func (p *exprParser) next() cToken {
	t := p.peek()
	if p.pos < len(p.toks) {
		p.pos++
	}
	return t
}

func (p *exprParser) parseTernary() (int64, error) {
	cond, err := p.parseLogOr()
	if err != nil {
		return 0, err
	}
	if p.peek().val == "?" {
		p.next()
		thenVal, err := p.parseTernary()
		if err != nil {
			return 0, err
		}
		if p.peek().val != ":" {
			return 0, fmt.Errorf("expected ':' in ternary, got %q", p.peek().val)
		}
		p.next()
		elseVal, err := p.parseTernary()
		if err != nil {
			return 0, err
		}
		if cond != 0 {
			return thenVal, nil
		}
		return elseVal, nil
	}
	return cond, nil
}

func (p *exprParser) parseLogOr() (int64, error) {
	v, err := p.parseLogAnd()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "||" {
		p.next()
		r, err := p.parseLogAnd()
		if err != nil {
			return 0, err
		}
		if v != 0 || r != 0 {
			v = 1
		} else {
			v = 0
		}
	}
	return v, nil
}

func (p *exprParser) parseLogAnd() (int64, error) {
	v, err := p.parseBitOr()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "&&" {
		p.next()
		r, err := p.parseBitOr()
		if err != nil {
			return 0, err
		}
		if v != 0 && r != 0 {
			v = 1
		} else {
			v = 0
		}
	}
	return v, nil
}

func (p *exprParser) parseBitOr() (int64, error) {
	v, err := p.parseBitXor()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "|" {
		p.next()
		r, err := p.parseBitXor()
		if err != nil {
			return 0, err
		}
		v |= r
	}
	return v, nil
}

func (p *exprParser) parseBitXor() (int64, error) {
	v, err := p.parseBitAnd()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "^" {
		p.next()
		r, err := p.parseBitAnd()
		if err != nil {
			return 0, err
		}
		v ^= r
	}
	return v, nil
}

func (p *exprParser) parseBitAnd() (int64, error) {
	v, err := p.parseEquality()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "&" {
		p.next()
		r, err := p.parseEquality()
		if err != nil {
			return 0, err
		}
		v &= r
	}
	return v, nil
}

func (p *exprParser) parseEquality() (int64, error) {
	v, err := p.parseRel()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "==" || p.peek().val == "!=" {
		op := p.next().val
		r, err := p.parseRel()
		if err != nil {
			return 0, err
		}
		if (op == "==" && v == r) || (op == "!=" && v != r) {
			v = 1
		} else {
			v = 0
		}
	}
	return v, nil
}

func (p *exprParser) parseRel() (int64, error) {
	v, err := p.parseShift()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "<" || p.peek().val == "<=" || p.peek().val == ">" || p.peek().val == ">=" {
		op := p.next().val
		r, err := p.parseShift()
		if err != nil {
			return 0, err
		}
		var ok bool
		switch op {
		case "<":
			ok = v < r
		case "<=":
			ok = v <= r
		case ">":
			ok = v > r
		case ">=":
			ok = v >= r
		}
		if ok {
			v = 1
		} else {
			v = 0
		}
	}
	return v, nil
}

func (p *exprParser) parseShift() (int64, error) {
	v, err := p.parseAdd()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "<<" || p.peek().val == ">>" {
		op := p.next().val
		r, err := p.parseAdd()
		if err != nil {
			return 0, err
		}
		if op == "<<" {
			v = int64(uint64(v) << uint(r))
		} else {
			v = int64(uint64(v) >> uint(r))
		}
	}
	return v, nil
}

func (p *exprParser) parseAdd() (int64, error) {
	v, err := p.parseMul()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "+" || p.peek().val == "-" {
		op := p.next().val
		r, err := p.parseMul()
		if err != nil {
			return 0, err
		}
		if op == "+" {
			v += r
		} else {
			v -= r
		}
	}
	return v, nil
}

func (p *exprParser) parseMul() (int64, error) {
	v, err := p.parseUnary()
	if err != nil {
		return 0, err
	}
	for p.peek().val == "*" || p.peek().val == "/" || p.peek().val == "%" {
		op := p.next().val
		r, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		switch op {
		case "*":
			v *= r
		case "/":
			if r == 0 {
				return 0, fmt.Errorf("division by zero")
			}
			v /= r
		case "%":
			if r == 0 {
				return 0, fmt.Errorf("modulo by zero")
			}
			v %= r
		}
	}
	return v, nil
}

func (p *exprParser) parseUnary() (int64, error) {
	t := p.peek()
	switch t.val {
	case "+":
		p.next()
		return p.parseUnary()
	case "-":
		p.next()
		v, err := p.parseUnary()
		return -v, err
	case "~":
		p.next()
		v, err := p.parseUnary()
		return ^v, err
	case "!":
		p.next()
		v, err := p.parseUnary()
		if err != nil {
			return 0, err
		}
		if v == 0 {
			return 1, nil
		}
		return 0, nil
	case "(":
		// Manejar casts simples de C como `(u32)(...)` o `(s8)-1` o `(const u8 *)...`
		if p.looksLikeCast() {
			p.skipCast()
			return p.parseUnary()
		}
		p.next()
		v, err := p.parseTernary()
		if err != nil {
			return 0, err
		}
		if p.peek().val != ")" {
			return 0, fmt.Errorf("expected ')', got %q", p.peek().val)
		}
		p.next()
		return v, nil
	}
	return p.parsePrimary()
}

func (p *exprParser) looksLikeCast() bool {
	if p.pos+2 >= len(p.toks) || p.toks[p.pos].val != "(" {
		return false
	}
	first := p.toks[p.pos+1]
	if first.kind != tokIdent {
		return false
	}
	switch first.val {
	case "const", "unsigned", "signed", "struct", "enum", "void",
		"u8", "u16", "u32", "u64", "s8", "s16", "s32", "s64",
		"int", "char", "short", "long", "uint8_t", "uint16_t", "uint32_t", "int8_t", "int16_t", "int32_t", "bool8":
		return true
	}
	return false
}

func (p *exprParser) skipCast() {
	depth := 0
	for p.pos < len(p.toks) {
		v := p.next().val
		if v == "(" {
			depth++
		} else if v == ")" {
			depth--
			if depth == 0 {
				return
			}
		}
	}
}

func (p *exprParser) parsePrimary() (int64, error) {
	t := p.next()
	switch t.kind {
	case tokNumber:
		return parseCIntLiteral(t.val)
	case tokIdent:
		if v, ok := p.syms[t.val]; ok {
			return v, nil
		}
		return 0, fmt.Errorf("unknown identifier %q", t.val)
	default:
		return 0, fmt.Errorf("unexpected token %q in constant expression", t.val)
	}
}

func parseCIntLiteral(lit string) (int64, error) {
	if strings.HasPrefix(lit, "'") && strings.HasSuffix(lit, "'") && len(lit) >= 3 {
		u, err := strconv.Unquote(lit)
		if err != nil {
			return 0, err
		}
		return int64([]rune(u)[0]), nil
	}
	s := strings.TrimRight(lit, "uUlL")
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		u, err := strconv.ParseUint(s[2:], 16, 64)
		return int64(u), err
	}
	if strings.HasPrefix(s, "0b") || strings.HasPrefix(s, "0B") {
		u, err := strconv.ParseUint(s[2:], 2, 64)
		return int64(u), err
	}
	if len(s) > 1 && s[0] == '0' {
		u, err := strconv.ParseUint(s[1:], 8, 64)
		return int64(u), err
	}
	u, err := strconv.ParseUint(s, 10, 64)
	return int64(u), err
}
