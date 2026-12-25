package gamedata

import (
	"strings"
	"time"
)

// EncounterZone maps a concrete mapID (e.g. MAP_GRANITE_CAVE_B1F, MAP_VICTORY_ROAD_B2F)
// to its shared Randomlocke encounter zone so multi-floor caves count as a single route.
func (c *Catalog) EncounterZone(mapID string) string {
	prefixes := []string{
		"MAP_GRANITE_CAVE",
		"MAP_VICTORY_ROAD",
		"MAP_METEOR_FALLS",
		"MAP_MT_PYRE",
		"MAP_SHOAL_CAVE",
		"MAP_CAVE_OF_ORIGIN",
		"MAP_SKY_PILLAR",
		"MAP_SEAFLOOR_CAVERN",
		"MAP_ABANDONED_SHIP",
		"MAP_NEW_MAUVILLE",
		"MAP_SAFARI_ZONE",
		"MAP_SCORCHED_SLAB",
		"MAP_MAGMA_HIDEOUT",
		"MAP_AQUA_HIDEOUT",
		"MAP_MIRAGE_TOWER",
	}
	for _, p := range prefixes {
		if mapID == p || strings.HasPrefix(mapID, p+"_") {
			return p
		}
	}
	for _, suf := range []string{"_B4F", "_B3F", "_B2F", "_B1F", "_1F", "_2F", "_3F", "_4F", "_5F", "_6F", "_UNDERWATER"} {
		if strings.HasSuffix(mapID, suf) {
			return strings.TrimSuffix(mapID, suf)
		}
	}
	return mapID
}

// Metatile behaviors from vendor/Pokeemerald-Base-Hispana/include/constants/metatile_behaviors.h
const (
	MBTallGrass          = 2
	MBLongGrass          = 3
	MBDeepSand           = 6
	MBLongGrassSouthEdge = 9
	MBPuddle             = 22
	MBSand               = 33
	MBAshGrass           = 36
	MBThinIce            = 38
	MBHotSprings         = 40
	MBCrackedIce         = 71
	MBImpassableEast     = 48
	MBImpassableWest  = 49
	MBImpassableNorth = 50
	MBImpassableSouth = 51
	MBJumpEast        = 56
	MBJumpWest        = 57
	MBJumpNorth       = 58
	MBJumpSouth       = 59
	MBNonAnimatedDoor = 96
	MBLadder          = 97
	MBEastArrowWarp   = 98
	MBWestArrowWarp   = 99
	MBNorthArrowWarp  = 100
	MBSouthArrowWarp  = 101
	MBAnimatedDoor    = 105
	MBPC              = 131
	MBPlayerRoomPCOn  = 196
	MBPondWater       = 16
	MBInteriorDeep    = 17
	MBDeepWater       = 18
	MBWaterfall       = 19
	MBSootopolisWater = 20
	MBOceanWater      = 21
	MBShallowWater    = 23
	MBFastWater       = 44
	MBCyclingWater    = 45
)

func (c *Catalog) BehaviorAt(mapID string, x, y int) int {
	md, ok := c.Maps[mapID]
	if !ok || x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return 0
	}
	idx := y*md.Width + x
	if idx < len(md.Behaviors) {
		return md.Behaviors[idx]
	}
	return 0
}

func (c *Catalog) ElevationAt(mapID string, x, y int) int {
	md, ok := c.Maps[mapID]
	if !ok || x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return 3
	}
	idx := y*md.Width + x
	if idx < len(md.Elevations) {
		return md.Elevations[idx]
	}
	return 3
}

// CanTransitionElevation implements GBA Emerald elevation rules:
// 0 (universal bridge/stair/ground transition) and 15 (multi-level bridge) connect freely;
// distinct non-zero/non-15 elevations (e.g. ground=3 vs cycling road overpass=4) cannot cross directly.
func CanTransitionElevation(fromElev, toElev int) bool {
	if fromElev == toElev || fromElev == 0 || toElev == 0 || fromElev == 15 || toElev == 15 {
		return true
	}
	return false
}

func (c *Catalog) IsSurfWater(mapID string, x, y int) bool {
	beh := c.BehaviorAt(mapID, x, y)
	switch beh {
	case MBPondWater, MBInteriorDeep, MBDeepWater, MBWaterfall, MBSootopolisWater, MBOceanWater, MBFastWater, MBCyclingWater:
		return true
	}
	elev := c.ElevationAt(mapID, x, y)
	return elev == 1 && beh != MBShallowWater
}

// IsDeepWater reports whether (x, y) on mapID is diveable deep ocean/crater water.
func (c *Catalog) IsDeepWater(mapID string, x, y int) bool {
	beh := c.BehaviorAt(mapID, x, y)
	return beh == MBDeepWater || beh == MBInteriorDeep || beh == MBSootopolisWater
}

// IsUnderwaterMap reports whether mapID is an underwater Hoenn map.
func (c *Catalog) IsUnderwaterMap(mapID string) bool {
	if md, ok := c.Maps[mapID]; ok && md.MapType == "MAP_TYPE_UNDERWATER" {
		return true
	}
	return strings.HasPrefix(mapID, "MAP_UNDERWATER_")
}

// FindNearestValidTile returns (targetX, targetY) clamped to map bounds if valid,
// or the nearest walkable/surfable tile within a 12-tile search radius.
func (c *Catalog) FindNearestValidTile(mapID string, targetX, targetY int, surfing bool, collectedFlags map[string]bool) (int, int, bool) {
	md, ok := c.Maps[mapID]
	if !ok || md.Width <= 0 || md.Height <= 0 {
		return 0, 0, false
	}
	tx := max(0, min(md.Width-1, targetX))
	ty := max(0, min(md.Height-1, targetY))
	if c.IsWalkableOrSurfWithFlags(mapID, tx, ty, surfing, collectedFlags) {
		return tx, ty, true
	}
	for r := 1; r <= 12; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx != -r && dx != r && dy != -r && dy != r {
					continue
				}
				nx, ny := tx+dx, ty+dy
				if nx < 0 || ny < 0 || nx >= md.Width || ny >= md.Height {
					continue
				}
				if c.IsWalkableOrSurfWithFlags(mapID, nx, ny, surfing, collectedFlags) {
					return nx, ny, true
				}
			}
		}
	}
	return tx, ty, false
}

func (c *Catalog) IsWalkable(mapID string, x, y int) bool {
	return c.IsWalkableWithFlags(mapID, x, y, nil)
}

func (c *Catalog) IsWalkableWithFlags(mapID string, x, y int, collectedFlags map[string]bool) bool {
	return c.IsWalkableOrSurfWithFlags(mapID, x, y, false, collectedFlags)
}

func (c *Catalog) IsWalkableOrSurfWithFlags(mapID string, x, y int, surfing bool, collectedFlags map[string]bool) bool {
	md, ok := c.Maps[mapID]
	if !ok {
		wm, okW := c.World.Maps[mapID]
		return okW && x >= 0 && y >= 0 && x < wm.Width && y < wm.Height
	}
	if x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return false
	}
	if c.WarpAt(mapID, x, y) != nil {
		return true
	}
	idx := y*md.Width + x
	if surfing {
		if !c.IsSurfWater(mapID, x, y) {
			if idx < len(md.Walkable) && md.Walkable[idx] == 0 {
				return false
			}
		}
	} else {
		if idx < len(md.Walkable) && md.Walkable[idx] == 0 {
			return false
		}
	}
	nowMs := time.Now().UnixMilli()
	for i := range md.NPCs {
		npc := &md.NPCs[i]
		if (npc.Action == "item_ball" || npc.Action == "obstacle") && npc.FlagKey != "" && collectedFlags != nil && collectedFlags[npc.FlagKey] {
			continue
		}
		if npc.StaticEncounter != nil && npc.StaticEncounter.DefeatedFlag != "" && collectedFlags != nil && collectedFlags[npc.StaticEncounter.DefeatedFlag] {
			continue
		}
		if npc.FlagKey != "" && collectedFlags != nil && collectedFlags[npc.FlagKey] {
			continue
		}
		pose := NpcPoseAt(npc, nowMs)
		if pose.X == x && pose.Y == y {
			return false
		}
	}
	return true
}

// IsWalkableForPlayer evaluates tile walkability taking per-player NPC visibility (ShowIf & DefeatedFlag) into account.
func (c *Catalog) IsWalkableForPlayer(mapID string, x, y int, surfing bool, flags map[string]int, badgeCount int, hasItem func(string) bool) bool {
	md, ok := c.Maps[mapID]
	if !ok {
		wm, okW := c.World.Maps[mapID]
		return okW && x >= 0 && y >= 0 && x < wm.Width && y < wm.Height
	}
	if x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return false
	}
	if c.WarpAt(mapID, x, y) != nil {
		return true
	}
	idx := y*md.Width + x
	if surfing {
		if !c.IsSurfWater(mapID, x, y) {
			if idx < len(md.Walkable) && md.Walkable[idx] == 0 {
				return false
			}
		}
	} else {
		if idx < len(md.Walkable) && md.Walkable[idx] == 0 {
			return false
		}
	}
	nowMs := time.Now().UnixMilli()
	for i := range md.NPCs {
		npc := &md.NPCs[i]
		visible := IsNPCVisible(npc, flags, badgeCount, hasItem)
		if !visible {
			// Invisible blockers like Route 120 Kecleon still block passage until defeated.
			if npc.StaticEncounter == nil || npc.StaticEncounter.MissingItemText == "" || flags[npc.StaticEncounter.DefeatedFlag] > 0 {
				continue
			}
		}
		pose := NpcPoseAt(npc, nowMs)
		if pose.X == x && pose.Y == y {
			return false
		}
	}
	return true
}

func (c *Catalog) HiddenItemAt(mapID string, x, y int, collectedFlags map[string]bool) *MapHiddenItem {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.HiddenItems {
		hi := &md.HiddenItems[i]
		if hi.X == x && hi.Y == y {
			if hi.FlagKey != "" && collectedFlags != nil && collectedFlags[hi.FlagKey] {
				continue
			}
			return hi
		}
	}
	return nil
}

func (c *Catalog) RequiredBadgesForMap(mapID string) int {
	if md, ok := c.Maps[mapID]; ok {
		return md.RequiredBadges
	}
	return 0
}

func (c *Catalog) IsTallGrass(mapID string, x, y int) bool {
	md, ok := c.Maps[mapID]
	if !ok || x < 0 || y < 0 || x >= md.Width || y >= md.Height {
		return false
	}
	idx := y*md.Width + x
	return idx < len(md.TallGrass) && md.TallGrass[idx] == 1
}

// GroundFXAt returns the authentic overworld ground visual effect for a tile.
func (c *Catalog) GroundFXAt(mapID string, x, y int, biking, surfing bool) string {
	if surfing {
		return "ripple"
	}
	beh := c.BehaviorAt(mapID, x, y)
	switch beh {
	case MBLongGrass, MBLongGrassSouthEdge:
		return "long_grass"
	case MBTallGrass:
		return "tall_grass"
	case MBAshGrass:
		return "ash"
	case MBDeepSand:
		if biking {
			return "bike_sand"
		}
		return "deep_sand"
	case MBSand:
		if biking {
			return "bike_sand"
		}
		return "sand"
	case MBPuddle, MBShallowWater:
		return "splash"
	case MBHotSprings:
		return "hot_springs"
	default:
		if c.IsTallGrass(mapID, x, y) {
			return "tall_grass"
		}
		return ""
	}
}

func (c *Catalog) WarpAt(mapID string, x, y int) *MapWarp {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.Warps {
		if md.Warps[i].X == x && md.Warps[i].Y == y {
			return &md.Warps[i]
		}
	}
	return nil
}

func (c *Catalog) NpcAt(mapID string, x, y int) *MapNPC {
	return c.NpcAtTime(mapID, x, y, time.Now().UnixMilli())
}

func (c *Catalog) NpcAtTime(mapID string, x, y int, nowMs int64) *MapNPC {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.NPCs {
		pose := NpcPoseAt(&md.NPCs[i], nowMs)
		if (pose.X == x && pose.Y == y) || (pose.Moving && pose.FromX == x && pose.FromY == y) {
			return &md.NPCs[i]
		}
	}
	return nil
}

func (c *Catalog) SignAt(mapID string, x, y int) *MapSign {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.Signs {
		if md.Signs[i].X == x && md.Signs[i].Y == y {
			return &md.Signs[i]
		}
	}
	return nil
}

func (c *Catalog) IsNearPC(mapID string, x, y int) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			b := c.BehaviorAt(mapID, x+dx, y+dy)
			if b == MBPC || b == MBPlayerRoomPCOn {
				return true
			}
		}
	}
	return false
}

func (c *Catalog) NearbyShopNPC(mapID string, x, y int) *MapNPC {
	md, ok := c.Maps[mapID]
	if !ok {
		return nil
	}
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.Action != "shop" {
			continue
		}
		dx := n.X - x
		if dx < 0 {
			dx = -dx
		}
		dy := n.Y - y
		if dy < 0 {
			dy = -dy
		}
		if dx+dy <= 3 {
			return n
		}
	}
	return nil
}

func (c *Catalog) BattleEnv(mapID string) string {
	if md, ok := c.Maps[mapID]; ok && md.BattleEnv != "" {
		return md.BattleEnv
	}
	return "tall_grass"
}

func (c *Catalog) MusicID(mapID string) string {
	if md, ok := c.Maps[mapID]; ok && md.Music != "" {
		return md.Music
	}
	return "MUS_LITTLEROOT"
}
