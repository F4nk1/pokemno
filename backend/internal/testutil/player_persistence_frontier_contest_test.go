// PBH Ref: include/test/test.h (validación integral P09-P11: player, persistence, frontier, contest y puertos *Port)
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"context"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/contest"
	"github.com/F4nk1/pokemno/backend/internal/frontier"
	"github.com/F4nk1/pokemno/backend/internal/persistence"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
)

func TestPlayerPersistenceFrontierContestIntegration(t *testing.T) {
	snap := buildMinimalTestCatalog()
	rig := NewOverworldTestRig(snap, 2027)

	// Preparar equipo del jugador
	blaziken := makeBattleTestMon(snap, constants.SpeciesBlaziken, 50,
		constants.MoveTackle, constants.MoveScratch, constants.MoveGrowl, constants.MoveCelebrate)
	blaziken.Box.Cool = 250
	blaziken.Box.Beauty = 200
	blaziken.Box.Tough = 200
	blaziken.Box.Sheen = 150
	blaziken.Box.CoolRibbon = 3
	blaziken.Box.HeldItem = constants.ItemRedScarf
	rig.Session.Party.Mons[0] = blaziken
	rig.Session.Party.CalculateCount()

	// Instanciar P10 (Frontier) y P11 (Contest) conectados a P08/P09
	frontierMgr := frontier.NewFrontierManager(frontier.NewBattleFrontierState(), rig.Session, rig.Profile, nil)
	contestMgr := contest.NewContestManager(contest.NewContestState(2027), rig.Session, rig.Profile, rig.Session.Storage)

	// Conectar puertos en ScriptEnv y registrar specials de P10 y P11
	rig.Env.Frontier = frontierMgr
	rig.Env.Contest = contestMgr
	frontier.RegisterFrontierSpecials(rig.Registry, frontierMgr)
	contest.RegisterContestSpecials(rig.Registry, contestMgr)

	// P09 NewGameInitData limpiando P10 y P11 a través de FrontierPlayerPort y ContestPlayerPort
	if err := player.NewGameInitData(player.NewGameDeps{
		Profile:  rig.Profile,
		Session:  rig.Session,
		Frontier: frontierMgr,
		Contest:  contestMgr,
	}); err != nil {
		t.Fatalf("NewGameInitData failed: %v", err)
	}
	if contestMgr.CountPlayerMuseumPaintings() != 0 {
		t.Fatal("expected 0 museum paintings after NewGameInitData")
	}

	// Reponer a Blaziken y ejecutar un ciclo completo de Licuabayas + Concurso Maestro
	rig.Session.Party.Mons[0] = blaziken
	rig.Session.Party.CalculateCount()

	blendRes := contestMgr.BlendWithNPCs(constants.ItemCheriBerry, 1, []contest.BlenderHitKind{
		contest.BlenderHitBest, contest.BlenderHitBest,
	})
	if !blendRes.AddedToCase || blendRes.Produced.Color == contest.PokeblockColorNone {
		t.Fatalf("expected valid Pokeblock from BlendWithNPCs, got %+v", blendRes)
	}

	if elig := contestMgr.TryEnterContestMon(0, constants.ContestCategoryCool, constants.ContestRankMaster); elig != constants.CanEnterContestEqualRank {
		t.Fatalf("expected CanEnterContestEqualRank, got %d", elig)
	}
	contestMgr.RunFullContest([constants.ContestNumAppeals]uint8{0, 1, 2, 0, 1})
	playerIdx := contestMgr.GetContestPlayerID()
	contestMgr.State.Run.FinalStandings = [constants.ContestantCount]uint8{1, 2, 3, 0}
	contestMgr.State.Run.TotalPoints[playerIdx] = 900
	if !contestMgr.GiveMonContestRibbon() || !contestMgr.SaveMuseumContestPainting() {
		t.Fatal("expected Master Cool ribbon and museum painting saved")
	}

	// Validar special de P11 ejecutado desde bytecode de scriptvm (P08 -> P11)
	checkScript := NewOverworldScriptBuilder().
		SpecialVar(constants.VarResult, scriptvm.SpecialCountPlayerMuseumPaintings).
		End()
	rig.RunScript(checkScript)
	if rig.Session.State.SpecialVarResult != 1 {
		t.Fatalf("expected SpecialCountPlayerMuseumPaintings via scriptvm = 1, got %d", rig.Session.State.SpecialVarResult)
	}

	// Validar P09 Persistence ACID (MemorySaveStore)
	store := persistence.NewMemorySaveStore()
	saveSnap := persistence.PlayerSaveSnapshot{
		PlayerID:      "player-p12",
		SchemaVersion: persistence.SnapshotSchemaVersion,
		Profile:       *rig.Profile,
	}
	if err := store.Save(context.Background(), saveSnap); err != nil {
		t.Fatalf("MemorySaveStore.Save failed: %v", err)
	}
	loaded, err := store.Load(context.Background(), "player-p12")
	if err != nil || loaded.Profile.PlayerName() != "BRENDAN" {
		t.Fatalf("MemorySaveStore.Load mismatch: err=%v loaded=%+v", err, loaded)
	}
}
