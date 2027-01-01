// Verificación real del Trozo A3 (items, berries, hold_effects, apricorn_trees,
// trainer_classes, trainers, battle_partners, pool_rules, wild_encounters,
// heal_locations, battle_environments, decorations) cargando el árbol data/ completo (A1+A2+A3)
// con DisallowUnknownFields y CatalogSnapshot.Validate().
// --- cuidado revisar por ser implementacion de IA
package loader_test

import (
	"path/filepath"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/loader"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

func TestLoadDataA3ItemsTrainersEncounters(t *testing.T) {
	dataDir := filepath.Join("..", "..", "..", "..", "data")
	snap, err := loader.LoadFromDir(dataDir, loader.Options{})
	if err != nil {
		t.Fatalf("LoadFromDir(%q) failed: %v", dataDir, err)
	}

	// 1. Items, Berries, HoldEffects, ApricornTrees
	if got, want := len(snap.Items), int(constants.ItemsCount); got != want {
		t.Errorf("Items count = %d, want %d", got, want)
	}
	if ball := snap.Items[constants.ItemPokeBall]; ball.Name == "" || ball.Pocket != constants.PocketPokeBalls || ball.Price != 200 {
		t.Errorf("ItemPokeBall unexpected: %+v", ball)
	}
	if len(snap.Berries) < 60 {
		t.Errorf("Berries count too low: %d", len(snap.Berries))
	}
	if cheri := snap.Berries[0]; cheri.Name != "Zreza" || cheri.Spicy != 10 {
		t.Errorf("Cheri Berry unexpected: %+v", cheri)
	}
	if got, want := len(snap.HoldEffects), int(constants.HoldEffectCount); got != want {
		t.Errorf("HoldEffects count = %d, want %d", got, want)
	}
	if got, want := len(snap.ApricornTrees), int(constants.ApricornTreeCount); got != want {
		t.Errorf("ApricornTrees count = %d, want %d", got, want)
	}

	// 2. TrainerClasses, Trainers, BattlePartners, PoolRules
	if got, want := len(snap.TrainerClasses), int(constants.TrainerClassCount); got != want {
		t.Errorf("TrainerClasses count = %d, want %d", got, want)
	}
	if hiker := snap.TrainerClasses[constants.TrainerClassHiker]; hiker.Name != "MONTAÑERO" || hiker.Money != 10 {
		t.Errorf("TrainerClassHiker unexpected: %+v", hiker)
	}
	normalTrainers := snap.Trainers[constants.DifficultyNormal]
	if len(normalTrainers) < 800 {
		t.Errorf("DifficultyNormal trainers count too low: %d", len(normalTrainers))
	}
	if sawyer, ok := normalTrainers[constants.TrainerSawyer1]; !ok || sawyer.TrainerName != "SAWYER" || len(sawyer.Party) == 0 {
		t.Errorf("TrainerSawyer1 unexpected: %+v (ok=%v)", sawyer, ok)
	}
	normalPartners := snap.BattlePartners[constants.DifficultyNormal]
	if steven, ok := normalPartners[constants.PartnerSteven]; !ok || steven.TrainerName != "STEVEN" || len(steven.Party) != 3 {
		t.Errorf("PartnerSteven unexpected: %+v (ok=%v)", steven, ok)
	}
	if len(snap.PoolRules) != 5 {
		t.Errorf("PoolRules count = %d, want 5", len(snap.PoolRules))
	}
	if basic := snap.PoolRules[model.PoolRulesetBasic]; basic.TagMaxMembers[model.PoolTagLead] != 1 {
		t.Errorf("PoolRulesetBasic unexpected: %+v", basic)
	}

	// 3. WildEncounters (385 headers con las 4 franjas horarias pobladas)
	if len(snap.WildEncounters) < 300 {
		t.Errorf("WildEncounters count too low: %d", len(snap.WildEncounters))
	}
	route101Found := false
	r101Group := uint8(constants.MapRoute101 >> 8)
	r101Num := uint8(constants.MapRoute101 & 0xFF)
	for _, hdr := range snap.WildEncounters {
		if hdr.MapGroup == r101Group && hdr.MapNum == r101Num {
			route101Found = true
			for tod := 0; tod < int(constants.TimesOfDayCount); tod++ {
				if hdr.EncounterTypes[tod].LandMonsInfo == nil || len(hdr.EncounterTypes[tod].LandMonsInfo.WildPokemon) == 0 {
					t.Errorf("Route 101 missing LandMonsInfo at TimeOfDay=%d", tod)
				}
			}
			break
		}
	}
	if !route101Found {
		t.Errorf("MapRoute101 not found in WildEncounters")
	}

	// 4. HealLocations
	if len(snap.HealLocations) < 20 {
		t.Errorf("HealLocations count too low: %d", len(snap.HealLocations))
	}

	// 5. BattleEnvironments
	if got, want := len(snap.BattleEnvironments), int(constants.BattleEnvironmentCount); got != want {
		t.Errorf("BattleEnvironments count = %d, want %d", got, want)
	}
	if grass := snap.BattleEnvironments[constants.BattleEnvironmentGrass]; grass.Name != "Grass" || grass.CamouflageType != constants.TypeGrass {
		t.Errorf("BattleEnvironmentGrass unexpected: %+v", grass)
	}

	// 6. Decorations
	if len(snap.Decorations) < 120 {
		t.Errorf("Decorations count too low: %d", len(snap.Decorations))
	}
	if desk := snap.Decorations[constants.DecorSmallDesk]; desk.Name != "MESA PEQUEÑA" || desk.Price != 3000 {
		t.Errorf("DecorSmallDesk unexpected: %+v", desk)
	}
}
