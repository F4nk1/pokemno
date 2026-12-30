// PBH Ref: include/test/battle.h, include/test/test_runner_battle.h, src/debug.c (validación integral P07)
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

func makeBattleTestMon(snap *catalog.CatalogSnapshot, species constants.SpeciesID, level uint8, moves ...constants.Move) entity.Pokemon {
	var mon entity.Pokemon
	ctx := entity.CreateContext{
		GameLanguage: constants.LanguageSpanish,
		GameVersion:  constants.VersionEmerald,
		PokemonCfg:   config.DefaultPokemonConfig(),
		BattleCfg:    config.TestBattleConfig(),
		PlayerOTID:   10001,
		PlayerName:   "BRENDAN",
	}
	entity.CreateMonWithIVs(rng.New(1), snap, ctx, &mon, species, level, 0x100, entity.OTIDPlayerID(), 31)
	for i := 0; i < constants.MaxMonMoves; i++ {
		if i < len(moves) {
			mon.Box.Moves[i] = moves[i]
			mon.Box.PP[i] = snap.GetMoveInfo(moves[i]).PP
		} else {
			mon.Box.Moves[i] = constants.MoveNone
			mon.Box.PP[i] = 0
		}
	}
	return mon
}

func TestBattleScenarioSinglesAndSceneMatcher(t *testing.T) {
	snap := buildMinimalTestCatalog()

	playerMon := makeBattleTestMon(snap, constants.SpeciesBlaziken, 50, constants.MoveScratch, constants.MoveCelebrate)
	enemyMon := makeBattleTestMon(snap, constants.SpeciesWobbuffet, 50, constants.MoveCelebrate)

	sc := NewBattleScenario(BattleTestSingles, snap, 1001).
		AddPlayerMon(playerMon).
		AddEnemyMon(enemyMon).
		SetActor(0, NewScriptedActor(ActionMove(constants.MoveScratch), ActionRun())).
		SetActor(1, NewScriptedActor(ActionMove(constants.MoveCelebrate), ActionMove(constants.MoveCelebrate)))

	bs := sc.Build()
	initialEnemyHP := bs.State.BattleMons[1].HP
	if initialEnemyHP == 0 {
		t.Fatal("expected nonzero enemy HP")
	}

	// Ejecutar suficientes pasos para completar al menos el turno 1.
	res := sc.Run(500)
	if res == engine.StepWaitingInput {
		t.Fatal("scripted battle should not suspend waiting for human input")
	}

	if bs.State.BattleMons[1].HP >= initialEnemyHP {
		t.Fatalf("expected Scratch to reduce enemy HP below %d, got %d", initialEnemyHP, bs.State.BattleMons[1].HP)
	}

	// Verificar SCENE ordenado sobre SliceEventSink.
	scene := sc.Scene()
	scene.ExpectOneOf(t, "move animation or HP update",
		func(ev bstate.BattleEvent) bool {
			return ev.Kind == bstate.EventMoveAnimation && ev.Move == constants.MoveScratch
		},
		func(ev bstate.BattleEvent) bool { return ev.Kind == bstate.EventHPUpdate && ev.Battler == 1 },
	)
	scene.ExpectNoneOf(t, "no unexpected burn status", func(ev bstate.BattleEvent) bool {
		return ev.Kind == bstate.EventStatusUpdate && (ev.Status&constants.Status1Burn) != 0
	})
}

func TestBattleMultibattleFlagsAndDebugTrainerLookup(t *testing.T) {
	if IsMultibattleTest(BattleTestSingles) || IsMultibattleTest(BattleTestDoubles) || IsMultibattleTest(BattleTestWild) {
		t.Fatal("singles/doubles/wild should not be multibattle")
	}
	for _, kind := range []BattleTestType{
		BattleTestMulti, BattleTestTwoVsOne, BattleTestOneVsTwo,
		BattleTestAIMulti, BattleTestAITwoVsOne, BattleTestAIOneVsTwo,
	} {
		if !IsMultibattleTest(kind) {
			t.Fatalf("expected IsMultibattleTest(%d) true", kind)
		}
	}

	// Validar integración de DebugBattleContext con catalog.GetTrainer (src/debug.c + catalog/trainers.go)
	snap := buildMinimalTestCatalog()
	dbgCtx := NewDebugBattleContext()
	tr, ok := snap.GetTrainerStructFromID(constants.TrainerID(1), dbgCtx.ToTrainerLookupContext())
	if !ok || tr.TrainerName != "Debugger" || len(tr.Party) != 3 {
		t.Fatalf("expected GetDebugAITrainer 'Debugger' with 3 mons via TrainerLookupContext, got (%+v, %v)", tr, ok)
	}
	if tr.Party[0].Species != constants.SpeciesMetang || tr.Party[1].Species != constants.SpeciesSkarmory || tr.Party[2].Species != constants.SpeciesAggron {
		t.Fatalf("unexpected debug AI trainer party: %+v", tr.Party)
	}
	playerTr := DebugPlayerTrainer()
	if playerTr.Party[0].Species != constants.SpeciesWobbuffet || playerTr.Party[0].Nickname != "Buffie" || playerTr.Party[0].Level != 100 {
		t.Fatalf("unexpected debug player trainer party: %+v", playerTr.Party)
	}
}
