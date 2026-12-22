package gamedata

import "testing"

func TestCatalogLoadIntegrityAndDynamicLookups(t *testing.T) {
	cat, err := Load("../../data")
	if err != nil {
		t.Fatalf("Load catalog failed: %v", err)
	}
	if len(cat.SpeciesByID) != 1025 {
		t.Fatalf("expected 1025 species, got %d", len(cat.SpeciesByID))
	}
	if len(cat.Natures) != 25 {
		t.Fatalf("expected 25 Spanish natures, got %d", len(cat.Natures))
	}
	if len(cat.ExpTables) < 6 {
		t.Fatalf("expected 6 exp curves, got %d", len(cat.ExpTables))
	}
	if len(cat.GymLevelCaps) != 8 {
		t.Fatalf("expected 8 Hoenn gym level caps, got %d", len(cat.GymLevelCaps))
	}
	if cap0 := cat.LevelCapForBadges(0); cap0 <= 0 {
		t.Fatalf("expected positive dynamic level cap for 0 badges, got %d", cap0)
	}
	if len(cat.RandomItemPool) == 0 {
		t.Fatal("expected non-empty RandomItemPool")
	}

	// Full Hoenn BFS campaign coverage
	if len(cat.Maps) < 300 {
		t.Fatalf("expected >=300 Hoenn maps, got %d", len(cat.Maps))
	}
	for _, reqMap := range []string{
		"MAP_RUSTBORO_CITY_GYM",
		"MAP_DEWFORD_TOWN_GYM",
		"MAP_MAUVILLE_CITY_GYM",
		"MAP_LAVARIDGE_TOWN_GYM_1F",
		"MAP_PETALBURG_CITY_GYM",
		"MAP_FORTREE_CITY_GYM",
		"MAP_MOSSDEEP_CITY_GYM",
		"MAP_SOOTOPOLIS_CITY_GYM_1F",
		"MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM",
	} {
		if _, ok := cat.Maps[reqMap]; !ok {
			t.Fatalf("required campaign map missing: %s", reqMap)
		}
	}

	// Verify elevation transition rules (Route 110 Cycling Road overpass vs ground)
	if CanTransitionElevation(3, 4) {
		t.Fatal("elevation 3 must not transition directly to elevation 4 without ramp/bridge (0 or 15)")
	}
	if !CanTransitionElevation(3, 0) || !CanTransitionElevation(0, 4) || !CanTransitionElevation(3, 15) {
		t.Fatal("elevations 0 and 15 must allow bridge/ramp transitions")
	}

	// Verify ocean water tiles in Dewford Town are NOT walkable on foot, and surf tiles are detected accurately
	dewford, ok := cat.Maps["MAP_DEWFORD_TOWN"]
	if !ok || !dewford.HasWater {
		t.Fatal("MAP_DEWFORD_TOWN must be loaded and have HasWater=true")
	}
	if cat.IsWalkable("MAP_DEWFORD_TOWN", 0, 0) {
		t.Fatal("border tile (0,0) in Dewford Town must not be walkable")
	}
	surfTiles := 0
	for y := 0; y < dewford.Height; y++ {
		for x := 0; x < dewford.Width; x++ {
			if cat.IsSurfWater("MAP_DEWFORD_TOWN", x, y) {
				surfTiles++
				if cat.IsWalkable("MAP_DEWFORD_TOWN", x, y) {
					t.Fatalf("surf tile (%d,%d) in Dewford Town must NOT be walkable on foot", x, y)
				}
			}
		}
	}
	if surfTiles == 0 {
		t.Fatal("expected Dewford Town to contain surfable ocean tiles")
	}

	// Verify teachable TM/HM learnsets compiled from vendor/all_learnables.json
	if mv, can := cat.CanLearnTM(25, "ITEM_TM_THUNDERBOLT"); !can || mv != "MOVE_THUNDERBOLT" {
		t.Fatalf("expected Pikachu (#25) to learn ITEM_TM_THUNDERBOLT (MOVE_THUNDERBOLT), got mv=%q can=%v", mv, can)
	}

	// Verify item_balls & hidden_items exist across Hoenn
	itemBalls, hiddenItems, flySpots := 0, 0, 0
	for _, md := range cat.Maps {
		for _, n := range md.NPCs {
			if n.Action == "item_ball" {
				itemBalls++
			}
		}
		hiddenItems += len(md.HiddenItems)
		if md.FlySpot != nil {
			flySpots++
		}
	}
	if itemBalls < 100 || hiddenItems < 80 || flySpots < 12 {
		t.Fatalf("unexpected Hoenn object counts: itemBalls=%d hiddenItems=%d flySpots=%d", itemBalls, hiddenItems, flySpots)
	}

	// Verify Poke Mart has dynamic shop items
	mart, ok := cat.Maps["MAP_OLDALE_TOWN_MART"]
	if !ok {
		t.Fatal("MAP_OLDALE_TOWN_MART missing from Maps")
	}
	foundShop := false
	for _, npc := range mart.NPCs {
		if npc.Action == "shop" && len(npc.ShopItems) > 0 {
			foundShop = true
			break
		}
	}
	if !foundShop {
		t.Fatal("expected MAP_OLDALE_TOWN_MART to have dynamic shopItems")
	}
}
