package randomizer

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

func loadTestCatalog(t *testing.T) *gamedata.Catalog {
	t.Helper()
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}

func TestUniquePlayerStartersAndCanonicalMode(t *testing.T) {
	cat := loadTestCatalog(t)
	rules := model.DefaultRoomRules()

	s1 := GeneratePlayerStarters(cat, "SEED-ABC", "char-1", rules)
	s2 := GeneratePlayerStarters(cat, "SEED-ABC", "char-2", rules)
	if len(s1) != 3 || len(s2) != 3 {
		t.Fatalf("expected 3 starters each, got %d and %d", len(s1), len(s2))
	}

	typesSeen := map[string]bool{}
	for _, opt := range s1 {
		sp := cat.SpeciesByID[opt.SpeciesID]
		if sp.Stage != 0 {
			t.Fatalf("starter %s must be stage 0, got %d", sp.Name, sp.Stage)
		}
		if sp.IsLegendaryOrSpecial {
			t.Fatalf("starter %s must not be legendary/special", sp.Name)
		}
		if typesSeen[sp.Types[0]] {
			t.Fatalf("starters must have 3 distinct primary types, repeated %s", sp.Types[0])
		}
		typesSeen[sp.Types[0]] = true
	}

	same := s1[0].SpeciesID == s2[0].SpeciesID && s1[1].SpeciesID == s2[1].SpeciesID && s1[2].SpeciesID == s2[2].SpeciesID
	if same {
		t.Fatal("expected distinct starter trios for different characters in the same room")
	}

	// Non-randomized mode returns canonical Hoenn starters (Treecko, Torchic, Mudkip)
	canonRules := model.DefaultRoomRules()
	canonRules.RandomizeStarters = false
	canon := GeneratePlayerStarters(cat, "SEED-ABC", "char-1", canonRules)
	if len(canon) != 3 || canon[0].SpeciesID != 252 || canon[1].SpeciesID != 255 || canon[2].SpeciesID != 258 {
		t.Fatalf("expected canonical Hoenn starters [252,255,258], got %+v", canon)
	}
}

func TestWildScalingDupesClauseAndCanonicalMode(t *testing.T) {
	cat := loadTestCatalog(t)
	rules := model.DefaultRoomRules()
	r101 := cat.World.Maps["MAP_ROUTE101"]
	r110 := cat.World.Maps["MAP_ROUTE110"]

	for i := uint64(0); i < 30; i++ {
		w := RollWildEncounter(cat, "SEED-X", "c1", r101, i, nil, rules, true)
		if w == nil {
			t.Fatal("expected wild roll on Route 101")
		}
		if w.Species.Stage != 0 || w.Species.BST > 360 {
			t.Fatalf("Route 101 spawned too-strong mon: %s (stage=%d bst=%d)", w.Species.Name, w.Species.Stage, w.Species.BST)
		}
	}

	// Verify Dupes Clause excludes owned evolutionary family
	owned := map[int]bool{}
	first := RollWildEncounter(cat, "SEED-D", "c1", r101, 1, nil, rules, true)
	owned[first.Species.FamilyRootID] = true
	for i := uint64(1); i <= 40; i++ {
		w := RollWildEncounter(cat, "SEED-D", "c1", r101, i, owned, rules, true)
		if owned[w.Species.FamilyRootID] {
			t.Fatalf("dupes clause leaked already-owned family: %s", w.Species.Name)
		}
	}

	// Mid-game Route 110 (tier 3) allows stronger mons than Route 101
	midStrong := false
	for i := uint64(0); i < 40; i++ {
		w := RollWildEncounter(cat, "SEED-X", "c1", r110, i, nil, rules, false)
		if w.Species.BST >= 400 {
			midStrong = true
			break
		}
	}
	if !midStrong {
		t.Fatal("expected stronger BST species on Route 110 (tier 3)")
	}

	// Endgame tier 5 map allows BST >= 450
	endgameMap := gamedata.WorldMap{MapID: "MAP_VICTORY_ROAD_1F", Tier: 5, MinLevel: 40, MaxLevel: 46}
	strongFound := false
	for i := uint64(0); i < 40; i++ {
		w := RollWildEncounter(cat, "SEED-X", "c1", endgameMap, i, nil, rules, false)
		if w.Species.BST >= 450 {
			strongFound = true
			break
		}
	}
	if !strongFound {
		t.Fatal("expected stronger BST species on tier-5 endgame map")
	}

	// Canonical non-randomized mode uses wild_encounters_es.json (Route 101: Wurmple 265, Poochyena 261, Zigzagoon 263)
	canonRules := model.DefaultRoomRules()
	canonRules.RandomizeWild = false
	allowedR101 := map[int]bool{261: true, 263: true, 265: true}
	for i := uint64(0); i < 20; i++ {
		w := RollWildEncounter(cat, "SEED-CANON", "c1", r101, i, nil, canonRules, false)
		if !allowedR101[w.Species.SpeciesID] {
			t.Fatalf("canonical Route 101 spawned non-Hoenn species %s (#%d)", w.Species.Name, w.Species.SpeciesID)
		}
	}
}

func TestTrainerPartySeededCanonicalAndGroundItems(t *testing.T) {
	cat := loadTestCatalog(t)
	rules := model.DefaultRoomRules()
	gym := cat.World.Maps["MAP_RUSTBORO_CITY_GYM"]
	roxanne, ok := cat.Trainers["TRAINER_ROXANNE_1"]
	if !ok {
		t.Fatal("missing TRAINER_ROXANNE_1 in trainers_es.json")
	}

	p1 := BuildTrainerParty(cat, "SEED-ONE", gym, roxanne, rules)
	p1Repeat := BuildTrainerParty(cat, "SEED-ONE", gym, roxanne, rules)
	p2 := BuildTrainerParty(cat, "SEED-TWO", gym, roxanne, rules)

	if len(p1) != len(roxanne.Party) {
		t.Fatalf("expected %d mons, got %d", len(roxanne.Party), len(p1))
	}
	for i := range p1 {
		if p1[i].Species.SpeciesID != p1Repeat[i].Species.SpeciesID {
			t.Fatal("trainer randomization must be deterministic for the same room seed")
		}
		if p1[i].Species.IsLegendaryOrSpecial {
			t.Fatalf("trainer got legendary/special mon: %s", p1[i].Species.Name)
		}
		if p1[i].Species.BST > 465 {
			t.Fatalf("early Gym leader got overpowered mon: %s (bst=%d)", p1[i].Species.Name, p1[i].Species.BST)
		}
	}
	allSame := true
	for i := range p1 {
		if p1[i].Species.SpeciesID != p2[i].Species.SpeciesID {
			allSame = false
			break
		}
	}
	if allSame {
		t.Fatal("expected different seeds to randomize Roxanne differently")
	}

	// Canonical trainer mode preserves exact Roxanne species
	canonRules := model.DefaultRoomRules()
	canonRules.RandomizeTrainers = false
	canonParty := BuildTrainerParty(cat, "SEED-ONE", gym, roxanne, canonRules)
	if len(canonParty) != len(roxanne.Party) || canonParty[0].Species.SpeciesID != roxanne.Party[0].SpeciesID {
		t.Fatalf("canonical trainer party mismatch: got %+v", canonParty)
	}

	// Ground item randomization
	canonItem := RollGroundItem(cat, "SEED-ONE", "MAP_ROUTE102", "FLAG_ITEM_R102", "ITEM_POTION", model.RoomRules{RandomizeItems: false})
	if canonItem != "ITEM_POTION" {
		t.Fatalf("expected canonical ITEM_POTION, got %s", canonItem)
	}
	randItem := RollGroundItem(cat, "SEED-ONE", "MAP_ROUTE102", "FLAG_ITEM_R102", "ITEM_POTION", model.RoomRules{RandomizeItems: true})
	if _, exists := cat.Items[randItem]; !exists {
		t.Fatalf("randomized ground item %q not found in catalog", randItem)
	}
}

func TestFishingRodSliceSeparation(t *testing.T) {
	cat := loadTestCatalog(t)
	// Build a synthetic map with 10 distinct species across Old [0:2], Good [2:5], Super [5:10]
	// so any cross-rod leakage is detected immediately.
	testMapID := "MAP_TEST_FISHING_RODS"
	oldSpecies := []int{129, 72}                  // Magikarp, Tentacool
	goodSpecies := []int{118, 318, 320}           // Goldeen, Carvanha, Wailmer
	superSpecies := []int{130, 319, 321, 116, 369} // Gyarados, Sharpedo, Wailord, Horsea, Relicanth

	slots := make([]gamedata.WildSlot, 0, 10)
	for _, sid := range oldSpecies {
		slots = append(slots, gamedata.WildSlot{SpeciesID: sid, MinLevel: 5, MaxLevel: 10, Weight: 50})
	}
	for _, sid := range goodSpecies {
		slots = append(slots, gamedata.WildSlot{SpeciesID: sid, MinLevel: 15, MaxLevel: 25, Weight: 33})
	}
	for _, sid := range superSpecies {
		slots = append(slots, gamedata.WildSlot{SpeciesID: sid, MinLevel: 30, MaxLevel: 40, Weight: 20})
	}
	cat.WildEncounters[testMapID] = gamedata.MapWildEncounters{FishingMons: slots}
	t.Cleanup(func() { delete(cat.WildEncounters, testMapID) })

	wm := gamedata.WorldMap{MapID: testMapID, Tier: 3, MinLevel: 5, MaxLevel: 40}
	rules := model.DefaultRoomRules()
	rules.RandomizeWild = false

	checkRod := func(kind string, allowed []int) {
		t.Helper()
		allowedSet := make(map[int]bool, len(allowed))
		for _, id := range allowed {
			allowedSet[id] = true
		}
		seen := map[int]bool{}
		for nonce := uint64(0); nonce < 120; nonce++ {
			roll := RollSpecialEncounter(cat, "FISH-SEED", "char-1", wm, kind, nonce, nil, rules, false)
			if roll == nil || roll.Species == nil {
				t.Fatalf("%s returned nil roll", kind)
			}
			if !allowedSet[roll.Species.SpeciesID] {
				t.Fatalf("%s leaked species #%d (%s) outside allowed slice %v", kind, roll.Species.SpeciesID, roll.Species.Name, allowed)
			}
			seen[roll.Species.SpeciesID] = true
		}
		if len(seen) < 2 {
			t.Fatalf("%s expected multiple species from its slice, only saw %v", kind, seen)
		}
	}

	checkRod("fish_old", oldSpecies)
	checkRod("fish_good", goodSpecies)
	checkRod("fish_super", superSpecies)
}
