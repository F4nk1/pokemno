package gamedata

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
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
	StoryEvents        map[string]StoryEventSpec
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
		StoryEvents:        make(map[string]StoryEventSpec),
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
	for id, mv := range c.Moves {
		mv.MoveID = id
		c.Moves[id] = mv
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
	if err := c.loadOptionalTables(dataDir); err != nil {
		return nil, err
	}
	c.buildDerivedIndexes()
	return c, nil
}

func (c *Catalog) loadOptionalTables(dataDir string) error {
	if _, err := os.Stat(filepath.Join(dataDir, "natures_es.json")); err == nil {
		if err := readJSON(filepath.Join(dataDir, "natures_es.json"), &c.Natures); err != nil {
			return fmt.Errorf("load natures_es.json: %w", err)
		}
		for _, n := range c.Natures {
			c.NatureByName[n.Name] = n
			c.NatureByName[n.ID] = n
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, "experience_tables.json")); err == nil {
		if err := readJSON(filepath.Join(dataDir, "experience_tables.json"), &c.ExpTables); err != nil {
			return fmt.Errorf("load experience_tables.json: %w", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, "wild_encounters_es.json")); err == nil {
		if err := readJSON(filepath.Join(dataDir, "wild_encounters_es.json"), &c.WildEncounters); err != nil {
			return fmt.Errorf("load wild_encounters_es.json: %w", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dataDir, "teachable_learnsets.json")); err == nil {
		var tl struct {
			Species map[string][]string `json:"species"`
			TMs     map[string]string   `json:"tms"`
		}
		if err := readJSON(filepath.Join(dataDir, "teachable_learnsets.json"), &tl); err != nil {
			return fmt.Errorf("load teachable_learnsets.json: %w", err)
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
			return fmt.Errorf("load maps_collision.json: %w", err)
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
			return fmt.Errorf("load trainers_es.json: %w", err)
		}
	}
	sePath := filepath.Join(dataDir, "story_events.json")
	if _, err := os.Stat(sePath); err == nil {
		if err := readJSON(sePath, &c.StoryEvents); err != nil {
			return fmt.Errorf("load story_events.json: %w", err)
		}
	}
	return nil
}

func (c *Catalog) buildDerivedIndexes() {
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

func readJSON(path string, dst any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}
