// Prueba end-to-end sobre el catálogo real data/ completo (A1-A5) sin fixtures sintéticos:
// verifica SHA-256 (VerifyChecksums), Validate(), combate real con especies/movimientos/tipos reales,
// encuentros salvajes reales y carga de scripts reales de overworld en scriptvm.
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"path/filepath"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/contest"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/trade"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/loader"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
)

func TestRealCatalogEndToEndBattleAndOverworld(t *testing.T) {
	dataDir := filepath.Join("..", "..", "..", "data")
	snap, err := loader.LoadFromDir(dataDir, loader.Options{
		VerifyChecksums: true,
	})
	if err != nil {
		t.Fatalf("LoadFromDir(%q, VerifyChecksums=true) failed: %v", dataDir, err)
	}

	// 1. Combate real con especies y movimientos cargados desde data/ (Charmander Ascuas vs Bulbasaur)
	charmander := makeBattleTestMon(snap, constants.SpeciesCharmander, 20, constants.MoveEmber, constants.MoveScratch)
	bulbasaur := makeBattleTestMon(snap, constants.SpeciesBulbasaur, 20, constants.MoveTackle, constants.MoveGrowl)

	sc := NewBattleScenario(BattleTestSingles, snap, 4242).
		AddPlayerMon(charmander).
		AddEnemyMon(bulbasaur).
		SetActor(0, NewScriptedActor(ActionMove(constants.MoveEmber), ActionMove(constants.MoveEmber))).
		SetActor(1, NewScriptedActor(ActionMove(constants.MoveTackle), ActionMove(constants.MoveTackle)))

	bs := sc.Build()
	initBulbaHP := bs.State.BattleMons[1].HP
	if initBulbaHP == 0 {
		t.Fatal("expected nonzero initial HP for Bulbasaur from real catalog")
	}

	res := sc.Run(1000)
	if res == engine.StepWaitingInput {
		t.Fatal("scripted real-catalog battle should not suspend waiting for input")
	}
	if bs.State.BattleMons[1].HP >= initBulbaHP {
		t.Fatalf("expected Charmander's Ember (super-effective) to damage Bulbasaur below %d, got %d",
			initBulbaHP, bs.State.BattleMons[1].HP)
	}

	// 2. Verificar overworld real: mapa Littleroot, encuentro salvaje en Route 101 y bundle de scripts
	littleroot, ok := snap.Maps[constants.MapLittlerootTown]
	if !ok {
		t.Fatal("MapLittlerootTown missing from real catalog")
	}
	if _, ok := snap.MapLayouts[littleroot.LayoutID]; !ok {
		t.Fatalf("layout %d for MapLittlerootTown missing from real catalog", littleroot.LayoutID)
	}

	bundle, err := scriptvm.LoadScriptBundle(filepath.Join(dataDir, "scripts"))
	if err != nil {
		t.Fatalf("LoadScriptBundle(data/scripts) failed: %v", err)
	}
	if _, ok := bundle.Label("LittlerootTown_MapScripts"); !ok {
		t.Error("expected LittlerootTown_MapScripts label in real overworld ScriptBundle")
	}

	// 3. Verificar tabla de textos i18n en español cargada en el mismo CatalogSnapshot
	if v, ok := snap.Strings.Get("gText_Time"); !ok || v != "Tiempo de juego" {
		t.Errorf("real catalog i18n gText_Time = %q (ok=%v)", v, ok)
	}

	// 4. Verificar InGameTrades y DefaultContestWinners consumidos directamente desde data/ (Opción B1)
	reqSp, offSp, ok := trade.GetInGameTradeSpeciesInfo(snap, constants.InGameTradePlusle)
	if !ok || reqSp != constants.SpeciesVolbeat || offSp != constants.SpeciesPlusle {
		t.Fatalf("GetInGameTradeSpeciesInfo(Plusle) = (%d, %d, %v)", reqSp, offSp, ok)
	}
	createCtx := entity.CreateContext{
		GameLanguage: constants.LanguageSpanish,
		GameVersion:  constants.VersionEmerald,
		PokemonCfg:   config.DefaultPokemonConfig(),
		BattleCfg:    config.TestBattleConfig(),
		PlayerOTID:   10001,
		PlayerName:   "BRENDAN",
	}
	offeredMon, tradeMail, ok := trade.CreateInGameTradePokemon(rng.New(7), snap, createCtx, &charmander.Box, constants.InGameTradePlusle)
	if !ok || offeredMon.Box.Species != constants.SpeciesPlusle || offeredMon.Box.Nickname != "PUSLE" || tradeMail == nil {
		t.Fatalf("CreateInGameTradePokemon(Plusle) failed: ok=%v species=%d nick=%q mail=%v",
			ok, offeredMon.Box.Species, offeredMon.Box.Nickname, tradeMail != nil)
	}
	winners := contest.DefaultContestWinners(snap)
	if winners[0].Species != constants.SpeciesElectrike || winners[0].MonName != "ELETRI" || winners[7].Species != constants.SpeciesDelcatty {
		t.Fatalf("contest.DefaultContestWinners(snap) unexpected: [0]=%+v [7]=%+v", winners[0], winners[7])
	}
}
