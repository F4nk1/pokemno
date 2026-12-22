package gamedata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Metatile behaviors from vendor/Pokeemerald-Base-Hispana/include/constants/metatile_behaviors.h
const (
	MBTallGrass       = 2
	MBLongGrass       = 3
	MBDeepSand        = 6
	MBPuddle          = 22
	MBSand            = 33
	MBImpassableEast  = 48
	MBImpassableWest  = 49
	MBImpassableNorth = 50
	MBImpassableSouth = 51
	MBJumpEast        = 56
	MBJumpWest        = 57
	MBJumpNorth       = 58
	MBJumpSouth       = 59
	MBNonAnimatedDoor = 96
	MBLadder          = 97
	MBEastArrowWarp   = 98
	MBWestArrowWarp   = 99
	MBNorthArrowWarp  = 100
	MBSouthArrowWarp  = 101
	MBAnimatedDoor    = 105
	MBPC              = 131
	MBPlayerRoomPCOn  = 196
	MBPondWater       = 16
	MBInteriorDeep    = 17
	MBDeepWater       = 18
	MBWaterfall       = 19
	MBSootopolisWater = 20
	MBOceanWater      = 21
	MBShallowWater    = 23
	MBFastWater       = 44
	MBCyclingWater    = 45
)

// Catalog holds immutable Spanish game data compiled directly from Pokeemerald-Base-Hispana.
type Catalog struct {
	Types              TypeTable
	Abilities          map[string]Ability
	Moves              map[string]Move
	Items              map[string]Item
	Natures            []Nature
	NatureByName       map[string]Nature
	ExpTables          map[string][]int
	WildEncounters     map[string]MapWildEncounters
	TeachableLearnsets map[string][]string // speciesConst or speciesId -> []MOVE_*
	TMMoveMap          map[string]string   // ITEM_TM01 -> MOVE_*
	SpeciesList        []Species
	SpeciesByID        map[int]*Species
	World              WorldData
	Maps               map[string]MapCollisionData
	Trainers           map[string]TrainerDef
	BadgeNames         map[string]string
	GymLevelCaps       []int // sorted by badgeOrder (1..8)
	EquippableItems    []string
	RandomItemPool     []string
}

func Load(dataDir string) (*Catalog, error) {
	c := &Catalog{
		SpeciesByID:        make(map[int]*Species),
		NatureByName:       make(map[string]Nature),
		ExpTables:          make(map[string][]int),
		WildEncounters:     make(map[string]MapWildEncounters),
		TeachableLearnsets: make(map[string][]string),
		TMMoveMap:          make(map[string]string),
		Maps:               make(map[string]MapCollisionData),
		Trainers:           make(map[string]TrainerDef),
		BadgeNames:         make(map[string]string),
	}
	if err := readJSON(filepath.Join(dataDir, "types_es.json"), &c.Types); err != nil {
		return nil, fmt.Errorf("load types_es.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "abilities_es.json"), &c.Abilities); err != nil {
		return nil, fmt.Errorf("load abilities_es.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "moves_es.json"), &c.Moves); err != nil {
		return nil, fmt.Errorf("load moves_es.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "items_es.json"), &c.Items); err != nil {
		return nil, fmt.Errorf("load items_es.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "species_es.json"), &c.SpeciesList); err != nil {
		return nil, fmt.Errorf("load species_es.json: %w", err)
	}
	if err := readJSON(filepath.Join(dataDir, "world_slice.json"), &c.World); err != nil {
		return nil, fmt.Errorf("load world_slice.json: %w", err)
	}
	if c.World.Maps == nil {
		c.World.Maps = make(map[string]WorldMap)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "natures_es.json")); err == nil {
		if err := readJSON(filepath.Join(dataDir, "natures_es.json"), &c.Natures); err != nil {
			return nil, fmt.Errorf("load natures_es.json: %w", err)
		}
		for _, n := range c.Natures {
			c.NatureByName[n.Name] = n
			c.NatureByName[n.ID] = n
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, "experience_tables.json")); err == nil {
		if err := readJSON(filepath.Join(dataDir, "experience_tables.json"), &c.ExpTables); err != nil {
			return nil, fmt.Errorf("load experience_tables.json: %w", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, "wild_encounters_es.json")); err == nil {
		if err := readJSON(filepath.Join(dataDir, "wild_encounters_es.json"), &c.WildEncounters); err != nil {
			return nil, fmt.Errorf("load wild_encounters_es.json: %w", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, "teachable_learnsets.json")); err == nil {
		var tl struct {
			Species map[string][]string `json:"species"`
			TMs     map[string]string   `json:"tms"`
		}
		if err := readJSON(filepath.Join(dataDir, "teachable_learnsets.json"), &tl); err != nil {
			return nil, fmt.Errorf("load teachable_learnsets.json: %w", err)
		}
		if tl.Species != nil {
			c.TeachableLearnsets = tl.Species
		}
		if tl.TMs != nil {
			c.TMMoveMap = tl.TMs
		}
	}
	mapsColPath := filepath.Join(dataDir, "maps_collision.json")
	if _, err := os.Stat(mapsColPath); err == nil {
		if err := readJSON(mapsColPath, &c.Maps); err != nil {
			return nil, fmt.Errorf("load maps_collision.json: %w", err)
		}
		for id, md := range c.Maps {
			c.World.Maps[id] = WorldMap{
				MapID:         md.MapID,
				Name:          md.Name,
				Music:         md.Music,
				Width:         md.Width,
				Height:        md.Height,
				Tier:          md.Tier,
				HasWild:       md.HasWild,
				EncounterRate: md.EncounterRate,
				MinLevel:      md.MinLevel,
				MaxLevel:      md.MaxLevel,
				Connections:   md.Connections,
			}
		}
	}
	trPath := filepath.Join(dataDir, "trainers_es.json")
	if _, err := os.Stat(trPath); err == nil {
		if err := readJSON(trPath, &c.Trainers); err != nil {
			return nil, fmt.Errorf("load trainers_es.json: %w", err)
		}
	}

	// Build dynamic Gym Badge registry and Badge Level Caps directly from trainers_es.json!
	type gymEntry struct {
		order  int
		maxLvl int
	}
	var gyms []gymEntry
	for _, tr := range c.Trainers {
		if tr.BadgeID != "" && tr.BadgeName != "" {
			c.BadgeNames[tr.BadgeID] = tr.BadgeName
		}
		if tr.BadgeOrder > 0 && len(tr.Party) > 0 {
			mx := 0
			for _, p := range tr.Party {
				if p.Level > mx {
					mx = p.Level
				}
			}
			gyms = append(gyms, gymEntry{order: tr.BadgeOrder, maxLvl: mx})
		}
	}
	sort.Slice(gyms, func(i, j int) bool { return gyms[i].order < gyms[j].order })
	for _, g := range gyms {
		c.GymLevelCaps = append(c.GymLevelCaps, g.maxLvl)
	}

	// Build deterministic randomized ground item pool from real non-key usable/held items
	for iid, it := range c.Items {
		if it.IsBall || it.Category == "medicine" || it.IsEvoStone || (it.Equippable && !it.IsMegaStone && it.Price > 0) {
			if iid != "ITEM_MASTER_BALL" {
				c.RandomItemPool = append(c.RandomItemPool, iid)
			}
		}
		if it.Equippable {
			c.EquippableItems = append(c.EquippableItems, iid)
		}
	}
	sort.Strings(c.RandomItemPool)
	sort.Strings(c.EquippableItems)

	for i := range c.SpeciesList {
		sp := &c.SpeciesList[i]
		c.SpeciesByID[sp.SpeciesID] = sp
	}
	return c, nil
}

func (c *Catalog) TypeName(typeConst string) string {
	if n, ok := c.Types.Names[typeConst]; ok {
		return n
	}
	return typeConst
}

func (c *Catalog) AbilityName(abilityID string) string {
	if ab, ok := c.Abilities[abilityID]; ok && ab.Name != "" {
		return ab.Name
	}
	return abilityID
}

func (c *Catalog) BadgeName(badgeID string) string {
	if nm, ok := c.BadgeNames[badgeID]; ok && nm != "" {
		return nm
	}
	return badgeID
}

// LevelCapForBadges returns the dynamic level cap for the player's current badge count.
func (c *Catalog) LevelCapForBadges(badgeCount int) int {
	if len(c.GymLevelCaps) == 0 {
		return 100
	}
	if badgeCount < 0 {
		badgeCount = 0
	}
	if badgeCount >= len(c.GymLevelCaps) {
		return 100
	}
	return c.GymLevelCaps[badgeCount]
}

func (c *Catalog) TypeEffectiveness(moveType string, targetTypes []string) float64 {
	row := c.Types.Chart[moveType]
	mult := 1.0
	for _, t := range targetTypes {
		if m, ok := row[t]; ok {
			mult *= m
		}
	}
	return mult
}

func (c *Catalog) BehaviorAt(mapID string, x, y int) int {
	md, ok := c.Maps[mapID]
	if !ok || x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return 0
	}
	idx := y*md.Width + x
	if idx < len(md.Behaviors) {
		return md.Behaviors[idx]
	}
	return 0
}

func (c *Catalog) ElevationAt(mapID string, x, y int) int {
	md, ok := c.Maps[mapID]
	if !ok || x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return 3
	}
	idx := y*md.Width + x
	if idx < len(md.Elevations) {
		return md.Elevations[idx]
	}
	return 3
}

// CanTransitionElevation implements GBA Emerald elevation rules:
// 0 (universal bridge/stair/ground transition) and 15 (multi-level bridge) connect freely;
// distinct non-zero/non-15 elevations (e.g. ground=3 vs cycling road overpass=4) cannot cross directly.
func CanTransitionElevation(fromElev, toElev int) bool {
	if fromElev == toElev || fromElev == 0 || toElev == 0 || fromElev == 15 || toElev == 15 {
		return true
	}
	return false
}

func (c *Catalog) IsSurfWater(mapID string, x, y int) bool {
	beh := c.BehaviorAt(mapID, x, y)
	switch beh {
	case MBPondWater, MBInteriorDeep, MBDeepWater, MBWaterfall, MBSootopolisWater, MBOceanWater, MBFastWater, MBCyclingWater:
		return true
	}
	elev := c.ElevationAt(mapID, x, y)
	return elev == 1 && beh != MBShallowWater
}

func (c *Catalog) IsWalkable(mapID string, x, y int) bool {
	return c.IsWalkableWithFlags(mapID, x, y, nil)
}

func (c *Catalog) IsWalkableWithFlags(mapID string, x, y int, collectedFlags map[string]bool) bool {
	return c.IsWalkableOrSurfWithFlags(mapID, x, y, false, collectedFlags)
}

func (c *Catalog) IsWalkableOrSurfWithFlags(mapID string, x, y int, surfing bool, collectedFlags map[string]bool) bool {
	md, ok := c.Maps[mapID]
	if !ok {
		wm, okW := c.World.Maps[mapID]
		return okW && x >= 0 && y >= 0 && x < wm.Width && y < wm.Height
	}
	if x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return false
	}
	if c.WarpAt(mapID, x, y) != nil {
		return true
	}
	idx := y*md.Width + x
	if surfing {
		if !c.IsSurfWater(mapID, x, y) {
			if idx < len(md.Walkable) && md.Walkable[idx] == 0 {
				return false
			}
		}
	} else {
		if idx < len(md.Walkable) && md.Walkable[idx] == 0 {
			return false
		}
	}
	for _, npc := range md.NPCs {
		if npc.X == x && npc.Y == y {
			if (npc.Action == "item_ball" || npc.Action == "obstacle") && npc.FlagKey != "" && collectedFlags != nil && collectedFlags[npc.FlagKey] {
				continue
			}
			return false
		}
	}
	return true
}

func (c *Catalog) HiddenItemAt(mapID string, x, y int, collectedFlags map[string]bool) *MapHiddenItem {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.HiddenItems {
		hi := &md.HiddenItems[i]
		if hi.X == x && hi.Y == y {
			if hi.FlagKey != "" && collectedFlags != nil && collectedFlags[hi.FlagKey] {
				continue
			}
			return hi
		}
	}
	return nil
}

func (c *Catalog) RequiredBadgesForMap(mapID string) int {
	if md, ok := c.Maps[mapID]; ok {
		return md.RequiredBadges
	}
	return 0
}

func (c *Catalog) CanLearnTM(speciesID int, itemID string) (string, bool) {
	mvID, ok := c.TMMoveMap[itemID]
	if !ok || mvID == "" {
		return "", false
	}
	list := c.TeachableLearnsets[fmt.Sprintf("%d", speciesID)]
	for _, m := range list {
		if m == mvID {
			return mvID, true
		}
	}
	return mvID, false
}

func (c *Catalog) IsTallGrass(mapID string, x, y int) bool {
	md, ok := c.Maps[mapID]
	if !ok || x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return false
	}
	idx := y*md.Width + x
	return idx < len(md.TallGrass) && md.TallGrass[idx] == 1
}

// GroundFXAt returns the authentic overworld ground visual effect for a tile.
func (c *Catalog) GroundFXAt(mapID string, x, y int, biking, surfing bool) string {
	if surfing {
		return "ripple"
	}
	if c.IsTallGrass(mapID, x, y) {
		return "tall_grass"
	}
	beh := c.BehaviorAt(mapID, x, y)
	switch beh {
	case MBTallGrass, MBLongGrass:
		return "tall_grass"
	case MBSand, MBDeepSand:
		if biking {
			return "bike_sand"
		}
		return "sand"
	case MBPuddle, MBShallowWater:
		return "ripple"
	default:
		return ""
	}
}

func (c *Catalog) WarpAt(mapID string, x, y int) *MapWarp {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.Warps {
		if md.Warps[i].X == x && md.Warps[i].Y == y {
			return &md.Warps[i]
		}
	}
	return nil
}

func (c *Catalog) NpcAt(mapID string, x, y int) *MapNPC {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.NPCs {
		if md.NPCs[i].X == x && md.NPCs[i].Y == y {
			return &md.NPCs[i]
		}
	}
	return nil
}

func (c *Catalog) SignAt(mapID string, x, y int) *MapSign {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.Signs {
		if md.Signs[i].X == x && md.Signs[i].Y == y {
			return &md.Signs[i]
		}
	}
	return nil
}

func (c *Catalog) IsNearPC(mapID string, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			b := c.BehaviorAt(mapID, x+dx, y+dy)
			if b == MBPC || b == MBPlayerRoomPCOn {
				return true
			}
		}
	}
	return false
}

func (c *Catalog) NearbyShopNPC(mapID string, x, y int) *MapNPC {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.Action != "shop" {
			continue
		}
		dx := n.X - x
		if dx < 0 {
			dx = -dx
		}
		dy := n.Y - y
		if dy < 0 {
			dy = -dy
		}
		if dx+dy <= 3 {
			return n
		}
	}
	return nil
}

func (c *Catalog) BattleEnv(mapID string) string {
	if md, ok := c.Maps[mapID]; ok && md.BattleEnv != "" {
		return md.BattleEnv
	}
	return "tall_grass"
}

func (c *Catalog) MusicID(mapID string) string {
	if md, ok := c.Maps[mapID]; ok && md.Music != "" {
		return md.Music
	}
	return "MUS_LITTLEROOT"
}

func readJSON(path string, dst any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}
