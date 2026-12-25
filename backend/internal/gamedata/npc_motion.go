package gamedata

import "strings"

// NpcLivePose represents an NPC's deterministic position and facing at a given Unix timestamp (ms).
// Mirrors client NpcMotion.kt so server collision/interaction/sight stay synced with rendered NPCs.
type NpcLivePose struct {
	X      int
	Y      int
	FromX  int
	FromY  int
	Facing string
	Moving bool
}

func npcMotionSeed(id string, x, y int) int64 {
	var h int64 = 2166136261
	for i := 0; i < len(id); i++ {
		h ^= int64(id[i])
		h = (h * 16777619) & 0x7FFFFFFF
	}
	h = (h + int64(x)*31 + int64(y)*17) & 0x7FFFFFFF
	return h
}

func stepDirection(fx, fy, tx, ty int, fallback string) string {
	switch {
	case tx > fx:
		return "right"
	case tx < fx:
		return "left"
	case ty > fy:
		return "down"
	case ty < fy:
		return "up"
	default:
		if fallback != "" {
			return fallback
		}
		return "down"
	}
}

func stationaryFacing(mov, baseFacing string, seed, nowMs int64) string {
	if baseFacing == "" {
		baseFacing = "down"
	}
	switch mov {
	case "MOVEMENT_TYPE_ROTATE_CLOCKWISE":
		dirs := [4]string{"down", "left", "up", "right"}
		return dirs[((nowMs/800)+seed)%4]
	case "MOVEMENT_TYPE_ROTATE_COUNTERCLOCKWISE":
		dirs := [4]string{"down", "right", "up", "left"}
		return dirs[((nowMs/800)+seed)%4]
	case "MOVEMENT_TYPE_LOOK_AROUND",
		"MOVEMENT_TYPE_WANDER_AROUND",
		"MOVEMENT_TYPE_WANDER_UP_AND_DOWN",
		"MOVEMENT_TYPE_WANDER_LEFT_AND_RIGHT":
		period := 2200 + (seed%19)*120
		dirs := [4]string{"down", "left", "up", "right"}
		if mov == "MOVEMENT_TYPE_WANDER_UP_AND_DOWN" {
			return [2]string{"up", "down"}[((nowMs+seed*137)/period)%2]
		}
		if mov == "MOVEMENT_TYPE_WANDER_LEFT_AND_RIGHT" {
			return [2]string{"left", "right"}[((nowMs+seed*137)/period)%2]
		}
		step := (nowMs + seed*137) / period
		return dirs[(step*3+seed)%4]
	case "MOVEMENT_TYPE_FACE_DOWN_AND_UP":
		period := 2200 + (seed%11)*140
		return [2]string{"down", "up"}[((nowMs+seed*97)/period)%2]
	case "MOVEMENT_TYPE_FACE_LEFT_AND_RIGHT":
		period := 2200 + (seed%11)*140
		return [2]string{"left", "right"}[((nowMs+seed*97)/period)%2]
	case "MOVEMENT_TYPE_FACE_UP_AND_LEFT":
		period := 2200 + (seed%11)*140
		return [2]string{"up", "left"}[((nowMs+seed*97)/period)%2]
	case "MOVEMENT_TYPE_FACE_UP_AND_RIGHT":
		period := 2200 + (seed%11)*140
		return [2]string{"up", "right"}[((nowMs+seed*97)/period)%2]
	case "MOVEMENT_TYPE_FACE_DOWN_AND_LEFT":
		period := 2200 + (seed%11)*140
		return [2]string{"down", "left"}[((nowMs+seed*97)/period)%2]
	case "MOVEMENT_TYPE_FACE_DOWN_AND_RIGHT":
		period := 2200 + (seed%11)*140
		return [2]string{"down", "right"}[((nowMs+seed*97)/period)%2]
	case "MOVEMENT_TYPE_FACE_UP_LEFT_AND_RIGHT":
		period := 2000 + (seed%11)*130
		return [3]string{"up", "left", "right"}[((nowMs+seed*97)/period)%3]
	case "MOVEMENT_TYPE_FACE_DOWN_LEFT_AND_RIGHT":
		period := 2000 + (seed%11)*130
		return [3]string{"down", "left", "right"}[((nowMs+seed*97)/period)%3]
	case "MOVEMENT_TYPE_FACE_DOWN_UP_AND_RIGHT":
		period := 2000 + (seed%11)*130
		return [3]string{"down", "up", "right"}[((nowMs+seed*97)/period)%3]
	default:
		return baseFacing
	}
}

// NpcPoseAt returns the deterministic logical tile and facing for npc at Unix epoch nowMs.
func NpcPoseAt(npc *MapNPC, nowMs int64) NpcLivePose {
	if npc == nil {
		return NpcLivePose{Facing: "down"}
	}
	if nowMs < 0 {
		nowMs = 0
	}
	if len(npc.PatrolPath) >= 2 {
		stepMs := int64(npc.PatrolStepMs)
		if stepMs <= 0 {
			stepMs = 267
		}
		pauseMs := int64(npc.PatrolPauseMs)
		if pauseMs < 0 {
			pauseMs = 0
		}
		slotMs := stepMs + pauseMs
		n := int64(len(npc.PatrolPath))
		cycleMs := n * slotMs
		t := ((nowMs + int64(npc.PatrolPhaseMs)) % cycleMs + cycleMs) % cycleMs
		idx := int(t / slotMs)
		inSlot := t % slotMs
		from := npc.PatrolPath[idx]
		to := npc.PatrolPath[(idx+1)%len(npc.PatrolPath)]
		dir := stepDirection(from[0], from[1], to[0], to[1], npc.Facing)
		if inSlot < stepMs {
			return NpcLivePose{
				X:      to[0],
				Y:      to[1],
				FromX:  from[0],
				FromY:  from[1],
				Facing: dir,
				Moving: true,
			}
		}
		facing := dir
		if strings.HasPrefix(npc.MovementType, "MOVEMENT_TYPE_WANDER_") && pauseMs >= 1200 && inSlot >= stepMs+pauseMs/2 {
			seed := npcMotionSeed(npc.ID, npc.X, npc.Y)
			facing = stationaryFacing(npc.MovementType, dir, seed+int64(idx), nowMs)
		}
		return NpcLivePose{
			X:      to[0],
			Y:      to[1],
			FromX:  to[0],
			FromY:  to[1],
			Facing: facing,
			Moving: false,
		}
	}

	seed := npcMotionSeed(npc.ID, npc.X, npc.Y)
	return NpcLivePose{
		X:      npc.X,
		Y:      npc.Y,
		FromX:  npc.X,
		FromY:  npc.Y,
		Facing: stationaryFacing(npc.MovementType, npc.Facing, seed, nowMs),
		Moving: false,
	}
}
