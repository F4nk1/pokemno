package randomizer

import (
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

type StarterOption struct {
	Slot      int
	SpeciesID int
	Level     int
}

// GeneratePlayerStarters returns canonical Hoenn starters (Treecko #252, Torchic #255, Mudkip #258)
// when RandomizeStarters is false, or a deterministic randomized trio of first-stage, non-legendary
// Pokémon with 3 distinct primary types when RandomizeStarters is true.
func GeneratePlayerStarters(cat *gamedata.Catalog, roomSeed, characterID string, rules model.RoomRules) []StarterOption {
	if !rules.RandomizeStarters {
		canonical := []int{252, 255, 258}
		out := make([]StarterOption, 0, 3)
		for idx, id := range canonical {
			if cat.SpeciesByID[id] != nil {
				out = append(out, StarterOption{Slot: idx, SpeciesID: id, Level: 5})
			}
		}
		if len(out) == 3 {
			return out
		}
	}

	seedParts := []string{roomSeed, "starters"}
	if rules.UniqueStarters {
		seedParts = append(seedParts, characterID)
	}
	rng := NewSeededRNG(seedParts...)

	pool := make([]*gamedata.Species, 0, len(cat.SpeciesList))
	for i := range cat.SpeciesList {
		sp := &cat.SpeciesList[i]
		if sp.Generation > rules.MaxGeneration {
			continue
		}
		if sp.Stage != 0 || sp.IsLegendaryOrSpecial || len(sp.Types) == 0 {
			continue
		}
		if sp.BST > 460 {
			continue
		}
		pool = append(pool, sp)
	}
	if len(pool) < 3 {
		return nil
	}

	rng.Shuffle(len(pool), func(i, j int) {
		pool[i], pool[j] = pool[j], pool[i]
	})

	usedTypes := make(map[string]bool, 3)
	usedFamilies := make(map[int]bool, 3)
	picked := make([]StarterOption, 0, 3)

	for _, sp := range pool {
		primaryType := sp.Types[0]
		if usedTypes[primaryType] || usedFamilies[sp.FamilyRootID] {
			continue
		}
		usedTypes[primaryType] = true
		usedFamilies[sp.FamilyRootID] = true
		picked = append(picked, StarterOption{
			Slot:      len(picked),
			SpeciesID: sp.SpeciesID,
			Level:     5,
		})
		if len(picked) == 3 {
			break
		}
	}
	return picked
}
