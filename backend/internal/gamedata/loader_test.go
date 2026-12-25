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

func TestMovesItemsAndMapsAuditFixes(t *testing.T) {
	cat, err := Load("../../data")
	if err != nil {
		t.Fatalf("Load catalog failed: %v", err)
	}

	// 1. Secondary effect chances must reflect real PBH values (not hardcoded 100).
	expectedChances := map[string]int{
		"MOVE_FLAMETHROWER": 10,
		"MOVE_THUNDERBOLT":  10,
		"MOVE_SHADOW_BALL":  20,
		"MOVE_ICE_BEAM":     10,
		"MOVE_SCALD":        30,
	}
	for mvID, want := range expectedChances {
		mv, ok := cat.Moves[mvID]
		if !ok {
			t.Fatalf("missing move %s", mvID)
		}
		if mv.AdditionalChance != want {
			t.Fatalf("%s expected additionalChance=%d, got %d", mvID, want, mv.AdditionalChance)
		}
	}
	nonHundredCount := 0
	for _, mv := range cat.Moves {
		if mv.AdditionalEffect != "" && mv.AdditionalChance > 0 && mv.AdditionalChance < 100 {
			nonHundredCount++
		}
	}
	if nonHundredCount < 100 {
		t.Fatalf("expected >=100 moves with additionalChance < 100, got %d", nonHundredCount)
	}

	// 2. Self-Destruct, Explosion, and Misty Explosion must be flagged as selfDestruct.
	for _, mvID := range []string{"MOVE_SELF_DESTRUCT", "MOVE_EXPLOSION", "MOVE_MISTY_EXPLOSION"} {
		mv, ok := cat.Moves[mvID]
		if !ok || !mv.SelfDestruct {
			t.Fatalf("expected %s to have SelfDestruct=true, got %+v", mvID, mv)
		}
	}

	// 3. All HOLD_EFFECT_TYPE_POWER items must expose HoldType.
	typePowerCount := 0
	for id, it := range cat.Items {
		if it.HoldEffect == "HOLD_EFFECT_TYPE_POWER" {
			typePowerCount++
			if it.HoldType == "" {
				t.Fatalf("item %s has HOLD_EFFECT_TYPE_POWER but empty HoldType", id)
			}
		}
	}
	if typePowerCount < 20 {
		t.Fatalf("expected >=20 HOLD_EFFECT_TYPE_POWER items, got %d", typePowerCount)
	}
	if got := cat.Items["ITEM_CHARCOAL"].HoldType; got != "TYPE_FIRE" {
		t.Fatalf("expected ITEM_CHARCOAL HoldType=TYPE_FIRE, got %q", got)
	}
	if got := cat.Items["ITEM_MYSTIC_WATER"].HoldType; got != "TYPE_WATER" {
		t.Fatalf("expected ITEM_MYSTIC_WATER HoldType=TYPE_WATER, got %q", got)
	}

	// 4. Champion Wallace in Champions Room must trigger TRAINER_WALLACE (and Birch cutscene sprite hidden).
	champRoom := cat.Maps["MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM"]
	foundWallace := false
	for _, n := range champRoom.NPCs {
		if n.TrainerID == "TRAINER_WALLACE" && n.Action == "trainer" {
			foundWallace = true
			if n.Dialog == "" || n.Dialog == "¡Bienvenido a Hoenn!" {
				t.Fatalf("expected Wallace to have real champion dialog, got %q", n.Dialog)
			}
		}
		if n.Sprite == "prof_birch" {
			t.Fatalf("unexpected cutscene Prof. Birch NPC in Champions Room: %+v", n)
		}
	}
	if !foundWallace {
		t.Fatalf("expected TRAINER_WALLACE trainer NPC in MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM, got %+v", champRoom.NPCs)
	}

	// 8. No duplicate legendaries or Voltorb/Electrode traps exported as item_balls.
	for _, n := range cat.Maps["MAP_SOOTOPOLIS_CITY"].NPCs {
		if n.Sprite == "groudon" || n.Sprite == "kyogre" || n.Sprite == "rayquaza" || n.Sprite == "rayquaza_cutscene" {
			t.Fatalf("unexpected cutscene legendary NPC in MAP_SOOTOPOLIS_CITY: %+v", n)
		}
	}
	magmaGroudons := 0
	for _, n := range cat.Maps["MAP_MAGMA_HIDEOUT_4F"].NPCs {
		if n.Sprite == "groudon" {
			magmaGroudons++
		}
	}
	if magmaGroudons > 1 {
		t.Fatalf("expected at most 1 Groudon in MAP_MAGMA_HIDEOUT_4F, got %d", magmaGroudons)
	}
	for _, n := range cat.Maps["MAP_SKY_PILLAR_TOP"].NPCs {
		if n.Sprite == "rayquaza_cutscene" {
			t.Fatalf("unexpected rayquaza_cutscene duplicate in MAP_SKY_PILLAR_TOP: %+v", n)
		}
	}
	for _, n := range cat.Maps["MAP_NEW_MAUVILLE_INSIDE"].NPCs {
		if n.Action == "item_ball" && (n.FlagKey == "FLAG_HIDE_NEW_MAUVILLE_VOLTORB_1" || n.FlagKey == "FLAG_HIDE_NEW_MAUVILLE_VOLTORB_2" || n.FlagKey == "FLAG_HIDE_NEW_MAUVILLE_VOLTORB_3") {
			t.Fatalf("Voltorb trap must not be exported as item_ball: %+v", n)
		}
	}
}

func TestEvalStoryConditionAndNPCVisibility(t *testing.T) {
	items := map[string]bool{"ITEM_DEVON_SCOPE": true}
	hasItem := func(id string) bool { return items[id] }

	// Nil condition always true.
	if !EvalStoryCondition(nil, nil, 0, nil) {
		t.Fatal("nil StoryCondition must evaluate to true")
	}

	cond := &StoryCondition{
		RequireFlags: []string{"story:cave_opened"},
		ForbidFlags:  []string{"static:rayquaza"},
		MinBadges:    8,
		RequireItems: []string{"ITEM_DEVON_SCOPE"},
	}

	// Fails when badges < MinBadges.
	if EvalStoryCondition(cond, map[string]int{"story:cave_opened": 1}, 7, hasItem) {
		t.Fatal("expected condition to fail when badgeCount < MinBadges")
	}
	// Fails when RequireFlags missing.
	if EvalStoryCondition(cond, map[string]int{}, 8, hasItem) {
		t.Fatal("expected condition to fail when RequireFlags missing")
	}
	// Fails when ForbidFlags is set.
	if EvalStoryCondition(cond, map[string]int{"story:cave_opened": 1, "static:rayquaza": 1}, 8, hasItem) {
		t.Fatal("expected condition to fail when ForbidFlags is set")
	}
	// Fails when RequireItems missing.
	if EvalStoryCondition(cond, map[string]int{"story:cave_opened": 1}, 8, func(string) bool { return false }) {
		t.Fatal("expected condition to fail when RequireItems missing")
	}
	// Passes when all conditions satisfied.
	if !EvalStoryCondition(cond, map[string]int{"story:cave_opened": 1}, 8, hasItem) {
		t.Fatal("expected condition to pass when all requirements are satisfied")
	}

	// IsNPCVisible hides defeated static encounters and collected item_balls.
	rayquaza := &MapNPC{
		ID:      "NPC_1",
		Action:  "static_encounter",
		FlagKey: "static:rayquaza",
		ShowIf:  &StoryCondition{MinBadges: 8, ForbidFlags: []string{"static:rayquaza"}},
		StaticEncounter: &StaticEncounterSpec{
			SpeciesID: 384, Level: 70, DefeatedFlag: "static:rayquaza", GuaranteedIV31: 3,
		},
	}
	if IsNPCVisible(rayquaza, map[string]int{}, 7, hasItem) {
		t.Fatal("Rayquaza must not be visible with 7 badges")
	}
	if !IsNPCVisible(rayquaza, map[string]int{}, 8, hasItem) {
		t.Fatal("Rayquaza must be visible with 8 badges before defeat")
	}
	if IsNPCVisible(rayquaza, map[string]int{"static:rayquaza": 1}, 8, hasItem) {
		t.Fatal("Rayquaza must be hidden once static:rayquaza flag is set")
	}

	ball := &MapNPC{ID: "B1", Action: "item_ball", FlagKey: "FLAG_ITEM_TEST"}
	if !IsNPCVisible(ball, map[string]int{}, 0, nil) {
		t.Fatal("uncollected item_ball must be visible")
	}
	if IsNPCVisible(ball, map[string]int{"FLAG_ITEM_TEST": 1}, 0, nil) {
		t.Fatal("collected item_ball must be hidden")
	}
}

func TestStoryStaticEncountersInCatalog(t *testing.T) {
	cat, err := Load("../../data")
	if err != nil {
		t.Fatalf("Load catalog failed: %v", err)
	}
	expected := []struct {
		mapID     string
		speciesID int
		flag      string
		iv31      int
	}{
		{"MAP_SKY_PILLAR_TOP", 384, "static:rayquaza", 3},
		{"MAP_MAGMA_HIDEOUT_4F", 383, "static:groudon", 3},
		{"MAP_UNDERWATER_SEAFLOOR_CAVERN", 382, "static:kyogre", 3},
		{"MAP_DESERT_RUINS", 377, "static:regirock", 3},
		{"MAP_ISLAND_CAVE", 378, "static:regice", 3},
		{"MAP_ANCIENT_TOMB", 379, "static:registeel", 3},
		{"MAP_ROUTE120", 352, "static:kecleon_r120", 0},
		{"MAP_NEW_MAUVILLE_INSIDE", 100, "static:new_mauville_voltorb_1", 0},
		{"MAP_NEW_MAUVILLE_INSIDE", 100, "static:new_mauville_voltorb_2", 0},
		{"MAP_NEW_MAUVILLE_INSIDE", 100, "static:new_mauville_voltorb_3", 0},
	}
	for _, want := range expected {
		md, ok := cat.Maps[want.mapID]
		if !ok {
			t.Fatalf("missing map %s", want.mapID)
		}
		found := false
		for _, n := range md.NPCs {
			if n.Action == "static_encounter" && n.StaticEncounter != nil && n.StaticEncounter.DefeatedFlag == want.flag {
				found = true
				if n.StaticEncounter.SpeciesID != want.speciesID || n.StaticEncounter.GuaranteedIV31 != want.iv31 {
					t.Fatalf("unexpected static encounter %s on %s: %+v", want.flag, want.mapID, n.StaticEncounter)
				}
				if n.FlagKey != want.flag {
					t.Fatalf("expected NPC FlagKey=%q to match DefeatedFlag, got %q", want.flag, n.FlagKey)
				}
				break
			}
		}
		if !found {
			t.Fatalf("static encounter %s (species #%d) not found in %s", want.flag, want.speciesID, want.mapID)
		}
	}
}

func TestStoryEventsAndTriggersLoaded(t *testing.T) {
	cat, err := Load("../../data")
	if err != nil {
		t.Fatalf("Load catalog failed: %v", err)
	}
	for _, evID := range []string{
		"story_rival_r103",
		"story_rival_r110",
		"story_rival_r119",
		"story_rival_lilycove",
		"story_wally_mauville",
		"story_wally_vr",
		"story_petalburg_woods",
		"story_mt_chimney",
		"story_weather_institute",
		"story_steven_devon_scope",
		"story_magma_hideout",
		"story_aqua_hideout",
	} {
		if _, ok := cat.StoryEvents[evID]; !ok {
			t.Fatalf("missing story event %q in catalog", evID)
		}
	}
	wi := cat.StoryEvents["story_weather_institute"]
	if wi.RewardSpecies != 351 || wi.RewardLevel != 25 {
		t.Fatalf("expected Weather Institute to reward Castform (#351) Lv 25, got %+v", wi)
	}
	ds := cat.StoryEvents["story_steven_devon_scope"]
	if ds.RewardItems["ITEM_DEVON_SCOPE"] != 1 {
		t.Fatalf("expected Steven Route 120 to reward ITEM_DEVON_SCOPE x1, got %+v", ds.RewardItems)
	}

	r120 := cat.Maps["MAP_ROUTE120"]
	foundR120Trig := false
	for _, tr := range r120.Triggers {
		if tr.EventID == "story_steven_devon_scope" {
			foundR120Trig = true
			if !tr.ContainsTile(tr.X, tr.Y) || tr.ContainsTile(tr.X-1, tr.Y) {
				t.Fatalf("MapTrigger.ContainsTile unexpected result for %+v", tr)
			}
		}
	}
	if !foundR120Trig {
		t.Fatalf("expected story_steven_devon_scope trigger on MAP_ROUTE120, got %+v", r120.Triggers)
	}
}

func TestLeagueAndPetalburgWarpGatesLoaded(t *testing.T) {
	cat, err := Load("../../data")
	if err != nil {
		t.Fatalf("Load catalog failed: %v", err)
	}

	leagueGates := []struct {
		room    string
		destMap string
		flag    string
	}{
		{"MAP_EVER_GRANDE_CITY_SIDNEYS_ROOM", "MAP_EVER_GRANDE_CITY_HALL1", "trainer:TRAINER_SIDNEY"},
		{"MAP_EVER_GRANDE_CITY_PHOEBES_ROOM", "MAP_EVER_GRANDE_CITY_HALL2", "trainer:TRAINER_PHOEBE"},
		{"MAP_EVER_GRANDE_CITY_GLACIAS_ROOM", "MAP_EVER_GRANDE_CITY_HALL3", "trainer:TRAINER_GLACIA"},
		{"MAP_EVER_GRANDE_CITY_DRAKES_ROOM", "MAP_EVER_GRANDE_CITY_HALL4", "trainer:TRAINER_DRAKE"},
		{"MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM", "MAP_EVER_GRANDE_CITY_HALL_OF_FAME", "trainer:TRAINER_WALLACE"},
	}
	for _, want := range leagueGates {
		wp := cat.WarpAt(want.room, 6, 2)
		if wp == nil || wp.DestMap != want.destMap {
			t.Fatalf("%s: expected warp (6,2) -> %s, got %+v", want.room, want.destMap, wp)
		}
		if wp.Gate == nil || len(wp.Gate.RequireFlags) != 1 || wp.Gate.RequireFlags[0] != want.flag {
			t.Fatalf("%s: expected Gate RequireFlags=[%s], got %+v", want.room, want.flag, wp.Gate)
		}
	}

	pg := cat.Maps["MAP_PETALBURG_CITY_GYM"]
	fwdGated := 0
	for _, wp := range pg.Warps {
		if wp.DestMap != "MAP_PETALBURG_CITY_GYM" || wp.DestY >= wp.Y {
			if wp.Gate != nil {
				t.Fatalf("Petalburg Gym exit/backtrack warp %+v must NOT be gated", wp)
			}
			continue
		}
		if wp.Y == 105 {
			if wp.Gate != nil {
				t.Fatalf("Petalburg Gym entrance forward warp %+v must NOT be gated", wp)
			}
			continue
		}
		if wp.Gate == nil || len(wp.Gate.RequireFlags) == 0 {
			t.Fatalf("Petalburg Gym trainer-room forward warp %+v expected non-nil Gate", wp)
		}
		fwdGated++
	}
	if fwdGated != 10 {
		t.Fatalf("expected 10 gated forward warps across the 7 trainer rooms of Petalburg Gym, got %d", fwdGated)
	}
}
