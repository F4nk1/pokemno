// Verificación real del Trozo A1 (types, natures, abilities, moves y move_effects)
// cargando el árbol data/ con DisallowUnknownFields y CatalogSnapshot.Validate().
// --- cuidado revisar por ser implementacion de IA
package loader_test

import (
	"path/filepath"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/loader"
)

func TestLoadDataA1Catalog(t *testing.T) {
	dataDir := filepath.Join("..", "..", "..", "..", "data")
	snap, err := loader.LoadFromDir(dataDir, loader.Options{})
	if err != nil {
		t.Fatalf("LoadFromDir(%q) failed: %v", dataDir, err)
	}

	// 1. Types (21 tipos: TypeNone..TypeStellar)
	if got, want := len(snap.Types), int(constants.NumberOfMonTypes); got != want {
		t.Errorf("Types count = %d, want %d", got, want)
	}
	if fire := snap.Types[constants.TypeFire]; fire.Name != "Fuego" || fire.ZMove != constants.MoveInfernoOverdrive {
		t.Errorf("TypeFire unexpected: %+v", fire)
	}
	if fairy := snap.Types[constants.TypeFairy]; fairy.Name != "Hada" {
		t.Errorf("TypeFairy unexpected: %+v", fairy)
	}

	// 2. Natures (25 naturalezas: NatureHardy..NatureQuirky)
	if got, want := len(snap.Natures), int(constants.NumNatures); got != want {
		t.Errorf("Natures count = %d, want %d", got, want)
	}
	if adamant := snap.Natures[constants.NatureAdamant]; adamant.Name != "Firme" ||
		adamant.StatUp != constants.StatAtk || adamant.StatDown != constants.StatSpAtk {
		t.Errorf("NatureAdamant unexpected: %+v", adamant)
	}

	// 3. Abilities (todas las habilidades hasta AbilitiesCount)
	if got, want := len(snap.Abilities), int(constants.AbilitiesCount); got != want {
		t.Errorf("Abilities count = %d, want %d", got, want)
	}
	if intim := snap.Abilities[constants.AbilityIntimidate]; intim.Name != "Intimidación" || intim.AIRating != 7 {
		t.Errorf("AbilityIntimidate unexpected: %+v", intim)
	}

	// 4. MoveEffects (todos los efectos de batalla hasta NumBattleMoveEffects)
	if got, want := len(snap.MoveEffects), int(constants.NumBattleMoveEffects); got != want {
		t.Errorf("MoveEffects count = %d, want %d", got, want)
	}
	if hit := snap.MoveEffects[constants.EffectHit]; hit.BattleScript != "BattleScript_EffectHit" || hit.BattleTVScore != 1 {
		t.Errorf("EffectHit unexpected: %+v", hit)
	}

	// 5. Moves (todos los movimientos hasta MovesCountAll)
	if got, want := len(snap.Moves), int(constants.MovesCountAll); got != want {
		t.Errorf("Moves count = %d, want %d", got, want)
	}
	if pound := snap.Moves[constants.MovePound]; pound.Name != "Destructor" || pound.Power != 40 || !pound.MakesContact {
		t.Errorf("MovePound unexpected: %+v", pound)
	}
	if firePunch := snap.Moves[constants.MoveFirePunch]; firePunch.Name != "Puño fuego" ||
		firePunch.Power != 75 || !firePunch.PunchingMove || len(firePunch.AdditionalEffects) != 1 ||
		firePunch.AdditionalEffects[0].MoveEffect != constants.MoveEffectBurn ||
		firePunch.AdditionalEffects[0].Chance != 10 {
		t.Errorf("MoveFirePunch unexpected: %+v", firePunch)
	}
	if scratch := snap.Moves[constants.MoveScratch]; len(scratch.ContestComboMoves) == 0 {
		t.Errorf("MoveScratch expected non-empty ContestComboMoves: %+v", scratch)
	}
	if protect := snap.Moves[constants.MoveProtect]; protect.Argument.ProtectMethod == 0 {
		t.Errorf("MoveProtect expected ProtectMethod > 0: %+v", protect)
	}
}
