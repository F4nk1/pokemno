package battle

import (
	"math"
	"math/rand"
	"regexp"
	"strconv"
	"testing"
)

func TestMagicGuardBlocksAllIndirectDamageExceptStruggle(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(42))
	alakazam := cat.SpeciesByID[65]
	snorlax := cat.SpeciesByID[143]

	// 1. End-of-turn indirect damage: burn, poison, toxic, Leech Seed, Black Sludge -> 0 damage.
	for _, st := range []string{"brn", "psn", "tox"} {
		mg := &Combatant{
			ID: "mg", Species: alakazam, Nickname: "Alakazam", Level: 50,
			HP: 150, MaxHP: 150, AbilityID: "ABILITY_MAGIC_GUARD",
			Status: st, LeechSeeded: true, HeldItemID: "ITEM_BLACK_SLUDGE",
		}
		opp := &Combatant{ID: "opp", Species: snorlax, Nickname: "Snorlax", Level: 50, HP: 100, MaxHP: 200}
		ApplyEndOfTurnEffects(cat, mg, opp, "player", "opponent")
		if mg.HP != 150 {
			t.Fatalf("Magic Guard took indirect end-of-turn damage for status=%s: HP=%d/150", st, mg.HP)
		}
		if opp.HP != 100 {
			t.Fatalf("Leech Seed should not drain HP from Magic Guard user: opp.HP=%d", opp.HP)
		}
	}

	// 2. Entry hazards (Stealth Rock + Spikes) and Sandstorm -> 0 damage.
	field := NewBattleField()
	field.Weather = "sand"
	field.WeatherTurns = 5
	field.PlayerSide.StealthRock = true
	field.PlayerSide.Spikes = 3
	mg := &Combatant{
		ID: "mg2", Species: alakazam, Nickname: "Alakazam", Level: 50,
		HP: 150, MaxHP: 150, Atk: 90, SpAtk: 130, AbilityID: "ABILITY_MAGIC_GUARD",
		HeldItemID: "ITEM_LIFE_ORB", Status: "none",
	}
	opp := &Combatant{
		ID: "opp2", Species: snorlax, Nickname: "Snorlax", Level: 50,
		HP: 300, MaxHP: 300, Def: 80, SpDef: 80,
		AbilityID: "ABILITY_ROUGH_SKIN", HeldItemID: "ITEM_ROCKY_HELMET", Status: "none",
	}
	ApplySwitchInHazardsAndAbilities(cat, field, mg, opp, "player", "opponent")
	TickFieldEndOfTurn(field, mg, opp)
	if mg.HP != 150 {
		t.Fatalf("Magic Guard took hazard/sandstorm damage: HP=%d/150", mg.HP)
	}

	// 3. Contact recoil (Rough Skin + Rocky Helmet), Double-Edge recoil, and Life Orb -> 0 damage.
	ExecuteMoveTurn(cat, mg, opp, "player", "opponent", cat.Moves["MOVE_DOUBLE_EDGE"], rng)
	if mg.HP != 150 {
		t.Fatalf("Magic Guard took recoil/contact/Life Orb damage: HP=%d/150", mg.HP)
	}

	// 4. Struggle recoil MUST still damage Magic Guard user.
	ExecuteMoveTurn(cat, mg, opp, "player", "opponent", StruggleMove(cat), rng)
	if mg.HP >= 150 {
		t.Fatalf("Struggle recoil must bypass Magic Guard, HP still %d/150", mg.HP)
	}
}

func TestSheerForceBoostsDamageSuppressesSecondaryAndLifeOrb(t *testing.T) {
	cat := loadBattleCatalog(t)
	flamethrower := cat.Moves["MOVE_FLAMETHROWER"]
	if flamethrower.AdditionalChance != 10 {
		t.Fatalf("expected MOVE_FLAMETHROWER AdditionalChance=10, got %d", flamethrower.AdditionalChance)
	}

	baseAtk := Combatant{
		ID: "a", Species: cat.SpeciesByID[34], Nickname: "Nidoking", Level: 50,
		HP: 160, MaxHP: 160, SpAtk: 110, HeldItemID: "ITEM_LIFE_ORB", Status: "none",
	}
	sfAtk := baseAtk
	sfAtk.AbilityID = "ABILITY_SHEER_FORCE"

	def := &Combatant{
		ID: "d", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 300, MaxHP: 300, SpDef: 110, Status: "none",
	}

	// Verify 1.3x effective power boost.
	pBase := computeEffectivePower(cat, &baseAtk, def, flamethrower)
	pSF := computeEffectivePower(cat, &sfAtk, def, flamethrower)
	if math.Abs(pSF/pBase-1.3) > 1e-6 {
		t.Fatalf("expected Sheer Force 1.3x power boost, got %.4f/%.4f", pSF, pBase)
	}

	// Across 200 hits, Sheer Force must NEVER inflict burn AND NEVER lose HP to Life Orb.
	rng := rand.New(rand.NewSource(99))
	for i := 0; i < 200; i++ {
		sfAtk.HP = sfAtk.MaxHP
		def.HP = def.MaxHP
		def.Status = "none"
		ExecuteMoveTurn(cat, &sfAtk, def, "player", "opponent", flamethrower, rng)
		if def.Status != "none" {
			t.Fatalf("Sheer Force failed to suppress Flamethrower burn on trial %d", i)
		}
		if sfAtk.HP != sfAtk.MaxHP {
			t.Fatalf("Sheer Force failed to suppress Life Orb recoil on trial %d: HP=%d/%d", i, sfAtk.HP, sfAtk.MaxHP)
		}
	}

	// Non-eligible move (Tackle, no secondary) still takes Life Orb recoil.
	sfAtk.HP = sfAtk.MaxHP
	def.HP = def.MaxHP
	ExecuteMoveTurn(cat, &sfAtk, def, "player", "opponent", cat.Moves["MOVE_TACKLE"], rng)
	if sfAtk.HP >= sfAtk.MaxHP {
		t.Fatalf("Life Orb should still recoil on moves without Sheer Force secondary effect, HP=%d/%d", sfAtk.HP, sfAtk.MaxHP)
	}
}

func TestClearBodyBlocksOpponentDropsAllowsSelfDrops(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(11))
	metagross := &Combatant{
		ID: "m", Species: cat.SpeciesByID[376], Nickname: "Metagross", Level: 50,
		HP: 180, MaxHP: 180, Atk: 140, Def: 130, SpAtk: 100, SpDef: 100, Spd: 90,
		AbilityID: "ABILITY_CLEAR_BODY", Status: "none",
	}
	intimidator := &Combatant{
		ID: "g", Species: cat.SpeciesByID[130], Nickname: "Gyarados", Level: 50,
		HP: 180, MaxHP: 180, AbilityID: "ABILITY_INTIMIDATE", Status: "none",
	}

	// 1. Intimidate blocked.
	field := NewBattleField()
	TriggerEntryAbilityWithField(cat, field, intimidator, metagross, "opponent", "player")
	if metagross.Stages.Atk != 0 {
		t.Fatalf("Clear Body must block Intimidate, got Atk stage=%d", metagross.Stages.Atk)
	}

	// 2. Opponent stat-lowering move (Growl) blocked.
	ExecuteMoveTurnWithField(cat, field, intimidator, metagross, "opponent", "player", cat.Moves["MOVE_GROWL"], rng)
	if metagross.Stages.Atk != 0 {
		t.Fatalf("Clear Body must block Growl, got Atk stage=%d", metagross.Stages.Atk)
	}

	// 3. Sticky Web speed drop blocked.
	field.PlayerSide.StickyWeb = true
	ApplySwitchInHazardsAndAbilities(cat, field, metagross, intimidator, "player", "opponent")
	if metagross.Stages.Spd != 0 {
		t.Fatalf("Clear Body must block Sticky Web, got Spd stage=%d", metagross.Stages.Spd)
	}

	// 4. Self-inflicted drop (Shell Smash) MUST still lower Def & SpDef while raising offenses.
	ExecuteMoveTurnWithField(cat, field, metagross, intimidator, "player", "opponent", cat.Moves["MOVE_SHELL_SMASH"], rng)
	if metagross.Stages.Def != -1 || metagross.Stages.SpDef != -1 || metagross.Stages.Atk != 2 {
		t.Fatalf("Clear Body must allow self-inflicted Shell Smash drops, got stages=%+v", metagross.Stages)
	}
}

func TestFlashFireAbsorbsFireAndBoostsNextFireMove(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(7))
	arcanine := &Combatant{
		ID: "arc", Species: cat.SpeciesByID[59], Nickname: "Arcanine", Level: 50,
		HP: 170, MaxHP: 170, SpAtk: 110, SpDef: 90, AbilityID: "ABILITY_FLASH_FIRE", Status: "none",
	}
	opp := &Combatant{
		ID: "opp", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 300, MaxHP: 300, SpAtk: 100, SpDef: 110, Status: "none",
	}
	fireMv := cat.Moves["MOVE_FLAMETHROWER"]

	dmgBefore, _, _ := ComputeDamage(cat, arcanine, opp, fireMv, rand.New(rand.NewSource(55)))

	// Opponent hits Arcanine with Flamethrower -> absorbed, 0 damage, FlashFireBoost activated.
	ExecuteMoveTurn(cat, opp, arcanine, "opponent", "player", fireMv, rng)
	if arcanine.HP != 170 || !arcanine.FlashFireBoost {
		t.Fatalf("expected Flash Fire to absorb Fire move and activate boost, HP=%d boost=%v", arcanine.HP, arcanine.FlashFireBoost)
	}

	dmgAfter, _, _ := ComputeDamage(cat, arcanine, opp, fireMv, rand.New(rand.NewSource(55)))
	ratio := float64(dmgAfter) / float64(dmgBefore)
	if ratio < 1.4 || ratio > 1.6 {
		t.Fatalf("expected ~1.5x Fire damage after Flash Fire boost, got %d/%d (%.2fx)", dmgAfter, dmgBefore, ratio)
	}

	// Switching clears FlashFireBoost.
	arcanine.ClearSwitchVolatiles()
	if arcanine.FlashFireBoost {
		t.Fatal("expected ClearSwitchVolatiles to reset FlashFireBoost")
	}
}

func TestDrySkinFireWeaknessAndWeatherTicks(t *testing.T) {
	cat := loadBattleCatalog(t)
	fireMv := cat.Moves["MOVE_FLAMETHROWER"]

	atk := &Combatant{
		ID: "a", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 200, MaxHP: 200, SpAtk: 100, Status: "none",
	}
	baseDef := Combatant{
		ID: "d", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 160, MaxHP: 160, SpDef: 100, Status: "none",
	}
	dryDef := baseDef
	dryDef.AbilityID = "ABILITY_DRY_SKIN"

	// 1. 1.25x damage taken from Fire moves.
	mBase := computeDamageMultiplier(cat, nil, atk, &baseDef, fireMv, "opponent", 1.0, false)
	mDry := computeDamageMultiplier(cat, nil, atk, &dryDef, fireMv, "opponent", 1.0, false)
	if math.Abs(mDry/mBase-1.25) > 1e-6 {
		t.Fatalf("expected Dry Skin 1.25x Fire multiplier, got %.4f/%.4f", mDry, mBase)
	}

	// 2. Rain heals 1/8 MaxHP (20 HP).
	field := NewBattleField()
	field.Weather = "rain"
	field.WeatherTurns = 5
	dryDef.HP = 100
	TickFieldEndOfTurn(field, &dryDef, atk)
	if dryDef.HP != 120 {
		t.Fatalf("expected Dry Skin to heal 1/8 MaxHP (+20) in rain, got HP=%d", dryDef.HP)
	}

	// 3. Sun drains 1/8 MaxHP (-20 HP).
	field.Weather = "sun"
	field.WeatherTurns = 5
	TickFieldEndOfTurn(field, &dryDef, atk)
	if dryDef.HP != 100 {
		t.Fatalf("expected Dry Skin to lose 1/8 MaxHP (-20) in sun, got HP=%d", dryDef.HP)
	}
}

func TestOvercoatBlocksPowderMovesAndSandstorm(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(21))
	atk := &Combatant{ID: "a", Species: cat.SpeciesByID[47], Nickname: "Parasect", Level: 50, HP: 150, MaxHP: 150}
	def := &Combatant{
		ID: "d", Species: cat.SpeciesByID[579], Nickname: "Reuniclus", Level: 50,
		HP: 200, MaxHP: 200, AbilityID: "ABILITY_OVERCOAT", Status: "none",
	}

	for _, mvID := range []string{"MOVE_SPORE", "MOVE_SLEEP_POWDER", "MOVE_STUN_SPORE", "MOVE_POISON_POWDER"} {
		def.Status = "none"
		ExecuteMoveTurn(cat, atk, def, "player", "opponent", cat.Moves[mvID], rng)
		if def.Status != "none" {
			t.Fatalf("Overcoat must block %s, got status=%q", mvID, def.Status)
		}
	}

	field := NewBattleField()
	field.Weather = "sand"
	field.WeatherTurns = 5
	TickFieldEndOfTurn(field, def, atk)
	if def.HP != 200 {
		t.Fatalf("Overcoat must block Sandstorm damage, got HP=%d/200", def.HP)
	}
}

func TestPranksterFailsAgainstDarkTypeAndWorksOtherwise(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(33))

	prankster := &Combatant{
		ID: "p", Species: cat.SpeciesByID[302], Nickname: "Sableye", Level: 50,
		HP: 140, MaxHP: 140, Spd: 50, AbilityID: "ABILITY_PRANKSTER", Status: "none",
	}
	darkOpp := &Combatant{
		ID: "d", Species: cat.SpeciesByID[197], Nickname: "Umbreon", Level: 50,
		HP: 180, MaxHP: 180, Spd: 100, Status: "none",
	}
	normalOpp := &Combatant{
		ID: "n", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50,
		HP: 220, MaxHP: 220, Spd: 100, Status: "none",
	}

	// Opponent-targeting status move fails vs Dark type.
	tWave := cat.Moves["MOVE_THUNDER_WAVE"]
	ExecuteMoveTurn(cat, prankster, darkOpp, "player", "opponent", tWave, rng)
	if darkOpp.Status != "none" {
		t.Fatalf("Prankster Thunder Wave must fail against Dark-type Umbreon, got status=%q", darkOpp.Status)
	}

	// Opponent-targeting status move succeeds vs non-Dark type and gains +1 priority.
	if !PlayerGoesFirstWithField(cat, nil, prankster, normalOpp, tWave, cat.Moves["MOVE_TACKLE"], rng) {
		t.Fatal("Prankster must grant +1 priority to status moves")
	}
	ExecuteMoveTurn(cat, prankster, normalOpp, "player", "opponent", tWave, rng)
	if normalOpp.Status != "par" {
		t.Fatalf("Prankster Thunder Wave must paralyze non-Dark Snorlax, got status=%q", normalOpp.Status)
	}

	// Self-targeting status move (Calm Mind) STILL works vs Dark-type opponent and gains +1 priority.
	calmMind := cat.Moves["MOVE_CALM_MIND"]
	if !PlayerGoesFirstWithField(cat, nil, prankster, darkOpp, calmMind, cat.Moves["MOVE_TACKLE"], rng) {
		t.Fatal("Prankster must grant +1 priority to self-buff status moves")
	}
	ExecuteMoveTurn(cat, prankster, darkOpp, "player", "opponent", calmMind, rng)
	if prankster.Stages.SpAtk != 1 || prankster.Stages.SpDef != 1 {
		t.Fatalf("Prankster Calm Mind must boost user even against Dark opponent, got stages=%+v", prankster.Stages)
	}
}

func TestMultiHitTwoToFiveAndStopsOnKO(t *testing.T) {
	cat := loadBattleCatalog(t)
	hitRe := regexp.MustCompile(`Golpeó (\d+) veces`)

	for _, mvID := range []string{"MOVE_BULLET_SEED", "MOVE_PIN_MISSILE"} {
		mv := cat.Moves[mvID]
		if !mv.MultiHit && mv.Effect != "EFFECT_MULTI_HIT" {
			t.Fatalf("expected %s to be marked multiHit/EFFECT_MULTI_HIT, got %+v", mvID, mv)
		}
		rng := rand.New(rand.NewSource(1234))
		seenCounts := map[int]bool{}
		for i := 0; i < 150; i++ {
			atk := &Combatant{ID: "a", Species: cat.SpeciesByID[286], Nickname: "Breloom", Level: 50, HP: 150, MaxHP: 150, Atk: 80}
			def := &Combatant{ID: "d", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50, HP: 900, MaxHP: 900, Def: 120}
			evs := ExecuteMoveTurn(cat, atk, def, "player", "opponent", mv, rng)
			if len(evs) > 0 && evs[0].Kind == "miss" {
				continue
			}
			m := hitRe.FindStringSubmatch(evs[0].Text)
			if len(m) != 2 {
				t.Fatalf("%s did not hit multiple times: %q", mvID, evs[0].Text)
			}
			n, _ := strconv.Atoi(m[1])
			if n < 2 || n > 5 {
				t.Fatalf("%s hit count out of [2,5]: %d", mvID, n)
			}
			seenCounts[n] = true
		}
		for _, want := range []int{2, 3, 4, 5} {
			if !seenCounts[want] {
				t.Fatalf("%s never rolled %d hits across 120 trials (seen=%v)", mvID, want, seenCounts)
			}
		}

		// Stops immediately on KO (1 HP defender -> 1 hit, no "Golpeó N veces").
		atk := &Combatant{ID: "a", Species: cat.SpeciesByID[286], Nickname: "Breloom", Level: 50, HP: 150, MaxHP: 150, Atk: 120}
		fragile := &Combatant{ID: "d", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50, HP: 1, MaxHP: 200, Def: 60}
		evs := ExecuteMoveTurn(cat, atk, fragile, "player", "opponent", mv, rand.New(rand.NewSource(1)))
		if fragile.HP != 0 {
			t.Fatalf("expected 1 HP target to faint, HP=%d", fragile.HP)
		}
		if hitRe.MatchString(evs[0].Text) {
			t.Fatalf("multi-hit should stop after 1 hit when target faints, got %q", evs[0].Text)
		}
	}
}

func TestFixedHPDamageMovesAndTypeImmunity(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(7))
	atk := &Combatant{ID: "a", Species: cat.SpeciesByID[149], Nickname: "Dragonite", Level: 50, HP: 180, MaxHP: 180, Atk: 150}

	// Dragon Rage deals exactly 40 HP to non-Fairy targets.
	snorlax := &Combatant{ID: "s", Species: cat.SpeciesByID[143], Nickname: "Snorlax", Level: 50, HP: 200, MaxHP: 200, Def: 120}
	ExecuteMoveTurn(cat, atk, snorlax, "player", "opponent", cat.Moves["MOVE_DRAGON_RAGE"], rng)
	if snorlax.HP != 160 {
		t.Fatalf("expected MOVE_DRAGON_RAGE to deal exactly 40 HP (200->160), got %d", snorlax.HP)
	}

	// Sonic Boom deals exactly 20 HP to non-Ghost targets.
	ExecuteMoveTurn(cat, atk, snorlax, "player", "opponent", cat.Moves["MOVE_SONIC_BOOM"], rng)
	if snorlax.HP != 140 {
		t.Fatalf("expected MOVE_SONIC_BOOM to deal exactly 20 HP (160->140), got %d", snorlax.HP)
	}

	// Ghost is immune to Sonic Boom.
	gengar := &Combatant{ID: "g", Species: cat.SpeciesByID[94], Nickname: "Gengar", Level: 50, HP: 150, MaxHP: 150}
	ExecuteMoveTurn(cat, atk, gengar, "player", "opponent", cat.Moves["MOVE_SONIC_BOOM"], rng)
	if gengar.HP != 150 {
		t.Fatalf("Ghost-type Gengar must be immune to MOVE_SONIC_BOOM, got HP=%d", gengar.HP)
	}
}

func TestNewWildCombatantRollsHiddenAbilityAndPreservesSlotOnEvolution(t *testing.T) {
	cat := loadBattleCatalog(t)
	poochyena := cat.SpeciesByID[261]
	mightyena := cat.SpeciesByID[262]
	if poochyena == nil || len(poochyena.Abilities) < 3 || poochyena.Abilities[2] != "ABILITY_RATTLED" {
		t.Fatalf("expected Poochyena (#261) to have Hidden Ability ABILITY_RATTLED at slot 2, got %+v", poochyena.Abilities)
	}

	rng := rand.New(rand.NewSource(2026))
	haCount := 0
	const trials = 400
	for i := 0; i < trials; i++ {
		w := NewWildCombatant(cat, poochyena, 5, false, rng)
		if w.AbilitySlot == 2 {
			if w.AbilityID != "ABILITY_RATTLED" {
				t.Fatalf("slot 2 ability mismatch: got %q", w.AbilityID)
			}
			haCount++
		}
	}
	if haCount == 0 {
		t.Fatalf("expected NewWildCombatant to roll Hidden Ability (slot 2) at least once in %d trials", trials)
	}

	// Evolving Poochyena with AbilitySlot=2 (Rattled) must preserve Hidden Ability slot 2 (Moxie) on Mightyena.
	evolvedAb := EvolvedAbilityWithSlot(poochyena, mightyena, "ABILITY_RATTLED", 2)
	if evolvedAb != "ABILITY_MOXIE" {
		t.Fatalf("expected HA slot 2 preserved on evolution as ABILITY_MOXIE, got %q", evolvedAb)
	}
}

func TestRollIVsWithGuaranteed31(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(777))

	count31 := func(ivs []int) int {
		n := 0
		for _, v := range ivs {
			if v < 0 || v > 31 {
				t.Fatalf("IV out of [0,31]: %d", v)
			}
			if v == 31 {
				n++
			}
		}
		return n
	}

	for i := 0; i < 200; i++ {
		iv := RollIVsWithGuaranteed31(rng, 3)
		n := count31([]int{iv.HP, iv.Atk, iv.Def, iv.SpAtk, iv.SpDef, iv.Spd})
		if n < 3 {
			t.Fatalf("trial %d: expected >=3 IVs at 31, got %d (%+v)", i, n, iv)
		}
	}

	all6 := RollIVsWithGuaranteed31(rng, 6)
	if count31([]int{all6.HP, all6.Atk, all6.Def, all6.SpAtk, all6.SpDef, all6.Spd}) != 6 {
		t.Fatalf("expected all 6 IVs at 31, got %+v", all6)
	}

	// NewStaticCombatant propagates 3 guaranteed 31 IVs for Rayquaza.
	ray := NewStaticCombatant(cat, cat.SpeciesByID[384], 70, false, 3, rng)
	if count31([]int{ray.IVs.HP, ray.IVs.Atk, ray.IVs.Def, ray.IVs.SpAtk, ray.IVs.SpDef, ray.IVs.Spd}) < 3 {
		t.Fatalf("expected Rayquaza static combatant to have >=3 IVs at 31, got %+v", ray.IVs)
	}
}
