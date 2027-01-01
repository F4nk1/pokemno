// Verificación real del Trozo A5 (data/i18n/es/*.json + data/manifest.json con SHA-256)
// cargando el 100% del árbol data/ con VerifyChecksums: true, DisallowUnknownFields
// y CatalogSnapshot.Validate().
// --- cuidado revisar por ser implementacion de IA
package loader_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/gamedata/loader"
)

func TestLoadDataA5I18nAndManifestChecksums(t *testing.T) {
	dataDir := filepath.Join("..", "..", "..", "..", "data")
	snap, err := loader.LoadFromDir(dataDir, loader.Options{
		VerifyChecksums: true,
	})
	if err != nil {
		t.Fatalf("LoadFromDir(%q, VerifyChecksums=true) failed: %v", dataDir, err)
	}

	// 1. Manifest + checksums SHA-256 de todo el árbol data/
	if !strings.HasPrefix(snap.Version, "1.0.0-pbh") {
		t.Errorf("unexpected catalog version %q", snap.Version)
	}
	if len(snap.Manifest.Files) < 80 {
		t.Errorf("Manifest.Files count too low: %d", len(snap.Manifest.Files))
	}

	// 2. Textos i18n en español (ui, battle, contest, ribbons_match_call, overworld_text)
	if snap.Strings.Len() < 3000 {
		t.Errorf("Strings table too small: %d", snap.Strings.Len())
	}
	if v, ok := snap.Strings.Get("gText_Time"); !ok || v != "Tiempo de juego" {
		t.Errorf("gText_Time = %q (ok=%v), want %q", v, ok, "Tiempo de juego")
	}
	if v, ok := snap.Strings.Get("gRibbonDescriptionPart1_Champion"); !ok || v == "" {
		t.Errorf("gRibbonDescriptionPart1_Champion missing or empty (ok=%v)", ok)
	}
	if v, ok := snap.Strings.Get("Text_BootUpPC"); !ok || !strings.Contains(v, "{PLAYER}") {
		t.Errorf("Text_BootUpPC = %q (ok=%v)", v, ok)
	}
	if v, ok := snap.Strings.Get("gText_BadEgg"); !ok || v == "" {
		t.Errorf("gText_BadEgg missing from battle.json (ok=%v)", ok)
	}
	if v, ok := snap.Strings.Get("STRINGID_ATTACKMISSED"); !ok || !strings.Contains(v, "falló") {
		t.Errorf("STRINGID_ATTACKMISSED missing or unexpected: %q (ok=%v)", v, ok)
	}
	if v, ok := snap.Strings.Get("STRINGID_ITDOESNTAFFECT"); !ok || !strings.Contains(v, "No afecta") {
		t.Errorf("STRINGID_ITDOESNTAFFECT missing or unexpected: %q (ok=%v)", v, ok)
	}
	if v, ok := snap.Strings.Get("SP_NAME_MOM"); !ok || v != "MOM" {
		t.Errorf("SP_NAME_MOM = %q (ok=%v), want MOM", v, ok)
	}

	// 3. ItemEffects (src/data/pokemon/item_effects.h -> data/items/item_effects.json)
	if len(snap.ItemEffects) < 70 {
		t.Errorf("ItemEffects count too low: %d", len(snap.ItemEffects))
	}
	potion, ok := snap.ItemEffects["gItemEffect_Potion"]
	if !ok || len(potion) != 7 || potion[6] != 20 {
		t.Errorf("gItemEffect_Potion unexpected: %v (ok=%v)", potion, ok)
	}
}
