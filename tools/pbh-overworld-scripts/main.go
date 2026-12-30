// PBH Overworld Script Compiler — Compila deterministamente data/event_scripts.s,
// asm/macros/event.inc, data/specials.inc, data/scripts/*.inc y los mapas Emerald
// data/maps/*/scripts.inc hacia un bundle JSON determinista (overworld_scripts.json +
// strings.json) y backend/internal/scriptvm/script_ids_gen.go.
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const (
	ptrNull                uint32 = 0x00000000
	ptrTagMask             uint32 = 0xF0000000
	ptrTagBytecode         uint32 = 0x10000000
	ptrTagString           uint32 = 0x20000000
	ptrTagNative           uint32 = 0x30000000
	ptrFlagRequestsEffects uint32 = 0x08000000
	ptrPayloadMask         uint32 = 0x07FFFFFF
	romSizeSentinel        int64  = 0x08000000
)

type macroParam struct {
	name       string
	required   bool
	vararg     bool
	defaultVal string
}

type macroDef struct {
	name   string
	params []macroParam
	body   []string
}

type byteReloc struct {
	offset uint32
	expr   string
	src    string
}

type relocEntry struct {
	offset          uint32
	expr            string
	requestsEffects bool
	isNativeSlot    bool
	src             string
}

type specialDef struct {
	id              uint16
	name            string
	requestsEffects bool
}

type compiledMapScript2 struct {
	VarID   uint16 `json:"var_id"`
	Compare uint16 `json:"compare"`
	Script  uint32 `json:"script"`
}

type compiledMapScripts struct {
	OnLoad          uint32               `json:"on_load,omitempty"`
	OnTransition    uint32               `json:"on_transition,omitempty"`
	OnResume        uint32               `json:"on_resume,omitempty"`
	OnReturnToField uint32               `json:"on_return_to_field,omitempty"`
	OnDiveWarp      uint32               `json:"on_dive_warp,omitempty"`
	OnFrame         []compiledMapScript2 `json:"on_frame,omitempty"`
	OnWarpInto      []compiledMapScript2 `json:"on_warp_into,omitempty"`
}

type scriptBundle struct {
	FormatVersion          int                           `json:"format_version"`
	BytecodeB64            string                        `json:"bytecode_b64"`
	BytecodeLen            int                           `json:"bytecode_len"`
	BytecodeSHA256         string                        `json:"bytecode_sha256"`
	StdScripts             []uint32                      `json:"std_scripts"`
	Labels                 map[string]uint32             `json:"labels"`
	MapScripts             map[string]compiledMapScripts `json:"map_scripts"`
	SpecialNames           []string                      `json:"special_names"`
	SpecialRequestsEffects []bool                        `json:"special_requests_effects"`
	NativeNames            []string                      `json:"native_names"`
}

type stringsBundle struct {
	FormatVersion int               `json:"format_version"`
	Strings       []string          `json:"strings"`
	Labels        map[string]uint32 `json:"labels"`
}

type compiler struct {
	pbhDir string

	consts map[string]int64
	// cMacros almacena macros C simples con cuerpo de expresión sin argumentos.
	macros map[string]*macroDef

	bytecode   []byte
	labels     map[string]uint32 // nombre -> ptr etiquetado (bytecode o string)
	global     map[string]bool   // labels declaradas con ::
	relocs     []relocEntry
	byteRelocs []byteReloc

	stringsList []string
	stringIdx   map[string]uint32

	specials    []specialDef
	specialMap  map[string]uint16
	nativeOrder []string
	nativeMap   map[string]uint32

	// estado de acumulación de cadenas bajo etiqueta actual
	pendingLabels []string
	curStringLbls []string
	curStringBuf  strings.Builder
	inString      bool

	// contador único para \@ en macros GAS
	macroInvocations int

	// métricas
	includedFiles int
	unresolved4   map[string]int
	warnings      []string
}

func newCompiler(pbhDir string) *compiler {
	c := &compiler{
		pbhDir:      pbhDir,
		consts:      make(map[string]int64, 32768),
		macros:      make(map[string]*macroDef, 512),
		labels:      make(map[string]uint32, 32768),
		global:      make(map[string]bool, 8192),
		stringIdx:   make(map[string]uint32, 16384),
		specialMap:  make(map[string]uint16, 1024),
		nativeMap:   make(map[string]uint32, 256),
		unresolved4: make(map[string]int),
	}
	c.consts["FALSE"] = 0
	c.consts["TRUE"] = 1
	c.consts["NULL"] = 0
	c.consts["IS_FRLG"] = 0
	c.consts["ROM_SIZE"] = romSizeSentinel
	c.consts["ALLOCATE_SCRIPT_CMD_TABLE"] = 0
	// Reservar índice 0 de bytecode como NOP centinela para que ningún puntero válido tenga offset 0
	c.bytecode = append(c.bytecode, 0x00)
	// Reservar string 0 vacía
	c.stringsList = append(c.stringsList, "")
	return c
}

// --- Carga de constantes desde PBH ---

var (
	reDefine  = regexp.MustCompile(`^\s*#\s*define\s+([A-Za-z_][A-Za-z0-9_]*)\s+(.+)$`)
	reEnumIt  = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)(?:\s*=\s*(.+?))?\s*,?\s*$`)
	reGoConst = regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s+(?:[A-Za-z0-9_]+\s+)?=\s+(.+)$`)
)

func stripCComments(src string) string {
	var out strings.Builder
	out.Grow(len(src))
	inBlock := false
	inLine := false
	inStr := false
	for i := 0; i < len(src); i++ {
		ch := src[i]
		if inLine {
			if ch == '\n' {
				inLine = false
				out.WriteByte('\n')
			}
			continue
		}
		if inBlock {
			if ch == '*' && i+1 < len(src) && src[i+1] == '/' {
				inBlock = false
				i++
			} else if ch == '\n' {
				out.WriteByte('\n')
			}
			continue
		}
		if inStr {
			out.WriteByte(ch)
			if ch == '\\' && i+1 < len(src) {
				i++
				out.WriteByte(src[i])
			} else if ch == '"' {
				inStr = false
			}
			continue
		}
		if ch == '"' {
			inStr = true
			out.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < len(src) {
			if src[i+1] == '/' {
				inLine = true
				i++
				continue
			}
			if src[i+1] == '*' {
				inBlock = true
				i++
				continue
			}
		}
		out.WriteByte(ch)
	}
	return out.String()
}

func joinLineContinuations(src string) string {
	lines := strings.Split(src, "\n")
	var out []string
	var cur strings.Builder
	continuing := false
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t\r")
		if strings.HasSuffix(trimmed, "\\") {
			cur.WriteString(strings.TrimSuffix(trimmed, "\\"))
			cur.WriteByte(' ')
			continuing = true
			continue
		}
		if continuing {
			cur.WriteString(trimmed)
			out = append(out, cur.String())
			cur.Reset()
			continuing = false
		} else {
			out = append(out, trimmed)
		}
	}
	if continuing {
		out = append(out, cur.String())
	}
	return strings.Join(out, "\n")
}

func (c *compiler) loadJSONGeneratedConstants() error {
	// 1. map_groups.json -> MAP_* y MAP_GROUP_* / MAP_NUM_*
	mgPath := filepath.Join(c.pbhDir, "data/maps/map_groups.json")
	mgRaw, err := os.ReadFile(mgPath)
	if err != nil {
		return err
	}
	var mgDoc map[string]json.RawMessage
	if err := json.Unmarshal(mgRaw, &mgDoc); err != nil {
		return err
	}
	var groupOrder []string
	if err := json.Unmarshal(mgDoc["group_order"], &groupOrder); err != nil {
		return err
	}
	c.consts["MAP_NONE"] = (0x7F << 8) | 0x7F
	c.consts["MAP_UNDEFINED"] = (0xFF << 8) | 0xFF
	c.consts["MAP_DYNAMIC"] = (0x7F << 8) | 0x7F

	for gIdx, gName := range groupOrder {
		var maps []string
		if err := json.Unmarshal(mgDoc[gName], &maps); err != nil {
			continue
		}
		c.consts["MAP_GROUP_"+strings.TrimPrefix(gName, "gMapGroup_")] = int64(gIdx)
		for mIdx, mName := range maps {
			mapConst := "MAP_" + camelToUpperSnake(mName)
			packed := int64((gIdx << 8) | mIdx)
			c.consts[mapConst] = packed

			// Leer map.json para obtener id exacto (MAP_*) y LOCALID_* de object_events
			mjPath := filepath.Join(c.pbhDir, "data/maps", mName, "map.json")
			mjRaw, err := os.ReadFile(mjPath)
			if err != nil {
				continue
			}
			var mj struct {
				ID           string `json:"id"`
				ObjectEvents []struct {
					LocalID string `json:"local_id"`
				} `json:"object_events"`
			}
			if err := json.Unmarshal(mjRaw, &mj); err != nil {
				continue
			}
			if mj.ID != "" {
				c.consts[mj.ID] = packed
			}
			for oi, obj := range mj.ObjectEvents {
				if obj.LocalID != "" {
					c.consts[obj.LocalID] = int64(oi + 1)
				}
			}
		}
	}

	// 2. layouts.json -> LAYOUT_*
	lyPath := filepath.Join(c.pbhDir, "data/layouts/layouts.json")
	if lyRaw, err := os.ReadFile(lyPath); err == nil {
		var lyDoc struct {
			Layouts []struct {
				ID string `json:"id"`
			} `json:"layouts"`
		}
		if err := json.Unmarshal(lyRaw, &lyDoc); err == nil {
			for i, l := range lyDoc.Layouts {
				if l.ID != "" {
					c.consts[l.ID] = int64(i + 1)
				}
			}
		}
	}

	// 3. heal_locations.json -> HEAL_LOCATION_*
	hlPath := filepath.Join(c.pbhDir, "src/data/heal_locations.json")
	if hlRaw, err := os.ReadFile(hlPath); err == nil {
		var hlDoc struct {
			HealLocations []struct {
				ID string `json:"id"`
			} `json:"heal_locations"`
		}
		if err := json.Unmarshal(hlRaw, &hlDoc); err == nil {
			c.consts["HEAL_LOCATION_NONE"] = 0
			for i, h := range hlDoc.HealLocations {
				if h.ID != "" {
					c.consts[h.ID] = int64(i + 1)
				}
			}
			c.consts["NUM_HEAL_LOCATIONS"] = int64(len(hlDoc.HealLocations) + 1)
		}
	}

	// 4. region_map_entries.json -> MAPSEC_*
	rmPath := filepath.Join(c.pbhDir, "src/data/region_map/region_map_entries.json")
	if rmRaw, err := os.ReadFile(rmPath); err == nil {
		var rmDoc struct {
			MapSections []struct {
				MapSection string `json:"map_section"`
			} `json:"map_sections"`
		}
		if err := json.Unmarshal(rmRaw, &rmDoc); err == nil {
			for i, ms := range rmDoc.MapSections {
				if ms.MapSection != "" {
					c.consts[ms.MapSection] = int64(i)
				}
			}
			c.consts["MAPSEC_NONE"] = int64(len(rmDoc.MapSections))
			c.consts["MAPSEC_COUNT"] = int64(len(rmDoc.MapSections))
		}
	}
	return nil
}

func camelToUpperSnake(s string) string {
	var out strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if r == '_' {
			out.WriteRune('_')
			continue
		}
		if i > 0 && unicode.IsUpper(r) && runes[i-1] != '_' {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || nextLower {
				out.WriteRune('_')
			}
		}
		out.WriteRune(unicode.ToUpper(r))
	}
	return out.String()
}

type pendingDef struct {
	name string
	expr string
}

func (c *compiler) loadCHeaders() error {
	dirs := []string{
		filepath.Join(c.pbhDir, "include/config"),
		filepath.Join(c.pbhDir, "include/constants"),
	}
	var files []string
	// PBH include/constants/vars.h:4 hace #include "constants/vars_frlg.h" ANTES de definir las vars de Emerald.
	// Por el contrario, flags_frlg.h y metatile_behaviors_frlg.h son exclusivos de #if IS_FRLG y deben excluirse
	// para no pisar con 0 las constantes Emerald de flags.h / metatile_behaviors.h.
	if varsFrlg := filepath.Join(c.pbhDir, "include/constants/vars_frlg.h"); func() bool { _, err := os.Stat(varsFrlg); return err == nil }() {
		files = append(files, varsFrlg)
	}
	var sortedFiles []string
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".h") {
				if strings.Contains(strings.ToLower(e.Name()), "frlg") {
					continue
				}
				sortedFiles = append(sortedFiles, filepath.Join(d, e.Name()))
			}
		}
	}
	// También añadir headers específicos útiles en include/
	for _, extra := range []string{
		"include/global.h",
		"include/constants/battle_script_commands.h",
	} {
		p := filepath.Join(c.pbhDir, extra)
		if _, err := os.Stat(p); err == nil {
			sortedFiles = append(sortedFiles, p)
		}
	}
	sort.Strings(sortedFiles)
	files = append(files, sortedFiles...)

	var pending []pendingDef

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		cleaned := joinLineContinuations(stripCComments(string(raw)))
		lines := strings.Split(cleaned, "\n")

		inEnum := false
		enumVal := int64(0)
		enumExprPending := ""
		enumOffset := int64(0)

		// Control muy simple de #if IS_FRLG / #if 0 para evitar sobrescribir constantes de Emerald con FRLG
		type ifState struct {
			active     bool
			branchDone bool
		}
		var ifStack []ifState
		isActive := func() bool {
			for _, st := range ifStack {
				if !st.active {
					return false
				}
			}
			return true
		}

		for _, line := range lines {
			t := strings.TrimSpace(line)
			if t == "" {
				continue
			}
			if strings.HasPrefix(t, "#") {
				if strings.HasPrefix(t, "#if ") || strings.HasPrefix(t, "#ifdef ") || strings.HasPrefix(t, "#ifndef ") {
					cond := true
					if strings.HasPrefix(t, "#ifdef ") {
						sym := strings.TrimSpace(strings.TrimPrefix(t, "#ifdef "))
						if sym == "FRLG" || sym == "FIRERED" || sym == "LEAFGREEN" || sym == "TESTING" {
							cond = false
						}
					} else if strings.HasPrefix(t, "#ifndef ") {
						sym := strings.TrimSpace(strings.TrimPrefix(t, "#ifndef "))
						if sym == "EMERALD" {
							cond = false
						}
					} else {
						expr := strings.TrimSpace(strings.TrimPrefix(t, "#if "))
						if expr == "0" || expr == "IS_FRLG" || expr == "IS_FRLG == TRUE" || strings.Contains(expr, "FREE_MATCH_CALL == TRUE") {
							cond = false
						} else if v, ok := c.evalExpr(expr); ok {
							cond = v != 0
						}
					}
					ifStack = append(ifStack, ifState{active: cond, branchDone: cond})
					continue
				}
				if strings.HasPrefix(t, "#elif ") {
					if len(ifStack) > 0 {
						top := &ifStack[len(ifStack)-1]
						if top.branchDone {
							top.active = false
						} else {
							expr := strings.TrimSpace(strings.TrimPrefix(t, "#elif "))
							cond := true
							if expr == "0" || expr == "IS_FRLG" {
								cond = false
							} else if v, ok := c.evalExpr(expr); ok {
								cond = v != 0
							}
							top.active = cond
							if cond {
								top.branchDone = true
							}
						}
					}
					continue
				}
				if strings.HasPrefix(t, "#else") {
					if len(ifStack) > 0 {
						top := &ifStack[len(ifStack)-1]
						top.active = !top.branchDone
						top.branchDone = true
					}
					continue
				}
				if strings.HasPrefix(t, "#endif") {
					if len(ifStack) > 0 {
						ifStack = ifStack[:len(ifStack)-1]
					}
					continue
				}
				if !isActive() {
					continue
				}
				if m := reDefine.FindStringSubmatch(t); m != nil {
					name := m[1]
					valStr := strings.TrimSpace(m[2])
					if strings.HasPrefix(valStr, "\"") || valStr == "" {
						continue
					}
					if v, ok := c.evalExpr(valStr); ok {
						c.consts[name] = v
					} else {
						pending = append(pending, pendingDef{name: name, expr: valStr})
					}
				}
				continue
			}
			if !isActive() {
				continue
			}

			if strings.HasPrefix(t, "enum") && (strings.Contains(t, "{") || !strings.Contains(t, ";")) {
				inEnum = true
				enumVal = 0
				enumExprPending = ""
				enumOffset = 0
				if idx := strings.Index(t, "{"); idx >= 0 {
					rest := strings.TrimSpace(t[idx+1:])
					if rest == "" {
						continue
					}
					t = rest
				} else {
					continue
				}
			}
			if inEnum {
				if strings.Contains(t, "}") {
					before := strings.TrimSpace(t[:strings.Index(t, "}")])
					if before != "" {
						for _, part := range strings.Split(before, ",") {
							c.parseEnumItem(part, &enumVal, &enumExprPending, &enumOffset, &pending)
						}
					}
					inEnum = false
					continue
				}
				if strings.HasPrefix(t, "{") {
					t = strings.TrimSpace(t[1:])
					if t == "" {
						continue
					}
				}
				for _, part := range strings.Split(t, ",") {
					c.parseEnumItem(part, &enumVal, &enumExprPending, &enumOffset, &pending)
				}
			}
		}
	}

	// Resolver definiciones pendientes en varias pasadas hasta punto fijo
	for pass := 0; pass < 12; pass++ {
		changed := false
		var next []pendingDef
		for _, p := range pending {
			if v, ok := c.evalExpr(p.expr); ok {
				c.consts[p.name] = v
				changed = true
			} else {
				next = append(next, p)
			}
		}
		pending = next
		if !changed {
			break
		}
	}

	// Reafirmar overrides autoritativos Emerald
	c.consts["IS_FRLG"] = 0
	c.consts["TRUE"] = 1
	c.consts["FALSE"] = 0
	c.consts["NULL"] = 0
	c.consts["ROM_SIZE"] = romSizeSentinel
	if _, ok := c.consts["FIELD_MOVE_ROCK_CLIMB"]; !ok {
		c.consts["FIELD_MOVE_ROCK_CLIMB"] = 15
	}
	if _, ok := c.consts["FIELD_MOVE_DEFOG"]; !ok {
		c.consts["FIELD_MOVE_DEFOG"] = 16
	}
	c.loadTMHMConstants()
	return nil
}

func (c *compiler) loadTMHMConstants() {
	raw, err := os.ReadFile(filepath.Join(c.pbhDir, "include/constants/tms_hms.h"))
	if err != nil {
		return
	}
	reF := regexp.MustCompile(`F\(([A-Za-z0-9_]+)\)`)
	text := stripCComments(string(raw))
	parseSection := func(marker, prefix, baseConst string) {
		idx := strings.Index(text, marker)
		if idx < 0 {
			return
		}
		sub := text[idx:]
		if end := strings.Index(sub, "\n\n"); end > 0 {
			sub = sub[:end]
		}
		base, ok := c.consts[baseConst]
		if !ok {
			return
		}
		for i, m := range reF.FindAllStringSubmatch(sub, -1) {
			c.consts[prefix+m[1]] = base + int64(i)
		}
	}
	parseSection("#define FOREACH_TM(F)", "ITEM_TM_", "ITEM_TM01")
	parseSection("#define FOREACH_HM(F)", "ITEM_HM_", "ITEM_HM01")
}

func (c *compiler) parseEnumItem(part string, enumVal *int64, enumExprPending *string, enumOffset *int64, pending *[]pendingDef) {
	part = strings.TrimSpace(part)
	if part == "" {
		return
	}
	m := reEnumIt.FindStringSubmatch(part)
	if m == nil {
		return
	}
	name := m[1]
	rhs := strings.TrimSpace(m[2])
	if rhs != "" {
		if v, ok := c.evalExpr(rhs); ok {
			c.consts[name] = v
			*enumVal = v + 1
			*enumExprPending = ""
			*enumOffset = 0
		} else {
			*pending = append(*pending, pendingDef{name: name, expr: rhs})
			*enumExprPending = name
			*enumOffset = 1
		}
	} else {
		if *enumExprPending == "" {
			c.consts[name] = *enumVal
			*enumVal++
		} else {
			*pending = append(*pending, pendingDef{name: name, expr: fmt.Sprintf("(%s) + %d", *enumExprPending, *enumOffset)})
			*enumOffset++
		}
	}
}

func (c *compiler) loadScriptCmdTableAndSpecials() error {
	// 1. data/script_cmd_table.inc -> SCR_OP_*
	cmdPath := filepath.Join(c.pbhDir, "data/script_cmd_table.inc")
	raw, err := os.ReadFile(cmdPath)
	if err != nil {
		return err
	}
	reCmd := regexp.MustCompile(`^\s*script_cmd_table_entry\s+(SCR_OP_[A-Za-z0-9_]+)\s+`)
	opIdx := int64(0)
	for _, line := range strings.Split(string(raw), "\n") {
		if m := reCmd.FindStringSubmatch(line); m != nil {
			c.consts[m[1]] = opIdx
			opIdx++
		}
	}

	// 2. data/specials.inc -> SPECIAL_*
	spPath := filepath.Join(c.pbhDir, "data/specials.inc")
	spRaw, err := os.ReadFile(spPath)
	if err != nil {
		return err
	}
	reSp := regexp.MustCompile(`^\s*def_special\s+([A-Za-z0-9_]+)(?:\s*,\s*(?:requests_effects\s*=\s*)?([01]))?`)
	for _, line := range strings.Split(string(spRaw), "\n") {
		if m := reSp.FindStringSubmatch(line); m != nil {
			id := uint16(len(c.specials))
			reqEff := m[2] == "1"
			c.specials = append(c.specials, specialDef{
				id:              id,
				name:            m[1],
				requestsEffects: reqEff,
			})
			c.specialMap[m[1]] = id
			c.consts["SPECIAL_"+m[1]] = int64(id)
		}
	}
	return nil
}

// --- Evaluador de expresiones C / GAS ---

type exprParser struct {
	s   string
	pos int
	c   *compiler
	ok  bool
}

func (c *compiler) evalExpr(raw string) (int64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	// Desenvolver funciones macro conocidas MAP_GROUP(X), MAP_NUM(X), ITEM_TO_BERRY(X), BERRY_TO_ITEM(X), FLAG_BIT(X), etc.
	p := &exprParser{s: s, c: c, ok: true}
	v := p.parseTernary()
	p.skipWS()
	if !p.ok || p.pos != len(p.s) {
		return 0, false
	}
	return v, true
}

func (p *exprParser) skipWS() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t' || p.s[p.pos] == '\r') {
		p.pos++
	}
}

func (p *exprParser) parseTernary() int64 {
	v := p.parseOr()
	p.skipWS()
	if p.pos < len(p.s) && p.s[p.pos] == '?' {
		p.pos++
		tVal := p.parseTernary()
		p.skipWS()
		if p.pos >= len(p.s) || p.s[p.pos] != ':' {
			p.ok = false
			return 0
		}
		p.pos++
		fVal := p.parseTernary()
		if v != 0 {
			return tVal
		}
		return fVal
	}
	return v
}

func (p *exprParser) parseOr() int64 {
	v := p.parseAnd()
	for {
		p.skipWS()
		if strings.HasPrefix(p.s[p.pos:], "||") {
			p.pos += 2
			r := p.parseAnd()
			if v != 0 || r != 0 {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseAnd() int64 {
	v := p.parseBitOr()
	for {
		p.skipWS()
		if strings.HasPrefix(p.s[p.pos:], "&&") {
			p.pos += 2
			r := p.parseBitOr()
			if v != 0 && r != 0 {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseBitOr() int64 {
	v := p.parseBitXor()
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '|' && !strings.HasPrefix(p.s[p.pos:], "||") {
			p.pos++
			v |= p.parseBitXor()
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseBitXor() int64 {
	v := p.parseBitAnd()
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '^' {
			p.pos++
			v ^= p.parseBitAnd()
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseBitAnd() int64 {
	v := p.parseEquality()
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '&' && !strings.HasPrefix(p.s[p.pos:], "&&") {
			p.pos++
			v &= p.parseEquality()
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseEquality() int64 {
	v := p.parseRel()
	for {
		p.skipWS()
		if strings.HasPrefix(p.s[p.pos:], "==") {
			p.pos += 2
			r := p.parseRel()
			if v == r {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		if strings.HasPrefix(p.s[p.pos:], "!=") || strings.HasPrefix(p.s[p.pos:], "<>") {
			p.pos += 2
			r := p.parseRel()
			if v != r {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseRel() int64 {
	v := p.parseShift()
	for {
		p.skipWS()
		if strings.HasPrefix(p.s[p.pos:], "<=") {
			p.pos += 2
			if v <= p.parseShift() {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		if strings.HasPrefix(p.s[p.pos:], ">=") {
			p.pos += 2
			if v >= p.parseShift() {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		if p.pos < len(p.s) && p.s[p.pos] == '<' && !strings.HasPrefix(p.s[p.pos:], "<<") {
			p.pos++
			if v < p.parseShift() {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		if p.pos < len(p.s) && p.s[p.pos] == '>' && !strings.HasPrefix(p.s[p.pos:], ">>") {
			p.pos++
			if v > p.parseShift() {
				v = 1
			} else {
				v = 0
			}
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseShift() int64 {
	v := p.parseAdd()
	for {
		p.skipWS()
		if strings.HasPrefix(p.s[p.pos:], "<<") {
			p.pos += 2
			v <<= uint(p.parseAdd())
			continue
		}
		if strings.HasPrefix(p.s[p.pos:], ">>") {
			p.pos += 2
			v >>= uint(p.parseAdd())
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseAdd() int64 {
	v := p.parseMul()
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '+' {
			p.pos++
			v += p.parseMul()
			continue
		}
		if p.pos < len(p.s) && p.s[p.pos] == '-' {
			p.pos++
			v -= p.parseMul()
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseMul() int64 {
	v := p.parseUnary()
	for {
		p.skipWS()
		if p.pos < len(p.s) && p.s[p.pos] == '*' {
			p.pos++
			v *= p.parseUnary()
			continue
		}
		if p.pos < len(p.s) && p.s[p.pos] == '/' {
			p.pos++
			d := p.parseUnary()
			if d == 0 {
				p.ok = false
				return 0
			}
			v /= d
			continue
		}
		if p.pos < len(p.s) && p.s[p.pos] == '%' {
			p.pos++
			d := p.parseUnary()
			if d == 0 {
				p.ok = false
				return 0
			}
			v %= d
			continue
		}
		break
	}
	return v
}

func (p *exprParser) parseUnary() int64 {
	p.skipWS()
	if p.pos >= len(p.s) {
		p.ok = false
		return 0
	}
	switch p.s[p.pos] {
	case '+':
		p.pos++
		return p.parseUnary()
	case '-':
		p.pos++
		return -p.parseUnary()
	case '~':
		p.pos++
		return ^p.parseUnary()
	case '!':
		p.pos++
		if p.parseUnary() == 0 {
			return 1
		}
		return 0
	}
	return p.parsePrimary()
}

func (p *exprParser) parsePrimary() int64 {
	p.skipWS()
	if p.pos >= len(p.s) {
		p.ok = false
		return 0
	}
	if p.s[p.pos] == '(' {
		p.pos++
		// Soportar cast simple (u32), (s16), (u8), (u16), (s8), (s32)
		saved := p.pos
		ident := p.readIdent()
		p.skipWS()
		if isCTypeCast(ident) && p.pos < len(p.s) && p.s[p.pos] == ')' {
			p.pos++
			return p.parseUnary()
		}
		p.pos = saved
		v := p.parseTernary()
		p.skipWS()
		if p.pos >= len(p.s) || p.s[p.pos] != ')' {
			p.ok = false
			return 0
		}
		p.pos++
		return v
	}
	if p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
		start := p.pos
		if strings.HasPrefix(p.s[p.pos:], "0x") || strings.HasPrefix(p.s[p.pos:], "0X") {
			p.pos += 2
			for p.pos < len(p.s) && isHexDigit(p.s[p.pos]) {
				p.pos++
			}
		} else if strings.HasPrefix(p.s[p.pos:], "0b") || strings.HasPrefix(p.s[p.pos:], "0B") {
			p.pos += 2
			for p.pos < len(p.s) && (p.s[p.pos] == '0' || p.s[p.pos] == '1') {
				p.pos++
			}
		} else {
			for p.pos < len(p.s) && p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
				p.pos++
			}
		}
		tok := p.s[start:p.pos]
		// Sufijos C U / UL / L
		for p.pos < len(p.s) && (p.s[p.pos] == 'u' || p.s[p.pos] == 'U' || p.s[p.pos] == 'l' || p.s[p.pos] == 'L') {
			p.pos++
		}
		v, err := strconv.ParseInt(tok, 0, 64)
		if err != nil {
			u, uerr := strconv.ParseUint(tok, 0, 64)
			if uerr != nil {
				p.ok = false
				return 0
			}
			return int64(u)
		}
		return v
	}
	if p.s[p.pos] == '\'' && p.pos+2 < len(p.s) && p.s[p.pos+2] == '\'' {
		v := int64(p.s[p.pos+1])
		p.pos += 3
		return v
	}

	ident := p.readIdent()
	if ident == "" {
		p.ok = false
		return 0
	}
	p.skipWS()
	// Llamadas tipo función C: MAP_GROUP(x), MAP_NUM(x), MAP(x), ITEM_TO_BERRY(x), BERRY_TO_ITEM(x), EC_WORD_...
	if p.pos < len(p.s) && p.s[p.pos] == '(' {
		p.pos++
		var args []int64
		for {
			p.skipWS()
			if p.pos < len(p.s) && p.s[p.pos] == ')' {
				p.pos++
				break
			}
			args = append(args, p.parseTernary())
			p.skipWS()
			if p.pos < len(p.s) && p.s[p.pos] == ',' {
				p.pos++
				continue
			}
			if p.pos < len(p.s) && p.s[p.pos] == ')' {
				p.pos++
				break
			}
			p.ok = false
			return 0
		}
		return p.evalFunc(ident, args)
	}

	if v, ok := p.c.consts[ident]; ok {
		return v
	}
	p.ok = false
	return 0
}

func (p *exprParser) evalFunc(name string, args []int64) int64 {
	switch name {
	case "MAP_GROUP":
		if len(args) == 1 {
			return (args[0] >> 8) & 0xFF
		}
	case "MAP_NUM":
		if len(args) == 1 {
			return args[0] & 0xFF
		}
	case "ITEM_TO_BERRY":
		if len(args) == 1 {
			first := p.c.consts["FIRST_BERRY_INDEX"]
			return args[0] - first + 1
		}
	case "BERRY_TO_ITEM":
		if len(args) == 1 {
			first := p.c.consts["FIRST_BERRY_INDEX"]
			return args[0] + first - 1
		}
	case "EC_WORD":
		if len(args) == 2 {
			return (args[0] << 9) | args[1]
		}
	case "Q_8_8":
		if len(args) == 1 {
			return args[0] * 256
		}
	case "MIN":
		if len(args) == 2 {
			if args[0] < args[1] {
				return args[0]
			}
			return args[1]
		}
	case "MAX":
		if len(args) == 2 {
			if args[0] > args[1] {
				return args[0]
			}
			return args[1]
		}
	case "defined":
		if len(args) == 1 {
			return 1
		}
	}
	p.ok = false
	return 0
}

func (p *exprParser) readIdent() string {
	start := p.pos
	if p.pos < len(p.s) && (isIdentStart(p.s[p.pos])) {
		p.pos++
		for p.pos < len(p.s) && isIdentCont(p.s[p.pos]) {
			p.pos++
		}
	}
	return p.s[start:p.pos]
}

func isCTypeCast(s string) bool {
	switch s {
	case "u8", "s8", "u16", "s16", "u32", "s32", "int", "unsigned":
		return true
	}
	return false
}

func isHexDigit(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func isIdentStart(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b == '_' || b == '.'
}

func isIdentCont(b byte) bool {
	return isIdentStart(b) || (b >= '0' && b <= '9')
}

// --- Procesador GAS (macros, includes, condicionales, emisión de bytecode/strings) ---

func stripAsmComment(line string) string {
	inStr := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inStr {
			if ch == '\\' && i+1 < len(line) {
				i++
			} else if ch == '"' {
				inStr = false
			}
			continue
		}
		if ch == '"' {
			inStr = true
			continue
		}
		// Preservar escape GAS \@ (contador único de invocación de macro)
		if ch == '\\' && i+1 < len(line) && line[i+1] == '@' {
			i++
			continue
		}
		if ch == '@' {
			return line[:i]
		}
		if ch == '/' && i+1 < len(line) && line[i+1] == '/' {
			return line[:i]
		}
	}
	return line
}

// splitSemicolonStatements divide sentencias separadas por ';' respetando comillas.
func splitSemicolonStatements(line string) []string {
	var parts []string
	var cur strings.Builder
	inStr := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inStr {
			cur.WriteByte(ch)
			if ch == '\\' && i+1 < len(line) {
				i++
				cur.WriteByte(line[i])
			} else if ch == '"' {
				inStr = false
			}
			continue
		}
		if ch == '"' {
			inStr = true
			cur.WriteByte(ch)
			continue
		}
		if ch == ';' {
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	parts = append(parts, cur.String())
	return parts
}

func splitTopLevelCommas(s string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	inStr := false
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inStr {
			cur.WriteByte(ch)
			if ch == '\\' && i+1 < len(s) {
				i++
				cur.WriteByte(s[i])
			} else if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
			cur.WriteByte(ch)
		case '(':
			depth++
			cur.WriteByte(ch)
		case ')':
			if depth > 0 {
				depth--
			}
			cur.WriteByte(ch)
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(cur.String()))
				cur.Reset()
			} else {
				cur.WriteByte(ch)
			}
		default:
			cur.WriteByte(ch)
		}
	}
	rest := strings.TrimSpace(cur.String())
	if rest != "" || len(out) > 0 {
		out = append(out, rest)
	}
	return out
}

func (c *compiler) flushString() {
	if !c.inString {
		return
	}
	text := c.curStringBuf.String()
	id, exists := c.stringIdx[text]
	if !exists {
		id = uint32(len(c.stringsList))
		c.stringsList = append(c.stringsList, text)
		c.stringIdx[text] = id
	}
	ptr := ptrTagString | id
	for _, lbl := range c.curStringLbls {
		c.labels[lbl] = ptr
	}
	c.curStringLbls = nil
	c.curStringBuf.Reset()
	c.inString = false
}

func (c *compiler) flushPendingAsBytecode() {
	if len(c.pendingLabels) == 0 {
		return
	}
	ptr := ptrTagBytecode | uint32(len(c.bytecode))
	for _, lbl := range c.pendingLabels {
		c.labels[lbl] = ptr
	}
	c.pendingLabels = nil
}

func (c *compiler) assembleFile(relPath string) error {
	fullPath := filepath.Join(c.pbhDir, relPath)
	raw, err := os.ReadFile(fullPath)
	if err != nil {
		return fmt.Errorf("leyendo %s: %w", relPath, err)
	}
	c.includedFiles++
	cleaned := stripCComments(string(raw))
	lines := strings.Split(cleaned, "\n")
	return c.assembleLines(lines, relPath, 0)
}

type gasIfFrame struct {
	parentActive bool
	active       bool
	branchDone   bool
}

func (c *compiler) assembleLines(lines []string, src string, depth int) error {
	if depth > 32 {
		return fmt.Errorf("profundidad excesiva de expansión en %s", src)
	}
	var ifStack []gasIfFrame
	isActive := func() bool {
		if len(ifStack) == 0 {
			return true
		}
		return ifStack[len(ifStack)-1].active
	}

	var curMacro *macroDef
	macroNest := 0

	for lineNo := 0; lineNo < len(lines); lineNo++ {
		rawLine := stripAsmComment(lines[lineNo])
		stmts := splitSemicolonStatements(rawLine)
		for _, stmt := range stmts {
			line := strings.TrimSpace(stmt)
			if line == "" {
				continue
			}

			// Captura de cuerpo de macro (.macro ... .endm)
			if curMacro != nil {
				low := strings.ToLower(firstWord(line))
				if low == ".macro" {
					macroNest++
					curMacro.body = append(curMacro.body, line)
					continue
				}
				if low == ".endm" {
					if macroNest > 0 {
						macroNest--
						curMacro.body = append(curMacro.body, line)
					} else {
						c.macros[curMacro.name] = curMacro
						curMacro = nil
					}
					continue
				}
				curMacro.body = append(curMacro.body, line)
				continue
			}

			// Preprocesador C en archivos .s (#include, #if, etc.)
			if strings.HasPrefix(line, "#") {
				if strings.HasPrefix(line, "#if ") || strings.HasPrefix(line, "#ifdef ") || strings.HasPrefix(line, "#ifndef ") {
					parent := isActive()
					cond := false
					if parent {
						cond = c.evalGasCond(line)
					}
					ifStack = append(ifStack, gasIfFrame{parentActive: parent, active: parent && cond, branchDone: cond})
				} else if strings.HasPrefix(line, "#elif ") {
					if len(ifStack) > 0 {
						top := &ifStack[len(ifStack)-1]
						if top.parentActive && !top.branchDone {
							cond := c.evalGasCond(strings.Replace(line, "#elif ", "#if ", 1))
							top.active = cond
							if cond {
								top.branchDone = true
							}
						} else {
							top.active = false
						}
					}
				} else if strings.HasPrefix(line, "#else") {
					if len(ifStack) > 0 {
						top := &ifStack[len(ifStack)-1]
						top.active = top.parentActive && !top.branchDone
						top.branchDone = true
					}
				} else if strings.HasPrefix(line, "#endif") {
					if len(ifStack) > 0 {
						ifStack = ifStack[:len(ifStack)-1]
					}
				}
				continue
			}

			// Condicionales GAS (.if, .ifdef, .ifndef, .ifnb, .ifb, .ifgt, .iflt, .ifge, .ifle, .ifeq, .ifne, .ifc, .ifnc, .elseif, .else, .endif)
			fw := strings.ToLower(firstWord(line))
			if isGasIfDirective(fw) {
				parent := isActive()
				cond := false
				if parent {
					cond = c.evalGasCond(line)
				}
				ifStack = append(ifStack, gasIfFrame{parentActive: parent, active: parent && cond, branchDone: cond})
				continue
			}
			if fw == ".elseif" || fw == ".elseifb" || fw == ".elseifnb" {
				if len(ifStack) > 0 {
					top := &ifStack[len(ifStack)-1]
					if top.parentActive && !top.branchDone {
						mapped := ".if" + strings.TrimPrefix(line[len(".elseif"):], "")
						if fw == ".elseifb" {
							mapped = ".ifb" + line[len(".elseifb"):]
						} else if fw == ".elseifnb" {
							mapped = ".ifnb" + line[len(".elseifnb"):]
						}
						cond := c.evalGasCond(mapped)
						top.active = cond
						if cond {
							top.branchDone = true
						}
					} else {
						top.active = false
					}
				}
				continue
			}
			if fw == ".else" {
				if len(ifStack) > 0 {
					top := &ifStack[len(ifStack)-1]
					top.active = top.parentActive && !top.branchDone
					top.branchDone = true
				}
				continue
			}
			if fw == ".endif" {
				if len(ifStack) > 0 {
					ifStack = ifStack[:len(ifStack)-1]
				}
				continue
			}
			if !isActive() {
				continue
			}

			// Definición de macro
			if fw == ".macro" {
				m, err := parseMacroHeader(strings.TrimSpace(line[len(".macro"):]))
				if err != nil {
					return fmt.Errorf("%s:%d: %w", src, lineNo+1, err)
				}
				curMacro = m
				macroNest = 0
				continue
			}

			// Etiquetas (Foo:: o Foo:) al principio de la línea (puede haber código detrás)
			for {
				lbl, isGlob, rest, found := extractLeadingLabel(line)
				if !found {
					break
				}
				c.flushString()
				// Si ya había pendingLabels de una línea anterior sin datos, siguen apuntando al mismo punto
				c.pendingLabels = append(c.pendingLabels, lbl)
				if isGlob {
					c.global[lbl] = true
				}
				line = strings.TrimSpace(rest)
				if line == "" {
					break
				}
			}
			if line == "" {
				continue
			}

			fw = strings.ToLower(firstWord(line))
			argsStr := strings.TrimSpace(line[len(fw):])

			// Directivas GAS
			switch fw {
			case ".include":
				inc := strings.Trim(argsStr, "\" ")
				if inc == "data/specials.inc" || inc == "data/script_cmd_table.inc" {
					// Ya cargados en loadScriptCmdTableAndSpecials; evitar duplicados
					continue
				}
				if err := c.assembleFile(inc); err != nil {
					return err
				}
				continue
			case ".string", ".braille":
				strVal, ok := parseGasStringLiteral(argsStr)
				if !ok {
					continue
				}
				if !c.inString {
					// Todas las pendingLabels pertenecen a esta cadena
					c.curStringLbls = append(c.curStringLbls, c.pendingLabels...)
					c.pendingLabels = nil
					c.inString = true
				} else if len(c.pendingLabels) > 0 {
					c.flushString()
					c.curStringLbls = append(c.curStringLbls, c.pendingLabels...)
					c.pendingLabels = nil
					c.inString = true
				}
				c.curStringBuf.WriteString(strVal)
				continue
			case ".set", ".equ", ".equiv":
				parts := splitTopLevelCommas(argsStr)
				if len(parts) >= 2 {
					name := strings.TrimSpace(parts[0])
					if v, ok := c.evalExpr(parts[1]); ok {
						c.consts[name] = v
					}
				}
				continue
			case ".byte":
				c.flushString()
				c.flushPendingAsBytecode()
				for _, item := range splitTopLevelCommas(argsStr) {
					if item == "" {
						continue
					}
					v, ok := c.evalExpr(item)
					if !ok {
						// Soportar expresiones con etiquetas locales adelantadas (p. ej. (.Ldynmultichoice_1_2 - .Ldynmultichoice_1_1) / 4)
						if strings.Contains(item, ".L") || strings.Contains(item, "-") {
							c.byteRelocs = append(c.byteRelocs, byteReloc{
								offset: uint32(len(c.bytecode)),
								expr:   item,
								src:    fmt.Sprintf("%s:%d", src, lineNo+1),
							})
							c.bytecode = append(c.bytecode, 0)
							continue
						}
						c.warnings = append(c.warnings, fmt.Sprintf("%s:%d: .byte no resuelto: %s", src, lineNo+1, item))
						v = 0
					}
					c.bytecode = append(c.bytecode, byte(v))
				}
				continue
			case ".2byte", ".hword", ".short":
				c.flushString()
				c.flushPendingAsBytecode()
				for _, item := range splitTopLevelCommas(argsStr) {
					if item == "" {
						continue
					}
					v, ok := c.evalExpr(item)
					if !ok {
						c.warnings = append(c.warnings, fmt.Sprintf("%s:%d: .2byte no resuelto: %s", src, lineNo+1, item))
						v = 0
					}
					var buf [2]byte
					binary.LittleEndian.PutUint16(buf[:], uint16(v))
					c.bytecode = append(c.bytecode, buf[:]...)
				}
				continue
			case ".4byte", ".word":
				c.flushString()
				c.flushPendingAsBytecode()
				for _, item := range splitTopLevelCommas(argsStr) {
					if item == "" {
						continue
					}
					c.emit4Byte(item, fmt.Sprintf("%s:%d", src, lineNo+1))
				}
				continue
			case ".space", ".skip":
				c.flushString()
				c.flushPendingAsBytecode()
				parts := splitTopLevelCommas(argsStr)
				if len(parts) >= 1 {
					if n, ok := c.evalExpr(parts[0]); ok && n > 0 {
						fill := byte(0)
						if len(parts) >= 2 {
							if fv, ok := c.evalExpr(parts[1]); ok {
								fill = byte(fv)
							}
						}
						for i := int64(0); i < n; i++ {
							c.bytecode = append(c.bytecode, fill)
						}
					}
				}
				continue
			case ".align", ".balign", ".section", ".global", ".globl", ".arm", ".thumb", ".syntax", ".warning", ".error", ".ascii", ".asciz":
				continue
			}

			// Asignación `NAME = expr`
			if eqIdx := strings.Index(line, "="); eqIdx > 0 && !strings.HasPrefix(line, ".") {
				lhs := strings.TrimSpace(line[:eqIdx])
				rhs := strings.TrimSpace(line[eqIdx+1:])
				if isValidIdent(lhs) && !strings.HasPrefix(rhs, "=") {
					if v, ok := c.evalExpr(rhs); ok {
						c.consts[lhs] = v
					}
					continue
				}
			}

			// Invocación de macro
			opName := firstWord(line)
			if m, ok := c.macros[opName]; ok {
				expanded := c.expandMacro(m, strings.TrimSpace(line[len(opName):]))
				if err := c.assembleLines(expanded, src+":"+opName, depth+1); err != nil {
					return err
				}
				continue
			}
			// Intentar insensible a mayúsculas por si acaso
			if m, ok := c.macros[strings.ToLower(opName)]; ok {
				expanded := c.expandMacro(m, strings.TrimSpace(line[len(opName):]))
				if err := c.assembleLines(expanded, src+":"+opName, depth+1); err != nil {
					return err
				}
				continue
			}
		}
	}
	return nil
}

func (c *compiler) emit4Byte(expr string, src string) {
	off := uint32(len(c.bytecode))
	// Detectar si el byte anterior fue SCR_OP_CALLNATIVE (0x23) o SCR_OP_GOTONATIVE (0x24)
	isNative := len(c.bytecode) > 0 && (c.bytecode[len(c.bytecode)-1] == 0x23 || c.bytecode[len(c.bytecode)-1] == 0x24)

	// Comprobar sufijo `+ ROM_SIZE` (requests_effects=1 en callnative/gotonative)
	clean := strings.TrimSpace(expr)
	reqEff := false
	if strings.HasSuffix(clean, "+ ROM_SIZE") {
		clean = strings.TrimSpace(strings.TrimSuffix(clean, "+ ROM_SIZE"))
		reqEff = true
	} else if strings.HasSuffix(clean, "+ROM_SIZE") {
		clean = strings.TrimSpace(strings.TrimSuffix(clean, "+ROM_SIZE"))
		reqEff = true
	}

	// Si es constante numérica conocida (p. ej. NULL, 0, flags de givemon/createmon, valores loadword), emitir directo
	if !isNative && !reqEff {
		if v, ok := c.evalExpr(clean); ok {
			var buf [4]byte
			binary.LittleEndian.PutUint32(buf[:], uint32(v))
			c.bytecode = append(c.bytecode, buf[:]...)
			return
		}
	}

	// Si es puntero/etiqueta/native, reservar 4 bytes y registrar relocación
	c.bytecode = append(c.bytecode, 0, 0, 0, 0)
	c.relocs = append(c.relocs, relocEntry{
		offset:          off,
		expr:            clean,
		requestsEffects: reqEff,
		isNativeSlot:    isNative,
		src:             src,
	})
}

func parseMacroHeader(rest string) (*macroDef, error) {
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return nil, fmt.Errorf(".macro sin nombre")
	}
	name := fields[0]
	paramPart := strings.TrimSpace(rest[len(name):])
	m := &macroDef{name: name}
	if paramPart == "" {
		return m, nil
	}
	// En event.inc (p. ej. trainerbattle) algunos parámetros se separan por espacio sin coma!
	// Normalizar: dividir por comas primero, y si un trozo contiene múltiples tokens `a:req b:req` sin `=`, dividirlos.
	rawParams := splitTopLevelCommas(paramPart)
	var toks []string
	for _, rp := range rawParams {
		rp = strings.TrimSpace(rp)
		if rp == "" {
			continue
		}
		if strings.Contains(rp, "=") {
			toks = append(toks, rp)
		} else {
			toks = append(toks, strings.Fields(rp)...)
		}
	}
	for _, tk := range toks {
		p := macroParam{}
		if eq := strings.Index(tk, "="); eq >= 0 {
			p.name = strings.TrimSpace(tk[:eq])
			p.defaultVal = strings.TrimSpace(tk[eq+1:])
		} else {
			p.name = tk
		}
		if strings.HasSuffix(p.name, ":req") {
			p.required = true
			p.name = strings.TrimSuffix(p.name, ":req")
		} else if strings.HasSuffix(p.name, ":vararg") {
			p.vararg = true
			p.name = strings.TrimSuffix(p.name, ":vararg")
		}
		m.params = append(m.params, p)
	}
	return m, nil
}

func (c *compiler) expandMacro(m *macroDef, argsStr string) []string {
	c.macroInvocations++
	invID := strconv.Itoa(c.macroInvocations)

	vals := make(map[string]string, len(m.params))
	for _, p := range m.params {
		vals[p.name] = p.defaultVal
	}

	rawArgs := splitMacroCallArgs(argsStr, len(m.params))
	posIdx := 0
	for i, arg := range rawArgs {
		arg = strings.TrimSpace(arg)
		// Soporte de argumento con nombre: `requests_effects=1` o `item=ITEM_POTION`
		if eq := strings.Index(arg, "="); eq > 0 {
			k := strings.TrimSpace(arg[:eq])
			if _, isParam := vals[k]; isParam {
				vals[k] = strings.TrimSpace(arg[eq+1:])
				continue
			}
		}
		if posIdx < len(m.params) {
			p := m.params[posIdx]
			if p.vararg {
				vals[p.name] = strings.Join(rawArgs[i:], ", ")
				break
			}
			if arg != "" || !p.required {
				if arg != "" {
					vals[p.name] = arg
				}
			}
			posIdx++
		}
	}

	// Ordenar parámetros de más largo a más corto para evitar sustituciones parciales (\item vs \item2)
	paramNames := make([]string, 0, len(m.params))
	for _, p := range m.params {
		paramNames = append(paramNames, p.name)
	}
	sort.Slice(paramNames, func(i, j int) bool {
		return len(paramNames[i]) > len(paramNames[j])
	})

	out := make([]string, 0, len(m.body))
	for _, bl := range m.body {
		s := strings.ReplaceAll(bl, `\@`, invID)
		for _, pn := range paramNames {
			v := vals[pn]
			s = strings.ReplaceAll(s, `\`+pn+`\()`, v)
			s = replaceMacroParam(s, pn, v)
		}
		out = append(out, s)
	}
	return out
}

func replaceMacroParam(s, name, val string) string {
	needle := `\` + name
	if !strings.Contains(s, needle) {
		return s
	}
	var out strings.Builder
	i := 0
	for i < len(s) {
		if strings.HasPrefix(s[i:], needle) {
			end := i + len(needle)
			if end == len(s) || !isIdentCont(s[end]) {
				out.WriteString(val)
				i = end
				continue
			}
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func isGasIfDirective(fw string) bool {
	switch fw {
	case ".if", ".ifdef", ".ifndef", ".ifnb", ".ifb", ".ifgt", ".iflt", ".ifge", ".ifle", ".ifeq", ".ifne", ".ifc", ".ifnc":
		return true
	}
	return false
}

func (c *compiler) evalGasCond(line string) bool {
	fw := strings.ToLower(firstWord(line))
	arg := strings.TrimSpace(line[len(fw):])
	switch fw {
	case ".if", "#if":
		v, ok := c.evalExpr(arg)
		if !ok {
			// Soporte de `sym == FALSE` cuando sym es etiqueta no definida como constante numérica
			if strings.Contains(arg, "==") {
				parts := strings.SplitN(arg, "==", 2)
				l := strings.TrimSpace(parts[0])
				r := strings.TrimSpace(parts[1])
				lv, lok := c.evalExpr(l)
				rv, rok := c.evalExpr(r)
				if lok && rok {
					return lv == rv
				}
				return l == r
			}
			if strings.Contains(arg, "!=") {
				parts := strings.SplitN(arg, "!=", 2)
				l := strings.TrimSpace(parts[0])
				r := strings.TrimSpace(parts[1])
				lv, lok := c.evalExpr(l)
				rv, rok := c.evalExpr(r)
				if lok && rok {
					return lv != rv
				}
				return l != r
			}
			return false
		}
		return v != 0
	case ".ifdef", "#ifdef":
		_, ok := c.consts[arg]
		return ok
	case ".ifndef", "#ifndef":
		_, ok := c.consts[arg]
		return !ok
	case ".ifnb":
		return strings.TrimSpace(arg) != ""
	case ".ifb":
		return strings.TrimSpace(arg) == ""
	case ".ifgt":
		v, ok := c.evalExpr(arg)
		return ok && v > 0
	case ".iflt":
		v, ok := c.evalExpr(arg)
		return ok && v < 0
	case ".ifge":
		v, ok := c.evalExpr(arg)
		return ok && v >= 0
	case ".ifle":
		v, ok := c.evalExpr(arg)
		return ok && v <= 0
	case ".ifeq":
		v, ok := c.evalExpr(arg)
		return ok && v == 0
	case ".ifne":
		v, ok := c.evalExpr(arg)
		return ok && v != 0
	case ".ifc":
		parts := splitTopLevelCommas(arg)
		if len(parts) == 2 {
			return strings.TrimSpace(parts[0]) == strings.TrimSpace(parts[1])
		}
		return false
	case ".ifnc":
		parts := splitTopLevelCommas(arg)
		if len(parts) == 2 {
			return strings.TrimSpace(parts[0]) != strings.TrimSpace(parts[1])
		}
		return true
	}
	return false
}

func firstWord(s string) string {
	i := 0
	for i < len(s) && s[i] != ' ' && s[i] != '\t' {
		i++
	}
	return s[:i]
}

func isValidIdent(s string) bool {
	if s == "" || !isIdentStart(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isIdentCont(s[i]) {
			return false
		}
	}
	return true
}

func extractLeadingLabel(line string) (label string, isGlobal bool, rest string, found bool) {
	if line == "" || line[0] == '#' || line[0] == '"' {
		return "", false, line, false
	}
	// Permitir etiquetas locales GAS `.Lfoo:` pero no directivas `.byte`, `.if`, etc.
	if line[0] == '.' && !strings.HasPrefix(line, ".L") {
		return "", false, line, false
	}
	i := 0
	for i < len(line) && (isIdentCont(line[i]) || line[i] == '$') {
		i++
	}
	if i == 0 || i >= len(line) || line[i] != ':' {
		return "", false, line, false
	}
	label = line[:i]
	if i+1 < len(line) && line[i+1] == ':' {
		return label, true, line[i+2:], true
	}
	return label, false, line[i+1:], true
}

// splitMacroCallArgs divide argumentos de invocación de macro GAS soportando tanto comas
// como argumentos separados por espacio sin coma (p. ej. `copyvar VAR_0x8006 VAR_0x8004`).
func splitMacroCallArgs(s string, maxParams int) []string {
	commaParts := splitTopLevelCommas(s)
	if len(commaParts) == 0 {
		return nil
	}
	var out []string
	for _, part := range commaParts {
		if len(out) >= maxParams {
			out = append(out, part)
			continue
		}
		// Si no tiene operadores aritméticos ni paréntesis ni comillas y contiene espacios, dividir por espacios
		if strings.ContainsAny(part, " \t") && !strings.ContainsAny(part, `"+-*/%&|^~<>()?!`) {
			fields := strings.Fields(part)
			if len(fields) > 1 && !strings.Contains(fields[0], "=") {
				out = append(out, fields...)
				continue
			}
		}
		out = append(out, part)
	}
	return out
}

func parseGasStringLiteral(s string) (string, bool) {
	q1 := strings.IndexByte(s, '"')
	if q1 < 0 {
		return "", false
	}
	q2 := strings.LastIndexByte(s, '"')
	if q2 <= q1 {
		return "", false
	}
	raw := s[q1+1 : q2]
	// Quitar terminador '$' de PBH si existe al final
	raw = strings.TrimSuffix(raw, "$")
	return raw, true
}

// --- Resolución de relocaciones y extracción de tablas ---

func (c *compiler) internNative(name string) uint32 {
	if id, ok := c.nativeMap[name]; ok {
		return id
	}
	id := uint32(len(c.nativeOrder) + 1) // base 1; 0 = NativeNone
	c.nativeOrder = append(c.nativeOrder, name)
	c.nativeMap[name] = id
	return id
}

func (c *compiler) resolveRelocations() {
	c.flushString()
	c.flushPendingAsBytecode()

	// Exponer offsets de etiquetas de bytecode como constantes temporales para resolver byteRelocs (.Ldynmultichoice_*)
	for _, br := range c.byteRelocs {
		for lbl, ptr := range c.labels {
			if strings.HasPrefix(lbl, ".L") && (ptr&ptrTagMask) == ptrTagBytecode {
				c.consts[lbl] = int64(ptr & ptrPayloadMask)
			}
		}
		if v, ok := c.evalExpr(br.expr); ok {
			c.bytecode[br.offset] = byte(v)
		} else {
			c.warnings = append(c.warnings, fmt.Sprintf("%s: .byte diferido no resuelto: %s", br.src, br.expr))
		}
	}

	for _, rel := range c.relocs {
		var ptr uint32
		if rel.isNativeSlot {
			id := c.internNative(rel.expr)
			ptr = ptrTagNative | id
			if rel.requestsEffects {
				ptr |= ptrFlagRequestsEffects
			}
		} else if target, ok := c.labels[rel.expr]; ok {
			ptr = target
		} else if v, ok := c.evalExpr(rel.expr); ok {
			ptr = uint32(v)
		} else {
			// Soporte de desplazamientos simples `Label + N`
			if plus := strings.Index(rel.expr, "+"); plus > 0 {
				lhs := strings.TrimSpace(rel.expr[:plus])
				rhs := strings.TrimSpace(rel.expr[plus+1:])
				if base, bok := c.labels[lhs]; bok {
					if off, ook := c.evalExpr(rhs); ook && (base&ptrTagMask) == ptrTagBytecode {
						ptr = ptrTagBytecode | ((base & ptrPayloadMask) + uint32(off))
					}
				}
			}
			if ptr == 0 {
				// Referencia externa a símbolo C (p. ej. gText_* en src/strings.c o puntero de tabla)
				// Asignar string placeholder simbólica para trazabilidad limpia en cliente/servidor
				symText := "@" + rel.expr
				id, exists := c.stringIdx[symText]
				if !exists {
					id = uint32(len(c.stringsList))
					c.stringsList = append(c.stringsList, symText)
					c.stringIdx[symText] = id
				}
				ptr = ptrTagString | id
				c.unresolved4[rel.expr]++
			}
		}
		binary.LittleEndian.PutUint32(c.bytecode[rel.offset:rel.offset+4], ptr)
	}
}

func (c *compiler) extractStdScripts() []uint32 {
	ptr, ok := c.labels["gStdScripts"]
	if !ok || (ptr&ptrTagMask) != ptrTagBytecode {
		return nil
	}
	endPtr, hasEnd := c.labels["gStdScripts_End"]
	start := ptr & ptrPayloadMask
	count := uint32(13)
	if hasEnd && (endPtr&ptrTagMask) == ptrTagBytecode && (endPtr&ptrPayloadMask) > start {
		count = ((endPtr & ptrPayloadMask) - start) / 4
	}
	out := make([]uint32, 0, count)
	for i := uint32(0); i < count; i++ {
		off := start + i*4
		if int(off+4) > len(c.bytecode) {
			break
		}
		out = append(out, binary.LittleEndian.Uint32(c.bytecode[off:off+4]))
	}
	return out
}

func (c *compiler) extractMapScripts() map[string]compiledMapScripts {
	out := make(map[string]compiledMapScripts)
	for lbl, ptr := range c.labels {
		if !strings.HasSuffix(lbl, "_MapScripts") || (ptr&ptrTagMask) != ptrTagBytecode {
			continue
		}
		off := int(ptr & ptrPayloadMask)
		var ms compiledMapScripts
		for off < len(c.bytecode) {
			tag := c.bytecode[off]
			if tag == 0 {
				break
			}
			if off+5 > len(c.bytecode) {
				break
			}
			target := binary.LittleEndian.Uint32(c.bytecode[off+1 : off+5])
			off += 5
			switch tag {
			case 1: // MAP_SCRIPT_ON_LOAD
				ms.OnLoad = target
			case 2: // MAP_SCRIPT_ON_FRAME_TABLE
				ms.OnFrame = c.parseMapScript2Table(target)
			case 3: // MAP_SCRIPT_ON_TRANSITION
				ms.OnTransition = target
			case 4: // MAP_SCRIPT_ON_WARP_INTO_MAP_TABLE
				ms.OnWarpInto = c.parseMapScript2Table(target)
			case 5: // MAP_SCRIPT_ON_RESUME
				ms.OnResume = target
			case 6: // MAP_SCRIPT_ON_DIVE_WARP
				ms.OnDiveWarp = target
			case 7: // MAP_SCRIPT_ON_RETURN_TO_FIELD
				ms.OnReturnToField = target
			}
		}
		out[lbl] = ms
	}
	return out
}

func (c *compiler) parseMapScript2Table(ptr uint32) []compiledMapScript2 {
	if (ptr & ptrTagMask) != ptrTagBytecode {
		return nil
	}
	off := int(ptr & ptrPayloadMask)
	var entries []compiledMapScript2
	for off+2 <= len(c.bytecode) {
		v1 := binary.LittleEndian.Uint16(c.bytecode[off : off+2])
		if v1 == 0 {
			break
		}
		if off+8 > len(c.bytecode) {
			break
		}
		v2 := binary.LittleEndian.Uint16(c.bytecode[off+2 : off+4])
		scriptPtr := binary.LittleEndian.Uint32(c.bytecode[off+4 : off+8])
		entries = append(entries, compiledMapScript2{
			VarID:   v1,
			Compare: v2,
			Script:  scriptPtr,
		})
		off += 8
	}
	return entries
}

// --- Generación de backend/internal/scriptvm/script_ids_gen.go ---

func toExportedGoIdent(prefix, raw string) string {
	parts := strings.Split(raw, "_")
	var b strings.Builder
	b.WriteString(prefix)
	for _, p := range parts {
		if p == "" {
			continue
		}
		r := []rune(p)
		r[0] = unicode.ToUpper(r[0])
		b.WriteString(string(r))
	}
	return b.String()
}

func (c *compiler) generateScriptIDsGo() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by tools/pbh-overworld-scripts; DO NOT EDIT.\n")
	buf.WriteString("// PBH Ref: data/specials.inc, asm/macros/event.inc, data/event_scripts.s\n")
	buf.WriteString("package scriptvm\n\n")

	buf.WriteString("// Etiquetas de puntero de 32 bits usadas en el bytecode compilado de overworld.\n")
	buf.WriteString("const (\n")
	buf.WriteString("\tPtrNull                uint32 = 0x00000000\n")
	buf.WriteString("\tPtrTagMask             uint32 = 0xF0000000\n")
	buf.WriteString("\tPtrTagBytecode         uint32 = 0x10000000\n")
	buf.WriteString("\tPtrTagString           uint32 = 0x20000000\n")
	buf.WriteString("\tPtrTagNative           uint32 = 0x30000000\n")
	buf.WriteString("\tPtrFlagRequestsEffects uint32 = 0x08000000\n")
	buf.WriteString("\tPtrPayloadMask         uint32 = 0x07FFFFFF\n")
	buf.WriteString(")\n\n")

	// SpecialID
	buf.WriteString("// SpecialID identifica cada función registrada en gSpecials (PBH: data/specials.inc).\n")
	buf.WriteString("type SpecialID uint16\n\n")
	buf.WriteString("const (\n")
	usedSpec := make(map[string]int)
	for _, sp := range c.specials {
		ident := toExportedGoIdent("Special", sp.name)
		if n := usedSpec[ident]; n > 0 {
			ident = fmt.Sprintf("%s_%d", ident, n+1)
		}
		usedSpec[ident]++
		fmt.Fprintf(&buf, "\t%s SpecialID = %d // %s\n", ident, sp.id, sp.name)
	}
	fmt.Fprintf(&buf, "\tSpecialCount SpecialID = %d\n", len(c.specials))
	buf.WriteString(")\n\n")

	// Tabla de nombres y requests_effects de specials (no exportada)
	fmt.Fprintf(&buf, "var specialNames = [%d]string{\n", len(c.specials))
	for _, sp := range c.specials {
		fmt.Fprintf(&buf, "\t%d: %q,\n", sp.id, sp.name)
	}
	buf.WriteString("}\n\n")

	fmt.Fprintf(&buf, "var specialRequestsEffects = [%d]bool{\n", len(c.specials))
	for _, sp := range c.specials {
		if sp.requestsEffects {
			fmt.Fprintf(&buf, "\t%d: true,\n", sp.id)
		}
	}
	buf.WriteString("}\n\n")

	buf.WriteString("// SpecialName devuelve el nombre PBH del special id.\n")
	buf.WriteString("func SpecialName(id SpecialID) string {\n")
	buf.WriteString("\tif int(id) >= len(specialNames) {\n\t\treturn \"\"\n\t}\n")
	buf.WriteString("\treturn specialNames[id]\n}\n\n")

	buf.WriteString("// SpecialRequestsEffects indica si el special está instrumentado con requests_effects=1 en PBH.\n")
	buf.WriteString("func SpecialRequestsEffects(id SpecialID) bool {\n")
	buf.WriteString("\tif int(id) >= len(specialRequestsEffects) {\n\t\treturn false\n\t}\n")
	buf.WriteString("\treturn specialRequestsEffects[id]\n}\n\n")

	// NativeID (ordenado alfabéticamente de forma determinista)
	sortedNatives := make([]string, len(c.nativeOrder))
	copy(sortedNatives, c.nativeOrder)
	// Mantener orden determinista del slice tal como se indexa en el bytecode; ordenamos antes de resolver relocs.
	buf.WriteString("// NativeID identifica cada función nativa invocada vía callnative/gotonative.\n")
	buf.WriteString("type NativeID uint32\n\n")
	buf.WriteString("const (\n")
	buf.WriteString("\tNativeNone NativeID = 0\n")
	usedNat := make(map[string]int)
	for i, name := range c.nativeOrder {
		ident := toExportedGoIdent("Native", name)
		if n := usedNat[ident]; n > 0 {
			ident = fmt.Sprintf("%s_%d", ident, n+1)
		}
		usedNat[ident]++
		fmt.Fprintf(&buf, "\t%s NativeID = %d // %s\n", ident, i+1, name)
	}
	fmt.Fprintf(&buf, "\tNativeCount NativeID = %d\n", len(c.nativeOrder)+1)
	buf.WriteString(")\n\n")

	fmt.Fprintf(&buf, "var nativeNames = [%d]string{\n", len(c.nativeOrder)+1)
	for i, name := range c.nativeOrder {
		fmt.Fprintf(&buf, "\t%d: %q,\n", i+1, name)
	}
	buf.WriteString("}\n\n")

	buf.WriteString("// NativeName devuelve el nombre PBH de la función nativa id.\n")
	buf.WriteString("func NativeName(id NativeID) string {\n")
	buf.WriteString("\tif int(id) >= len(nativeNames) {\n\t\treturn \"\"\n\t}\n")
	buf.WriteString("\treturn nativeNames[id]\n}\n\n")

	// Nombres de etiquetas globales EventScript_* y Std_*
	var eventLabels []string
	for lbl := range c.global {
		if strings.HasPrefix(lbl, "EventScript_") || strings.HasPrefix(lbl, "Std_") || strings.HasPrefix(lbl, "Common_EventScript_") {
			eventLabels = append(eventLabels, lbl)
		}
	}
	sort.Strings(eventLabels)
	buf.WriteString("// Etiquetas globales estándar de scripts de overworld (EventScript_*, Std_*, Common_EventScript_*).\n")
	buf.WriteString("const (\n")
	usedLbl := make(map[string]int)
	for _, lbl := range eventLabels {
		ident := "Label" + strings.ReplaceAll(lbl, "_", "")
		if n := usedLbl[ident]; n > 0 {
			ident = fmt.Sprintf("%s_%d", ident, n+1)
		}
		usedLbl[ident]++
		fmt.Fprintf(&buf, "\t%s = %q\n", ident, lbl)
	}
	buf.WriteString(")\n")

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return buf.Bytes(), fmt.Errorf("gofmt falló en script_ids_gen.go: %w", err)
	}
	return formatted, nil
}

func main() {
	pbhDir := flag.String("pbh", "/home/f4nk1/Projects/Pokeemerald-Base-Hispana", "Ruta al repositorio PBH")
	outDir := flag.String("out", "", "Directorio donde emitir overworld_scripts.json y strings.json")
	outGo := flag.String("out-go", "", "Ruta de salida para script_ids_gen.go")
	checkMode := flag.Bool("check", false, "Verifica determinismo y coincidencia con script_ids_gen.go sin sobreescribirlo")
	flag.Parse()

	c := newCompiler(*pbhDir)
	if err := c.loadJSONGeneratedConstants(); err != nil {
		fmt.Fprintf(os.Stderr, "error cargando constantes JSON PBH: %v\n", err)
		os.Exit(1)
	}
	if err := c.loadCHeaders(); err != nil {
		fmt.Fprintf(os.Stderr, "error cargando headers C PBH: %v\n", err)
		os.Exit(1)
	}
	if err := c.loadScriptCmdTableAndSpecials(); err != nil {
		fmt.Fprintf(os.Stderr, "error cargando script_cmd_table/specials: %v\n", err)
		os.Exit(1)
	}

	// Compilar punto de entrada principal de PBH (incluye macros, scripts globales y mapas Emerald)
	if err := c.assembleFile("data/event_scripts.s"); err != nil {
		fmt.Fprintf(os.Stderr, "error ensamblando data/event_scripts.s: %v\n", err)
		os.Exit(1)
	}

	// Pre-ordenar natives alfabéticamente (tanto los usados en scripts como los declarados en asm/macros/event.inc)
	// antes de resolver relocaciones para IDs 100% deterministas.
	nativeSet := make(map[string]struct{})
	for _, rel := range c.relocs {
		if rel.isNativeSlot {
			nativeSet[rel.expr] = struct{}{}
		}
	}
	if evInc, err := os.ReadFile(filepath.Join(*pbhDir, "asm/macros/event.inc")); err == nil {
		reNat := regexp.MustCompile(`(?m)^\s*(?:callnative|gotonative)\s+([A-Za-z_][A-Za-z0-9_]*)`)
		for _, m := range reNat.FindAllStringSubmatch(string(evInc), -1) {
			if m[1] != "func" {
				nativeSet[m[1]] = struct{}{}
			}
		}
	}
	var preSortedNatives []string
	for name := range nativeSet {
		preSortedNatives = append(preSortedNatives, name)
	}
	sort.Strings(preSortedNatives)
	for _, name := range preSortedNatives {
		c.internNative(name)
	}

	c.resolveRelocations()

	stdScripts := c.extractStdScripts()
	mapScripts := c.extractMapScripts()

	sum := sha256.Sum256(c.bytecode)
	hashHex := hex.EncodeToString(sum[:])

	specNames := make([]string, len(c.specials))
	specEff := make([]bool, len(c.specials))
	for i, sp := range c.specials {
		specNames[i] = sp.name
		specEff[i] = sp.requestsEffects
	}

	bundle := scriptBundle{
		FormatVersion:          1,
		BytecodeB64:            base64.StdEncoding.EncodeToString(c.bytecode),
		BytecodeLen:            len(c.bytecode),
		BytecodeSHA256:         hashHex,
		StdScripts:             stdScripts,
		Labels:                 c.labels,
		MapScripts:             mapScripts,
		SpecialNames:           specNames,
		SpecialRequestsEffects: specEff,
		NativeNames:            c.nativeOrder,
	}

	strLabels := make(map[string]uint32)
	for lbl, ptr := range c.labels {
		if (ptr & ptrTagMask) == ptrTagString {
			strLabels[lbl] = ptr & ptrPayloadMask
		}
	}
	strBundle := stringsBundle{
		FormatVersion: 1,
		Strings:       c.stringsList,
		Labels:        strLabels,
	}

	if *outDir != "" {
		if err := os.MkdirAll(*outDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error creando %s: %v\n", *outDir, err)
			os.Exit(1)
		}
		bJSON, err := json.Marshal(bundle)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error serializando bundle: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(*outDir, "overworld_scripts.json"), bJSON, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "error escribiendo overworld_scripts.json: %v\n", err)
			os.Exit(1)
		}
		sJSON, err := json.Marshal(strBundle)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error serializando strings: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(filepath.Join(*outDir, "strings.json"), sJSON, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "error escribiendo strings.json: %v\n", err)
			os.Exit(1)
		}
	}

	genGo, err := c.generateScriptIDsGo()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error generando script_ids_gen.go: %v\n", err)
		os.Exit(1)
	}

	if *outGo != "" {
		if *checkMode {
			existing, err := os.ReadFile(*outGo)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error leyendo %s para --check: %v\n", *outGo, err)
				os.Exit(1)
			}
			if !bytes.Equal(existing, genGo) {
				fmt.Fprintf(os.Stderr, "DIFF detectado en %s (--check falló)\n", *outGo)
				os.Exit(1)
			}
		} else {
			if err := os.MkdirAll(filepath.Dir(*outGo), 0o755); err != nil {
				fmt.Fprintf(os.Stderr, "error creando dir para %s: %v\n", *outGo, err)
				os.Exit(1)
			}
			if err := os.WriteFile(*outGo, genGo, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "error escribiendo %s: %v\n", *outGo, err)
				os.Exit(1)
			}
		}
	}

	mode := "BUILD"
	if *checkMode {
		mode = "CHECK"
	}
	fmt.Printf("OK (%s): %d archivos, %d bytes bytecode (sha256=%s), %d etiquetas, %d map_scripts, %d std_scripts, %d strings, %d specials, %d natives, %d avisos, %d símbolos C externos\n",
		mode, c.includedFiles, len(c.bytecode), hashHex[:12], len(c.labels), len(mapScripts), len(stdScripts), len(c.stringsList), len(c.specials), len(c.nativeOrder), len(c.warnings), len(c.unresolved4))
	if len(c.warnings) > 0 {
		limit := len(c.warnings)
		if limit > 15 {
			limit = 15
		}
		for i := 0; i < limit; i++ {
			fmt.Fprintf(os.Stderr, "  WARN: %s\n", c.warnings[i])
		}
	}
}
