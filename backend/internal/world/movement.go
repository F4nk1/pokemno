package world

import (
	"strings"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// DayPhase returns "day", "dusk", or "night" based on local wall clock hour.
func DayPhase(now time.Time) string {
	h := now.Hour()
	switch {
	case h >= 6 && h < 18:
		return "day"
	case h >= 18 && h < 20:
		return "dusk"
	default:
		return "night"
	}
}

// CanUsePCAt reports whether the player is near a PC tile or inside a safe Center/House interior.
func CanUsePCAt(cat *gamedata.Catalog, mapID string, x, y int) bool {
	if cat.IsNearPC(mapID, x, y) {
		return true
	}
	return strings.Contains(mapID, "POKEMON_CENTER") || strings.Contains(mapID, "HOUSE_")
}

// StepInput captures the pure domain inputs for resolving a single overworld step.
type StepInput struct {
	MapID          string
	X              int
	Y              int
	DX             int
	DY             int
	Facing         string
	Surfing        bool
	Biking         bool
	BadgeCount     int
	CollectedFlags map[string]bool
}

// StepResult captures the outcome of an overworld movement step without touching transport or DB.
type StepResult struct {
	Accepted       bool
	MapID          string
	X              int
	Y              int
	Facing         string
	Surfing        bool
	Biking         bool
	MapChanged     bool
	Warped         bool
	Jumped         bool
	RequiredBadges int
}

// ResolveStep evaluates directional blocks, one-way ledges, warps (with badge gates & landing offsets),
// elevation transitions, surf mount/dismount, and seamless edge map connections.
func ResolveStep(cat *gamedata.Catalog, in StepInput) StepResult {
	res := StepResult{
		MapID:   in.MapID,
		X:       in.X,
		Y:       in.Y,
		Facing:  in.Facing,
		Surfing: in.Surfing,
		Biking:  in.Biking,
	}

	wm := cat.World.Maps[in.MapID]
	nx, ny := in.X+in.DX, in.Y+in.DY

	curBeh := cat.BehaviorAt(in.MapID, in.X, in.Y)
	dirBlocked := (in.Facing == "east" || in.Facing == "right") && curBeh == gamedata.MBImpassableEast ||
		in.Facing == "left" && curBeh == gamedata.MBImpassableWest ||
		in.Facing == "up" && curBeh == gamedata.MBImpassableNorth ||
		in.Facing == "down" && curBeh == gamedata.MBImpassableSouth

	if dirBlocked {
		return res
	}

	if nx >= 0 && ny >= 0 && nx < wm.Width && ny < wm.Height {
		nextBeh := cat.BehaviorAt(in.MapID, nx, ny)
		isMatchingLedge := (in.Facing == "down" && nextBeh == gamedata.MBJumpSouth) ||
			(in.Facing == "up" && nextBeh == gamedata.MBJumpNorth) ||
			(in.Facing == "right" && nextBeh == gamedata.MBJumpEast) ||
			(in.Facing == "left" && nextBeh == gamedata.MBJumpWest)

		if isMatchingLedge {
			lx, ly := nx+in.DX, ny+in.DY
			if cat.IsWalkableWithFlags(in.MapID, lx, ly, in.CollectedFlags) {
				res.X, res.Y = lx, ly
				res.Accepted = true
				res.Jumped = true
			}
			return res
		}

		if warp := cat.WarpAt(in.MapID, nx, ny); warp != nil {
			if reqB := cat.RequiredBadgesForMap(warp.DestMap); reqB > 0 && in.BadgeCount < reqB {
				res.RequiredBadges = reqB
				return res
			}
			dest, ok := cat.World.Maps[warp.DestMap]
			if !ok {
				return res
			}
			destMD := cat.Maps[warp.DestMap]
			srcMD := cat.Maps[in.MapID]
			tx, ty, newFacing := resolveWarpLanding(cat, dest, srcMD.IsInterior, destMD.IsInterior, warp.DestX, warp.DestY, in.DY, in.Facing, in.CollectedFlags)
			res.MapID = dest.MapID
			res.X, res.Y = tx, ty
			res.Facing = newFacing
			if destMD.IsInterior {
				res.Biking = false
				res.Surfing = false
			}
			res.Accepted = true
			res.MapChanged = true
			res.Warped = true
			return res
		}

		curElev := cat.ElevationAt(in.MapID, in.X, in.Y)
		nextElev := cat.ElevationAt(in.MapID, nx, ny)
		if gamedata.CanTransitionElevation(curElev, nextElev) && cat.IsWalkableOrSurfWithFlags(in.MapID, nx, ny, in.Surfing, in.CollectedFlags) {
			if in.Surfing && !cat.IsSurfWater(in.MapID, nx, ny) {
				res.Surfing = false
			}
			res.X, res.Y = nx, ny
			res.Accepted = true
		}
		return res
	}

	// Seamless edge map connections
	for _, conn := range wm.Connections {
		if conn.Direction != in.Facing {
			continue
		}
		dest, ok := cat.World.Maps[conn.Map]
		if !ok {
			continue
		}
		tx, ty := in.X, in.Y
		switch in.Facing {
		case "up":
			tx, ty = in.X-conn.Offset, dest.Height-1
		case "down":
			tx, ty = in.X-conn.Offset, 0
		case "left":
			tx, ty = dest.Width-1, in.Y-conn.Offset
		case "right":
			tx, ty = 0, in.Y-conn.Offset
		}
		if tx >= 0 && ty >= 0 && tx < dest.Width && ty < dest.Height {
			if !cat.IsWalkableOrSurfWithFlags(dest.MapID, tx, ty, in.Surfing, in.CollectedFlags) {
				continue
			}
			if in.Surfing && !cat.IsSurfWater(dest.MapID, tx, ty) {
				res.Surfing = false
			}
			res.MapID = dest.MapID
			res.X, res.Y = tx, ty
			res.Accepted = true
			res.MapChanged = true
			break
		}
	}
	return res
}

func resolveWarpLanding(
	cat *gamedata.Catalog,
	dest gamedata.WorldMap,
	srcInterior, destInterior bool,
	tx, ty, dy int,
	facing string,
	flags map[string]bool,
) (int, int, string) {
	if !destInterior && srcInterior {
		if ty+1 < dest.Height && cat.IsWalkableWithFlags(dest.MapID, tx, ty+1, flags) {
			ty++
		}
		return tx, ty, "down"
	}
	if destInterior && !srcInterior {
		if ty-1 >= 0 && cat.IsWalkableWithFlags(dest.MapID, tx, ty-1, flags) {
			ty--
		}
		return tx, ty, "up"
	}
	if destInterior && srcInterior {
		if tx-1 >= 0 && cat.WarpAt(dest.MapID, tx-1, ty) == nil && cat.IsWalkableWithFlags(dest.MapID, tx-1, ty, flags) {
			return tx - 1, ty, "left"
		}
		if tx+1 < dest.Width && cat.WarpAt(dest.MapID, tx+1, ty) == nil && cat.IsWalkableWithFlags(dest.MapID, tx+1, ty, flags) {
			return tx + 1, ty, "right"
		}
		if ty+1 < dest.Height && cat.WarpAt(dest.MapID, tx, ty+1) == nil && cat.IsWalkableWithFlags(dest.MapID, tx, ty+1, flags) {
			return tx, ty + 1, "down"
		}
		return tx, ty, facing
	}
	if ty+dy >= 0 && ty+dy < dest.Height && cat.WarpAt(dest.MapID, tx, ty+dy) == nil && cat.IsWalkableWithFlags(dest.MapID, tx, ty+dy, flags) {
		ty += dy
	}
	return tx, ty, facing
}

// FindSpottingTrainer returns an undefeated trainer on mapID whose live facing ray hits (x, y) within SightRange.
func FindSpottingTrainer(cat *gamedata.Catalog, mapID string, x, y int, flags map[string]bool) *gamedata.MapNPC {
	return FindSpottingTrainerAt(cat, mapID, x, y, flags, time.Now().UnixMilli())
}

func FindSpottingTrainerAt(cat *gamedata.Catalog, mapID string, x, y int, flags map[string]bool, nowMs int64) *gamedata.MapNPC {
	md, ok := cat.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.Action != "trainer" || n.TrainerID == "" || n.SightRange <= 0 {
			continue
		}
		if flags["trainer:"+n.TrainerID] {
			continue
		}
		pose := gamedata.NpcPoseAt(n, nowMs)
		dx, dy := 0, 0
		switch pose.Facing {
		case "up":
			dy = -1
		case "down":
			dy = 1
		case "left":
			dx = -1
		case "right":
			dx = 1
		}
		for step := 1; step <= n.SightRange; step++ {
			rx, ry := pose.X+dx*step, pose.Y+dy*step
			if rx == x && ry == y {
				return n
			}
			if !cat.IsWalkableWithFlags(mapID, rx, ry, flags) {
				break
			}
		}
	}
	return nil
}
