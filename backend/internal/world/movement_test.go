package world

import (
	"testing"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

func TestResolveStepAndDayPhase(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}

	if got := DayPhase(time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)); got != "day" {
		t.Fatalf("expected day, got %s", got)
	}
	if got := DayPhase(time.Date(2026, 1, 1, 19, 0, 0, 0, time.UTC)); got != "dusk" {
		t.Fatalf("expected dusk, got %s", got)
	}
	if got := DayPhase(time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC)); got != "night" {
		t.Fatalf("expected night, got %s", got)
	}

	// Normal walkable step in Littleroot Town
	res := ResolveStep(cat, StepInput{
		MapID: "MAP_LITTLEROOT_TOWN", X: 10, Y: 9, DX: 0, DY: 1, Facing: "down",
	})
	if !res.Accepted || res.X != 10 || res.Y != 10 {
		t.Fatalf("expected accepted step to (10,10), got %+v", res)
	}

	if !CanUsePCAt(cat, "MAP_OLDALE_TOWN_POKEMON_CENTER_1F", 5, 5) {
		t.Fatal("expected PC access inside Pokemon Center")
	}
	if CanUsePCAt(cat, "MAP_ROUTE101", 5, 5) {
		t.Fatal("expected PC access blocked on Route 101")
	}
}
