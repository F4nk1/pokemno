// PBH Ref: include/test/test.h, include/test_runner.h, src/debug.c (validación integral P01-P06 y arnés P12)
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
)

func buildMinimalTestCatalog() *catalog.CatalogSnapshot {
	snap := catalog.NewEmptySnapshot("p12-integration")
	snap.Species[constants.SpeciesWobbuffet] = model.SpeciesInfo{
		SpeciesName: "Wobbuffet",
		BaseHP:      190,
		BaseAttack:  33, BaseDefense: 58, BaseSpeed: 33, BaseSpAttack: 33, BaseSpDefense: 58,
		Types:       [2]constants.Type{constants.TypePsychic, constants.TypePsychic},
		GrowthRate:  constants.GrowthMediumFast,
		Abilities:   [constants.NumAbilitySlots]constants.Ability{constants.AbilityShadowTag, constants.AbilityNone, constants.AbilityTelepathy},
		GenderRatio: 127,
		Friendship:  70,
		CatchRate:   45,
		ExpYield:    142,
	}
	snap.Species[constants.SpeciesBlaziken] = model.SpeciesInfo{
		SpeciesName: "Blaziken",
		BaseHP:      80,
		BaseAttack:  120, BaseDefense: 70, BaseSpeed: 80, BaseSpAttack: 110, BaseSpDefense: 70,
		Types:       [2]constants.Type{constants.TypeFire, constants.TypeFighting},
		GrowthRate:  constants.GrowthMediumSlow,
		Abilities:   [constants.NumAbilitySlots]constants.Ability{constants.AbilityBlaze, constants.AbilityNone, constants.AbilitySpeedBoost},
		GenderRatio: 31,
		Friendship:  70,
		CatchRate:   45,
		ExpYield:    209,
	}
	snap.Species[constants.SpeciesSwampert] = model.SpeciesInfo{
		SpeciesName: "Swampert",
		BaseHP:      100,
		BaseAttack:  110, BaseDefense: 90, BaseSpeed: 60, BaseSpAttack: 85, BaseSpDefense: 90,
		Types:       [2]constants.Type{constants.TypeWater, constants.TypeGround},
		GrowthRate:  constants.GrowthMediumSlow,
		Abilities:   [constants.NumAbilitySlots]constants.Ability{constants.AbilityTorrent, constants.AbilityNone, constants.AbilityDamp},
		GenderRatio: 31,
		Friendship:  70,
		CatchRate:   45,
		ExpYield:    210,
	}
	snap.Abilities[constants.AbilityShadowTag] = model.AbilityInfo{Name: "Shadow Tag"}
	snap.Abilities[constants.AbilityTelepathy] = model.AbilityInfo{Name: "Telepathy"}
	snap.Abilities[constants.AbilityBlaze] = model.AbilityInfo{Name: "Blaze"}
	snap.Abilities[constants.AbilitySpeedBoost] = model.AbilityInfo{Name: "Speed Boost"}
	snap.Abilities[constants.AbilityTorrent] = model.AbilityInfo{Name: "Torrent"}

	snap.Moves[constants.MoveScratch] = model.MoveInfo{
		Name:            "Scratch",
		Effect:          constants.EffectHit,
		Power:           40,
		Type:            constants.TypeNormal,
		Accuracy:        100,
		PP:              35,
		Category:        constants.DamageCategoryPhysical,
		Target:          constants.TargetSelected,
		ContestEffect:   constants.ContestEffectHighlyAppealing,
		ContestCategory: constants.ContestCategoryTough,
	}
	snap.Moves[constants.MoveTackle] = model.MoveInfo{
		Name:            "Tackle",
		Effect:          constants.EffectHit,
		Power:           40,
		Type:            constants.TypeNormal,
		Accuracy:        100,
		PP:              35,
		Category:        constants.DamageCategoryPhysical,
		Target:          constants.TargetSelected,
		ContestEffect:   constants.ContestEffectHighlyAppealing,
		ContestCategory: constants.ContestCategoryCool,
	}
	snap.Moves[constants.MoveCelebrate] = model.MoveInfo{
		Name:            "Celebrate",
		Effect:          constants.EffectCelebrate,
		Power:           0,
		Type:            constants.TypeNormal,
		Accuracy:        0,
		PP:              40,
		Category:        constants.DamageCategoryStatus,
		Target:          constants.TargetUser,
		ContestEffect:   constants.ContestEffectHighlyAppealing,
		ContestCategory: constants.ContestCategoryCute,
	}
	snap.Moves[constants.MoveGrowl] = model.MoveInfo{
		Name:            "Growl",
		Effect:          constants.EffectAttackDown,
		Power:           0,
		Type:            constants.TypeNormal,
		Accuracy:        100,
		PP:              40,
		Category:        constants.DamageCategoryStatus,
		Target:          constants.TargetBoth,
		ContestEffect:   constants.ContestEffectStartlePrevMons,
		ContestCategory: constants.ContestCategoryCute,
	}

	snap.Items[constants.ItemPotion] = model.ItemInfo{
		Name:   "Potion",
		Price:  300,
		Pocket: constants.PocketItems,
	}
	snap.Items[constants.ItemPokeBall] = model.ItemInfo{
		Name:   "Poke Ball",
		Price:  200,
		Pocket: constants.PocketPokeBalls,
	}
	snap.Berries[constants.ItemToBerry(constants.ItemCheriBerry)] = model.BerryInfo{
		Name: "Cheri", Spicy: 10, Smoothness: 25,
	}
	return snap
}

func TestRunnerPrimitivesAndRiggedRNG(t *testing.T) {
	cfg := DefaultRunnerConfig()
	Assume(t, cfg, cfg.Enabled && cfg.Headless && !cfg.SkipIsFail, "default config must be enabled & headless")

	// Filter detection and matching
	if DetectFilterMode("test/battle/spikes.c") != TestFilterModeFilenameExact {
		t.Fatal("expected exact filename filter mode for .c")
	}
	if !MatchesFilter("*Spikes*", "Move Spikes deals hazard damage", "spikes.go") {
		t.Fatal("expected infix filter match")
	}
	if !MatchesFilter("Spikes", "Spikes sets hazard", "spikes.go") || MatchesFilter("Spikes", "Other Spikes", "spikes.go") {
		t.Fatal("prefix filter mismatch")
	}

	// Q4.12 ExpectMulEq
	ExpectMulEq(t, 100, mathutil.ToQ4_12(1.5), 150)
	ExpectMulEq(t, 100, mathutil.ToQ4_12(0.5), 50)

	// RiggedRNGHook overrides + BattleDefaults
	hook := NewBattleDefaultRNGHook()
	r := rng.New(42)
	r.Hook = hook
	if got := r.RandomUniform(rng.RNGCriticalHit, 0, 15); got != 15 {
		t.Fatalf("expected BattleDefaults critical hit roll 15 (no crit), got %d", got)
	}
	hook.SetRNG(rng.RNGCriticalHit, 0)
	if got := r.RandomUniform(rng.RNGCriticalHit, 0, 15); got != 0 {
		t.Fatalf("expected explicit override 0 for RNGCriticalHit, got %d", got)
	}
	hook.SetRNG(rng.RNGDamageModifier, 5)
	if got := r.RandomUniformExcept(rng.RNGDamageModifier, 0, 10, func(v uint32) bool { return v == 9 }); got != 5 {
		t.Fatalf("expected RandomUniformExcept override 5, got %d", got)
	}
	if got := r.RandomWeightedArray(rng.RNGNone, 100, []uint16{50, 50}); got > 1 {
		t.Fatalf("unexpected weighted index %d", got)
	}
	hook.ClearRiggedRNG()

	// PassesRandomly exhaustive tag sweep (25/100 paralysis check)
	PassesRandomly(t, 25, 100, rng.RNGParalysis, func(r *rng.RNG, _ *RiggedRNGHook) bool {
		return r.RandomUniform(rng.RNGParalysis, 0, 99) < 25
	})

	// Parametrize helper
	Parametrize(t, []struct {
		Name  string
		Value int
	}{
		{Name: "zero", Value: 0},
		{Name: "ten", Value: 10},
	}, func(t *testing.T, idx int, val int) {
		if idx == 1 && val != 10 {
			t.Fatalf("expected 10 at idx 1, got %d", val)
		}
	})
}

func TestCoreMonEconomyAndDebugHelpers(t *testing.T) {
	snap := buildMinimalTestCatalog()
	r := rng.New(1337)
	ctx := entity.CreateContext{
		GameLanguage: constants.LanguageSpanish,
		GameVersion:  constants.VersionEmerald,
		PokemonCfg:   config.DefaultPokemonConfig(),
		BattleCfg:    config.TestBattleConfig(),
		PlayerOTID:   54321,
		PlayerName:   "BRENDAN",
	}

	var party storage.Party
	entity.CreateMonWithIVs(r, snap, ctx, &party.Mons[0], constants.SpeciesWobbuffet, 50, 1000, entity.OTIDPlayerID(), 31)
	party.Mons[0].Box.Moves[0] = constants.MoveScratch
	party.CalculateCount()
	if party.Count != 1 || party.Mons[0].MaxHP == 0 {
		t.Fatalf("expected valid created mon in party, count=%d maxHP=%d", party.Count, party.Mons[0].MaxHP)
	}

	// Debug helpers (P12 rescue from src/debug.c + include/debug.h)
	party.Mons[0].HP = 1
	party.Mons[0].Status = constants.Status1Burn
	party.Mons[0].Box.PP[0] = 0
	DebugHealParty(&party, snap)
	if party.Mons[0].HP != party.Mons[0].MaxHP || party.Mons[0].Status != constants.Status1None || party.Mons[0].Box.PP[0] != 35 {
		t.Fatalf("DebugHealParty did not fully restore mon: hp=%d/%d status=%d pp=%d",
			party.Mons[0].HP, party.Mons[0].MaxHP, party.Mons[0].Status, party.Mons[0].Box.PP[0])
	}

	if !DebugSetPartyFriendship(&party, 0, 220) || party.Mons[0].Box.Friendship != 220 {
		t.Fatal("DebugSetPartyFriendship failed")
	}
	if !DebugSetPartyPokerus(&party, 0, 3, 2) || party.Mons[0].Box.Pokerus != 0x32 {
		t.Fatalf("DebugSetPartyPokerus failed: got 0x%x", party.Mons[0].Box.Pokerus)
	}
	DebugClearPartyPokerus(&party)
	if party.Mons[0].Box.Pokerus != 0 {
		t.Fatal("DebugClearPartyPokerus failed")
	}

	abilities := DebugGetAbilityNames(&party, snap, 0)
	if abilities[0] != "Shadow Tag" || abilities[2] != "Telepathy" {
		t.Fatalf("unexpected DebugGetAbilityNames: %+v", abilities)
	}

	if got := GetWeatherName(constants.WeatherRain); got != "RAIN" {
		t.Fatalf("expected RAIN, got %q", got)
	}
	if got := GetWeatherName(constants.Weather(17)); got != "NOT DEFINED!!!" {
		t.Fatalf("expected NOT DEFINED!!! for weather gap 17, got %q", got)
	}

	// P05 PC Storage + Pokedex + P06 Bag
	var pc storage.PokemonStorage
	pc.Reset()
	pc.Boxes[0][0] = party.Mons[0].Box
	if pc.Boxes[0][0].Species != constants.SpeciesWobbuffet {
		t.Fatal("PC box deposit check failed")
	}
	var dex pokedex.State
	dex.GetSetFlag(constants.NationalDexWobbuffet, constants.FlagSetSeen)
	dex.GetSetFlag(constants.NationalDexWobbuffet, constants.FlagSetCaught)
	if !dex.GetSetFlag(constants.NationalDexWobbuffet, constants.FlagGetCaught) {
		t.Fatal("pokedex caught flag not set")
	}

	var b bag.Bag
	bagCtx := bag.BagContext{Snap: snap, ItemCfg: config.DefaultItemConfig()}
	if !b.AddItem(constants.ItemPotion, 5, bagCtx) || !b.CheckHasItem(constants.ItemPotion, 5, bagCtx) {
		t.Fatal("bag AddItem/CheckHasItem failed")
	}
	if !b.RemoveItem(constants.ItemPotion, 2, bagCtx) || !b.CheckHasItem(constants.ItemPotion, 3, bagCtx) {
		t.Fatal("bag RemoveItem failed")
	}

	DebugClearParty(&party)
	if party.Count != 0 {
		t.Fatalf("expected empty party after DebugClearParty, got count=%d", party.Count)
	}
}
