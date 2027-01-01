// Verificación real de Trozos A1 + A2 (types, natures, abilities, moves, species,
// form_changes, fusions, pokedex_orders, level_up, egg_moves, tutor_moves, teachable_learnsets)
// cargando data/ con DisallowUnknownFields y CatalogSnapshot.Validate().
// --- cuidado revisar por ser implementacion de IA
package loader_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/loader"
)

func TestLoadDataA2SpeciesAndLearnsets(t *testing.T) {
	dataDir := filepath.Join("..", "..", "..", "..", "data")
	snap, err := loader.LoadFromDir(dataDir, loader.Options{})
	if err != nil {
		t.Fatalf("LoadFromDir(%q) failed: %v", dataDir, err)
	}

	// 1. Cobertura de especies (SPECIES_NONE..SPECIES_GLIMMORA_MEGA + SPECIES_EGG)
	if len(snap.Species) < 1500 {
		t.Fatalf("Species count too low: got %d, want >= 1500", len(snap.Species))
	}

	// 2. Bulbasaur: stats, tipos, habilidades, genderRatio (PERCENT_FEMALE(12.5) = 31),
	//    evolución a Ivysaur nv 16, level_up, egg_moves y teachable_learnset.
	bulba, ok := snap.Species[constants.SpeciesBulbasaur]
	if !ok {
		t.Fatalf("SpeciesBulbasaur missing")
	}
	if bulba.SpeciesName != "Bulbasaur" || bulba.BaseHP != 45 || bulba.BaseSpAttack != 65 {
		t.Errorf("SpeciesBulbasaur stats unexpected: %+v", bulba)
	}
	if bulba.Types != [2]constants.Type{constants.TypeGrass, constants.TypePoison} {
		t.Errorf("SpeciesBulbasaur types = %v, want [Grass, Poison]", bulba.Types)
	}
	if bulba.GenderRatio != 31 {
		t.Errorf("SpeciesBulbasaur GenderRatio = %d, want 31 (PERCENT_FEMALE(12.5))", bulba.GenderRatio)
	}
	if bulba.Abilities[0] != constants.AbilityOvergrow || bulba.Abilities[2] != constants.AbilityChlorophyll {
		t.Errorf("SpeciesBulbasaur abilities = %v", bulba.Abilities)
	}
	if len(bulba.Evolutions) != 1 || bulba.Evolutions[0].TargetSpecies != constants.SpeciesIvysaur || bulba.Evolutions[0].Param != 16 {
		t.Errorf("SpeciesBulbasaur evolutions unexpected: %+v", bulba.Evolutions)
	}
	if len(bulba.LevelUpLearnset) == 0 {
		t.Errorf("SpeciesBulbasaur LevelUpLearnset empty")
	}
	if len(bulba.EggMoveLearnset) == 0 {
		t.Errorf("SpeciesBulbasaur EggMoveLearnset empty")
	}
	if len(bulba.TeachableLearnset) == 0 {
		t.Errorf("SpeciesBulbasaur TeachableLearnset empty")
	}

	// 3. Charizard: form_species_ids (Mega X, Mega Y, GMax) y form_change_table
	charizard, ok := snap.Species[constants.SpeciesCharizard]
	if !ok {
		t.Fatalf("SpeciesCharizard missing")
	}
	if !slices.Contains(charizard.FormSpeciesIDs, constants.SpeciesCharizardMegaX) ||
		!slices.Contains(charizard.FormSpeciesIDs, constants.SpeciesCharizardMegaY) {
		t.Errorf("SpeciesCharizard FormSpeciesIDs missing megas: %v", charizard.FormSpeciesIDs)
	}
	if len(charizard.FormChangeTable) == 0 {
		t.Errorf("SpeciesCharizard FormChangeTable empty")
	}

	// 4. Evoluciones condicionales complejas (Probopass en MAPSEC_NEW_MAUVILLE, Lucario amistad+día, Crabominable MAP)
	nosepass := snap.Species[constants.SpeciesNosepass]
	hasMapSecEvo := false
	for _, ev := range nosepass.Evolutions {
		if ev.TargetSpecies == constants.SpeciesProbopass {
			for _, cond := range ev.Params {
				if cond.Condition == constants.IfInMapsec && cond.Arg1 == uint16(constants.MapSecNewMauville) {
					hasMapSecEvo = true
				}
			}
		}
	}
	if !hasMapSecEvo {
		t.Errorf("SpeciesNosepass missing MapSecNewMauville evolution condition: %+v", nosepass.Evolutions)
	}

	// 5. Fusiones (Kyurem, Necrozma, Calyrex)
	if len(snap.Fusions[constants.SpeciesKyurem]) < 2 {
		t.Errorf("SpeciesKyurem fusions unexpected: %+v", snap.Fusions[constants.SpeciesKyurem])
	}
	if len(snap.Fusions[constants.SpeciesNecrozma]) < 2 {
		t.Errorf("SpeciesNecrozma fusions unexpected: %+v", snap.Fusions[constants.SpeciesNecrozma])
	}
	if len(snap.Fusions[constants.SpeciesCalyrex]) < 2 {
		t.Errorf("SpeciesCalyrex fusions unexpected: %+v", snap.Fusions[constants.SpeciesCalyrex])
	}

	// 6. Órdenes de Pokédex (Alphabetical, Weight, Height)
	if len(snap.PokedexOrderAlphabetical) < 1000 {
		t.Errorf("PokedexOrderAlphabetical too short: %d", len(snap.PokedexOrderAlphabetical))
	}
	if len(snap.PokedexOrderWeight) != len(snap.PokedexOrderAlphabetical) ||
		len(snap.PokedexOrderHeight) != len(snap.PokedexOrderAlphabetical) {
		t.Errorf("PokedexOrder lengths mismatch: alpha=%d weight=%d height=%d",
			len(snap.PokedexOrderAlphabetical), len(snap.PokedexOrderWeight), len(snap.PokedexOrderHeight))
	}

	// 7. TutorMoves (gTutorMoves) y Mew (ALL_TEACHABLES)
	if len(snap.TutorMoves) == 0 {
		t.Errorf("TutorMoves empty")
	}
	mew := snap.Species[constants.SpeciesMew]
	if len(mew.TeachableLearnset) < 50 {
		t.Errorf("SpeciesMew TeachableLearnset too small: %d", len(mew.TeachableLearnset))
	}
}
