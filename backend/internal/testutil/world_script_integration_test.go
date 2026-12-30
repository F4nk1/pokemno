// PBH Ref: include/test/overworld_script.h (validación integral P08: scriptvm, world/*, social, minigames)
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
)

func TestOverworldScriptBuilderAndExecution(t *testing.T) {
	snap := buildMinimalTestCatalog()
	rig := NewOverworldTestRig(snap, 2026)

	// Registrar un special de prueba dentro de SpecialCount para verificar SpecialVar desde bytecode.
	const customSpecial = scriptvm.SpecialID(10)
	rig.Registry.RegisterSpecial(customSpecial, func(ctx *scriptvm.ScriptContext) uint16 {
		return 77
	})

	// Script: setvar 0x4000=10; addvar 0x4000, 5; compare 0x4000==15 -> branch; setflag; additem Potion x3; specialvar Result
	script := NewOverworldScriptBuilder().
		SetVar(constants.VarTemp0, 10).
		AddVar(constants.VarTemp0, 5).
		CompareVarToValue(constants.VarTemp0, 15).
		GotoIf(1, "matched"). // 1 = EQ
		SetVar(constants.VarTemp1, 999).
		End().
		Label("matched").
		SetVar(constants.VarTemp1, 42).
		SetFlag(constants.FlagSysPokedexGet).
		AddItem(constants.ItemPotion, 3).
		SpecialVar(constants.VarResult, customSpecial).
		End()

	ctx := rig.RunScript(script)
	if ctx.Status != scriptvm.ContextShutdown {
		t.Fatalf("expected script to complete cleanly, status=%d wait=%d", ctx.Status, ctx.Wait)
	}
	if got := rig.Session.State.VarGet(constants.VarTemp0); got != 15 {
		t.Fatalf("expected VarTemp0=15, got %d", got)
	}
	if got := rig.Session.State.VarGet(constants.VarTemp1); got != 42 {
		t.Fatalf("expected VarTemp1=42 (branch taken), got %d", got)
	}
	if !rig.Session.State.FlagGet(constants.FlagSysPokedexGet) {
		t.Fatal("expected FlagSysPokedexGet to be set")
	}
	if !rig.Session.Bag.CheckHasItem(constants.ItemPotion, 3, rig.Session.BagCtx) {
		t.Fatal("expected 3 Potions added by overworld script")
	}
	if got := rig.Session.State.SpecialVarResult; got != 77 {
		t.Fatalf("expected SpecialVarResult=77 from custom special, got %d", got)
	}
}

func TestWorldSubsystemsIntegration(t *testing.T) {
	snap := buildMinimalTestCatalog()
	rig := NewOverworldTestRig(snap, 777)

	// WorldState flags, vars, game stats, weather
	ws := rig.Session.State
	ws.IncrementGameStat(constants.GameStatSteps)
	ws.IncrementGameStat(constants.GameStatSteps)
	if ws.GetGameStat(constants.GameStatSteps) != 2 {
		t.Fatalf("expected 2 steps game stat, got %d", ws.GetGameStat(constants.GameStatSteps))
	}
	ws.SetSavedWeather(constants.WeatherRain)
	if ws.GetSavedWeather() != constants.WeatherRain {
		t.Fatalf("expected saved weather Rain, got %d", ws.GetSavedWeather())
	}

	// Clock, BerryFarm, SecretBases, SocialSession initialized cleanly
	if rig.Session.Clock == nil || rig.Session.Berries == nil || rig.Session.SecretBases == nil || rig.Session.Social == nil {
		t.Fatal("expected all P08 world/social subsystems to be non-nil")
	}
}
