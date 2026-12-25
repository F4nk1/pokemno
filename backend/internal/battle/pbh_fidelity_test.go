package battle

import (
	"math"
	"math/rand"
	"testing"
)

func TestCritPreservesAbilitiesAndHeldItems(t *testing.T) {
	cat := loadBattleCatalog(t)
	azumarill := cat.SpeciesByID[184] // Huge Power user
	chansey := cat.SpeciesByID[113]   // Has evolution (Blissey) so Eviolite applies

	mv := cat.Moves["MOVE_TACKLE"]
	mv.CritStage = 0

	// Helper to find a seed that triggers a critical hit (rng.Intn(24) == 0).
	findCritSeed := func() int64 {
		for s := int64(1); s < 5000; s++ {
			if rand.New(rand.NewSource(s)).Intn(24) == 0 {
				return s
			}
		}
		t.Fatal("failed to find crit seed")
		return 0
	}
	critSeed := findCritSeed()

	// Attacker has Huge Power (2x), Choice Band (1.5x), and unfavorable -2 Atk stage.
	// Defender has Eviolite (1.5x) and unfavorable +2 Def stage.
	atk := &Combatant{
		ID: "a", Species: azumarill, Nickname: "Azumarill", Level: 50,
		HP: 200, MaxHP: 200, Atk: 100, Def: 80, SpAtk: 60, SpDef: 80, Spd: 50,
		AbilityID: "ABILITY_HUGE_POWER", HeldItemID: "ITEM_CHOICE_BAND",
		Stages: StatStages{Atk: -2}, Status: "none",
	}
	def := &Combatant{
		ID: "d", Species: chansey, Nickname: "Chansey", Level: 50,
		HP: 300, MaxHP: 300, Atk: 50, Def: 100, SpAtk: 50, SpDef: 100, Spd: 50,
		HeldItemID: "ITEM_EVIOLITE", Stages: StatStages{Def: 2}, Status: "none",
	}

	// Compute crit stats directly: crit must ignore -2 Atk and +2 Def stages ONLY,
	// keeping Huge Power (2.0x), Choice Band (1.5x) => 300 Atk, and Eviolite (1.5x) => 150 Def.
	atkStat, defStat := computeAttackDefenseStats(cat, atk, def, mv, true)
	if math.Abs(atkStat-300.0) > 1e-6 {
		t.Fatalf("expected crit atkStat=300 (100 * 2.0 HugePower * 1.5 ChoiceBand), got %.2f", atkStat)
	}
	if math.Abs(defStat-150.0) > 1e-6 {
		t.Fatalf("expected crit defStat=150 (100 * 1.5 Eviolite), got %.2f", defStat)
	}

	// Verify ComputeDamage with a guaranteed crit seed matches the preserved modifiers (not wiped to 100/100).
	dmgWithMods, _, crit := ComputeDamage(cat, atk, def, mv, rand.New(rand.NewSource(critSeed)))
	if !crit {
		t.Fatalf("expected crit=true for seed %d", critSeed)
	}
	atkNoMods := *atk
	atkNoMods.AbilityID = ""
	atkNoMods.HeldItemID = ""
	defNoMods := *def
	defNoMods.HeldItemID = ""
	dmgNoMods, _, crit2 := ComputeDamage(cat, &atkNoMods, &defNoMods, mv, rand.New(rand.NewSource(critSeed)))
	if !crit2 {
		t.Fatalf("expected crit=true for baseline seed %d", critSeed)
	}
	// With HugePower*ChoiceBand/Eviolite = (2*1.5)/1.5 = 2.0x net ratio, dmgWithMods must be roughly ~2x dmgNoMods.
	if dmgWithMods < int(float64(dmgNoMods)*1.7) {
		t.Fatalf("crit wiped ability/item modifiers: dmgWithMods=%d dmgNoMods=%d", dmgWithMods, dmgNoMods)
	}

	// Special crit preserves Choice Specs, Thick Fat, and Assault Vest.
	fireMv := cat.Moves["MOVE_FLAMETHROWER"]
	spAtk := &Combatant{
		ID: "sa", Species: cat.SpeciesByID[6], Nickname: "Charizard", Level: 50,
		HP: 150, MaxHP: 150, SpAtk: 100, HeldItemID: "ITEM_CHOICE_SPECS",
		Stages: StatStages{SpAtk: -1}, Status: "none",
	}
	spDef := &Combatant{
		ID: "sd", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 250, MaxHP: 250, SpDef: 100, AbilityID: "ABILITY_THICK_FAT", HeldItemID: "ITEM_ASSAULT_VEST",
		Stages: StatStages{SpDef: 2}, Status: "none",
	}
	sAtk, sDef := computeAttackDefenseStats(cat, spAtk, spDef, fireMv, true)
	// 100 * 0.5 (Thick Fat) * 1.5 (Choice Specs) = 75; 100 * 1.5 (Assault Vest) = 150.
	if math.Abs(sAtk-75.0) > 1e-6 || math.Abs(sDef-150.0) > 1e-6 {
		t.Fatalf("expected special crit sAtk=75 sDef=150, got sAtk=%.2f sDef=%.2f", sAtk, sDef)
	}
}

func TestProtectConsecutiveStreakDecaysAndResets(t *testing.T) {
	cat := loadBattleCatalog(t)
	protect := cat.Moves["MOVE_PROTECT"]
	tackle := cat.Moves["MOVE_TACKLE"]

	user := &Combatant{ID: "u", Species: cat.SpeciesByID[25], Nickname: "Pikachu", Level: 30, HP: 100, MaxHP: 100, Atk: 60, Def: 50}
	opp := &Combatant{ID: "o", Species: cat.SpeciesByID[1], Nickname: "Bulbasaur", Level: 30, HP: 100, MaxHP: 100, Atk: 60, Def: 50}

	// First Protect always succeeds and sets ProtectStreak = 1.
	ExecuteMoveTurn(cat, user, opp, "player", "opponent", protect, rand.New(rand.NewSource(1)))
	if !user.Protected || user.ProtectStreak != 1 {
		t.Fatalf("expected first Protect to succeed with ProtectStreak=1, got protected=%v streak=%d", user.Protected, user.ProtectStreak)
	}

	// Using any other move resets ProtectStreak to 0.
	user.ClearTurnVolatiles()
	ExecuteMoveTurn(cat, user, opp, "player", "opponent", tackle, rand.New(rand.NewSource(2)))
	if user.ProtectStreak != 0 {
		t.Fatalf("expected ProtectStreak reset to 0 after Tackle, got %d", user.ProtectStreak)
	}

	// Consecutive Protect calls must fail most of the time (~1/3 on 2nd use) and reset streak on failure.
	rng := rand.New(rand.NewSource(77))
	secondSuccesses := 0
	const trials = 600
	for i := 0; i < trials; i++ {
		user.Protected = false
		user.ProtectStreak = 1
		ExecuteMoveTurn(cat, user, opp, "player", "opponent", protect, rng)
		if user.Protected {
			secondSuccesses++
			if user.ProtectStreak != 2 {
				t.Fatalf("expected ProtectStreak=2 after 2nd consecutive Protect, got %d", user.ProtectStreak)
			}
		} else if user.ProtectStreak != 0 {
			t.Fatalf("expected ProtectStreak reset to 0 on failed Protect, got %d", user.ProtectStreak)
		}
	}
	rate := float64(secondSuccesses) / float64(trials)
	if rate < 0.25 || rate > 0.42 {
		t.Fatalf("expected ~33%% 2nd consecutive Protect success rate, got %.2f (%d/%d)", rate, secondSuccesses, trials)
	}
}

func TestOHKOFormulaSturdyLevelAndIceImmunity(t *testing.T) {
	cat := loadBattleCatalog(t)
	sheerCold := cat.Moves["MOVE_SHEER_COLD"]
	fissure := cat.Moves["MOVE_FISSURE"]
	rng := rand.New(rand.NewSource(123))

	// 1. Lower level attacker always fails even with +6 Acc and -6 Eva.
	lowAtk := &Combatant{ID: "a", Species: cat.SpeciesByID[365], Nickname: "Walrein", Level: 40, HP: 150, MaxHP: 150, Stages: StatStages{Acc: 6}}
	highDef := &Combatant{ID: "d", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50, HP: 250, MaxHP: 250, Stages: StatStages{Eva: -6}}
	for i := 0; i < 50; i++ {
		if CheckAccuracy(lowAtk, highDef, sheerCold, rng) {
			t.Fatal("OHKO must always fail when atk.Level < def.Level regardless of Acc/Eva stages")
		}
	}

	// 2. Sturdy blocks OHKO completely.
	highAtk := &Combatant{ID: "a2", Species: cat.SpeciesByID[383], Nickname: "Groudon", Level: 100, HP: 300, MaxHP: 300}
	sturdyDef := &Combatant{ID: "d2", Species: cat.SpeciesByID[81], Nickname: "Magnemite", Level: 10, HP: 30, MaxHP: 30, AbilityID: "ABILITY_STURDY"}
	ExecuteMoveTurn(cat, highAtk, sturdyDef, "player", "opponent", fissure, rng)
	if sturdyDef.HP != 30 {
		t.Fatalf("Sturdy must block OHKO move, got HP=%d", sturdyDef.HP)
	}

	// 3. Sheer Cold cannot hit Ice-type targets.
	iceDef := &Combatant{ID: "d3", Species: cat.SpeciesByID[362], Nickname: "Glalie", Level: 10, HP: 40, MaxHP: 40}
	ExecuteMoveTurn(cat, highAtk, iceDef, "player", "opponent", sheerCold, rng)
	if iceDef.HP != 40 {
		t.Fatalf("Sheer Cold must fail against Ice-type defender, got HP=%d", iceDef.HP)
	}

	// 4. Exact formula 30 + (atk.Level - def.Level)% ignoring Acc/Eva stages: Lv100 vs Lv30 => 100% even at -6 Acc / +6 Eva.
	highAtk.Stages.Acc = -6
	normalDef := &Combatant{ID: "d4", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 30, HP: 120, MaxHP: 120, Stages: StatStages{Eva: 6}}
	for i := 0; i < 20; i++ {
		if !CheckAccuracy(highAtk, normalDef, sheerCold, rng) {
			t.Fatal("expected 100% OHKO hit rate for Lv100 vs Lv30 ignoring Acc/Eva stages")
		}
	}
	ExecuteMoveTurn(cat, highAtk, normalDef, "player", "opponent", sheerCold, rng)
	if normalDef.HP != 0 {
		t.Fatalf("expected OHKO to KO Lv30 Snorlax, got HP=%d", normalDef.HP)
	}
}

func TestCaptureUsesFourIndependentShakeChecks(t *testing.T) {
	cat := loadBattleCatalog(t)
	// Pick a target with intermediate per-check odds so p^4 vs p^3 is clearly distinguishable.
	sp := cat.SpeciesByID[143] // Snorlax (low catchRate = 25)
	wild := &Combatant{ID: "w", Species: sp, Nickname: sp.Name, Level: 30, HP: 150, MaxHP: 150, Status: "none"}
	odds := ComputeBallShakeOdds(wild.MaxHP, wild.HP, sp.CatchRate, 2.0, "none") // Ultra Ball
	p := float64(odds) / 65536.0
	expected4 := math.Pow(p, 4)

	rng := rand.New(rand.NewSource(2026))
	const trials = 4000
	caught := 0
	sawThreeShakeFail := false
	for i := 0; i < trials; i++ {
		res := ResolvePokeball(cat, wild, "ITEM_ULTRA_BALL", false, false, 2, rng)
		if res.Caught {
			caught++
			if res.Shakes != 3 {
				t.Fatalf("expected Shakes=3 on capture, got %d", res.Shakes)
			}
		} else if res.Shakes == 3 {
			sawThreeShakeFail = true
		}
	}
	if !sawThreeShakeFail {
		t.Fatal("expected at least one breakout on the 4th check (Shakes=3, Caught=false)")
	}
	observed := float64(caught) / float64(trials)
	if math.Abs(observed-expected4) > 0.03 {
		t.Fatalf("capture rate %.4f does not match 4-check probability %.4f (odds=%d)", observed, expected4, odds)
	}
}

func TestAbilityImmunitiesBlockOpponentTargetingStatusMoves(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(9))

	atk := &Combatant{ID: "a", Species: cat.SpeciesByID[25], Nickname: "Pikachu", Level: 40, HP: 100, MaxHP: 100, Status: "none"}

	// Thunder Wave vs Volt Absorb heals HP and does NOT paralyze.
	voltDef := &Combatant{ID: "v", Species: cat.SpeciesByID[135], Nickname: "Jolteon", Level: 40, HP: 60, MaxHP: 120, AbilityID: "ABILITY_VOLT_ABSORB", Status: "none"}
	ExecuteMoveTurn(cat, atk, voltDef, "player", "opponent", cat.Moves["MOVE_THUNDER_WAVE"], rng)
	if voltDef.Status != "none" || voltDef.HP != 90 {
		t.Fatalf("Thunder Wave vs Volt Absorb must heal 1/4 HP without paralyzing: status=%s HP=%d", voltDef.Status, voltDef.HP)
	}

	// Thunder Wave vs Lightning Rod boosts SpAtk +1 and does NOT paralyze.
	rodDef := &Combatant{ID: "r", Species: cat.SpeciesByID[310], Nickname: "Manectric", Level: 40, HP: 100, MaxHP: 100, AbilityID: "ABILITY_LIGHTNING_ROD", Status: "none"}
	ExecuteMoveTurn(cat, atk, rodDef, "player", "opponent", cat.Moves["MOVE_THUNDER_WAVE"], rng)
	if rodDef.Status != "none" || rodDef.Stages.SpAtk != 1 {
		t.Fatalf("Thunder Wave vs Lightning Rod must raise SpAtk +1 without paralyzing: status=%s spAtk=%d", rodDef.Status, rodDef.Stages.SpAtk)
	}

	// Will-O-Wisp vs Flash Fire is blocked and does NOT burn.
	ffDef := &Combatant{ID: "f", Species: cat.SpeciesByID[59], Nickname: "Arcanine", Level: 40, HP: 120, MaxHP: 120, AbilityID: "ABILITY_FLASH_FIRE", Status: "none"}
	ExecuteMoveTurn(cat, atk, ffDef, "player", "opponent", cat.Moves["MOVE_WILL_O_WISP"], rng)
	if ffDef.Status != "none" {
		t.Fatalf("Will-O-Wisp vs Flash Fire must be blocked, got status=%s", ffDef.Status)
	}

	// Field-targeting Rain Dance must NOT be blocked by Water Absorb.
	field := NewBattleField()
	waDef := &Combatant{ID: "w", Species: cat.SpeciesByID[134], Nickname: "Vaporeon", Level: 40, HP: 100, MaxHP: 150, AbilityID: "ABILITY_WATER_ABSORB", Status: "none"}
	ExecuteMoveTurnWithField(cat, field, atk, waDef, "player", "opponent", cat.Moves["MOVE_RAIN_DANCE"], rng)
	if field.Weather != "rain" {
		t.Fatalf("Rain Dance (TARGET_FIELD) must not be blocked by Water Absorb, weather=%q", field.Weather)
	}
}

func TestKnockOffAndImmediateBerries(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(42))

	atk := &Combatant{ID: "a", Species: cat.SpeciesByID[359], Nickname: "Absol", Level: 50, HP: 150, MaxHP: 150, Atk: 90, Def: 80, Status: "none"}
	knockOff := cat.Moves["MOVE_KNOCK_OFF"]

	// 1. Knock Off removes Eviolite and White Herb (both contain "ITE" substring in old buggy check!).
	evioliteDef := &Combatant{ID: "d1", Species: cat.SpeciesByID[113], Nickname: "Chansey", Level: 50, HP: 300, MaxHP: 300, Def: 120, HeldItemID: "ITEM_EVIOLITE", Status: "none"}
	ExecuteMoveTurn(cat, atk, evioliteDef, "player", "opponent", knockOff, rng)
	if evioliteDef.HeldItemID != "" {
		t.Fatalf("Knock Off must remove Eviolite, still holding %q", evioliteDef.HeldItemID)
	}

	whiteHerbDef := &Combatant{ID: "d2", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50, HP: 300, MaxHP: 300, Def: 120, HeldItemID: "ITEM_WHITE_HERB", Status: "none"}
	ExecuteMoveTurn(cat, atk, whiteHerbDef, "player", "opponent", knockOff, rng)
	if whiteHerbDef.HeldItemID != "" {
		t.Fatalf("Knock Off must remove White Herb, still holding %q", whiteHerbDef.HeldItemID)
	}

	// 2. Knock Off does NOT remove Mega Stones (Charizardite X).
	megaDef := &Combatant{ID: "d3", Species: cat.SpeciesByID[6], Nickname: "Charizard", Level: 50, HP: 300, MaxHP: 300, Def: 120, HeldItemID: "ITEM_CHARIZARDITE_X", Status: "none"}
	ExecuteMoveTurn(cat, atk, megaDef, "player", "opponent", knockOff, rng)
	if megaDef.HeldItemID != "ITEM_CHARIZARDITE_X" {
		t.Fatalf("Knock Off must NOT remove Mega Stone, got %q", megaDef.HeldItemID)
	}

	// 3. Sitrus Berry triggers IMMEDIATELY after taking damage to <= 50% HP (within ExecuteMoveTurn, before end-of-turn).
	berryDef := &Combatant{ID: "d4", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50, HP: 110, MaxHP: 200, Def: 120, HeldItemID: "ITEM_SITRUS_BERRY", Status: "none"}
	evs := ExecuteMoveTurn(cat, atk, berryDef, "player", "opponent", cat.Moves["MOVE_TACKLE"], rng)
	if berryDef.HeldItemID != "" {
		t.Fatalf("expected Sitrus Berry to trigger immediately upon dropping <= 50%% HP (HP=%d/200)", berryDef.HP)
	}
	if berryDef.HP <= 100 {
		t.Fatalf("expected Sitrus Berry to heal 25%% (+50 HP) above 100, got HP=%d (events=%+v)", berryDef.HP, evs)
	}

	// 4. Lum Berry cures paralysis IMMEDIATELY upon being hit by Thunder Wave.
	lumDef := &Combatant{ID: "d5", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50, HP: 200, MaxHP: 200, HeldItemID: "ITEM_LUM_BERRY", Status: "none"}
	ExecuteMoveTurn(cat, atk, lumDef, "player", "opponent", cat.Moves["MOVE_THUNDER_WAVE"], rng)
	if lumDef.Status != "none" || lumDef.HeldItemID != "" {
		t.Fatalf("expected Lum Berry to immediately cure Thunder Wave paralysis, got status=%s item=%q", lumDef.Status, lumDef.HeldItemID)
	}
}

func TestWildEscapeFormulaTrapsGhostAndRunAway(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(55))

	slowNormal := &Combatant{ID: "p1", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Spd: 20, Status: "none"}
	fastShadow := &Combatant{ID: "w1", Species: cat.SpeciesByID[202], Nickname: "Wobbuffet", Spd: 100, AbilityID: "ABILITY_SHADOW_TAG", Status: "none"}

	// Shadow Tag traps non-Ghost/non-RunAway targets.
	if esc, msg := TryEscapeWild(cat, slowNormal, fastShadow, 1, rng); esc || msg == "" {
		t.Fatalf("expected Shadow Tag to trap Snorlax, got esc=%v msg=%q", esc, msg)
	}

	// Ghost type escapes even against Shadow Tag.
	ghost := &Combatant{ID: "p2", Species: cat.SpeciesByID[94], Nickname: "Gengar", Spd: 10, Status: "none"}
	if esc, msg := TryEscapeWild(cat, ghost, fastShadow, 1, rng); !esc || msg != "" {
		t.Fatalf("expected Ghost type to bypass Shadow Tag, got esc=%v msg=%q", esc, msg)
	}

	// Run Away escapes even against Shadow Tag.
	runner := &Combatant{ID: "p3", Species: cat.SpeciesByID[261], Nickname: "Poochyena", Spd: 10, AbilityID: "ABILITY_RUN_AWAY", Status: "none"}
	if esc, msg := TryEscapeWild(cat, runner, fastShadow, 1, rng); !esc || msg != "" {
		t.Fatalf("expected Run Away to bypass Shadow Tag, got esc=%v msg=%q", esc, msg)
	}

	// Arena Trap traps grounded targets, but NOT Flying/Levitate.
	arenaTrap := &Combatant{ID: "w2", Species: cat.SpeciesByID[328], Nickname: "Trapinch", Spd: 10, AbilityID: "ABILITY_ARENA_TRAP", Status: "none"}
	if esc, msg := TryEscapeWild(cat, slowNormal, arenaTrap, 1, rng); esc || msg == "" {
		t.Fatalf("expected Arena Trap to trap grounded Snorlax, got esc=%v msg=%q", esc, msg)
	}
	flying := &Combatant{ID: "p4", Species: cat.SpeciesByID[276], Nickname: "Taillow", Spd: 80, Status: "none"}
	if esc, msg := TryEscapeWild(cat, flying, arenaTrap, 1, rng); !esc || msg != "" {
		t.Fatalf("expected Flying type to escape Arena Trap, got esc=%v msg=%q", esc, msg)
	}

	// Magnet Pull traps Steel targets, not non-Steel.
	magPull := &Combatant{ID: "w3", Species: cat.SpeciesByID[81], Nickname: "Magnemite", Spd: 10, AbilityID: "ABILITY_MAGNET_PULL", Status: "none"}
	steel := &Combatant{ID: "p5", Species: cat.SpeciesByID[304], Nickname: "Aron", Spd: 80, Status: "none"}
	if esc, msg := TryEscapeWild(cat, steel, magPull, 1, rng); esc || msg == "" {
		t.Fatalf("expected Magnet Pull to trap Steel type, got esc=%v msg=%q", esc, msg)
	}

	// Slower target fails probabilistically on attempt 1 and always succeeds once odds >= 256.
	fastWild := &Combatant{ID: "w4", Species: cat.SpeciesByID[291], Nickname: "Ninjask", Spd: 200, Status: "none"}
	failedOnce := false
	for i := 0; i < 40; i++ {
		if esc, _ := TryEscapeWild(cat, slowNormal, fastWild, 1, rng); !esc {
			failedOnce = true
			break
		}
	}
	if !failedOnce {
		t.Fatal("expected slow player vs fast wild to fail escape at least once on attempt 1")
	}
	// Attempt 9 => (20*128)/200 + 30*9 = 12 + 270 = 282 >= 256 => guaranteed escape!
	if esc, _ := TryEscapeWild(cat, slowNormal, fastWild, 9, rng); !esc {
		t.Fatal("expected guaranteed escape once odds >= 256")
	}
}

func TestSelfDestructAndExplosionKOAttacker(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(17))

	for _, mvID := range []string{"MOVE_EXPLOSION", "MOVE_SELF_DESTRUCT", "MOVE_MISTY_EXPLOSION"} {
		mv, ok := cat.Moves[mvID]
		if !ok {
			t.Fatalf("missing move %s", mvID)
		}
		atk := &Combatant{
			ID: "a", Species: cat.SpeciesByID[101], Nickname: "Electrode", Level: 50,
			HP: 150, MaxHP: 150, Atk: 90, Def: 80, SpAtk: 90, SpDef: 80, Spd: 120, Status: "none",
		}
		def := &Combatant{
			ID: "d", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
			HP: 300, MaxHP: 300, Atk: 80, Def: 90, SpAtk: 60, SpDef: 110, Spd: 30, Status: "none",
		}
		evs := ExecuteMoveTurn(cat, atk, def, "player", "opponent", mv, rng)
		if def.HP >= def.MaxHP {
			t.Fatalf("%s expected defender to take damage, HP still %d/%d", mvID, def.HP, def.MaxHP)
		}
		if atk.HP != 0 {
			t.Fatalf("%s must KO attacker (atk.HP=0), got %d", mvID, atk.HP)
		}
		sawSelfKO := false
		for _, e := range evs {
			if e.Side == "player" && e.HPAfter == 0 {
				sawSelfKO = true
				break
			}
		}
		if !sawSelfKO {
			t.Fatalf("%s expected self-KO damage event on attacker side, events=%+v", mvID, evs)
		}
	}

	// Even against an immune Ghost-type defender, Explosion must still KO the user.
	atk := &Combatant{
		ID: "a", Species: cat.SpeciesByID[101], Nickname: "Electrode", Level: 50,
		HP: 150, MaxHP: 150, Atk: 90, Def: 80, Spd: 120, Status: "none",
	}
	ghostDef := &Combatant{
		ID: "g", Species: cat.SpeciesByID[94], Nickname: "Gengar", Level: 50,
		HP: 150, MaxHP: 150, Def: 80, Status: "none",
	}
	ExecuteMoveTurn(cat, atk, ghostDef, "player", "opponent", cat.Moves["MOVE_EXPLOSION"], rng)
	if ghostDef.HP != ghostDef.MaxHP {
		t.Fatalf("Ghost-type defender must be immune to Normal Explosion, HP=%d", ghostDef.HP)
	}
	if atk.HP != 0 {
		t.Fatalf("Explosion against Ghost-type must still KO user, got atk.HP=%d", atk.HP)
	}
}

func TestTypePowerHeldItemsBoostMatchingTypeOnly(t *testing.T) {
	cat := loadBattleCatalog(t)
	fireMv := cat.Moves["MOVE_FLAMETHROWER"]
	waterMv := cat.Moves["MOVE_SURF"]

	// Neutral attacker & defender (Normal-type so no STAB and 1.0x effectiveness for both Fire & Water).
	baseAtk := Combatant{
		ID: "a", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 200, MaxHP: 200, SpAtk: 100, Status: "none",
	}
	def := &Combatant{
		ID: "d", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 300, MaxHP: 300, SpDef: 100, Status: "none",
	}

	// Charcoal boosts Fire by 1.2x and does NOT boost Water.
	atkNoItem := baseAtk
	atkCharcoal := baseAtk
	atkCharcoal.HeldItemID = "ITEM_CHARCOAL"

	fireMultBase := computeDamageMultiplier(cat, nil, &atkNoItem, def, fireMv, "opponent", 1.0, false)
	fireMultCharcoal := computeDamageMultiplier(cat, nil, &atkCharcoal, def, fireMv, "opponent", 1.0, false)
	if math.Abs(fireMultCharcoal/fireMultBase-1.2) > 1e-6 {
		t.Fatalf("expected ITEM_CHARCOAL to multiply Fire move by 1.2x, got %.4f/%.4f", fireMultCharcoal, fireMultBase)
	}

	waterMultBase := computeDamageMultiplier(cat, nil, &atkNoItem, def, waterMv, "opponent", 1.0, false)
	waterMultCharcoal := computeDamageMultiplier(cat, nil, &atkCharcoal, def, waterMv, "opponent", 1.0, false)
	if math.Abs(waterMultCharcoal-waterMultBase) > 1e-6 {
		t.Fatalf("expected ITEM_CHARCOAL NOT to boost Water move, got %.4f vs %.4f", waterMultCharcoal, waterMultBase)
	}

	// Verify actual ComputeDamage with identical RNG seed reflects ~1.2x on Fire and exact equality on Water.
	dmgFireBase, _, _ := ComputeDamage(cat, &atkNoItem, def, fireMv, rand.New(rand.NewSource(100)))
	dmgFireBoost, _, _ := ComputeDamage(cat, &atkCharcoal, def, fireMv, rand.New(rand.NewSource(100)))
	if dmgFireBoost <= dmgFireBase {
		t.Fatalf("expected ITEM_CHARCOAL to increase Fire damage: boost=%d base=%d", dmgFireBoost, dmgFireBase)
	}
	dmgWaterBase, _, _ := ComputeDamage(cat, &atkNoItem, def, waterMv, rand.New(rand.NewSource(100)))
	dmgWaterWithCharcoal, _, _ := ComputeDamage(cat, &atkCharcoal, def, waterMv, rand.New(rand.NewSource(100)))
	if dmgWaterWithCharcoal != dmgWaterBase {
		t.Fatalf("expected ITEM_CHARCOAL not to change Water damage: with=%d base=%d", dmgWaterWithCharcoal, dmgWaterBase)
	}
}

func TestCheckTradeEvolutionWithAndWithoutHeldItem(t *testing.T) {
	cat := loadBattleCatalog(t)
	scyther := cat.SpeciesByID[123]
	haunter := cat.SpeciesByID[93]
	clamperl := cat.SpeciesByID[366]

	// Scyther without Metal Coat must NOT evolve.
	if target, consume := CheckTradeEvolution(cat, scyther, ""); target != nil || consume {
		t.Fatalf("Scyther without ITEM_METAL_COAT must not evolve, got target=%v consume=%v", target, consume)
	}
	// Scyther with wrong item must NOT evolve.
	if target, consume := CheckTradeEvolution(cat, scyther, "ITEM_KINGS_ROCK"); target != nil || consume {
		t.Fatalf("Scyther with wrong item must not evolve, got target=%v consume=%v", target, consume)
	}
	// Scyther with Metal Coat MUST evolve into Scizor (#212) and consume item.
	if target, consume := CheckTradeEvolution(cat, scyther, "ITEM_METAL_COAT"); target == nil || target.SpeciesID != 212 || !consume {
		t.Fatalf("Scyther with ITEM_METAL_COAT must evolve into Scizor (#212) with consume=true, got target=%v consume=%v", target, consume)
	}

	// Clamperl must branch cleanly based on Deep Sea Tooth vs Deep Sea Scale and not evolve empty-handed.
	if target, _ := CheckTradeEvolution(cat, clamperl, ""); target != nil {
		t.Fatalf("Clamperl without item must not evolve, got %v", target.Name)
	}
	if target, consume := CheckTradeEvolution(cat, clamperl, "ITEM_DEEP_SEA_TOOTH"); target == nil || target.SpeciesID != 367 || !consume {
		t.Fatalf("Clamperl with ITEM_DEEP_SEA_TOOTH must evolve into Huntail (#367) consume=true, got %v %v", target, consume)
	}
	if target, consume := CheckTradeEvolution(cat, clamperl, "ITEM_DEEP_SEA_SCALE"); target == nil || target.SpeciesID != 368 || !consume {
		t.Fatalf("Clamperl with ITEM_DEEP_SEA_SCALE must evolve into Gorebyss (#368) consume=true, got %v %v", target, consume)
	}

	// Haunter (plain EVO_TRADE without item) MUST evolve into Gengar (#94) with consume=false.
	if target, consume := CheckTradeEvolution(cat, haunter, ""); target == nil || target.SpeciesID != 94 || consume {
		t.Fatalf("Haunter must evolve into Gengar (#94) with consume=false, got target=%v consume=%v", target, consume)
	}
}
