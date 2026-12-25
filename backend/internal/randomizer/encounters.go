package randomizer

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

type WildRoll struct {
	Species *gamedata.Species
	Level   int
	IsShiny bool
}

// ZoneTierBounds defines sensible BST and max evolutionary stage ranges per route tier.
func ZoneTierBounds(tier int) (minBST, maxBST, maxStage int) {
	switch {
	case tier <= 1:
		return 180, 360, 0
	case tier == 2:
		return 240, 420, 1
	case tier == 3:
		return 310, 490, 1
	case tier == 4:
		return 380, 560, 2
	default:
		return 450, 620, 2
	}
}

// RollWildEncounter uses canonical Hoenn wild_encounters.json when RandomizeWild is false,
// or scales randomized encounters by BST + evolutionary stage when RandomizeWild is true.
func RollWildEncounter(
	cat *gamedata.Catalog,
	roomSeed string,
	characterID string,
	wm gamedata.WorldMap,
	stepNonce uint64,
	ownedFamilyRoots map[int]bool,
	rules model.RoomRules,
	enforceDupes bool,
) *WildRoll {
	rng := NewSeededRNG(roomSeed, characterID, wm.MapID, fmt.Sprintf("%d", stepNonce))
	isShiny := rng.Intn(4096) == 0

	// Authentic Hoenn encounter table when RandomizeWild is disabled
	if !rules.RandomizeWild {
		if enc, ok := cat.WildEncounters[wm.MapID]; ok && len(enc.LandMons) > 0 {
			pickFromSlots := func(skipDupes bool) *WildRoll {
				totalW := 0
				candidates := make([]gamedata.WildSlot, 0, len(enc.LandMons))
				for _, sl := range enc.LandMons {
					sp := cat.SpeciesByID[sl.SpeciesID]
					if sp == nil || sp.Generation > rules.MaxGeneration {
						continue
					}
					if skipDupes && ownedFamilyRoots[sp.FamilyRootID] {
						continue
					}
					w := sl.Weight
					if w < 1 {
						w = 1
					}
					totalW += w
					candidates = append(candidates, sl)
				}
				if len(candidates) == 0 || totalW <= 0 {
					return nil
				}
				r := rng.Intn(totalW)
				acc := 0
				chosen := candidates[0]
				for _, sl := range candidates {
					w := sl.Weight
					if w < 1 {
						w = 1
					}
					acc += w
					if r < acc {
						chosen = sl
						break
					}
				}
				span := chosen.MaxLevel - chosen.MinLevel + 1
				if span < 1 {
					span = 1
				}
				lvl := chosen.MinLevel + rng.Intn(span)
				return &WildRoll{
					Species: cat.SpeciesByID[chosen.SpeciesID],
					Level:   lvl,
					IsShiny: isShiny,
				}
			}
			if roll := pickFromSlots(enforceDupes); roll != nil {
				return roll
			}
			if roll := pickFromSlots(false); roll != nil {
				return roll
			}
		}
	}

	minBST, maxBST, maxStage := ZoneTierBounds(wm.Tier)
	buildPool := func(skipDupes, strictBounds bool) []*gamedata.Species {
		out := make([]*gamedata.Species, 0, 128)
		for i := range cat.SpeciesList {
			sp := &cat.SpeciesList[i]
			if sp.Generation > rules.MaxGeneration || sp.IsLegendaryOrSpecial {
				continue
			}
			if strictBounds && rules.ScaleByZoneBST {
				if sp.BST < minBST || sp.BST > maxBST || sp.Stage > maxStage {
					continue
				}
			}
			if skipDupes && ownedFamilyRoots[sp.FamilyRootID] {
				continue
			}
			out = append(out, sp)
		}
		return out
	}

	pool := buildPool(enforceDupes, true)
	if len(pool) == 0 {
		pool = buildPool(false, true)
	}
	if len(pool) == 0 {
		pool = buildPool(false, false)
	}
	if len(pool) == 0 {
		return nil
	}

	sp := pool[rng.Intn(len(pool))]
	lvlSpan := wm.MaxLevel - wm.MinLevel + 1
	if lvlSpan < 1 {
		lvlSpan = 1
	}
	lvl := wm.MinLevel + rng.Intn(lvlSpan)

	return &WildRoll{
		Species: sp,
		Level:   lvl,
		IsShiny: isShiny,
	}
}

// RollGroundItem returns the canonical ground item when RandomizeItems is false,
// or a deterministic randomized item from the catalog pool when RandomizeItems is true.
func RollGroundItem(cat *gamedata.Catalog, roomSeed, mapID, flagKey, canonicalItemID string, rules model.RoomRules) string {
	if !rules.RandomizeItems || len(cat.RandomItemPool) == 0 {
		return canonicalItemID
	}
	rng := NewSeededRNG(roomSeed, "ground_item", mapID, flagKey)
	return cat.RandomItemPool[rng.Intn(len(cat.RandomItemPool))]
}

// RollSpecialEncounter rolls wild encounters for "water" (Surf), "fish" (Rods), or "rock_smash".
func RollSpecialEncounter(
	cat *gamedata.Catalog,
	roomSeed string,
	characterID string,
	wm gamedata.WorldMap,
	kind string,
	stepNonce uint64,
	ownedFamilyRoots map[int]bool,
	rules model.RoomRules,
	enforceDupes bool,
) *WildRoll {
	rng := NewSeededRNG(roomSeed, characterID, wm.MapID, kind, fmt.Sprintf("%d", stepNonce))
	isShiny := rng.Intn(4096) == 0

	if !rules.RandomizeWild {
		if enc, ok := cat.WildEncounters[wm.MapID]; ok {
			var slots []gamedata.WildSlot
			switch kind {
			case "water":
				slots = enc.WaterMons
			case "fish_old":
				if len(enc.FishingMons) > 0 {
					slots = enc.FishingMons[0:min(2, len(enc.FishingMons))]
				}
				if len(slots) == 0 {
					slots = enc.WaterMons
				}
			case "fish_good":
				if len(enc.FishingMons) > 2 {
					slots = enc.FishingMons[2:min(5, len(enc.FishingMons))]
				} else {
					slots = enc.FishingMons
				}
				if len(slots) == 0 {
					slots = enc.WaterMons
				}
			case "fish_super":
				if len(enc.FishingMons) > 5 {
					slots = enc.FishingMons[5:min(10, len(enc.FishingMons))]
				} else {
					slots = enc.FishingMons
				}
				if len(slots) == 0 {
					slots = enc.WaterMons
				}
			case "fish":
				slots = enc.FishingMons
				if len(slots) == 0 {
					slots = enc.WaterMons
				}
			case "rock_smash":
				slots = enc.RockSmashMons
			}
			if len(slots) > 0 {
				pick := func(skipDupes bool) *WildRoll {
					totalW := 0
					cands := make([]gamedata.WildSlot, 0, len(slots))
					for _, sl := range slots {
						sp := cat.SpeciesByID[sl.SpeciesID]
						if sp == nil || sp.Generation > rules.MaxGeneration {
							continue
						}
						if skipDupes && ownedFamilyRoots[sp.FamilyRootID] {
							continue
						}
						w := max(1, sl.Weight)
						totalW += w
						cands = append(cands, sl)
					}
					if len(cands) == 0 || totalW <= 0 {
						return nil
					}
					r := rng.Intn(totalW)
					acc := 0
					chosen := cands[0]
					for _, sl := range cands {
						acc += max(1, sl.Weight)
						if r < acc {
							chosen = sl
							break
						}
					}
					span := max(1, chosen.MaxLevel-chosen.MinLevel+1)
					return &WildRoll{
						Species: cat.SpeciesByID[chosen.SpeciesID],
						Level:   chosen.MinLevel + rng.Intn(span),
						IsShiny: isShiny,
					}
				}
				if roll := pick(enforceDupes); roll != nil {
					return roll
				}
				if roll := pick(false); roll != nil {
					return roll
				}
			}
		}
	}
	// Fallback / Randomized mode: use scaled wild encounter with sensible level range
	if wm.Tier <= 0 {
		wm.Tier = 2
	}
	if wm.MinLevel <= 0 {
		wm.MinLevel = 10
		wm.MaxLevel = 20
	}
	return RollWildEncounter(cat, roomSeed, characterID, wm, stepNonce+777, ownedFamilyRoots, rules, enforceDupes)
}
