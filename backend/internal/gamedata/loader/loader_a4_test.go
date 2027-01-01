// Verificación real del Trozo A4 (world, social, frontier, contest, follower_messages y
// data/scripts/overworld_scripts.json) cargando el árbol data/ completo (A1+A2+A3+A4)
// con DisallowUnknownFields, CatalogSnapshot.Validate() y scriptvm.LoadScriptBundle().
// --- cuidado revisar por ser implementacion de IA
package loader_test

import (
	"path/filepath"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/loader"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
)

func TestLoadDataA4WorldFrontierContestSocialAndScripts(t *testing.T) {
	dataDir := filepath.Join("..", "..", "..", "..", "data")
	snap, err := loader.LoadFromDir(dataDir, loader.Options{})
	if err != nil {
		t.Fatalf("LoadFromDir(%q) failed: %v", dataDir, err)
	}

	// 1. World (maps, layouts, tilesets, region_map, multichoice)
	if len(snap.Maps) < 500 {
		t.Errorf("Maps count too low: %d", len(snap.Maps))
	}
	if _, ok := snap.Maps[constants.MapLittlerootTown]; !ok {
		t.Errorf("MapLittlerootTown missing from snap.Maps")
	}
	if len(snap.MapLayouts) < 400 {
		t.Errorf("MapLayouts count too low: %d", len(snap.MapLayouts))
	}
	if len(snap.Tilesets) < 70 {
		t.Errorf("Tilesets count too low: %d", len(snap.Tilesets))
	}
	if len(snap.RegionMap.Sections) < 200 {
		t.Errorf("RegionMap.Sections count too low: %d", len(snap.RegionMap.Sections))
	}
	if len(snap.MultichoiceLists) < 140 {
		t.Errorf("MultichoiceLists count too low: %d", len(snap.MultichoiceLists))
	}

	// 2. Social (easy_chat, lilycove_lady, match_call)
	if len(snap.EasyChatGroups) < 20 {
		t.Errorf("EasyChatGroups count too low: %d", len(snap.EasyChatGroups))
	}
	if len(snap.MatchCallDirectory) < 20 {
		t.Errorf("MatchCallDirectory count too low: %d", len(snap.MatchCallDirectory))
	}
	if len(snap.LilycoveLady.Quizzes) == 0 || len(snap.LilycoveLady.Contest) == 0 || len(snap.LilycoveLady.Favors) == 0 {
		t.Errorf("LilycoveLady incomplete: contest=%d quizzes=%d favors=%d",
			len(snap.LilycoveLady.Contest), len(snap.LilycoveLady.Quizzes), len(snap.LilycoveLady.Favors))
	}

	// 3. Battle Frontier (7 archivos)
	if len(snap.FrontierMons) < 880 {
		t.Errorf("FrontierMons count too low: %d", len(snap.FrontierMons))
	}
	if len(snap.FrontierTrainers) < 300 {
		t.Errorf("FrontierTrainers count too low: %d", len(snap.FrontierTrainers))
	}
	if len(snap.Apprentices) != 16 {
		t.Errorf("Apprentices count = %d, want 16", len(snap.Apprentices))
	}
	if len(snap.BattleTents.SlateportTrainers) != 30 || len(snap.BattleTents.SlateportMons) != 70 {
		t.Errorf("BattleTents Slateport unexpected: trainers=%d mons=%d",
			len(snap.BattleTents.SlateportTrainers), len(snap.BattleTents.SlateportMons))
	}
	if len(snap.PyramidWildMons.Level50Rounds) != 20 || len(snap.PyramidWildMons.OpenLevelRounds) != 20 {
		t.Errorf("PyramidWildMons rounds unexpected: lv50=%d open=%d",
			len(snap.PyramidWildMons.Level50Rounds), len(snap.PyramidWildMons.OpenLevelRounds))
	}
	if len(snap.TrainerHill) != 4 {
		t.Errorf("TrainerHill modes = %d, want 4", len(snap.TrainerHill))
	}
	if len(snap.FrontierExchangeCorner.Decor1) == 0 || len(snap.FrontierExchangeCorner.HoldItems) == 0 {
		t.Errorf("FrontierExchangeCorner unexpected: %+v", snap.FrontierExchangeCorner)
	}

	// 4. Contest (effects y opponents)
	if len(snap.ContestEffects) < 40 {
		t.Errorf("ContestEffects count too low: %d", len(snap.ContestEffects))
	}
	if eff := snap.ContestEffects[constants.ContestEffectHighlyAppealing]; eff.Appeal != 40 || eff.Function != "ContestEffect_HighlyAppealing" {
		t.Errorf("ContestEffectHighlyAppealing unexpected: %+v", eff)
	}
	if len(snap.ContestOpponents) < 90 {
		t.Errorf("ContestOpponents count too low: %d", len(snap.ContestOpponents))
	}
	if opp := snap.ContestOpponents[0]; opp.Species != constants.SpeciesPoochyena || opp.Nickname != "POOCHY" {
		t.Errorf("ContestOpponents[0] unexpected: %+v", opp)
	}
	if len(snap.DefaultContestWinners) != int(constants.MuseumContestWinnersStart) {
		t.Errorf("DefaultContestWinners count = %d, want %d", len(snap.DefaultContestWinners), constants.MuseumContestWinnersStart)
	}
	if w0 := snap.DefaultContestWinners[0]; w0.Species != constants.SpeciesElectrike || w0.MonName != "ELETRI" {
		t.Errorf("DefaultContestWinners[0] unexpected: %+v", w0)
	}

	// 4b. InGameTrades (sIngameTrades + sIngameTradeMail en data/social/ingame_trades.json)
	if len(snap.InGameTrades.Trades) != 13 || len(snap.InGameTrades.Mail) != 4 {
		t.Errorf("InGameTrades unexpected: trades=%d mail=%d", len(snap.InGameTrades.Trades), len(snap.InGameTrades.Mail))
	}
	if seedot := snap.InGameTrades.Trades[constants.InGameTradeSeedot]; seedot.Species != constants.SpeciesSeedot ||
		seedot.RequestedSpecies != constants.SpeciesRalts || seedot.Nickname != "SITOT" || seedot.MailNum != constants.MailNone {
		t.Errorf("InGameTradeSeedot unexpected: %+v", seedot)
	}

	// 5. FollowerMessages (11 pools)
	if len(snap.FollowerMessages) != 11 {
		t.Errorf("FollowerMessages pools = %d, want 11", len(snap.FollowerMessages))
	}
	if happy := snap.FollowerMessages["happy"]; len(happy.Messages) < 30 {
		t.Errorf("FollowerMessages[happy] too short: %d", len(happy.Messages))
	}

	// 6. Bundle de scripts de overworld (data/scripts/overworld_scripts.json + strings.json)
	bundle, err := scriptvm.LoadScriptBundle(filepath.Join(dataDir, "scripts"))
	if err != nil {
		t.Fatalf("LoadScriptBundle failed: %v", err)
	}
	if len(bundle.Bytecode) < 200000 || len(bundle.Labels) < 15000 || len(bundle.Strings) < 7000 {
		t.Errorf("ScriptBundle stats unexpectedly small: bytecode=%d labels=%d strings=%d",
			len(bundle.Bytecode), len(bundle.Labels), len(bundle.Strings))
	}
	if _, ok := bundle.Label("LittlerootTown_EventScript_Twin"); !ok {
		t.Errorf("expected LittlerootTown_EventScript_Twin label in ScriptBundle")
	}
}
