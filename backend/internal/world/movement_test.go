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

func TestResolveStepSurfAcrossMapConnection(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}

	// Find a real Hoenn sea route border crossing where source & destination edge tiles are both surf water.
	var foundWater, foundDismount bool
	for _, wm := range cat.World.Maps {
		for _, conn := range wm.Connections {
			dest, ok := cat.World.Maps[conn.Map]
			if !ok {
				continue
			}
			var dx, dy int
			switch conn.Direction {
			case "up":
				dy = -1
			case "down":
				dy = 1
			case "left":
				dx = -1
			case "right":
				dx = 1
			default:
				continue
			}

			for coord := 0; coord < max(wm.Width, wm.Height); coord++ {
				var x, y, tx, ty int
				switch conn.Direction {
				case "up":
					x, y, tx, ty = coord, 0, coord-conn.Offset, dest.Height-1
				case "down":
					x, y, tx, ty = coord, wm.Height-1, coord-conn.Offset, 0
				case "left":
					x, y, tx, ty = 0, coord, dest.Width-1, coord-conn.Offset
				case "right":
					x, y, tx, ty = wm.Width-1, coord, 0, coord-conn.Offset
				}
				if x < 0 || y < 0 || x >= wm.Width || y >= wm.Height || tx < 0 || ty < 0 || tx >= dest.Width || ty >= dest.Height {
					continue
				}
				if !cat.IsSurfWater(wm.MapID, x, y) {
					continue
				}
				if !foundWater && cat.IsSurfWater(dest.MapID, tx, ty) {
					// Walking without Surf must be blocked.
					blocked := ResolveStep(cat, StepInput{
						MapID: wm.MapID, X: x, Y: y, DX: dx, DY: dy, Facing: conn.Direction, Surfing: false,
					})
					if blocked.Accepted {
						t.Fatalf("expected non-surfing crossing from %s(%d,%d) to %s(%d,%d) to be blocked", wm.MapID, x, y, dest.MapID, tx, ty)
					}
					// Surfing must seamlessly cross into the neighboring sea route and remain surfing.
					crossed := ResolveStep(cat, StepInput{
						MapID: wm.MapID, X: x, Y: y, DX: dx, DY: dy, Facing: conn.Direction, Surfing: true,
					})
					if !crossed.Accepted || !crossed.MapChanged || crossed.MapID != dest.MapID || crossed.X != tx || crossed.Y != ty || !crossed.Surfing {
						t.Fatalf("expected surfing edge crossing %s(%d,%d) -> %s(%d,%d) staying Surfing=true, got %+v",
							wm.MapID, x, y, dest.MapID, tx, ty, crossed)
					}
					foundWater = true
				}
				if !foundDismount && !cat.IsSurfWater(dest.MapID, tx, ty) && cat.IsWalkableWithFlags(dest.MapID, tx, ty, nil) {
					landed := ResolveStep(cat, StepInput{
						MapID: wm.MapID, X: x, Y: y, DX: dx, DY: dy, Facing: conn.Direction, Surfing: true,
					})
					if !landed.Accepted || !landed.MapChanged || landed.MapID != dest.MapID || landed.Surfing {
						t.Fatalf("expected surfing edge crossing onto land %s(%d,%d) -> %s(%d,%d) to dismount Surf, got %+v",
							wm.MapID, x, y, dest.MapID, tx, ty, landed)
					}
					foundDismount = true
				}
				if foundWater && foundDismount {
					break
				}
			}
			if foundWater && foundDismount {
				break
			}
		}
		if foundWater && foundDismount {
			break
		}
	}
	if !foundWater {
		t.Fatal("could not find any Hoenn sea-route edge connection in catalog to test Surf border crossing")
	}
}
