package world

import (
	"fmt"
	"math/bits"
	"sort"
	"strconv"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

const (
	MapDewfordGym      = "MAP_DEWFORD_TOWN_GYM"
	MapMauvilleGym     = "MAP_MAUVILLE_CITY_GYM"
	MapSootopolisGym1F = "MAP_SOOTOPOLIS_CITY_GYM_1F"
	MapSootopolisGymB1 = "MAP_SOOTOPOLIS_CITY_GYM_B1F"

	DewfordLeaderTrainerID  = "TRAINER_BRAWLY_1"
	MauvilleLeaderTrainerID = "TRAINER_WATTSON_1"
	SootopolisLeaderID      = "TRAINER_JUAN_1"
	DewfordMaxLightLevel    = 7
)

// DewfordGymTrainers lists the 6 non-leader trainers inside Dewford Town Gym.
var DewfordGymTrainers = []string{
	"TRAINER_TAKAO",
	"TRAINER_JOCELYN",
	"TRAINER_LAURA",
	"TRAINER_CRISTIAN",
	"TRAINER_LILITH",
	"TRAINER_BRENDEN",
}

// MauvilleSwitchCoords holds the 4 authentic PBH floor switch coordinates in MAP_MAUVILLE_CITY_GYM.
var MauvilleSwitchCoords = [4][2]int{
	{0, 15}, // Switch 1
	{4, 12}, // Switch 2
	{3, 9},  // Switch 3
	{8, 9},  // Switch 4
}

// Green barriers are active (impassable) in the default Mauville Gym state and open in alt state.
var mauvilleGreenBarriers = map[[2]int]bool{
	{4, 7}:  true,
	{5, 7}:  true,
	{6, 9}:  true,
	{6, 10}: true,
	{1, 11}: true,
	{2, 11}: true,
	{4, 14}: true,
	{5, 14}: true,
}

// Red barriers are open in the default Mauville Gym state and active (impassable) in alt state.
var mauvilleRedBarriers = map[[2]int]bool{
	{3, 12}: true,
	{3, 13}: true,
	{4, 11}: true,
	{5, 11}: true,
	{7, 11}: true,
	{8, 11}: true,
}

// GymSessionState stores ephemeral per-session gym puzzle state in memory (reset on map changes).
type GymSessionState struct {
	MapID                    string
	MauvilleSwitchMask       uint8
	SootopolisIceSteps       map[[2]int]int
	SootopolisUnlockedStairs map[int]bool
}

// Reset clears all ephemeral gym puzzle state and binds the state to newMapID.
func (g *GymSessionState) Reset(newMapID string) {
	if g == nil {
		return
	}
	g.MapID = newMapID
	g.MauvilleSwitchMask = 0
	g.SootopolisIceSteps = nil
	g.SootopolisUnlockedStairs = nil
}

// EnsureMap resets ephemeral state if the player entered a different map.
func (g *GymSessionState) EnsureMap(mapID string) {
	if g == nil {
		return
	}
	if g.MapID != mapID {
		g.Reset(mapID)
	}
}

// DewfordLightLevel returns the progressive visibility level (0..7) for MAP_DEWFORD_TOWN_GYM:
// 0..6 for defeated non-leader gym trainers, and 7 (full visibility) once Brawly is defeated.
func DewfordLightLevel(flags map[string]int) int {
	if len(flags) == 0 {
		return 0
	}
	if flags["trainer:"+DewfordLeaderTrainerID] > 0 {
		return DewfordMaxLightLevel
	}
	count := 0
	for _, tid := range DewfordGymTrainers {
		if flags["trainer:"+tid] > 0 {
			count++
		}
	}
	return count
}

// MauvilleSwitchIndex returns 0..3 if (x, y) is a Mauville Gym floor switch, or -1 otherwise.
func MauvilleSwitchIndex(x, y int) int {
	for i, c := range MauvilleSwitchCoords {
		if c[0] == x && c[1] == y {
			return i
		}
	}
	return -1
}

// MauvilleBarriersAltState reports whether the electric barriers are currently toggled to the alt layout.
func MauvilleBarriersAltState(mask uint8) bool {
	return bits.OnesCount8(mask&0x0F)%2 == 1
}

// ToggleMauvilleSwitch flips the switch bit for idx (0..3) and returns the new mask.
func (g *GymSessionState) ToggleMauvilleSwitch(idx int) uint8 {
	if g == nil || idx < 0 || idx >= len(MauvilleSwitchCoords) {
		return 0
	}
	g.EnsureMap(MapMauvilleGym)
	g.MauvilleSwitchMask ^= uint8(1 << idx)
	return g.MauvilleSwitchMask
}

// MauvilleBarrierOverride returns whether (x, y) is governed by Mauville Gym electric barriers
// and whether it is currently walkable. Once Wattson is defeated, all barriers remain open.
func MauvilleBarrierOverride(x, y int, mask uint8, wattsonDefeated bool) (overridden bool, walkable bool) {
	pos := [2]int{x, y}
	alt := MauvilleBarriersAltState(mask)
	if mauvilleGreenBarriers[pos] {
		return true, wattsonDefeated || alt
	}
	if mauvilleRedBarriers[pos] {
		return true, wattsonDefeated || !alt
	}
	return false, false
}

// SootopolisStairSectionAt returns the 1-based ice section (1, 2, or 3) that unlocks the stair tile (x, y),
// or 0 if (x, y) is not one of the 3 ice-locked stairways on MAP_SOOTOPOLIS_CITY_GYM_1F.
func SootopolisStairSectionAt(x, y int) int {
	if x != 8 {
		return 0
	}
	switch y {
	case 15, 16:
		return 1
	case 10, 11:
		return 2
	case 4, 5:
		return 3
	default:
		return 0
	}
}

// SootopolisIsStairBlocked reports whether stepping onto a stair tile in MAP_SOOTOPOLIS_CITY_GYM_1F
// is blocked because its preceding ice section has not yet been completed in this session.
func SootopolisIsStairBlocked(x, y int, state *GymSessionState, juanDefeated bool) bool {
	sec := SootopolisStairSectionAt(x, y)
	if sec == 0 || juanDefeated {
		return false
	}
	if state != nil && state.MapID == MapSootopolisGym1F && state.SootopolisUnlockedStairs != nil && state.SootopolisUnlockedStairs[sec] {
		return false
	}
	return true
}

// SootopolisIceSections computes the connected components of MBThinIce (38) tiles on MAP_SOOTOPOLIS_CITY_GYM_1F,
// ordered south-to-north (section 1 = bottom 7 tiles, section 2 = middle 19 tiles, section 3 = top 38 tiles).
func SootopolisIceSections(cat *gamedata.Catalog) [][][2]int {
	md, ok := cat.Maps[MapSootopolisGym1F]
	if !ok {
		return nil
	}
	iceSet := make(map[[2]int]bool, 64)
	for y := 0; y < md.Height; y++ {
		for x := 0; x < md.Width; x++ {
			if cat.BehaviorAt(MapSootopolisGym1F, x, y) == gamedata.MBThinIce {
				iceSet[[2]int{x, y}] = true
			}
		}
	}
	visited := make(map[[2]int]bool, len(iceSet))
	type compInfo struct {
		maxY  int
		tiles [][2]int
	}
	var comps []compInfo
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for start := range iceSet {
		if visited[start] {
			continue
		}
		queue := [][2]int{start}
		visited[start] = true
		var tiles [][2]int
		maxY := start[1]
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			tiles = append(tiles, cur)
			if cur[1] > maxY {
				maxY = cur[1]
			}
			for _, d := range dirs {
				nb := [2]int{cur[0] + d[0], cur[1] + d[1]}
				if iceSet[nb] && !visited[nb] {
					visited[nb] = true
					queue = append(queue, nb)
				}
			}
		}
		sort.Slice(tiles, func(i, j int) bool {
			if tiles[i][1] != tiles[j][1] {
				return tiles[i][1] < tiles[j][1]
			}
			return tiles[i][0] < tiles[j][0]
		})
		comps = append(comps, compInfo{maxY: maxY, tiles: tiles})
	}
	sort.Slice(comps, func(i, j int) bool {
		return comps[i].maxY > comps[j].maxY
	})
	out := make([][][2]int, len(comps))
	for i, c := range comps {
		out[i] = c.tiles
	}
	return out
}

// StepSootopolisIce applies thin-ice step mechanics on MAP_SOOTOPOLIS_CITY_GYM_1F:
// - 1st step on (x, y): cracks the tile and checks if its section is now 100% cracked -> unlocks that section's stairs.
// - 2nd step on an already-cracked tile: breaks the ice, resets 1F ice state, and returns fall coordinates in B1F.
func StepSootopolisIce(cat *gamedata.Catalog, state *GymSessionState, x, y int, flags map[string]bool) (fell bool, unlockedSection int, destX int, destY int) {
	if state == nil {
		return false, 0, x, y
	}
	state.EnsureMap(MapSootopolisGym1F)
	if state.SootopolisIceSteps == nil {
		state.SootopolisIceSteps = make(map[[2]int]int)
	}
	if state.SootopolisUnlockedStairs == nil {
		state.SootopolisUnlockedStairs = make(map[int]bool)
	}
	pos := [2]int{x, y}
	if state.SootopolisIceSteps[pos] >= 1 {
		tx, ty, _ := cat.FindNearestValidTile(MapSootopolisGymB1, x, y, false, flags)
		state.Reset(MapSootopolisGymB1)
		return true, 0, tx, ty
	}
	state.SootopolisIceSteps[pos] = 1

	sections := SootopolisIceSections(cat)
	for idx, tiles := range sections {
		inSection := false
		complete := true
		for _, t := range tiles {
			if t == pos {
				inSection = true
			}
			if state.SootopolisIceSteps[t] < 1 {
				complete = false
			}
		}
		if inSection {
			secNum := idx + 1
			if complete && !state.SootopolisUnlockedStairs[secNum] {
				state.SootopolisUnlockedStairs[secNum] = true
				return false, secNum, x, y
			}
			break
		}
	}
	return false, 0, x, y
}

// GymVisualFlags returns ephemeral visual overlay flags for gym puzzles on mapID
// (sent over hiddenFlags without modifying the protobuf wire protocol).
func GymVisualFlags(mapID string, flags map[string]int, state *GymSessionState) []string {
	switch mapID {
	case MapDewfordGym:
		return []string{"dewford_light:" + strconv.Itoa(DewfordLightLevel(flags))}

	case MapMauvilleGym:
		wattsonDefeated := flags != nil && flags["trainer:"+MauvilleLeaderTrainerID] > 0
		var mask uint8
		if state != nil && state.MapID == MapMauvilleGym {
			mask = state.MauvilleSwitchMask
		}
		out := make([]string, 0, 12)
		if !wattsonDefeated {
			activeMap := mauvilleGreenBarriers
			if MauvilleBarriersAltState(mask) {
				activeMap = mauvilleRedBarriers
			}
			coords := make([][2]int, 0, len(activeMap))
			for pos := range activeMap {
				coords = append(coords, pos)
			}
			sort.Slice(coords, func(i, j int) bool {
				if coords[i][1] != coords[j][1] {
					return coords[i][1] < coords[j][1]
				}
				return coords[i][0] < coords[j][0]
			})
			for _, pos := range coords {
				out = append(out, fmt.Sprintf("mauville_barrier:%d,%d", pos[0], pos[1]))
			}
		}
		for i, c := range MauvilleSwitchCoords {
			pressed := 0
			if wattsonDefeated || (mask&(1<<i)) != 0 {
				pressed = 1
			}
			out = append(out, fmt.Sprintf("mauville_switch:%d,%d:%d", c[0], c[1], pressed))
		}
		return out

	case MapSootopolisGym1F:
		juanDefeated := flags != nil && flags["trainer:"+SootopolisLeaderID] > 0
		out := make([]string, 0, 16)
		if state != nil && state.MapID == MapSootopolisGym1F && len(state.SootopolisIceSteps) > 0 {
			coords := make([][2]int, 0, len(state.SootopolisIceSteps))
			for pos, steps := range state.SootopolisIceSteps {
				if steps >= 1 {
					coords = append(coords, pos)
				}
			}
			sort.Slice(coords, func(i, j int) bool {
				if coords[i][1] != coords[j][1] {
					return coords[i][1] < coords[j][1]
				}
				return coords[i][0] < coords[j][0]
			})
			for _, pos := range coords {
				out = append(out, fmt.Sprintf("ice_cracked:%d,%d", pos[0], pos[1]))
			}
		}
		for idx := 0; idx < 3; idx++ {
			if juanDefeated || (state != nil && state.MapID == MapSootopolisGym1F && state.SootopolisUnlockedStairs != nil && state.SootopolisUnlockedStairs[idx+1]) {
				out = append(out, fmt.Sprintf("ice_stairs:%d", idx))
			}
		}
		return out

	default:
		return nil
	}
}
