// Herramienta determinista de generación de constantes de mundo/scripts y extracción de datos de servidor
// desde Pokeemerald-Base-Hispana (PBH) hacia backend/internal/constants/*_gen.go y bundles JSON opcionales (--out).
package main

import (
	"bytes"
	"encoding/binary"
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
)

func main() {
	pbhDir := flag.String("pbh", "/home/f4nk1/Projects/Pokeemerald-Base-Hispana", "Ruta raíz del repositorio local de PBH")
	repoDir := flag.String("repo", ".", "Ruta raíz del repositorio pokemno_re")
	outDataDir := flag.String("out", "", "Directorio opcional donde exportar JSON de mundo/social para servidor (p. ej. /tmp/world_data)")
	checkOnly := flag.Bool("check", false, "Verifica que los archivos *_gen.go en constants/ coincidan bit a bit sin escribir en disco")
	flag.Parse()

	genFiles, stats, err := generateConstantFiles(*pbhDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error generando constantes: %v\n", err)
		os.Exit(1)
	}

	constDir := filepath.Join(*repoDir, "backend", "internal", "constants")
	for filename, wantBytes := range genFiles {
		dstPath := filepath.Join(constDir, filename)
		if *checkOnly {
			gotBytes, err := os.ReadFile(dstPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "FALLO (--check): no se pudo leer %s: %v\n", dstPath, err)
				os.Exit(1)
			}
			if !bytes.Equal(gotBytes, wantBytes) {
				fmt.Fprintf(os.Stderr, "FALLO (--check): %s difiere de la salida determinista de PBH\n", dstPath)
				os.Exit(1)
			}
		} else {
			if err := os.WriteFile(dstPath, wantBytes, 0o644); err != nil {
				fmt.Fprintf(os.Stderr, "error escribiendo %s: %v\n", dstPath, err)
				os.Exit(1)
			}
		}
	}

	if *outDataDir != "" {
		extStats, err := extractServerWorldData(*pbhDir, *outDataDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error extrayendo datos de servidor: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("OK (--out=%s): %d mapas Emerald, %d layouts, %d tilesets, %d mapsecs, %d multichoice, %d grupos EasyChat, %d MatchCall.\n",
			*outDataDir, extStats.maps, extStats.layouts, extStats.tilesets, extStats.mapSecs, extStats.multichoice, extStats.easyChatGroups, extStats.matchCallEntries)
	}

	mode := "GENERADO"
	if *checkOnly {
		mode = "OK (--check)"
	}
	fmt.Printf("%s: %d grupos (%d mapas), %d layouts, %d mapsecs, %d event IDs, %d heal locations, %d script opcodes verificados.\n",
		mode, stats.mapGroups, stats.maps, stats.layouts, stats.mapSecs, stats.eventIDs, stats.healLocations, stats.scriptOpcodes)
}

type genStats struct {
	mapGroups     int
	maps          int
	layouts       int
	mapSecs       int
	eventIDs      int
	healLocations int
	scriptOpcodes int
}

type extractStats struct {
	maps             int
	layouts          int
	tilesets         int
	mapSecs          int
	multichoice      int
	easyChatGroups   int
	matchCallEntries int
}

// =========================================================================
// 1. Generación de las 6 cabeceras faltantes en backend/internal/constants/
// =========================================================================

func generateConstantFiles(pbhDir string) (map[string][]byte, genStats, error) {
	var stats genStats
	files := make(map[string][]byte)

	// 1a. map_groups_gen.go + map_event_ids_gen.go
	mgBytes, meBytes, groupsCount, mapsCount, eventIDsCount, err := buildMapGroupsAndEventIDs(pbhDir)
	if err != nil {
		return nil, stats, err
	}
	files["map_groups_gen.go"] = mgBytes
	files["map_event_ids_gen.go"] = meBytes
	stats.mapGroups = groupsCount
	stats.maps = mapsCount
	stats.eventIDs = eventIDsCount

	// 1b. layouts_gen.go
	layBytes, layCount, err := buildLayoutsConstants(pbhDir)
	if err != nil {
		return nil, stats, err
	}
	files["layouts_gen.go"] = layBytes
	stats.layouts = layCount

	// 1c. region_map_sections_gen.go
	rmBytes, rmCount, err := buildRegionMapSections(pbhDir)
	if err != nil {
		return nil, stats, err
	}
	files["region_map_sections_gen.go"] = rmBytes
	stats.mapSecs = rmCount

	// 1d. heal_locations_gen.go
	hlBytes, hlCount, err := buildHealLocationsConstants(pbhDir)
	if err != nil {
		return nil, stats, err
	}
	files["heal_locations_gen.go"] = hlBytes
	stats.healLocations = hlCount

	// 1e. script_commands_gen.go
	scBytes, scCount, err := buildScriptCommandsConstants(pbhDir)
	if err != nil {
		return nil, stats, err
	}
	files["script_commands_gen.go"] = scBytes
	stats.scriptOpcodes = scCount

	return files, stats, nil
}

// --- Conversión determinista SNAKE_CASE -> GoCamelCase preservando acrónimos PBH ---

var knownAcronyms = map[string]string{
	"ID":   "ID",
	"NPC":  "NPC",
	"PC":   "PC",
	"HP":   "HP",
	"PP":   "PP",
	"TV":   "TV",
	"TM":   "TM",
	"HM":   "HM",
	"SS":   "SS",
	"VR":   "VR",
	"MT":   "Mt",
	"OK":   "OK",
	"NO":   "No",
	"BGM":  "BGM",
	"SE":   "SE",
	"RNG":  "RNG",
	"RTC":  "RTC",
	"IV":   "IV",
	"EV":   "EV",
	"IVS":  "IVs",
	"EVS":  "EVs",
	"EXP":  "Exp",
	"KO":   "KO",
	"FRLG": "FRLG",
	"ORAS": "ORAS",
	"BP":   "BP",
	"MC":   "MC",
	"EC":   "EC",
	"STD":  "Std",
	"RAM":  "RAM",
	"PTR":  "Ptr",
	"VAR":  "Var",
	"NOP":  "Nop",
	"XY":   "XY",
	"1F":   "1F",
	"2F":   "2F",
	"3F":   "3F",
	"4F":   "4F",
	"5F":   "5F",
	"6F":   "6F",
	"7F":   "7F",
	"B1F":  "B1F",
	"B2F":  "B2F",
	"B3F":  "B3F",
	"B4F":  "B4F",
	"1R":   "1R",
	"2R":   "2R",
	"3R":   "3R",
}

func snakeToGoIdent(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		up := strings.ToUpper(p)
		if rep, ok := knownAcronyms[up]; ok {
			b.WriteString(rep)
			continue
		}
		low := strings.ToLower(p)
		b.WriteString(strings.ToUpper(low[:1]))
		b.WriteString(low[1:])
	}
	return b.String()
}

func formatGoSource(name string, src []byte) ([]byte, error) {
	out, err := format.Source(src)
	if err != nil {
		return nil, fmt.Errorf("gofmt %s: %w\n--- source preview ---\n%s", name, err, string(src[:min(len(src), 1200)]))
	}
	return out, nil
}

// --- 1a. map_groups_gen.go & map_event_ids_gen.go ---

type pbhMapConnection struct {
	Map       string `json:"map"`
	Offset    int    `json:"offset"`
	Direction string `json:"direction"`
}

type pbhObjectEvent struct {
	Type              string `json:"type"`
	LocalID           string `json:"local_id"`
	GraphicsID        string `json:"graphics_id"`
	X                 int    `json:"x"`
	Y                 int    `json:"y"`
	Elevation         int    `json:"elevation"`
	MovementType      string `json:"movement_type"`
	MovementRangeX    int    `json:"movement_range_x"`
	MovementRangeY    int    `json:"movement_range_y"`
	TrainerType       string `json:"trainer_type"`
	TrainerSightBerry string `json:"trainer_sight_or_berry_tree_id"`
	Script            string `json:"script"`
	Flag              string `json:"flag"`
	TargetLocalID     string `json:"target_local_id"`
	TargetMap         string `json:"target_map"`
}

type pbhWarpEvent struct {
	WarpID     string `json:"warp_id"`
	X          int    `json:"x"`
	Y          int    `json:"y"`
	Elevation  int    `json:"elevation"`
	DestMap    string `json:"dest_map"`
	DestWarpID string `json:"dest_warp_id"`
}

type pbhCoordEvent struct {
	Type      string `json:"type"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Elevation int    `json:"elevation"`
	Var       string `json:"var"`
	VarValue  string `json:"var_value"`
	Script    string `json:"script"`
	Weather   string `json:"weather"`
}

type pbhBgEvent struct {
	Type            string `json:"type"`
	X               int    `json:"x"`
	Y               int    `json:"y"`
	Elevation       int    `json:"elevation"`
	PlayerFacingDir string `json:"player_facing_dir"`
	Script          string `json:"script"`
	Item            string `json:"item"`
	Flag            string `json:"flag"`
	SecretBaseID    string `json:"secret_base_id"`
}

type pbhMapJSON struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Layout           string          `json:"layout"`
	Music            string          `json:"music"`
	RegionMapSection string          `json:"region_map_section"`
	RequiresFlash    bool            `json:"requires_flash"`
	Weather          string          `json:"weather"`
	MapType          string          `json:"map_type"`
	AllowCycling     bool            `json:"allow_cycling"`
	AllowEscaping    bool            `json:"allow_escaping"`
	AllowRunning     bool            `json:"allow_running"`
	ShowMapName      bool            `json:"show_map_name"`
	BattleScene      string          `json:"battle_scene"`
	ConnectionsRaw   json.RawMessage `json:"connections"`
	ObjectEventsRaw  json.RawMessage `json:"object_events"`
	WarpEventsRaw    json.RawMessage `json:"warp_events"`
	CoordEventsRaw   json.RawMessage `json:"coord_events"`
	BgEventsRaw      json.RawMessage `json:"bg_events"`
}

func decodeOptionalSlice[T any](raw json.RawMessage) ([]T, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, nil
	}
	var out []T
	if err := json.Unmarshal(trimmed, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func loadMapGroupsOrder(pbhDir string) ([]string, map[string][]string, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "data", "maps", "map_groups.json"))
	if err != nil {
		return nil, nil, err
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, nil, err
	}
	var groupOrder []string
	if err := json.Unmarshal(obj["group_order"], &groupOrder); err != nil {
		return nil, nil, err
	}
	groups := make(map[string][]string, len(groupOrder))
	for _, g := range groupOrder {
		var list []string
		if err := json.Unmarshal(obj[g], &list); err != nil {
			return nil, nil, fmt.Errorf("map_groups %s: %w", g, err)
		}
		groups[g] = list
	}
	return groupOrder, groups, nil
}

func buildMapGroupsAndEventIDs(pbhDir string) ([]byte, []byte, int, int, int, error) {
	groupOrder, groups, err := loadMapGroupsOrder(pbhDir)
	if err != nil {
		return nil, nil, 0, 0, 0, err
	}

	var mgBuf bytes.Buffer
	mgBuf.WriteString("// Code generated by tools/pbh-world-data from data/maps/map_groups.json; DO NOT EDIT.\n")
	mgBuf.WriteString("// PBH Ref: include/constants/map_groups.h (generado por tools/mapjson)\n")
	mgBuf.WriteString("package constants\n\n")
	mgBuf.WriteString("const (\n")

	// Índices de grupo (MapGroupNum*)
	mgBuf.WriteString("\t// Índices de grupo de mapa (gMapGroup_*)\n")
	for gIdx, gName := range groupOrder {
		short := strings.TrimPrefix(gName, "gMapGroup_")
		mgBuf.WriteString(fmt.Sprintf("\tMapGroup%s uint8 = %d\n", snakeToGoIdent(short), gIdx))
	}
	mgBuf.WriteString(fmt.Sprintf("\tMapGroupsCount uint8 = %d\n\n", len(groupOrder)))

	var meBuf bytes.Buffer
	meBuf.WriteString("// Code generated by tools/pbh-world-data from data/maps/*/map.json; DO NOT EDIT.\n")
	meBuf.WriteString("// PBH Ref: include/constants/map_event_ids.h (ámbito Emerald; grupos *_Frlg excluidos como [frlg-pendiente])\n")
	meBuf.WriteString("package constants\n\n")
	meBuf.WriteString("const (\n")

	seenMapConst := make(map[string]bool)
	seenEventConst := make(map[string]bool)
	seenPBHMapIDs := make(map[string]bool)
	totalMaps := 0
	totalEventIDs := 0

	for gIdx, gName := range groupOrder {
		mgBuf.WriteString(fmt.Sprintf("\t// %s (grupo %d)\n", gName, gIdx))
		isFRLG := strings.HasSuffix(gName, "_Frlg")
		for mIdx, mapDirName := range groups[gName] {
			mapPath := filepath.Join(pbhDir, "data", "maps", mapDirName, "map.json")
			raw, err := os.ReadFile(mapPath)
			if err != nil {
				return nil, nil, 0, 0, 0, fmt.Errorf("read %s: %w", mapPath, err)
			}
			var mj pbhMapJSON
			if err := json.Unmarshal(raw, &mj); err != nil {
				return nil, nil, 0, 0, 0, fmt.Errorf("parse %s: %w", mapPath, err)
			}
			seenPBHMapIDs[mj.ID] = true
			goName := mapConstName(mj.ID)
			if seenMapConst[goName] {
				goName = fmt.Sprintf("%sG%dM%d", goName, gIdx, mIdx)
			}
			seenMapConst[goName] = true
			mgBuf.WriteString(fmt.Sprintf("\t%s MapID = %d | (%d << 8)\n", goName, mIdx, gIdx))
			totalMaps++

			if !isFRLG {
				objEvents, err := decodeOptionalSlice[pbhObjectEvent](mj.ObjectEventsRaw)
				if err != nil {
					return nil, nil, 0, 0, 0, fmt.Errorf("object_events %s: %w", mapPath, err)
				}
				warpEvents, err := decodeOptionalSlice[pbhWarpEvent](mj.WarpEventsRaw)
				if err != nil {
					return nil, nil, 0, 0, 0, fmt.Errorf("warp_events %s: %w", mapPath, err)
				}
				var perMap strings.Builder
				for i, oe := range objEvents {
					if oe.LocalID == "" {
						continue
					}
					cName := eventLocalIDName(oe.LocalID)
					if seenEventConst[cName] {
						continue
					}
					seenEventConst[cName] = true
					perMap.WriteString(fmt.Sprintf("\t%s LocalID = %d\n", cName, i+1))
					totalEventIDs++
				}
				for i, we := range warpEvents {
					if we.WarpID == "" {
						continue
					}
					cName := eventWarpIDName(we.WarpID)
					if seenEventConst[cName] {
						continue
					}
					seenEventConst[cName] = true
					perMap.WriteString(fmt.Sprintf("\t%s WarpID = %d\n", cName, i))
					totalEventIDs++
				}
				if perMap.Len() > 0 {
					meBuf.WriteString(fmt.Sprintf("\t// %s\n%s\n", mj.ID, perMap.String()))
				}
			}
		}
		mgBuf.WriteString("\n")
	}

	// Constantes para mapas requeridos no definidos en map_groups.json (tools/mapjson/required_map_defines.json)
	reqPath := filepath.Join(pbhDir, "tools", "mapjson", "required_map_defines.json")
	if rawReq, err := os.ReadFile(reqPath); err == nil {
		var reqData struct {
			RequiredMaps [][]json.RawMessage `json:"required_maps"`
		}
		if err := json.Unmarshal(rawReq, &reqData); err == nil {
			mgBuf.WriteString("\t// Constantes de reserva para mapas no definidos (required_map_defines.json)\n")
			oldGroup := -1
			num := 0
			for _, pair := range reqData.RequiredMaps {
				if len(pair) < 2 {
					continue
				}
				var id string
				var grp int
				if err := json.Unmarshal(pair[0], &id); err != nil {
					continue
				}
				if err := json.Unmarshal(pair[1], &grp); err != nil {
					continue
				}
				if grp != oldGroup {
					num = 0
				} else {
					num++
				}
				oldGroup = grp
				if seenPBHMapIDs[id] {
					continue
				}
				goName := mapConstName(id)
				if seenMapConst[goName] {
					continue
				}
				seenMapConst[goName] = true
				mgBuf.WriteString(fmt.Sprintf("\t%s MapID = %d | (%d << 8)\n", goName, num, grp))
			}
		}
	}

	mgBuf.WriteString(")\n")
	meBuf.WriteString(")\n")

	mgFmt, err := formatGoSource("map_groups_gen.go", mgBuf.Bytes())
	if err != nil {
		return nil, nil, 0, 0, 0, err
	}
	meFmt, err := formatGoSource("map_event_ids_gen.go", meBuf.Bytes())
	if err != nil {
		return nil, nil, 0, 0, 0, err
	}
	return mgFmt, meFmt, len(groupOrder), totalMaps, totalEventIDs, nil
}

func mapConstName(id string) string {
	trimmed := strings.TrimPrefix(id, "MAP_")
	return "Map" + snakeToGoIdent(trimmed)
}

func eventLocalIDName(id string) string {
	if strings.HasPrefix(id, "LOCALID_") {
		return "LocalID" + snakeToGoIdent(strings.TrimPrefix(id, "LOCALID_"))
	}
	return "LocalID" + snakeToGoIdent(id)
}

func eventWarpIDName(id string) string {
	if strings.HasPrefix(id, "WARP_ID_") {
		return "WarpID" + snakeToGoIdent(strings.TrimPrefix(id, "WARP_ID_"))
	}
	return "WarpID" + snakeToGoIdent(id)
}

// --- 1b. layouts_gen.go ---

type pbhLayoutsFile struct {
	LayoutsTableLabel string            `json:"layouts_table_label"`
	Layouts           []json.RawMessage `json:"layouts"`
}

type pbhLayoutEntry struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Width             int    `json:"width"`
	Height            int    `json:"height"`
	PrimaryTileset    string `json:"primary_tileset"`
	SecondaryTileset  string `json:"secondary_tileset"`
	BorderFilepath    string `json:"border_filepath"`
	BlockdataFilepath string `json:"blockdata_filepath"`
	BorderWidth       int    `json:"border_width"`
	BorderHeight      int    `json:"border_height"`
	LayoutVersion     string `json:"layout_version"`
}

func buildLayoutsConstants(pbhDir string) ([]byte, int, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "data", "layouts", "layouts.json"))
	if err != nil {
		return nil, 0, err
	}
	var lf pbhLayoutsFile
	if err := json.Unmarshal(raw, &lf); err != nil {
		return nil, 0, err
	}

	var buf bytes.Buffer
	buf.WriteString("// Code generated by tools/pbh-world-data from data/layouts/layouts.json; DO NOT EDIT.\n")
	buf.WriteString("// PBH Ref: include/constants/layouts.h (generado por tools/mapjson)\n")
	buf.WriteString("package constants\n\n")
	buf.WriteString("// LayoutID identifica un diseño de mapa (LAYOUT_* en PBH; 1-indexado, 0 = ninguno).\n")
	buf.WriteString("type LayoutID uint16\n\n")
	buf.WriteString("const (\n")
	buf.WriteString("\tLayoutNone LayoutID = 0\n")

	seen := make(map[string]bool)
	definedPBH := make(map[string]bool)
	idx := 1
	count := 0
	for _, rawEntry := range lf.Layouts {
		var le pbhLayoutEntry
		if err := json.Unmarshal(rawEntry, &le); err != nil {
			continue
		}
		if le.BorderFilepath == "" {
			continue
		}
		if _, err := os.Stat(filepath.Join(pbhDir, le.BorderFilepath)); err != nil {
			continue
		}
		if le.ID != "" {
			goName := "Layout" + snakeToGoIdent(strings.TrimPrefix(le.ID, "LAYOUT_"))
			if seen[goName] {
				goName = fmt.Sprintf("%s_%d", goName, idx)
			}
			seen[goName] = true
			definedPBH[le.ID] = true
			buf.WriteString(fmt.Sprintf("\t%s LayoutID = %d\n", goName, idx))
			count++
		}
		idx++
	}

	// Required unused layouts -> 0xFFFF (fiel a mapjson.cpp:881-897)
	reqPath := filepath.Join(pbhDir, "tools", "mapjson", "required_map_defines.json")
	if rawReq, err := os.ReadFile(reqPath); err == nil {
		var reqData struct {
			RequiredLayouts []string `json:"required_layouts"`
		}
		if err := json.Unmarshal(rawReq, &reqData); err == nil {
			for _, id := range reqData.RequiredLayouts {
				if definedPBH[id] {
					continue
				}
				goName := "Layout" + snakeToGoIdent(strings.TrimPrefix(id, "LAYOUT_"))
				if seen[goName] {
					continue
				}
				seen[goName] = true
				buf.WriteString(fmt.Sprintf("\t%s LayoutID = 0xFFFF\n", goName))
			}
		}
	}

	buf.WriteString(")\n")
	out, err := formatGoSource("layouts_gen.go", buf.Bytes())
	return out, count, err
}

// --- 1c. region_map_sections_gen.go ---

type pbhRegionMapSectionsFile struct {
	MapSections []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		X      int    `json:"x"`
		Y      int    `json:"y"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	} `json:"map_sections"`
}

func buildRegionMapSections(pbhDir string) ([]byte, int, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "region_map", "region_map_sections.json"))
	if err != nil {
		return nil, 0, err
	}
	var rms pbhRegionMapSectionsFile
	if err := json.Unmarshal(raw, &rms); err != nil {
		return nil, 0, err
	}

	var buf bytes.Buffer
	buf.WriteString("// Code generated by tools/pbh-world-data from src/data/region_map/region_map_sections.json; DO NOT EDIT.\n")
	buf.WriteString("// PBH Ref: include/constants/region_map_sections.h (Metloc* ya definidos en constants/metloc.go)\n")
	buf.WriteString("package constants\n\n")
	buf.WriteString("// MapSection identifica una sección del mapa regional (MAPSEC_* en PBH).\n")
	buf.WriteString("type MapSection uint16\n\n")
	buf.WriteString("const (\n")

	seen := make(map[string]bool)
	for i, sec := range rms.MapSections {
		goName := "MapSec" + snakeToGoIdent(strings.TrimPrefix(sec.ID, "MAPSEC_"))
		if seen[goName] {
			goName = fmt.Sprintf("%s_%d", goName, i)
		}
		seen[goName] = true
		buf.WriteString(fmt.Sprintf("\t%s MapSection = %d\n", goName, i))
	}
	buf.WriteString(fmt.Sprintf("\tMapSecNone MapSection = %d\n", len(rms.MapSections)))
	buf.WriteString(fmt.Sprintf("\tMapSecCount MapSection = %d\n", len(rms.MapSections)+1))
	buf.WriteString("\n\tKantoMapSecStart MapSection = MapSecPalletTown\n")
	buf.WriteString("\tKantoMapSecEnd MapSection = MapSecSpecialArea\n")
	buf.WriteString("\tKantoMapSecCount MapSection = KantoMapSecEnd - KantoMapSecStart + 1\n")
	buf.WriteString(")\n")

	out, err := formatGoSource("region_map_sections_gen.go", buf.Bytes())
	return out, len(rms.MapSections), err
}

// --- 1d. heal_locations_gen.go ---

type pbhHealLocationsFile struct {
	HealLocations []struct {
		ID         string `json:"id"`
		Map        string `json:"map"`
		X          int    `json:"x"`
		Y          int    `json:"y"`
		RespawnMap string `json:"respawn_map"`
		RespawnNPC string `json:"respawn_npc"`
		RespawnX   int    `json:"respawn_x"`
		RespawnY   int    `json:"respawn_y"`
	} `json:"heal_locations"`
}

func buildHealLocationsConstants(pbhDir string) ([]byte, int, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "heal_locations.json"))
	if err != nil {
		return nil, 0, err
	}
	var hl pbhHealLocationsFile
	if err := json.Unmarshal(raw, &hl); err != nil {
		return nil, 0, err
	}

	var buf bytes.Buffer
	buf.WriteString("// Code generated by tools/pbh-world-data from src/data/heal_locations.json; DO NOT EDIT.\n")
	buf.WriteString("// PBH Ref: include/constants/heal_locations.h\n")
	buf.WriteString("package constants\n\n")
	buf.WriteString("// HealLocationID identifica un punto de curación/reaparición (HEAL_LOCATION_* en PBH).\n")
	buf.WriteString("type HealLocationID uint16\n\n")
	buf.WriteString("const (\n")
	buf.WriteString("\tHealLocationNone HealLocationID = 0\n")

	for i, loc := range hl.HealLocations {
		goName := "HealLocation" + snakeToGoIdent(strings.TrimPrefix(loc.ID, "HEAL_LOCATION_"))
		buf.WriteString(fmt.Sprintf("\t%s HealLocationID = %d\n", goName, i+1))
	}
	buf.WriteString(fmt.Sprintf("\tNumHealLocations HealLocationID = %d\n", len(hl.HealLocations)+1))
	buf.WriteString(")\n")

	out, err := formatGoSource("heal_locations_gen.go", buf.Bytes())
	return out, len(hl.HealLocations), err
}

// --- 1e. script_commands_gen.go ---

var reScriptCmdEntry = regexp.MustCompile(`script_cmd_table_entry\s+(SCR_OP_\w+)\s+(\w+)(?:,\s*requests_effects\s*=\s*(\d+))?`)

func buildScriptCommandsConstants(pbhDir string) ([]byte, int, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "data", "script_cmd_table.inc"))
	if err != nil {
		return nil, 0, err
	}
	type opEntry struct {
		name            string
		handler         string
		requestsEffects bool
	}
	var ops []opEntry
	for _, line := range strings.Split(string(raw), "\n") {
		if idx := strings.Index(line, "@"); idx >= 0 {
			line = line[:idx]
		}
		m := reScriptCmdEntry.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		reqEff := false
		if len(m) > 3 && m[3] == "1" {
			reqEff = true
		}
		ops = append(ops, opEntry{
			name:            m[1],
			handler:         m[2],
			requestsEffects: reqEff,
		})
	}
	if len(ops) == 0 {
		return nil, 0, fmt.Errorf("no script_cmd_table_entry found in data/script_cmd_table.inc")
	}

	var buf bytes.Buffer
	buf.WriteString("// Code generated by tools/pbh-world-data from data/script_cmd_table.inc; DO NOT EDIT.\n")
	buf.WriteString("// PBH Ref: data/script_cmd_table.inc (231 opcodes de scriptvm)\n")
	buf.WriteString("package constants\n\n")
	buf.WriteString("// ScriptOpcode identifica cada opcode de bytecode de scripts de overworld (SCR_OP_*).\n")
	buf.WriteString("type ScriptOpcode uint8\n\n")
	buf.WriteString("const (\n")
	for i, op := range ops {
		goName := "ScrOp" + snakeToGoIdent(strings.TrimPrefix(op.name, "SCR_OP_"))
		buf.WriteString(fmt.Sprintf("\t%s ScriptOpcode = 0x%02X // %s\n", goName, i, op.handler))
	}
	buf.WriteString(fmt.Sprintf("\tScrOpCount ScriptOpcode = 0x%02X\n", len(ops)))
	buf.WriteString(")\n\n")

	buf.WriteString("// scriptOpcodeRequestsEffects almacena el atributo requests_effects de data/script_cmd_table.inc,\n")
	buf.WriteString("// sustituyendo el hack de puntero espejo ROM (+ROM_SIZE) usado por RunScriptImmediatelyUntilEffect en GBA.\n")
	buf.WriteString(fmt.Sprintf("var scriptOpcodeRequestsEffects = [%d]bool{\n", len(ops)))
	for i, op := range ops {
		if op.requestsEffects {
			buf.WriteString(fmt.Sprintf("\t0x%02X: true,\n", i))
		}
	}
	buf.WriteString("}\n\n")
	buf.WriteString("// ScriptOpcodeRequestsEffects devuelve true si el opcode participa en el análisis RunScriptImmediatelyUntilEffect.\n")
	buf.WriteString("func ScriptOpcodeRequestsEffects(op ScriptOpcode) bool {\n")
	buf.WriteString("\tif int(op) >= len(scriptOpcodeRequestsEffects) {\n")
	buf.WriteString("\t\treturn false\n")
	buf.WriteString("\t}\n")
	buf.WriteString("\treturn scriptOpcodeRequestsEffects[op]\n")
	buf.WriteString("}\n")

	out, err := formatGoSource("script_commands_gen.go", buf.Bytes())
	return out, len(ops), err
}

// =========================================================================
// 2. Extracción opcional de JSON de servidor (--out <dir>)
//    Solo datos autoritativos de servidor (Emerald; cero píxeles/paletas GBA).
// =========================================================================

type outMapConnection struct {
	Map       string `json:"map"`
	Offset    int32  `json:"offset"`
	Direction string `json:"direction"`
}

type outObjectEventTemplate struct {
	LocalID           string `json:"local_id,omitempty"`
	Type              string `json:"type,omitempty"`
	GraphicsID        string `json:"graphics_id,omitempty"`
	X                 int16  `json:"x"`
	Y                 int16  `json:"y"`
	Elevation         uint8  `json:"elevation"`
	MovementType      string `json:"movement_type,omitempty"`
	MovementRangeX    uint8  `json:"movement_range_x,omitempty"`
	MovementRangeY    uint8  `json:"movement_range_y,omitempty"`
	TrainerType       string `json:"trainer_type,omitempty"`
	TrainerSightBerry string `json:"trainer_sight_or_berry_tree_id,omitempty"`
	Script            string `json:"script,omitempty"`
	Flag              string `json:"flag,omitempty"`
	TargetLocalID     string `json:"target_local_id,omitempty"`
	TargetMap         string `json:"target_map,omitempty"`
}

type outWarpEvent struct {
	WarpID     string `json:"warp_id,omitempty"`
	X          int16  `json:"x"`
	Y          int16  `json:"y"`
	Elevation  uint8  `json:"elevation"`
	DestMap    string `json:"dest_map"`
	DestWarpID string `json:"dest_warp_id"`
}

type outCoordEvent struct {
	Type      string `json:"type"`
	X         int16  `json:"x"`
	Y         int16  `json:"y"`
	Elevation uint8  `json:"elevation"`
	Var       string `json:"var,omitempty"`
	VarValue  string `json:"var_value,omitempty"`
	Script    string `json:"script,omitempty"`
	Weather   string `json:"weather,omitempty"`
}

type outBgEvent struct {
	Type            string `json:"type"`
	X               int16  `json:"x"`
	Y               int16  `json:"y"`
	Elevation       uint8  `json:"elevation"`
	PlayerFacingDir string `json:"player_facing_dir,omitempty"`
	Script          string `json:"script,omitempty"`
	Item            string `json:"item,omitempty"`
	Flag            string `json:"flag,omitempty"`
	SecretBaseID    string `json:"secret_base_id,omitempty"`
}

type outMapHeader struct {
	ID               string                   `json:"id"`
	MapID            uint16                   `json:"map_id"`
	Group            uint8                    `json:"group"`
	Num              uint8                    `json:"num"`
	Name             string                   `json:"name"`
	Layout           string                   `json:"layout"`
	LayoutID         uint16                   `json:"layout_id"`
	Music            string                   `json:"music,omitempty"`
	RegionMapSection string                   `json:"region_map_section"`
	MapSecID         uint16                   `json:"map_sec_id"`
	RequiresFlash    bool                     `json:"requires_flash,omitempty"`
	Weather          string                   `json:"weather,omitempty"`
	MapType          string                   `json:"map_type,omitempty"`
	AllowCycling     bool                     `json:"allow_cycling,omitempty"`
	AllowEscaping    bool                     `json:"allow_escaping,omitempty"`
	AllowRunning     bool                     `json:"allow_running,omitempty"`
	ShowMapName      bool                     `json:"show_map_name,omitempty"`
	BattleScene      string                   `json:"battle_scene,omitempty"`
	Connections      []outMapConnection       `json:"connections,omitempty"`
	ObjectEvents     []outObjectEventTemplate `json:"object_events,omitempty"`
	WarpEvents       []outWarpEvent           `json:"warp_events,omitempty"`
	CoordEvents      []outCoordEvent          `json:"coord_events,omitempty"`
	BgEvents         []outBgEvent             `json:"bg_events,omitempty"`
}

type outMapLayout struct {
	ID               string   `json:"id"`
	LayoutID         uint16   `json:"layout_id"`
	Name             string   `json:"name"`
	Width            uint16   `json:"width"`
	Height           uint16   `json:"height"`
	BorderWidth      uint8    `json:"border_width"`
	BorderHeight     uint8    `json:"border_height"`
	PrimaryTileset   string   `json:"primary_tileset"`
	SecondaryTileset string   `json:"secondary_tileset"`
	Border           []uint16 `json:"border"`
	Blockdata        []uint16 `json:"blockdata"`
}

type outTileset struct {
	Name               string   `json:"name"`
	IsSecondary        bool     `json:"is_secondary"`
	MetatileAttributes []uint16 `json:"metatile_attributes"`
}

type outRegionMapSection struct {
	ID     string `json:"id"`
	MapSec uint16 `json:"map_sec"`
	Name   string `json:"name,omitempty"`
	X      uint8  `json:"x"`
	Y      uint8  `json:"y"`
	Width  uint8  `json:"width"`
	Height uint8  `json:"height"`
}

type outRegionMapData struct {
	Sections  []outRegionMapSection `json:"sections"`
	HoennGrid [][]uint16            `json:"hoenn_grid"`
}

type outMultichoiceList struct {
	ID      string   `json:"id"`
	Options []string `json:"options"`
}

type outEasyChatGroup struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	NumWords        int      `json:"num_words"`
	NumEnabledWords int      `json:"num_enabled_words"`
	Symbols         []string `json:"symbols,omitempty"`
	Words           []string `json:"words,omitempty"`
}

type outLilycoveLadyData struct {
	Contest []struct {
		Category     string `json:"category"`
		Species      string `json:"species"`
		MonName      string `json:"mon_name"`
		CategoryName string `json:"category_name"`
	} `json:"contest"`
	Quizzes []struct {
		Question []string `json:"question"`
		Answer   string   `json:"answer"`
		Prize    string   `json:"prize"`
	} `json:"quizzes"`
	Favors []struct {
		Request       string   `json:"request"`
		AcceptedItems []string `json:"accepted_items"`
		Prize         string   `json:"prize"`
	} `json:"favors"`
}

type outMatchCallEntry struct {
	HeaderID string `json:"header_id"`
	Symbol   string `json:"symbol"`
	Type     string `json:"type"`
	MapSec   string `json:"map_sec"`
	Flag     string `json:"flag"`
	Name     string `json:"name,omitempty"`
	Desc     string `json:"desc,omitempty"`
}

func extractServerWorldData(pbhDir, outDir string) (extractStats, error) {
	var st extractStats
	worldDir := filepath.Join(outDir, "world")
	socialDir := filepath.Join(outDir, "social")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		return st, err
	}
	if err := os.MkdirAll(socialDir, 0o755); err != nil {
		return st, err
	}

	// 1. Region map sections + Hoenn 15x28 grid
	rmData, mapSecByID, err := parseRegionMapData(pbhDir)
	if err != nil {
		return st, err
	}
	st.mapSecs = len(rmData.Sections)
	if err := writeJSONFile(filepath.Join(worldDir, "region_map.json"), rmData); err != nil {
		return st, err
	}

	// 2. Layouts (Emerald) + blockdata/border uint16
	layouts, layoutIDByName, err := parseEmeraldLayouts(pbhDir)
	if err != nil {
		return st, err
	}
	st.layouts = len(layouts)
	if err := writeJSONFile(filepath.Join(worldDir, "layouts.json"), layouts); err != nil {
		return st, err
	}

	// 3. Tilesets (Emerald metatile_attributes.bin)
	tilesets, err := parseEmeraldTilesets(pbhDir)
	if err != nil {
		return st, err
	}
	st.tilesets = len(tilesets)
	if err := writeJSONFile(filepath.Join(worldDir, "tilesets.json"), tilesets); err != nil {
		return st, err
	}

	// 4. Maps (Emerald groups)
	maps, err := parseEmeraldMaps(pbhDir, layoutIDByName, mapSecByID)
	if err != nil {
		return st, err
	}
	st.maps = len(maps)
	if err := writeJSONFile(filepath.Join(worldDir, "maps.json"), maps); err != nil {
		return st, err
	}

	// 5. Multichoice lists (src/data/script_menu.h)
	mcLists, err := parseMultichoiceLists(pbhDir)
	if err != nil {
		return st, err
	}
	st.multichoice = len(mcLists)
	if err := writeJSONFile(filepath.Join(worldDir, "multichoice.json"), mcLists); err != nil {
		return st, err
	}

	// 6. Easy Chat groups (src/data/easy_chat/*)
	ecGroups, err := parseEasyChatGroups(pbhDir)
	if err != nil {
		return st, err
	}
	st.easyChatGroups = len(ecGroups)
	if err := writeJSONFile(filepath.Join(socialDir, "easy_chat.json"), ecGroups); err != nil {
		return st, err
	}

	// 7. Lilycove Lady data (src/data/lilycove_lady.h)
	ladyData, err := parseLilycoveLadyData(pbhDir)
	if err != nil {
		return st, err
	}
	if err := writeJSONFile(filepath.Join(socialDir, "lilycove_lady.json"), ladyData); err != nil {
		return st, err
	}

	// 8. Match Call headers (src/pokenav_match_call_data.c)
	mcEntries, err := parseMatchCallEntries(pbhDir)
	if err != nil {
		return st, err
	}
	st.matchCallEntries = len(mcEntries)
	if err := writeJSONFile(filepath.Join(socialDir, "match_call.json"), mcEntries); err != nil {
		return st, err
	}

	return st, nil
}

func writeJSONFile(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func readUint16LEFile(path string) ([]uint16, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	n := len(raw) / 2
	out := make([]uint16, n)
	for i := 0; i < n; i++ {
		out[i] = binary.LittleEndian.Uint16(raw[i*2 : i*2+2])
	}
	return out, nil
}

func parseRegionMapData(pbhDir string) (outRegionMapData, map[string]uint16, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "region_map", "region_map_sections.json"))
	if err != nil {
		return outRegionMapData{}, nil, err
	}
	var rms pbhRegionMapSectionsFile
	if err := json.Unmarshal(raw, &rms); err != nil {
		return outRegionMapData{}, nil, err
	}
	idMap := make(map[string]uint16, len(rms.MapSections)+1)
	var out outRegionMapData
	for i, s := range rms.MapSections {
		idMap[s.ID] = uint16(i)
		w, h := s.Width, s.Height
		if w == 0 {
			w = 1
		}
		if h == 0 {
			h = 1
		}
		out.Sections = append(out.Sections, outRegionMapSection{
			ID:     s.ID,
			MapSec: uint16(i),
			Name:   s.Name,
			X:      uint8(s.X),
			Y:      uint8(s.Y),
			Width:  uint8(w),
			Height: uint8(h),
		})
	}
	idMap["MAPSEC_NONE"] = uint16(len(rms.MapSections))

	// Parse Hoenn 15x28 grid from src/data/region_map/region_map_layout.h
	layoutRaw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "region_map", "region_map_layout.h"))
	if err != nil {
		return out, idMap, err
	}
	src := string(layoutRaw)
	start := strings.Index(src, "sRegionMap_MapSectionLayout")
	if start >= 0 {
		sub := src[start:]
		end := strings.Index(sub, "};")
		if end > 0 {
			sub = sub[:end]
		}
		reRow := regexp.MustCompile(`\{([^{}]+)\}`)
		reSec := regexp.MustCompile(`MAPSEC_\w+`)
		for _, rm := range reRow.FindAllStringSubmatch(sub, -1) {
			secs := reSec.FindAllString(rm[1], -1)
			if len(secs) == 0 {
				continue
			}
			row := make([]uint16, len(secs))
			for j, sid := range secs {
				if v, ok := idMap[sid]; ok {
					row[j] = v
				} else {
					row[j] = idMap["MAPSEC_NONE"]
				}
			}
			out.HoennGrid = append(out.HoennGrid, row)
		}
	}
	return out, idMap, nil
}

func parseEmeraldLayouts(pbhDir string) ([]outMapLayout, map[string]uint16, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "data", "layouts", "layouts.json"))
	if err != nil {
		return nil, nil, err
	}
	var lf pbhLayoutsFile
	if err := json.Unmarshal(raw, &lf); err != nil {
		return nil, nil, err
	}
	layoutIDByName := make(map[string]uint16)
	var out []outMapLayout
	idx := 1
	for _, rawEntry := range lf.Layouts {
		var le pbhLayoutEntry
		if err := json.Unmarshal(rawEntry, &le); err != nil {
			continue
		}
		if le.BorderFilepath == "" {
			continue
		}
		borderAbs := filepath.Join(pbhDir, le.BorderFilepath)
		if _, err := os.Stat(borderAbs); err != nil {
			continue
		}
		curID := uint16(idx)
		idx++
		if le.ID == "" {
			continue
		}
		layoutIDByName[le.ID] = curID
		ver := le.LayoutVersion
		if ver == "" {
			ver = "emerald"
		}
		if ver != "emerald" {
			continue
		}
		border, err := readUint16LEFile(borderAbs)
		if err != nil {
			return nil, nil, err
		}
		blockdata, err := readUint16LEFile(filepath.Join(pbhDir, le.BlockdataFilepath))
		if err != nil {
			return nil, nil, err
		}
		bw, bh := le.BorderWidth, le.BorderHeight
		if bw == 0 {
			bw = 2
		}
		if bh == 0 {
			bh = 2
		}
		out = append(out, outMapLayout{
			ID:               le.ID,
			LayoutID:         curID,
			Name:             le.Name,
			Width:            uint16(le.Width),
			Height:           uint16(le.Height),
			BorderWidth:      uint8(bw),
			BorderHeight:     uint8(bh),
			PrimaryTileset:   le.PrimaryTileset,
			SecondaryTileset: le.SecondaryTileset,
			Border:           border,
			Blockdata:        blockdata,
		})
	}
	return out, layoutIDByName, nil
}

func parseEmeraldTilesets(pbhDir string) ([]outTileset, error) {
	// Mapear gMetatileAttributes_<X> -> ruta metatile_attributes.bin desde src/data/tilesets/metatiles.h (antes de #else FRLG)
	mtRaw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "tilesets", "metatiles.h"))
	if err != nil {
		return nil, err
	}
	mtSrc := stripFRLGBlocks(string(mtRaw))
	reAttrBin := regexp.MustCompile(`(gMetatileAttributes_\w+)\[\]\s*=\s*INCBIN_U16\("([^"]+)"\)`)
	attrPathBySym := make(map[string]string)
	for _, m := range reAttrBin.FindAllStringSubmatch(mtSrc, -1) {
		attrPathBySym[m[1]] = m[2]
	}

	hdrRaw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "tilesets", "headers.h"))
	if err != nil {
		return nil, err
	}
	hdrSrc := stripFRLGBlocks(string(hdrRaw))
	reTileset := regexp.MustCompile(`(?s)const\s+struct\s+Tileset\s+(gTileset_\w+)\s*=\s*\{(.*?)\};`)
	reIsSec := regexp.MustCompile(`\.isSecondary\s*=\s*(TRUE|FALSE)`)
	reAttrRef := regexp.MustCompile(`\.metatileAttributes\s*=\s*(gMetatileAttributes_\w+)`)

	var out []outTileset
	for _, m := range reTileset.FindAllStringSubmatch(hdrSrc, -1) {
		name := m[1]
		body := m[2]
		isSec := false
		if sm := reIsSec.FindStringSubmatch(body); sm != nil {
			isSec = sm[1] == "TRUE"
		}
		am := reAttrRef.FindStringSubmatch(body)
		if am == nil {
			continue
		}
		binRel, ok := attrPathBySym[am[1]]
		if !ok {
			continue
		}
		attrs, err := readUint16LEFile(filepath.Join(pbhDir, binRel))
		if err != nil {
			return nil, fmt.Errorf("tileset %s (%s): %w", name, binRel, err)
		}
		out = append(out, outTileset{
			Name:               name,
			IsSecondary:        isSec,
			MetatileAttributes: attrs,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// stripFRLGBlocks elimina los bloques #if IS_FRLG ... #endif o la rama #else de #if !IS_FRLG.
func stripFRLGBlocks(src string) string {
	lines := strings.Split(src, "\n")
	var out []string
	type frame struct {
		isFRLGCheck bool
		keep        bool
	}
	var stack []frame
	keeping := func() bool {
		for _, f := range stack {
			if !f.keep {
				return false
			}
		}
		return true
	}
	for _, line := range lines {
		trim := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(trim, "#if !IS_FRLG"):
			stack = append(stack, frame{isFRLGCheck: true, keep: true})
		case strings.HasPrefix(trim, "#if IS_FRLG"):
			stack = append(stack, frame{isFRLGCheck: true, keep: false})
		case strings.HasPrefix(trim, "#if ") || strings.HasPrefix(trim, "#ifdef ") || strings.HasPrefix(trim, "#ifndef "):
			stack = append(stack, frame{isFRLGCheck: false, keep: true})
		case strings.HasPrefix(trim, "#else"):
			if len(stack) > 0 && stack[len(stack)-1].isFRLGCheck {
				stack[len(stack)-1].keep = !stack[len(stack)-1].keep
			}
		case strings.HasPrefix(trim, "#endif"):
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		default:
			if keeping() {
				out = append(out, line)
			}
		}
	}
	return strings.Join(out, "\n")
}

func parseEmeraldMaps(pbhDir string, layoutIDByName, mapSecByID map[string]uint16) ([]outMapHeader, error) {
	groupOrder, groups, err := loadMapGroupsOrder(pbhDir)
	if err != nil {
		return nil, err
	}
	var out []outMapHeader
	for gIdx, gName := range groupOrder {
		if strings.HasSuffix(gName, "_Frlg") {
			continue
		}
		for mIdx, mapDirName := range groups[gName] {
			raw, err := os.ReadFile(filepath.Join(pbhDir, "data", "maps", mapDirName, "map.json"))
			if err != nil {
				return nil, err
			}
			var mj pbhMapJSON
			if err := json.Unmarshal(raw, &mj); err != nil {
				return nil, err
			}
			h := outMapHeader{
				ID:               mj.ID,
				MapID:            uint16(mIdx) | (uint16(gIdx) << 8),
				Group:            uint8(gIdx),
				Num:              uint8(mIdx),
				Name:             mj.Name,
				Layout:           mj.Layout,
				LayoutID:         layoutIDByName[mj.Layout],
				Music:            mj.Music,
				RegionMapSection: mj.RegionMapSection,
				MapSecID:         mapSecByID[mj.RegionMapSection],
				RequiresFlash:    mj.RequiresFlash,
				Weather:          mj.Weather,
				MapType:          mj.MapType,
				AllowCycling:     mj.AllowCycling,
				AllowEscaping:    mj.AllowEscaping,
				AllowRunning:     mj.AllowRunning,
				ShowMapName:      mj.ShowMapName,
				BattleScene:      mj.BattleScene,
			}
			conns, _ := decodeOptionalSlice[pbhMapConnection](mj.ConnectionsRaw)
			objEvents, _ := decodeOptionalSlice[pbhObjectEvent](mj.ObjectEventsRaw)
			warpEvents, _ := decodeOptionalSlice[pbhWarpEvent](mj.WarpEventsRaw)
			coordEvents, _ := decodeOptionalSlice[pbhCoordEvent](mj.CoordEventsRaw)
			bgEvents, _ := decodeOptionalSlice[pbhBgEvent](mj.BgEventsRaw)
			for _, c := range conns {
				h.Connections = append(h.Connections, outMapConnection{
					Map:       c.Map,
					Offset:    int32(c.Offset),
					Direction: c.Direction,
				})
			}
			for _, oe := range objEvents {
				h.ObjectEvents = append(h.ObjectEvents, outObjectEventTemplate{
					LocalID:           oe.LocalID,
					Type:              oe.Type,
					GraphicsID:        oe.GraphicsID,
					X:                 int16(oe.X),
					Y:                 int16(oe.Y),
					Elevation:         uint8(oe.Elevation),
					MovementType:      oe.MovementType,
					MovementRangeX:    uint8(oe.MovementRangeX),
					MovementRangeY:    uint8(oe.MovementRangeY),
					TrainerType:       oe.TrainerType,
					TrainerSightBerry: oe.TrainerSightBerry,
					Script:            oe.Script,
					Flag:              oe.Flag,
					TargetLocalID:     oe.TargetLocalID,
					TargetMap:         oe.TargetMap,
				})
			}
			for _, we := range warpEvents {
				h.WarpEvents = append(h.WarpEvents, outWarpEvent{
					WarpID:     we.WarpID,
					X:          int16(we.X),
					Y:          int16(we.Y),
					Elevation:  uint8(we.Elevation),
					DestMap:    we.DestMap,
					DestWarpID: we.DestWarpID,
				})
			}
			for _, ce := range coordEvents {
				h.CoordEvents = append(h.CoordEvents, outCoordEvent{
					Type:      ce.Type,
					X:         int16(ce.X),
					Y:         int16(ce.Y),
					Elevation: uint8(ce.Elevation),
					Var:       ce.Var,
					VarValue:  ce.VarValue,
					Script:    ce.Script,
					Weather:   ce.Weather,
				})
			}
			for _, be := range bgEvents {
				h.BgEvents = append(h.BgEvents, outBgEvent{
					Type:            be.Type,
					X:               int16(be.X),
					Y:               int16(be.Y),
					Elevation:       uint8(be.Elevation),
					PlayerFacingDir: be.PlayerFacingDir,
					Script:          be.Script,
					Item:            be.Item,
					Flag:            be.Flag,
					SecretBaseID:    be.SecretBaseID,
				})
			}
			out = append(out, h)
		}
	}
	return out, nil
}

func parseMultichoiceLists(pbhDir string) ([]outMultichoiceList, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "script_menu.h"))
	if err != nil {
		return nil, err
	}
	src := string(raw)
	// Parse each MenuAction array
	reArr := regexp.MustCompile(`(?s)static\s+const\s+struct\s+MenuAction\s+(MultichoiceList_\w+)\[\]\s*=\s*\{(.*?)\};`)
	reItem := regexp.MustCompile(`\{([^}]+)\}`)
	reCompStr := regexp.MustCompile(`COMPOUND_STRING\("([^"]*)"\)`)
	listsBySym := make(map[string][]string)
	for _, m := range reArr.FindAllStringSubmatch(src, -1) {
		sym := m[1]
		var opts []string
		for _, im := range reItem.FindAllStringSubmatch(m[2], -1) {
			inner := strings.TrimSpace(im[1])
			if cm := reCompStr.FindStringSubmatch(inner); cm != nil {
				opts = append(opts, cm[1])
			} else {
				opts = append(opts, inner)
			}
		}
		listsBySym[sym] = opts
	}

	// Parse sMultichoiceLists mapping [MULTI_*] = MULTICHOICE(MultichoiceList_*)
	reMap := regexp.MustCompile(`\[([A-Z0-9_]+)\]\s*=\s*MULTICHOICE\((\w+)\)`)
	var out []outMultichoiceList
	seen := make(map[string]bool)
	for _, m := range reMap.FindAllStringSubmatch(src, -1) {
		if seen[m[1]] {
			continue
		}
		seen[m[1]] = true
		out = append(out, outMultichoiceList{
			ID:      m[1],
			Options: listsBySym[m[2]],
		})
	}
	return out, nil
}

func parseEasyChatGroups(pbhDir string) ([]outEasyChatGroup, error) {
	ecDir := filepath.Join(pbhDir, "src", "data", "easy_chat")
	raw, err := os.ReadFile(filepath.Join(ecDir, "easy_chat_groups.h"))
	if err != nil {
		return nil, err
	}
	src := string(raw)

	reGroup := regexp.MustCompile(`(?s)\[(EC_GROUP_\w+)\]\s*=\s*\{(.*?)\n\s*\},`)
	reName := regexp.MustCompile(`\.name\s*=\s*COMPOUND_STRING\("([^"]*)"\)`)
	reArrRef := regexp.MustCompile(`\.(?:valueList|words)\s*=\s*(gEasyChatGroup_\w+)`)
	reMinus := regexp.MustCompile(`\.numEnabledWords\s*=\s*ARRAY_COUNT\([^)]+\)\s*-\s*(\d+)`)

	// Index all included group header files
	entries, err := os.ReadDir(ecDir)
	if err != nil {
		return nil, err
	}
	allFilesSrc := make(map[string]string)
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "easy_chat_group_") && strings.HasSuffix(e.Name(), ".h") {
			b, err := os.ReadFile(filepath.Join(ecDir, e.Name()))
			if err == nil {
				allFilesSrc[e.Name()] = string(b)
			}
		}
	}

	reValList := regexp.MustCompile(`(?s)const\s+u16\s+(gEasyChatGroup_\w+)\[\]\s*=\s*\{(.*?)\};`)
	reWordArr := regexp.MustCompile(`(?s)const\s+struct\s+EasyChatWordInfo\s+(gEasyChatGroup_\w+)\[\]\s*=\s*\{(.*?)\n\};`)
	reWordStr := regexp.MustCompile(`\.text\s*=\s*(?:COMPOUND_STRING\("([^"]*)"\)|(\w+))`)
	reSymTok := regexp.MustCompile(`\b(?:SPECIES|MOVE)_\w+\b`)

	symsByArr := make(map[string][]string)
	wordsByArr := make(map[string][]string)
	for _, fsrc := range allFilesSrc {
		for _, m := range reValList.FindAllStringSubmatch(fsrc, -1) {
			symsByArr[m[1]] = reSymTok.FindAllString(m[2], -1)
		}
		for _, m := range reWordArr.FindAllStringSubmatch(fsrc, -1) {
			var ws []string
			for _, wm := range reWordStr.FindAllStringSubmatch(m[2], -1) {
				if wm[1] != "" {
					ws = append(ws, wm[1])
				} else if wm[2] != "" {
					ws = append(ws, wm[2])
				}
			}
			wordsByArr[m[1]] = ws
		}
	}

	var out []outEasyChatGroup
	for _, m := range reGroup.FindAllStringSubmatch(src, -1) {
		id := m[1]
		body := m[2]
		name := ""
		if nm := reName.FindStringSubmatch(body); nm != nil {
			name = nm[1]
		}
		arrSym := ""
		if am := reArrRef.FindStringSubmatch(body); am != nil {
			arrSym = am[1]
		}
		syms := symsByArr[arrSym]
		words := wordsByArr[arrSym]
		total := len(syms)
		if len(words) > total {
			total = len(words)
		}
		enabled := total
		if mm := reMinus.FindStringSubmatch(body); mm != nil {
			if delta, err := strconv.Atoi(mm[1]); err == nil && enabled >= delta {
				enabled -= delta
			}
		}
		out = append(out, outEasyChatGroup{
			ID:              id,
			Name:            name,
			NumWords:        total,
			NumEnabledWords: enabled,
			Symbols:         syms,
			Words:           words,
		})
	}
	return out, nil
}

func parseLilycoveLadyData(pbhDir string) (outLilycoveLadyData, error) {
	var out outLilycoveLadyData
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "data", "lilycove_lady.h"))
	if err != nil {
		return out, err
	}
	src := string(raw)

	reContest := regexp.MustCompile(`(?s)\[(CONTEST_CATEGORY_\w+)\]\s*=\s*\{(.*?)\},`)
	reSp := regexp.MustCompile(`\.monSpecies\s*=\s*(SPECIES_\w+)`)
	reMonName := regexp.MustCompile(`\.monName\s*=\s*COMPOUND_STRING\("([^"]*)"\)`)
	reCatName := regexp.MustCompile(`\.categoryName\s*=\s*COMPOUND_STRING\("([^"]*)"\)`)
	for _, m := range reContest.FindAllStringSubmatch(src, -1) {
		item := struct {
			Category     string `json:"category"`
			Species      string `json:"species"`
			MonName      string `json:"mon_name"`
			CategoryName string `json:"category_name"`
		}{Category: m[1]}
		if x := reSp.FindStringSubmatch(m[2]); x != nil {
			item.Species = x[1]
		}
		if x := reMonName.FindStringSubmatch(m[2]); x != nil {
			item.MonName = x[1]
		}
		if x := reCatName.FindStringSubmatch(m[2]); x != nil {
			item.CategoryName = x[1]
		}
		out.Contest = append(out.Contest, item)
	}

	reQuizQ := regexp.MustCompile(`(?s)static\s+const\s+u16\s+(sQuizLadyQuestion\d+)\[QUIZ_QUESTION_LEN\]\s*=\s*\{(.*?)\};`)
	reECTok := regexp.MustCompile(`\bEC_WORD_\w+\b`)
	quizBySym := make(map[string][]string)
	for _, m := range reQuizQ.FindAllStringSubmatch(src, -1) {
		quizBySym[m[1]] = reECTok.FindAllString(m[2], -1)
	}
	reQuizRow := regexp.MustCompile(`\{\s*\.question\s*=\s*(sQuizLadyQuestion\d+),\s*\.answer\s*=\s*(EC_WORD_\w+),\s*\.prize\s*=\s*(ITEM_\w+),?\s*\}`)
	for _, m := range reQuizRow.FindAllStringSubmatch(src, -1) {
		out.Quizzes = append(out.Quizzes, struct {
			Question []string `json:"question"`
			Answer   string   `json:"answer"`
			Prize    string   `json:"prize"`
		}{
			Question: quizBySym[m[1]],
			Answer:   m[2],
			Prize:    m[3],
		})
	}

	reFavorItems := regexp.MustCompile(`(?s)static\s+const\s+u16\s+(sFavorLadyAcceptedItems_\w+)\[\]\s*=\s*\{(.*?)\};`)
	reItemTok := regexp.MustCompile(`\bITEM_\w+\b`)
	favorItemsBySym := make(map[string][]string)
	for _, m := range reFavorItems.FindAllStringSubmatch(src, -1) {
		favorItemsBySym[m[1]] = reItemTok.FindAllString(m[2], -1)
	}
	reFavorRow := regexp.MustCompile(`(?s)\{\s*\.request\s*=\s*COMPOUND_STRING\("([^"]*)"\),\s*\.acceptedItems\s*=\s*(sFavorLadyAcceptedItems_\w+),\s*\.prize\s*=\s*(ITEM_\w+),?\s*\}`)
	for _, m := range reFavorRow.FindAllStringSubmatch(src, -1) {
		out.Favors = append(out.Favors, struct {
			Request       string   `json:"request"`
			AcceptedItems []string `json:"accepted_items"`
			Prize         string   `json:"prize"`
		}{
			Request:       m[1],
			AcceptedItems: favorItemsBySym[m[2]],
			Prize:         m[3],
		})
	}

	return out, nil
}

func parseMatchCallEntries(pbhDir string) ([]outMatchCallEntry, error) {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "src", "pokenav_match_call_data.c"))
	if err != nil {
		return nil, err
	}
	src := string(raw)

	reHeaderMap := regexp.MustCompile(`\[(MC_HEADER_\w+)\]\s*=\s*\{\s*\.\w+\s*=\s*&(s\w+MatchCallHeader)\s*\}`)
	reStructDef := regexp.MustCompile(`(?s)static\s+const\s+struct\s+\w+\s+(s\w+MatchCallHeader)\s*=\s*\{(.*?)\};`)
	reType := regexp.MustCompile(`\.type\s*=\s*(MC_TYPE_\w+)`)
	reMapSec := regexp.MustCompile(`\.mapSec\s*=\s*(MAPSEC_\w+)`)
	reFlag := regexp.MustCompile(`\.flag\s*=\s*(\w+)`)
	reName := regexp.MustCompile(`\.name\s*=\s*(?:COMPOUND_STRING\("([^"]*)"\)|(\w+))`)
	reDesc := regexp.MustCompile(`\.desc\s*=\s*(?:COMPOUND_STRING\("([^"]*)"\)|(\w+))`)

	defs := make(map[string]string)
	for _, m := range reStructDef.FindAllStringSubmatch(src, -1) {
		defs[m[1]] = m[2]
	}

	var out []outMatchCallEntry
	for _, m := range reHeaderMap.FindAllStringSubmatch(src, -1) {
		entry := outMatchCallEntry{
			HeaderID: m[1],
			Symbol:   m[2],
		}
		if body, ok := defs[m[2]]; ok {
			if x := reType.FindStringSubmatch(body); x != nil {
				entry.Type = x[1]
			}
			if x := reMapSec.FindStringSubmatch(body); x != nil {
				entry.MapSec = x[1]
			}
			if x := reFlag.FindStringSubmatch(body); x != nil {
				entry.Flag = x[1]
			}
			if x := reName.FindStringSubmatch(body); x != nil {
				if x[1] != "" {
					entry.Name = x[1]
				} else {
					entry.Name = x[2]
				}
			}
			if x := reDesc.FindStringSubmatch(body); x != nil {
				if x[1] != "" {
					entry.Desc = x[1]
				} else {
					entry.Desc = x[2]
				}
			}
		}
		out = append(out, entry)
	}
	return out, nil
}
