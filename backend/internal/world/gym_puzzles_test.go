package world

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

func loadTestCatalog(t *testing.T) *gamedata.Catalog {
	t.Helper()
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}

func TestEliteFourWarpGatesRequireTrainerVictory(t *testing.T) {
	cat := loadTestCatalog(t)
	cases := []struct {
		room      string
		destMap   string
		trainerID string
	}{
		{"MAP_EVER_GRANDE_CITY_SIDNEYS_ROOM", "MAP_EVER_GRANDE_CITY_HALL1", "TRAINER_SIDNEY"},
		{"MAP_EVER_GRANDE_CITY_PHOEBES_ROOM", "MAP_EVER_GRANDE_CITY_HALL2", "TRAINER_PHOEBE"},
		{"MAP_EVER_GRANDE_CITY_GLACIAS_ROOM", "MAP_EVER_GRANDE_CITY_HALL3", "TRAINER_GLACIA"},
		{"MAP_EVER_GRANDE_CITY_DRAKES_ROOM", "MAP_EVER_GRANDE_CITY_HALL4", "TRAINER_DRAKE"},
		{"MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM", "MAP_EVER_GRANDE_CITY_HALL_OF_FAME", "TRAINER_WALLACE"},
	}

	for _, tc := range cases {
		// Step north from (6, 3) onto warp at (6, 2) without beating the room's trainer -> blocked!
		blocked := ResolveStep(cat, StepInput{
			MapID:          tc.room,
			X:              6,
			Y:              3,
			DX:             0,
			DY:             -1,
			Facing:         "up",
			BadgeCount:     8,
			CollectedFlags: map[string]bool{},
		})
		if blocked.Accepted || blocked.LockedMessage == "" {
			t.Fatalf("%s: expected locked door without %s victory, got %+v", tc.room, tc.trainerID, blocked)
		}

		// With trainer victory flag -> warps cleanly into the next hall!
		opened := ResolveStep(cat, StepInput{
			MapID:          tc.room,
			X:              6,
			Y:              3,
			DX:             0,
			DY:             -1,
			Facing:         "up",
			BadgeCount:     8,
			CollectedFlags: map[string]bool{"trainer:" + tc.trainerID: true},
		})
		if !opened.Accepted || !opened.Warped || opened.MapID != tc.destMap {
			t.Fatalf("%s: expected warp to %s after defeating %s, got %+v", tc.room, tc.destMap, tc.trainerID, opened)
		}
	}
}

func TestPetalburgGymDoorsLockForwardAndAllowBacktrack(t *testing.T) {
	cat := loadTestCatalog(t)
	gym := "MAP_PETALBURG_CITY_GYM"

	// Entrance door (1, 105) has no trainer in the entrance room -> always open.
	enterRes := ResolveStep(cat, StepInput{
		MapID: gym, X: 1, Y: 106, DX: 0, DY: -1, Facing: "up", CollectedFlags: map[string]bool{},
	})
	if !enterRes.Accepted || !enterRes.Warped {
		t.Fatalf("expected entrance forward door (1,105) to stay open, got %+v", enterRes)
	}

	// In Mary's room (trainer TRAINER_MARY at y=94), forward door (1, 92) is locked before beating Mary.
	lockedFwd := ResolveStep(cat, StepInput{
		MapID: gym, X: 1, Y: 93, DX: 0, DY: -1, Facing: "up", CollectedFlags: map[string]bool{},
	})
	if lockedFwd.Accepted || lockedFwd.LockedMessage == "" {
		t.Fatalf("expected Mary's forward door (1,92) to be locked before defeating TRAINER_MARY, got %+v", lockedFwd)
	}

	// Backtrack door (1, 98) in Mary's room MUST always be open even before defeating TRAINER_MARY.
	backRes := ResolveStep(cat, StepInput{
		MapID: gym, X: 1, Y: 97, DX: 0, DY: 1, Facing: "down", CollectedFlags: map[string]bool{},
	})
	if !backRes.Accepted || !backRes.Warped || backRes.Y <= 98 {
		t.Fatalf("expected Mary's backtrack door (1,98) to allow returning to entrance, got %+v", backRes)
	}

	// After defeating TRAINER_MARY, forward door (1, 92) opens!
	unlockedFwd := ResolveStep(cat, StepInput{
		MapID: gym, X: 1, Y: 93, DX: 0, DY: -1, Facing: "up",
		CollectedFlags: map[string]bool{"trainer:TRAINER_MARY": true},
	})
	if !unlockedFwd.Accepted || !unlockedFwd.Warped || unlockedFwd.Y >= 92 {
		t.Fatalf("expected Mary's forward door (1,92) to unlock after defeating TRAINER_MARY, got %+v", unlockedFwd)
	}
}

func TestDewfordLightLevelProgression(t *testing.T) {
	if got := DewfordLightLevel(nil); got != 0 {
		t.Fatalf("expected light level 0 with nil flags, got %d", got)
	}

	flags := map[string]int{}
	for i, tid := range DewfordGymTrainers {
		flags["trainer:"+tid] = 1
		if got := DewfordLightLevel(flags); got != i+1 {
			t.Fatalf("after defeating %d Dewford trainers expected light level %d, got %d", i+1, i+1, got)
		}
	}

	// Defeating Brawly alone grants maximum visibility (7).
	brawlyOnly := map[string]int{"trainer:" + DewfordLeaderTrainerID: 1}
	if got := DewfordLightLevel(brawlyOnly); got != DewfordMaxLightLevel {
		t.Fatalf("expected max light level %d after defeating Brawly, got %d", DewfordMaxLightLevel, got)
	}
}

func TestMauvilleGymSwitchesToggleBarriersAndAllowPathToWattson(t *testing.T) {
	cat := loadTestCatalog(t)
	gymState := &GymSessionState{MapID: MapMauvilleGym}

	// Initially (mask=0, default state), green barrier at (4,7) blocks access to Wattson.
	blocked := ResolveStep(cat, StepInput{
		MapID: MapMauvilleGym, X: 4, Y: 8, DX: 0, DY: -1, Facing: "up", GymState: gymState,
	})
	if blocked.Accepted {
		t.Fatalf("expected green barrier (4,7) to block initially, got %+v", blocked)
	}

	// Step onto Switch 1 at (0, 15) from (1, 15): toggles bit 0 and emits electric click feedback.
	swRes := ResolveStep(cat, StepInput{
		MapID: MapMauvilleGym, X: 1, Y: 15, DX: -1, DY: 0, Facing: "left", GymState: gymState,
	})
	if !swRes.Accepted || gymState.MauvilleSwitchMask != 1 || swRes.GymDialog == "" {
		t.Fatalf("expected stepping on Switch 1 (0,15) to toggle mask=1 with dialog, got res=%+v mask=%d", swRes, gymState.MauvilleSwitchMask)
	}

	// Now green barrier (4,7) is OPEN and red barrier (4,11) is CLOSED!
	openedGreen := ResolveStep(cat, StepInput{
		MapID: MapMauvilleGym, X: 4, Y: 8, DX: 0, DY: -1, Facing: "up", GymState: gymState,
	})
	if !openedGreen.Accepted || openedGreen.X != 4 || openedGreen.Y != 7 {
		t.Fatalf("expected green barrier (4,7) to open after Switch 1, got %+v", openedGreen)
	}
	blockedRed := ResolveStep(cat, StepInput{
		MapID: MapMauvilleGym, X: 4, Y: 12, DX: 0, DY: -1, Facing: "up", GymState: gymState,
	})
	if blockedRed.Accepted {
		t.Fatalf("expected red barrier (4,11) to close in alt state, got %+v", blockedRed)
	}

	// Full state-space BFS verifying a valid step-by-step path exists from entrance (4,19) to Wattson's front tile (5,3)
	// AND back out through the exit warp (4,20)/(5,20) to MAP_MAUVILLE_CITY using ResolveStep rules.
	type node struct {
		x, y int
		alt  bool
	}
	bfs := func(start node, goalStep func(StepResult, node) bool) bool {
		queue := []node{start}
		seen := map[node]bool{start: true}
		dirs := [4]struct {
			dx, dy int
			face   string
		}{{1, 0, "right"}, {-1, 0, "left"}, {0, 1, "down"}, {0, -1, "up"}}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				var mask uint8
				if cur.alt {
					mask = 1
				}
				st := &GymSessionState{MapID: MapMauvilleGym, MauvilleSwitchMask: mask}
				res := ResolveStep(cat, StepInput{
					MapID: MapMauvilleGym, X: cur.x, Y: cur.y, DX: d.dx, DY: d.dy, Facing: d.face, GymState: st,
				})
				if !res.Accepted {
					continue
				}
				next := node{x: res.X, y: res.Y, alt: MauvilleBarriersAltState(st.MauvilleSwitchMask)}
				if goalStep(res, next) {
					return true
				}
				if res.MapChanged {
					continue
				}
				if !seen[next] {
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}
		return false
	}

	if !bfs(node{x: 4, y: 19, alt: false}, func(r StepResult, n node) bool { return !r.MapChanged && n.x == 5 && n.y == 3 }) {
		t.Fatal("expected solvable path in Mauville Gym from entrance (4,19) to Wattson (5,3)")
	}
	if !bfs(node{x: 5, y: 3, alt: true}, func(r StepResult, _ node) bool { return r.Warped && r.MapID == "MAP_MAUVILLE_CITY" }) {
		t.Fatal("expected solvable return path in Mauville Gym from Wattson (5,3) back out to MAP_MAUVILLE_CITY")
	}
}

func TestSootopolisIceFirstStepCracksSecondStepFallsToB1F(t *testing.T) {
	cat := loadTestCatalog(t)
	sections := SootopolisIceSections(cat)
	if len(sections) != 3 {
		t.Fatalf("expected 3 ice sections in Sootopolis Gym 1F, got %d", len(sections))
	}
	if len(sections[0]) != 7 || len(sections[1]) != 19 || len(sections[2]) != 38 {
		t.Fatalf("unexpected Sootopolis ice section sizes: %d, %d, %d (want 7, 19, 38)",
			len(sections[0]), len(sections[1]), len(sections[2]))
	}

	gymState := &GymSessionState{MapID: MapSootopolisGym1F}

	// Before completing Section 1, stairs at (8, 16) are blocked.
	stairBlocked := ResolveStep(cat, StepInput{
		MapID: MapSootopolisGym1F, X: 8, Y: 17, DX: 0, DY: -1, Facing: "up", GymState: gymState,
	})
	if stairBlocked.Accepted || stairBlocked.LockedMessage == "" {
		t.Fatalf("expected Section 1 stairs (8,16) to be locked before cracking all 7 tiles, got %+v", stairBlocked)
	}

	// Step onto first thin ice tile (8, 19) from (8, 20): 1st step cracks it and stays on 1F.
	step1 := ResolveStep(cat, StepInput{
		MapID: MapSootopolisGym1F, X: 8, Y: 20, DX: 0, DY: -1, Facing: "up", GymState: gymState,
	})
	if !step1.Accepted || step1.MapChanged || step1.MapID != MapSootopolisGym1F || gymState.SootopolisIceSteps[[2]int{8, 19}] != 1 {
		t.Fatalf("expected 1st step on thin ice (8,19) to crack tile on 1F, got res=%+v steps=%v", step1, gymState.SootopolisIceSteps)
	}

	// Step right onto (9, 19) then left back onto already-cracked (8, 19): 2nd step breaks ice and falls to B1F!
	_ = ResolveStep(cat, StepInput{
		MapID: MapSootopolisGym1F, X: 8, Y: 19, DX: -1, DY: 0, Facing: "left", GymState: gymState,
	})
	fall := ResolveStep(cat, StepInput{
		MapID: MapSootopolisGym1F, X: 7, Y: 19, DX: 1, DY: 0, Facing: "right", GymState: gymState,
	})
	if !fall.Accepted || !fall.Warped || !fall.MapChanged || fall.MapID != MapSootopolisGymB1 {
		t.Fatalf("expected 2nd step on cracked ice (8,19) to fall into %s, got %+v", MapSootopolisGymB1, fall)
	}
	if gymState.MapID != MapSootopolisGymB1 || len(gymState.SootopolisIceSteps) != 0 {
		t.Fatalf("expected GymSessionState reset after falling to B1F, got %+v", gymState)
	}

	// Now walk cleanly across all 7 tiles of Section 1 without stepping on any tile twice:
	// Section 1 layout: (7,19),(8,19), (7,18),(8,18),(9,18), (8,17),(9,17)
	// Valid Hamiltonian path from (8,20): (8,19)->(7,19)->(7,18)->(8,18)->(9,18)->(9,17)->(8,17) -> then up to (8,16)!
	gymState.Reset(MapSootopolisGym1F)
	path := []struct {
		dx, dy int
		face   string
	}{
		{0, -1, "up"},    // (8,19)
		{-1, 0, "left"},  // (7,19)
		{0, -1, "up"},    // (7,18)
		{1, 0, "right"},  // (8,18)
		{1, 0, "right"},  // (9,18)
		{0, -1, "up"},    // (9,17)
		{-1, 0, "left"},  // (8,17) -> 7th tile completes Section 1!
	}
	cx, cy := 8, 20
	var lastRes StepResult
	for i, mv := range path {
		lastRes = ResolveStep(cat, StepInput{
			MapID: MapSootopolisGym1F, X: cx, Y: cy, DX: mv.dx, DY: mv.dy, Facing: mv.face, GymState: gymState,
		})
		if !lastRes.Accepted || lastRes.MapChanged {
			t.Fatalf("step %d (%d,%d -> %+v) failed unexpectedly: %+v", i, cx, cy, mv, lastRes)
		}
		cx, cy = lastRes.X, lastRes.Y
	}
	if !gymState.SootopolisUnlockedStairs[1] || lastRes.GymDialog == "" {
		t.Fatalf("expected Section 1 stairs to unlock after stepping on all 7 tiles once, unlocked=%v dialog=%q",
			gymState.SootopolisUnlockedStairs, lastRes.GymDialog)
	}

	// Stairs at (8, 16) are now passable!
	stairOpen := ResolveStep(cat, StepInput{
		MapID: MapSootopolisGym1F, X: 8, Y: 17, DX: 0, DY: -1, Facing: "up", GymState: gymState,
	})
	if !stairOpen.Accepted || stairOpen.X != 8 || stairOpen.Y != 16 {
		t.Fatalf("expected Section 1 stairs (8,16) to be open after completing Section 1, got %+v", stairOpen)
	}
}

func TestGymVisualFlagsForMauvilleAndSootopolis(t *testing.T) {
	cat := loadTestCatalog(t)
	hasFlag := func(list []string, want string) bool {
		for _, v := range list {
			if v == want {
				return true
			}
		}
		return false
	}

	// 1. Mauville Gym: default barriers + switches -> switch toggle -> Wattson defeated clears all barriers.
	mauvilleState := &GymSessionState{MapID: MapMauvilleGym}
	initialMauville := GymVisualFlags(MapMauvilleGym, map[string]int{}, mauvilleState)
	if !hasFlag(initialMauville, "mauville_barrier:4,7") || !hasFlag(initialMauville, "mauville_barrier:5,7") {
		t.Fatalf("expected initial green barriers (4,7) and (5,7), got %v", initialMauville)
	}
	if hasFlag(initialMauville, "mauville_barrier:4,11") {
		t.Fatalf("did not expect inactive red barrier (4,11) initially, got %v", initialMauville)
	}
	if !hasFlag(initialMauville, "mauville_switch:0,15:0") || !hasFlag(initialMauville, "mauville_switch:4,12:0") {
		t.Fatalf("expected unpressed switch flags initially, got %v", initialMauville)
	}

	// Step on Switch 1 at (0, 15).
	_ = ResolveStep(cat, StepInput{
		MapID: MapMauvilleGym, X: 1, Y: 15, DX: -1, DY: 0, Facing: "left", GymState: mauvilleState,
	})
	toggledMauville := GymVisualFlags(MapMauvilleGym, map[string]int{}, mauvilleState)
	if hasFlag(toggledMauville, "mauville_barrier:4,7") {
		t.Fatalf("expected green barrier (4,7) cleared after pressing Switch 1, got %v", toggledMauville)
	}
	if !hasFlag(toggledMauville, "mauville_barrier:4,11") || !hasFlag(toggledMauville, "mauville_switch:0,15:1") {
		t.Fatalf("expected red barrier (4,11) and switch (0,15)=1 after Switch 1, got %v", toggledMauville)
	}

	// Once Wattson is defeated, no barrier flags are emitted and all 4 switches read :1.
	afterWattson := GymVisualFlags(MapMauvilleGym, map[string]int{"trainer:" + MauvilleLeaderTrainerID: 1}, mauvilleState)
	for _, f := range afterWattson {
		if len(f) >= len("mauville_barrier:") && f[:len("mauville_barrier:")] == "mauville_barrier:" {
			t.Fatalf("expected zero mauville_barrier flags after defeating Wattson, got %v", afterWattson)
		}
	}
	if !hasFlag(afterWattson, "mauville_switch:8,9:1") {
		t.Fatalf("expected all switches pressed after defeating Wattson, got %v", afterWattson)
	}

	// 2. Sootopolis Gym 1F: 1st step cracks tile -> 2nd step falls to B1F and clears -> completing Section 1 emits ice_stairs:0.
	sootState := &GymSessionState{MapID: MapSootopolisGym1F}
	_ = ResolveStep(cat, StepInput{
		MapID: MapSootopolisGym1F, X: 8, Y: 20, DX: 0, DY: -1, Facing: "up", GymState: sootState,
	})
	afterFirstCrack := GymVisualFlags(MapSootopolisGym1F, map[string]int{}, sootState)
	if !hasFlag(afterFirstCrack, "ice_cracked:8,19") || hasFlag(afterFirstCrack, "ice_stairs:0") {
		t.Fatalf("expected ice_cracked:8,19 and no unlocked stairs yet, got %v", afterFirstCrack)
	}

	// Step left to (7,19), then back right onto cracked (8,19) -> fall to B1F clears ice flags.
	_ = ResolveStep(cat, StepInput{MapID: MapSootopolisGym1F, X: 8, Y: 19, DX: -1, DY: 0, Facing: "left", GymState: sootState})
	_ = ResolveStep(cat, StepInput{MapID: MapSootopolisGym1F, X: 7, Y: 19, DX: 1, DY: 0, Facing: "right", GymState: sootState})
	afterFall := GymVisualFlags(MapSootopolisGym1F, map[string]int{}, sootState)
	if len(afterFall) != 0 {
		t.Fatalf("expected Sootopolis 1F ice visual flags cleared after falling to B1F, got %v", afterFall)
	}

	// Walk all 7 tiles of Section 1 cleanly -> emits ice_stairs:0!
	sootState.Reset(MapSootopolisGym1F)
	path := [][2]int{{0, -1}, {-1, 0}, {0, -1}, {1, 0}, {1, 0}, {0, -1}, {-1, 0}}
	faces := []string{"up", "left", "up", "right", "right", "up", "left"}
	cx, cy := 8, 20
	for i, d := range path {
		r := ResolveStep(cat, StepInput{
			MapID: MapSootopolisGym1F, X: cx, Y: cy, DX: d[0], DY: d[1], Facing: faces[i], GymState: sootState,
		})
		cx, cy = r.X, r.Y
	}
	afterSection1 := GymVisualFlags(MapSootopolisGym1F, map[string]int{}, sootState)
	if !hasFlag(afterSection1, "ice_stairs:0") || hasFlag(afterSection1, "ice_stairs:1") {
		t.Fatalf("expected ice_stairs:0 (and not ice_stairs:1) after completing Section 1, got %v", afterSection1)
	}
	if !hasFlag(afterSection1, "ice_cracked:8,17") || !hasFlag(afterSection1, "ice_cracked:8,19") {
		t.Fatalf("expected cracked ice flags for Section 1 tiles, got %v", afterSection1)
	}
}
