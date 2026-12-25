package gamedata

import "testing"

func TestNpcPoseAtDeterministicPatrolAndRotation(t *testing.T) {
	patrolNpc := &MapNPC{
		ID:            "NPC_PATROL",
		X:             5,
		Y:             5,
		Facing:        "down",
		MovementType:  "MOVEMENT_TYPE_WALK_UP_AND_DOWN",
		PatrolPath:    [][2]int{{5, 5}, {5, 4}},
		PatrolStepMs:  267,
		PatrolPauseMs: 0,
		PatrolPhaseMs: 0,
	}

	// Mid-step from (5,5) -> (5,4): Moving=true, X/Y=destination (5,4), From=(5,5), Facing="up"
	p0 := NpcPoseAt(patrolNpc, 100)
	if !p0.Moving || p0.X != 5 || p0.Y != 4 || p0.FromX != 5 || p0.FromY != 5 || p0.Facing != "up" {
		t.Fatalf("unexpected mid-step pose at t=100: %+v", p0)
	}

	// Next slot from (5,4) -> (5,5): Moving=true, X/Y=(5,5), From=(5,4), Facing="down"
	p1 := NpcPoseAt(patrolNpc, 350)
	if !p1.Moving || p1.X != 5 || p1.Y != 5 || p1.FromX != 5 || p1.FromY != 4 || p1.Facing != "down" {
		t.Fatalf("unexpected return-step pose at t=350: %+v", p1)
	}

	// Stationary clockwise rotation cycles through all 4 directions
	rotNpc := &MapNPC{
		ID:           "NPC_ROT",
		X:            3,
		Y:            3,
		Facing:       "down",
		MovementType: "MOVEMENT_TYPE_ROTATE_CLOCKWISE",
	}
	seen := map[string]bool{}
	for step := int64(0); step < 4; step++ {
		seen[NpcPoseAt(rotNpc, step*800).Facing] = true
	}
	if len(seen) != 4 {
		t.Fatalf("expected all 4 directions from ROTATE_CLOCKWISE, got %v", seen)
	}
}

func TestCatalogNpcAtTimeMatchesMidStepAndDestination(t *testing.T) {
	cat := &Catalog{
		Maps: map[string]MapCollisionData{
			"MAP_TEST": {
				MapID:  "MAP_TEST",
				Width:  10,
				Height: 10,
				NPCs: []MapNPC{
					{
						ID:            "NPC_1",
						X:             4,
						Y:             4,
						Facing:        "right",
						MovementType:  "MOVEMENT_TYPE_WALK_RIGHT_AND_LEFT",
						PatrolPath:    [][2]int{{4, 4}, {5, 4}},
						PatrolStepMs:  300,
						PatrolPauseMs: 700,
						PatrolPhaseMs: 0,
					},
				},
			},
		},
	}

	// Mid-step (t=150): both from (4,4) and to (5,4) resolve to NPC_1
	if cat.NpcAtTime("MAP_TEST", 4, 4, 150) == nil || cat.NpcAtTime("MAP_TEST", 5, 4, 150) == nil {
		t.Fatal("expected mid-step NpcAtTime to match both origin and destination tiles")
	}
	// Paused at destination (t=500): only (5,4) matches
	if cat.NpcAtTime("MAP_TEST", 5, 4, 500) == nil {
		t.Fatal("expected paused NpcAtTime to match destination (5,4)")
	}
	if cat.NpcAtTime("MAP_TEST", 4, 4, 500) != nil {
		t.Fatal("did not expect paused NpcAtTime to still match vacated tile (4,4)")
	}
}

func TestGroundFXAtDistinguishesRichHoennTerrains(t *testing.T) {
	cat := &Catalog{
		Maps: map[string]MapCollisionData{
			"MAP_FX": {
				MapID:     "MAP_FX",
				Width:     8,
				Height:    1,
				Behaviors: []int{MBTallGrass, MBLongGrass, MBAshGrass, MBDeepSand, MBSand, MBPuddle, MBHotSprings, 0},
			},
		},
	}
	want := []string{"tall_grass", "long_grass", "ash", "deep_sand", "sand", "splash", "hot_springs", ""}
	for x, exp := range want {
		if got := cat.GroundFXAt("MAP_FX", x, 0, false, false); got != exp {
			t.Fatalf("x=%d: expected groundFx %q, got %q", x, exp, got)
		}
	}
	if got := cat.GroundFXAt("MAP_FX", 3, 0, true, false); got != "bike_sand" {
		t.Fatalf("expected bike_sand on deep sand while biking, got %q", got)
	}
	if got := cat.GroundFXAt("MAP_FX", 0, 0, false, true); got != "ripple" {
		t.Fatalf("expected ripple while surfing, got %q", got)
	}
}
