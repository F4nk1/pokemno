package randomizer

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

type RandomizedTrainerMon struct {
	Species    *gamedata.Species
	Level      int
	HeldItemID string
	AbilityID  string
	Nature     string
	IsShiny    bool
	IVs        *gamedata.BaseStats
	EVs        *gamedata.BaseStats
	Moves      []string
}

// BuildTrainerParty returns either the authentic vendor trainer party (with custom moves,
// held items, abilities, natures, IVs/EVs) or a deterministic randomized party scaled by zone tier.
func BuildTrainerParty(
	cat *gamedata.Catalog,
	roomSeed string,
	wm gamedata.WorldMap,
	tr gamedata.TrainerDef,
	rules model.RoomRules,
) []RandomizedTrainerMon {
	out := make([]RandomizedTrainerMon, 0, len(tr.Party))
	if !rules.RandomizeTrainers {
		for _, mem := range tr.Party {
			if sp := cat.SpeciesByID[mem.SpeciesID]; sp != nil {
				out = append(out, RandomizedTrainerMon{
					Species:    sp,
					Level:      mem.Level,
					HeldItemID: mem.HeldItemID,
					AbilityID:  mem.AbilityID,
					Nature:     mem.Nature,
					IsShiny:    mem.IsShiny,
					IVs:        mem.IVs,
					EVs:        mem.EVs,
					Moves:      mem.Moves,
				})
			}
		}
		return out
	}

	minBST, maxBST, maxStage := ZoneTierBounds(wm.Tier)
	if tr.IsGymLeader {
		minBST += 30
		maxBST += 45
	}

	pool := make([]*gamedata.Species, 0, 128)
	for i := range cat.SpeciesList {
		sp := &cat.SpeciesList[i]
		if sp.Generation > rules.MaxGeneration || sp.IsLegendaryOrSpecial {
			continue
		}
		if rules.ScaleByZoneBST && (sp.BST < minBST || sp.BST > maxBST || sp.Stage > maxStage) {
			continue
		}
		pool = append(pool, sp)
	}
	if len(pool) == 0 {
		for i := range cat.SpeciesList {
			sp := &cat.SpeciesList[i]
			if sp.Generation <= rules.MaxGeneration && !sp.IsLegendaryOrSpecial {
				pool = append(pool, sp)
			}
		}
	}

	for idx, mem := range tr.Party {
		rng := NewSeededRNG(roomSeed, "trainer", tr.TrainerID, fmt.Sprintf("%d", idx))
		sp := pool[rng.Intn(len(pool))]
		out = append(out, RandomizedTrainerMon{
			Species:    sp,
			Level:      mem.Level,
			HeldItemID: mem.HeldItemID,
			IVs:        mem.IVs,
			EVs:        mem.EVs,
		})
	}
	return out
}
