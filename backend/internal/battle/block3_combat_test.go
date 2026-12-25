package battle

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

func loadTestCatalog(t *testing.T) *gamedata.Catalog {
	t.Helper()
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}

func makeBlock3Mon(cat *gamedata.Catalog, speciesID int, name string, ability string, item string, maxHP int, types []string) *Combatant {
	sp := cat.SpeciesByID[speciesID]
	if sp == nil {
		sp = &gamedata.Species{SpeciesID: speciesID, Name: name, Types: types}
	} else if len(types) > 0 {
		cp := *sp
		cp.Types = types
		sp = &cp
	}
	return &Combatant{
		ID:         name,
		Species:    sp,
		Nickname:   name,
		Level:      50,
		HP:         maxHP,
		MaxHP:      maxHP,
		Atk:        120,
		Def:        100,
		SpAtk:      120,
		SpDef:      100,
		Spd:        100,
		AbilityID:  ability,
		HeldItemID: item,
		Status:     "none",
	}
}

func TestTwoTurnFlySemiInvulnerabilityAndRecharge(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(42))
	field := NewBattleField()

	swellow := makeBlock3Mon(cat, 277, "Swellow", "ABILITY_GUTS", "", 200, []string{"TYPE_NORMAL", "TYPE_FLYING"})
	swellow.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_FLY", PP: 15, MaxPP: 15}}
	target := makeBlock3Mon(cat, 289, "Slaking", "ABILITY_NONE", "", 300, []string{"TYPE_NORMAL"})

	// Turn 1: ResolveTurnMove deducts 1 PP, ExecuteMoveTurn sets ChargingMoveID & SemiInvulnState="air" with 0 dmg.
	mv1, errMsg := ResolveTurnMove(cat, swellow, 0)
	if errMsg != "" || swellow.Moves[0].PP != 14 {
		t.Fatalf("expected Fly Turn 1 PP 14, err=%q pp=%d", errMsg, swellow.Moves[0].PP)
	}
	evs := ExecuteMoveTurnWithField(cat, field, swellow, target, "player", "opponent", mv1, rng)
	if swellow.ChargingMoveID != "MOVE_FLY" || swellow.SemiInvulnState != "air" || target.HP != 300 {
		t.Fatalf("expected air semi-invuln charge with no damage, got charge=%q state=%q hp=%d evs=%+v",
			swellow.ChargingMoveID, swellow.SemiInvulnState, target.HP, evs)
	}

	// Normal attack misses airborne target.
	hpBefore := swellow.HP
	missEvs := ExecuteMoveTurnWithField(cat, field, target, swellow, "opponent", "player", cat.Moves["MOVE_TACKLE"], rng)
	if swellow.HP != hpBefore || len(missEvs) == 0 || missEvs[0].Kind != "miss" {
		t.Fatalf("expected Tackle to miss airborne Swellow, got hp=%d evs=%+v", swellow.HP, missEvs)
	}

	// Thunder hits airborne target!
	thunder := cat.Moves["MOVE_THUNDER"]
	thunder.Accuracy = 100
	ExecuteMoveTurnWithField(cat, field, target, swellow, "opponent", "player", thunder, rng)
	if swellow.HP >= hpBefore {
		t.Fatalf("expected Thunder to hit airborne Swellow, hp remained %d", swellow.HP)
	}

	// No Guard also hits airborne target even with normal move.
	swellow.HP = swellow.MaxHP
	noGuardAttacker := makeBlock3Mon(cat, 68, "Machamp", "ABILITY_NO_GUARD", "", 200, []string{"TYPE_FIGHTING"})
	ExecuteMoveTurnWithField(cat, field, noGuardAttacker, swellow, "opponent", "player", cat.Moves["MOVE_TACKLE"], rng)
	if swellow.HP >= swellow.MaxHP {
		t.Fatalf("expected No Guard Tackle to hit airborne Swellow, hp=%d", swellow.HP)
	}

	// Turn 2: ResolveTurnMove forces MOVE_FLY WITHOUT spending extra PP, lands damage, and clears charge state.
	mv2, _ := ResolveTurnMove(cat, swellow, 0)
	if swellow.Moves[0].PP != 14 {
		t.Fatalf("expected Turn 2 of Fly not to spend extra PP, got %d", swellow.Moves[0].PP)
	}
	ExecuteMoveTurnWithField(cat, field, swellow, target, "player", "opponent", mv2, rng)
	if swellow.ChargingMoveID != "" || swellow.SemiInvulnState != "" || target.HP >= 300 {
		t.Fatalf("expected Fly Turn 2 to hit and clear state, got charge=%q state=%q targetHP=%d",
			swellow.ChargingMoveID, swellow.SemiInvulnState, target.HP)
	}

	// Hyper Beam recharge: sets MustRecharge=true on hit, next turn skips attack without consuming PP.
	target.HP = 300
	swellow.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_HYPER_BEAM", PP: 5, MaxPP: 5}}
	hbMv, _ := ResolveTurnMove(cat, swellow, 0)
	ExecuteMoveTurnWithField(cat, field, swellow, target, "player", "opponent", hbMv, rng)
	if !swellow.MustRecharge || target.HP >= 300 {
		t.Fatalf("expected Hyper Beam to deal damage and set MustRecharge=true, recharge=%v hp=%d", swellow.MustRecharge, target.HP)
	}
	hpAfterHB := target.HP
	rechMv, _ := ResolveTurnMove(cat, swellow, 0)
	if swellow.Moves[0].PP != 4 {
		t.Fatalf("expected recharge turn not to spend PP, got %d", swellow.Moves[0].PP)
	}
	rechEvs := ExecuteMoveTurnWithField(cat, field, swellow, target, "player", "opponent", rechMv, rng)
	if swellow.MustRecharge || target.HP != hpAfterHB || len(rechEvs) == 0 || !strings.Contains(rechEvs[0].Text, "recargar") {
		t.Fatalf("expected recharge turn to skip attack and emit recharge message, got recharge=%v hp=%d evs=%+v",
			swellow.MustRecharge, target.HP, rechEvs)
	}
}

func TestSolarBeamSunRainAndPowerHerb(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(7))
	solar := cat.Moves["MOVE_SOLAR_BEAM"]

	// Normal weather: charges Turn 1, fires Turn 2.
	atk := makeBlock3Mon(cat, 3, "Venusaur", "ABILITY_OVERGROW", "", 200, []string{"TYPE_GRASS", "TYPE_POISON"})
	def := makeBlock3Mon(cat, 143, "Snorlax", "ABILITY_IMMUNITY", "", 400, []string{"TYPE_NORMAL"})
	field := NewBattleField()
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", solar, rng)
	if atk.ChargingMoveID != "MOVE_SOLAR_BEAM" || def.HP != 400 {
		t.Fatalf("expected Solar Beam to charge in neutral weather, charge=%q defHP=%d", atk.ChargingMoveID, def.HP)
	}
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", solar, rng)
	neutralDmg := 400 - def.HP
	if neutralDmg <= 0 || atk.ChargingMoveID != "" {
		t.Fatalf("expected Solar Beam Turn 2 to deal damage, dmg=%d", neutralDmg)
	}

	// Sun weather: fires in 1 turn with no charge!
	def.HP = 400
	field.Weather = "sun"
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", solar, rng)
	if atk.ChargingMoveID != "" || def.HP >= 400 {
		t.Fatalf("expected Solar Beam to fire in 1 turn under sun, charge=%q defHP=%d", atk.ChargingMoveID, def.HP)
	}

	// Rain + Power Herb: consumes Power Herb, fires in 1 turn, and deals ~0.5x damage compared to neutral.
	atk.HeldItemID = "ITEM_POWER_HERB"
	def.HP = 400
	field.Weather = "rain"
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", solar, rng)
	rainDmg := 400 - def.HP
	if atk.HeldItemID != "" || atk.ChargingMoveID != "" || rainDmg <= 0 {
		t.Fatalf("expected Power Herb to fire Solar Beam in 1 turn, item=%q charge=%q rainDmg=%d", atk.HeldItemID, atk.ChargingMoveID, rainDmg)
	}
	if rainDmg*100 > neutralDmg*65 {
		t.Fatalf("expected Solar Beam under rain to be ~0.5x neutral damage (rain=%d neutral=%d)", rainDmg, neutralDmg)
	}
}

func TestSubstituteEncoreYawnWishHazeHealBellSynthesisRoost(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(11))
	field := NewBattleField()

	// 1. Substitute absorbs damage & blocks opponent status; sound move bypasses.
	user := makeBlock3Mon(cat, 254, "Sceptile", "ABILITY_OVERGROW", "", 200, []string{"TYPE_GRASS"})
	foe := makeBlock3Mon(cat, 289, "Slaking", "ABILITY_NONE", "", 300, []string{"TYPE_NORMAL"})
	ExecuteMoveTurnWithField(cat, field, user, foe, "player", "opponent", cat.Moves["MOVE_SUBSTITUTE"], rng)
	if user.HP != 150 || user.SubstituteHP != 50 {
		t.Fatalf("expected Substitute to cost 50 HP and set SubstituteHP=50, got hp=%d sub=%d", user.HP, user.SubstituteHP)
	}
	// Toxic is blocked by Substitute.
	tox := cat.Moves["MOVE_TOXIC"]
	tox.Accuracy = 100
	ExecuteMoveTurnWithField(cat, field, foe, user, "opponent", "player", tox, rng)
	if user.Status != "none" {
		t.Fatalf("expected Substitute to block Toxic, got status=%s", user.Status)
	}
	// Direct damaging move breaks Substitute without spilling into user.HP.
	ExecuteMoveTurnWithField(cat, field, foe, user, "opponent", "player", cat.Moves["MOVE_HYPER_BEAM"], rng)
	if user.SubstituteHP != 0 || user.HP != 150 {
		t.Fatalf("expected Substitute to absorb all excess damage (hp stays 150, sub=0), got hp=%d sub=%d", user.HP, user.SubstituteHP)
	}
	// Sound move bypasses Substitute.
	foe.MustRecharge = false
	ExecuteMoveTurnWithField(cat, field, user, foe, "player", "opponent", cat.Moves["MOVE_SUBSTITUTE"], rng)
	hpBeforeVoice := user.HP
	ExecuteMoveTurnWithField(cat, field, foe, user, "opponent", "player", cat.Moves["MOVE_HYPER_VOICE"], rng)
	if user.HP >= hpBeforeVoice || user.SubstituteHP == 0 {
		t.Fatalf("expected Hyper Voice (sound) to bypass Substitute, hp=%d (was %d) sub=%d", user.HP, hpBeforeVoice, user.SubstituteHP)
	}

	// 2. Encore forces repetition for 3 turns.
	foe.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_SWORDS_DANCE", PP: 20, MaxPP: 20},
		{Slot: 1, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35},
	}
	ExecuteMoveTurnWithField(cat, field, foe, user, "opponent", "player", cat.Moves["MOVE_SWORDS_DANCE"], rng)
	ExecuteMoveTurnWithField(cat, field, user, foe, "player", "opponent", cat.Moves["MOVE_ENCORE"], rng)
	if foe.EncoreMoveID != "MOVE_SWORDS_DANCE" || foe.EncoreTurns != 3 {
		t.Fatalf("expected Encore lock on MOVE_SWORDS_DANCE for 3 turns, got %q (%d)", foe.EncoreMoveID, foe.EncoreTurns)
	}
	forcedMv, _ := ResolveTurnMove(cat, foe, 1) // requested Tackle, must get Swords Dance
	if forcedMv.MoveID != "MOVE_SWORDS_DANCE" {
		t.Fatalf("expected Encore to force MOVE_SWORDS_DANCE, got %q", forcedMv.MoveID)
	}
	for i := 0; i < 3; i++ {
		ApplyEndOfTurnEffects(cat, foe, user, "opponent", "player")
	}
	if foe.EncoreTurns != 0 || foe.EncoreMoveID != "" {
		t.Fatalf("expected Encore to expire after 3 turns, got %q (%d)", foe.EncoreMoveID, foe.EncoreTurns)
	}

	// 3. Yawn sleeps at end of NEXT turn (2 -> 1 awake, 1 -> 0 asleep).
	foe.Status = "none"
	ExecuteMoveTurnWithField(cat, field, user, foe, "player", "opponent", cat.Moves["MOVE_YAWN"], rng)
	if foe.YawnTurns != 2 || foe.Status != "none" {
		t.Fatalf("expected YawnTurns=2 immediately, got %d status=%s", foe.YawnTurns, foe.Status)
	}
	ApplyEndOfTurnEffects(cat, foe, user, "opponent", "player")
	if foe.Status != "none" || foe.YawnTurns != 1 {
		t.Fatalf("expected foe still awake after turn 1 of Yawn, got status=%s yawn=%d", foe.Status, foe.YawnTurns)
	}
	ApplyEndOfTurnEffects(cat, foe, user, "opponent", "player")
	if foe.Status != "slp" || foe.YawnTurns != 0 {
		t.Fatalf("expected foe asleep after turn 2 of Yawn, got status=%s yawn=%d", foe.Status, foe.YawnTurns)
	}

	// 4. Wish heals switched-in teammate at end of next turn.
	wishUser := makeBlock3Mon(cat, 242, "Blissey", "ABILITY_NATURAL_CURE", "", 400, []string{"TYPE_NORMAL"})
	teammate := makeBlock3Mon(cat, 257, "Blaziken", "ABILITY_BLAZE", "", 200, []string{"TYPE_FIRE", "TYPE_FIGHTING"})
	teammate.HP = 40
	field = NewBattleField()
	ExecuteMoveTurnWithField(cat, field, wishUser, foe, "player", "opponent", cat.Moves["MOVE_WISH"], rng)
	TickFieldEndOfTurn(field, wishUser, foe) // 2 -> 1
	if teammate.HP != 40 {
		t.Fatalf("Wish should not heal on turn 1, teammate HP=%d", teammate.HP)
	}
	TickFieldEndOfTurn(field, teammate, foe) // 1 -> 0 heals switched-in teammate by 400/2 = 200 (capped at 200)!
	if teammate.HP != 200 {
		t.Fatalf("expected Wish to heal switched-in teammate to full 200 HP, got %d", teammate.HP)
	}

	// 5. Haze resets stages of both combatants ignoring Clear Body & Substitute.
	cbMon := makeBlock3Mon(cat, 376, "Metagross", "ABILITY_CLEAR_BODY", "", 200, []string{"TYPE_STEEL", "TYPE_PSYCHIC"})
	cbMon.Stages.Atk = 3
	cbMon.SubstituteHP = 50
	user.Stages.SpAtk = 4
	ExecuteMoveTurnWithField(cat, field, user, cbMon, "player", "opponent", cat.Moves["MOVE_HAZE"], rng)
	if cbMon.Stages.Atk != 0 || user.Stages.SpAtk != 0 {
		t.Fatalf("expected Haze to reset both sides' stages, got user=%+v cbMon=%+v", user.Stages, cbMon.Stages)
	}

	// 6. Heal Bell cures active AND benched party members.
	benched := makeBlock3Mon(cat, 260, "Swampert", "ABILITY_TORRENT", "", 200, []string{"TYPE_WATER", "TYPE_GROUND"})
	benched.Status = "par"
	wishUser.Status = "brn"
	field.PlayerParty = []*Combatant{wishUser, benched}
	ExecuteMoveTurnWithField(cat, field, wishUser, foe, "player", "opponent", cat.Moves["MOVE_HEAL_BELL"], rng)
	if wishUser.Status != "none" || benched.Status != "none" {
		t.Fatalf("expected Heal Bell to cure active & bench, got active=%s bench=%s", wishUser.Status, benched.Status)
	}

	// 7. Synthesis heals 2/3 under sun vs 1/4 under rain.
	sunMon := makeBlock3Mon(cat, 3, "Venusaur", "ABILITY_OVERGROW", "", 300, []string{"TYPE_GRASS", "TYPE_POISON"})
	sunMon.HP = 50
	field.Weather = "sun"
	ExecuteMoveTurnWithField(cat, field, sunMon, foe, "player", "opponent", cat.Moves["MOVE_SYNTHESIS"], rng)
	if sunMon.HP != 250 { // 50 + 200
		t.Fatalf("expected Synthesis under sun to heal 2/3 (200 -> 250), got %d", sunMon.HP)
	}
	sunMon.HP = 50
	field.Weather = "rain"
	ExecuteMoveTurnWithField(cat, field, sunMon, foe, "player", "opponent", cat.Moves["MOVE_SYNTHESIS"], rng)
	if sunMon.HP != 125 { // 50 + 75
		t.Fatalf("expected Synthesis under rain to heal 1/4 (75 -> 125), got %d", sunMon.HP)
	}

	// 8. Roost removes TYPE_FLYING for the rest of the turn (Ground hits!), then restores it at end of turn.
	field.Weather = "none"
	foe.Status = "none"
	foe.SleepTurns = 0
	bird := makeBlock3Mon(cat, 277, "Swellow", "ABILITY_GUTS", "", 200, []string{"TYPE_NORMAL", "TYPE_FLYING"})
	bird.HP = 80
	ExecuteMoveTurnWithField(cat, field, bird, foe, "player", "opponent", cat.Moves["MOVE_ROOST"], rng)
	if bird.HP != 180 || !bird.Roosted || hasType(bird, "TYPE_FLYING") {
		t.Fatalf("expected Roost to heal to 180 and remove TYPE_FLYING, got hp=%d roosted=%v types=%v", bird.HP, bird.Roosted, bird.EffectiveTypes())
	}
	ExecuteMoveTurnWithField(cat, field, foe, bird, "opponent", "player", cat.Moves["MOVE_EARTHQUAKE"], rng)
	if bird.HP >= 180 {
		t.Fatalf("expected Earthquake to hit Roosted Flying-type, hp=%d", bird.HP)
	}
	ApplyEndOfTurnEffects(cat, bird, foe, "player", "opponent")
	if bird.Roosted || !hasType(bird, "TYPE_FLYING") {
		t.Fatalf("expected TYPE_FLYING restored after end of turn, roosted=%v types=%v", bird.Roosted, bird.EffectiveTypes())
	}
}

func TestHighImpactAbilitiesBatch(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(99))
	field := NewBattleField()

	// 1. Moxie: +1 Atk on KO.
	moxie := makeBlock3Mon(cat, 373, "Salamence", "ABILITY_MOXIE", "", 200, []string{"TYPE_DRAGON", "TYPE_FLYING"})
	fragile := makeBlock3Mon(cat, 263, "Zigzagoon", "ABILITY_NONE", "", 10, []string{"TYPE_NORMAL"})
	ExecuteMoveTurnWithField(cat, field, moxie, fragile, "player", "opponent", cat.Moves["MOVE_TACKLE"], rng)
	if fragile.HP != 0 || moxie.Stages.Atk != 1 {
		t.Fatalf("expected Moxie +1 Atk on KO, got defHP=%d atkStage=%d", fragile.HP, moxie.Stages.Atk)
	}

	// 2. Skill Link: always hits 5 times.
	skillLink := makeBlock3Mon(cat, 91, "Cloyster", "ABILITY_SKILL_LINK", "", 200, []string{"TYPE_WATER", "TYPE_ICE"})
	tank := makeBlock3Mon(cat, 143, "Snorlax", "ABILITY_NONE", "", 500, []string{"TYPE_NORMAL"})
	for trial := 0; trial < 5; trial++ {
		tank.HP = 500
		evs := ExecuteMoveTurnWithField(cat, field, skillLink, tank, "player", "opponent", cat.Moves["MOVE_BULLET_SEED"], rng)
		if len(evs) == 0 || !strings.Contains(evs[0].Text, "Golpeó 5 veces") {
			t.Fatalf("expected Skill Link to always hit 5 times, got %+v", evs)
		}
	}

	// 3. Contrary: inverts Intimidate (-1 -> +1) and Swords Dance (+2 -> -2).
	contrary := makeBlock3Mon(cat, 687, "Malamar", "ABILITY_CONTRARY", "", 200, []string{"TYPE_DARK", "TYPE_PSYCHIC"})
	intimidator := makeBlock3Mon(cat, 130, "Gyarados", "ABILITY_INTIMIDATE", "", 200, []string{"TYPE_WATER", "TYPE_FLYING"})
	TriggerEntryAbilityWithField(cat, field, intimidator, contrary, "opponent", "player")
	if contrary.Stages.Atk != 1 {
		t.Fatalf("expected Contrary to invert Intimidate into +1 Atk, got %d", contrary.Stages.Atk)
	}
	ExecuteMoveTurnWithField(cat, field, contrary, intimidator, "player", "opponent", cat.Moves["MOVE_SWORDS_DANCE"], rng)
	if contrary.Stages.Atk != -1 {
		t.Fatalf("expected Contrary to invert Swords Dance (+2 -> -2, net -1), got %d", contrary.Stages.Atk)
	}

	// 4. Defiant (+2 Atk) & Competitive (+2 SpAtk) on Intimidate.
	defiant := makeBlock3Mon(cat, 625, "Bisharp", "ABILITY_DEFIANT", "", 200, []string{"TYPE_DARK", "TYPE_STEEL"})
	TriggerEntryAbilityWithField(cat, field, intimidator, defiant, "opponent", "player")
	if defiant.Stages.Atk != 1 { // -1 + 2 = +1
		t.Fatalf("expected Defiant net +1 Atk after Intimidate, got %d", defiant.Stages.Atk)
	}
	competitive := makeBlock3Mon(cat, 350, "Milotic", "ABILITY_COMPETITIVE", "", 200, []string{"TYPE_WATER"})
	TriggerEntryAbilityWithField(cat, field, intimidator, competitive, "opponent", "player")
	if competitive.Stages.Atk != -1 || competitive.Stages.SpAtk != 2 {
		t.Fatalf("expected Competitive -1 Atk and +2 SpAtk after Intimidate, got atk=%d spAtk=%d", competitive.Stages.Atk, competitive.Stages.SpAtk)
	}

	// 5. Tough Claws: x1.3 on contact moves, unchanged on non-contact.
	clawMon := makeBlock3Mon(cat, 376, "Metagross", "ABILITY_TOUGH_CLAWS", "", 200, []string{"TYPE_STEEL", "TYPE_PSYCHIC"})
	plainMon := makeBlock3Mon(cat, 376, "Metagross", "ABILITY_NONE", "", 200, []string{"TYPE_STEEL", "TYPE_PSYCHIC"})
	dClaw, _, _ := ComputeDamage(cat, clawMon, tank, cat.Moves["MOVE_TACKLE"], rand.New(rand.NewSource(1)))
	dPlain, _, _ := ComputeDamage(cat, plainMon, tank, cat.Moves["MOVE_TACKLE"], rand.New(rand.NewSource(1)))
	if float64(dClaw) < float64(dPlain)*1.25 {
		t.Fatalf("expected Tough Claws ~1.3x contact damage, got claw=%d plain=%d", dClaw, dPlain)
	}

	// 6. Serene Grace: doubles secondary chance (50% -> 100%).
	sgMon := makeBlock3Mon(cat, 385, "Jirachi", "ABILITY_SERENE_GRACE", "", 200, []string{"TYPE_STEEL", "TYPE_PSYCHIC"})
	mv50 := gamedata.Move{MoveID: "MOVE_TEST_50", Name: "Test50", Type: "TYPE_PSYCHIC", Category: "special", Power: 40, Accuracy: 100, AdditionalEffect: "MOVE_EFFECT_PARALYSIS", AdditionalChance: 50}
	for i := 0; i < 5; i++ {
		dummy := makeBlock3Mon(cat, 143, "Snorlax", "ABILITY_NONE", "", 300, []string{"TYPE_NORMAL"})
		ExecuteMoveTurnWithField(cat, field, sgMon, dummy, "player", "opponent", mv50, rand.New(rand.NewSource(int64(i+1))))
		if dummy.Status != "par" {
			t.Fatalf("expected Serene Grace to turn 50%% secondary into 100%%, trial %d status=%s", i, dummy.Status)
		}
	}

	// 7. Compound Eyes: 80% accuracy * 1.3 = 104% -> always hits!
	ceMon := makeBlock3Mon(cat, 12, "Butterfree", "ABILITY_COMPOUND_EYES", "", 200, []string{"TYPE_BUG", "TYPE_FLYING"})
	mv80 := gamedata.Move{Name: "Test80", Type: "TYPE_GRASS", Category: "status", Accuracy: 80}
	for i := 0; i < 20; i++ {
		if !CheckAccuracyWithCatalog(cat, ceMon, tank, mv80, rand.New(rand.NewSource(int64(i)))) {
			t.Fatalf("expected Compound Eyes to boost 80%% accuracy to >=100%%")
		}
	}

	// 8. Mold Breaker bypasses Levitate & Sturdy & Disguise, but NOT Prism Armor!
	mbMon := makeBlock3Mon(cat, 612, "Haxorus", "ABILITY_MOLD_BREAKER", "", 200, []string{"TYPE_DRAGON"})
	mbMon.Atk = 220
	levDef := makeBlock3Mon(cat, 330, "Flygon", "ABILITY_LEVITATE", "", 200, []string{"TYPE_GROUND", "TYPE_DRAGON"})
	ExecuteMoveTurnWithField(cat, field, mbMon, levDef, "player", "opponent", cat.Moves["MOVE_EARTHQUAKE"], rng)
	if levDef.HP >= 200 {
		t.Fatalf("expected Mold Breaker Earthquake to bypass Levitate, hp=%d", levDef.HP)
	}
	sturdyDef := makeBlock3Mon(cat, 227, "Skarmory", "ABILITY_STURDY", "", 30, []string{"TYPE_STEEL", "TYPE_FLYING"})
	sturdyDef.Def = 40
	ExecuteMoveTurnWithField(cat, field, mbMon, sturdyDef, "player", "opponent", cat.Moves["MOVE_TACKLE"], rng)
	if sturdyDef.HP != 0 {
		t.Fatalf("expected Mold Breaker to OHKO through Sturdy, got hp=%d", sturdyDef.HP)
	}

	// Filter / Solid Rock / Prism Armor (0.75x super effective; Prism Armor resists Mold Breaker).
	plainRock := makeBlock3Mon(cat, 76, "Golem", "ABILITY_NONE", "", 300, []string{"TYPE_ROCK"})
	solidRock := makeBlock3Mon(cat, 464, "Rhyperior", "ABILITY_SOLID_ROCK", "", 300, []string{"TYPE_ROCK"})
	prismArmor := makeBlock3Mon(cat, 800, "Necrozma", "ABILITY_PRISM_ARMOR", "", 300, []string{"TYPE_ROCK"})
	surf := cat.Moves["MOVE_SURF"]
	dBase, _, _ := ComputeDamage(cat, mbMon, plainRock, surf, rand.New(rand.NewSource(5)))
	dSolidMB, _, _ := ComputeDamage(cat, mbMon, solidRock, surf, rand.New(rand.NewSource(5)))
	dSolidNormal, _, _ := ComputeDamage(cat, plainMon, solidRock, surf, rand.New(rand.NewSource(5)))
	dBaseNormal, _, _ := ComputeDamage(cat, plainMon, plainRock, surf, rand.New(rand.NewSource(5)))
	dPrismMB, _, _ := ComputeDamage(cat, mbMon, prismArmor, surf, rand.New(rand.NewSource(5)))
	if dSolidNormal >= dBaseNormal {
		t.Fatalf("expected Solid Rock to reduce SE damage (solid=%d base=%d)", dSolidNormal, dBaseNormal)
	}
	if dSolidMB != dBase {
		t.Fatalf("expected Mold Breaker to ignore Solid Rock (solidMB=%d base=%d)", dSolidMB, dBase)
	}
	if dPrismMB >= dBase {
		t.Fatalf("expected Prism Armor to resist Mold Breaker (prismMB=%d base=%d)", dPrismMB, dBase)
	}

	// 9. Unaware ignores defender Def boosts when attacking and attacker Atk boosts when defending.
	unaware := makeBlock3Mon(cat, 195, "Quagsire", "ABILITY_UNAWARE", "", 200, []string{"TYPE_WATER", "TYPE_GROUND"})
	boosted := makeBlock3Mon(cat, 143, "Snorlax", "ABILITY_NONE", "", 200, []string{"TYPE_NORMAL"})
	dU0, _, _ := ComputeDamage(cat, unaware, boosted, cat.Moves["MOVE_TACKLE"], rand.New(rand.NewSource(3)))
	boosted.Stages.Def = 6
	dU6, _, _ := ComputeDamage(cat, unaware, boosted, cat.Moves["MOVE_TACKLE"], rand.New(rand.NewSource(3)))
	if dU0 != dU6 {
		t.Fatalf("expected Unaware attacker to ignore +6 Def stages, got d0=%d d6=%d", dU0, dU6)
	}
	dDef0, _, _ := ComputeDamage(cat, boosted, unaware, cat.Moves["MOVE_TACKLE"], rand.New(rand.NewSource(3)))
	boosted.Stages.Atk = 6
	dDef6, _, _ := ComputeDamage(cat, boosted, unaware, cat.Moves["MOVE_TACKLE"], rand.New(rand.NewSource(3)))
	if dDef0 != dDef6 {
		t.Fatalf("expected Unaware defender to ignore +6 Atk stages, got d0=%d d6=%d", dDef0, dDef6)
	}

	// 10. Natural Cure heals status on switch out.
	ncMon := makeBlock3Mon(cat, 121, "Starmie", "ABILITY_NATURAL_CURE", "", 200, []string{"TYPE_WATER", "TYPE_PSYCHIC"})
	ncMon.Status = "par"
	ncMon.ClearSwitchVolatiles()
	if ncMon.Status != "none" {
		t.Fatalf("expected Natural Cure to clear status on switch, got %s", ncMon.Status)
	}

	// 11. Poison Heal heals 1/8 MaxHP instead of taking poison damage.
	phMon := makeBlock3Mon(cat, 286, "Breloom", "ABILITY_POISON_HEAL", "", 160, []string{"TYPE_GRASS", "TYPE_FIGHTING"})
	phMon.HP = 100
	phMon.Status = "tox"
	ApplyEndOfTurnEffects(cat, phMon, tank, "player", "opponent")
	if phMon.HP != 120 { // 100 + 160/8 = 120
		t.Fatalf("expected Poison Heal to restore 20 HP (100 -> 120), got %d", phMon.HP)
	}

	// 12. Disguise absorbs 1st hit for 1/8 MaxHP chip, persists busted across switch, 2nd hit deals full dmg.
	mimikyu := makeBlock3Mon(cat, 778, "Mimikyu", "ABILITY_DISGUISE", "", 160, []string{"TYPE_GHOST", "TYPE_FAIRY"})
	ExecuteMoveTurnWithField(cat, field, plainMon, mimikyu, "opponent", "player", cat.Moves["MOVE_SURF"], rng)
	if !mimikyu.DisguiseBusted || mimikyu.HP != 140 { // 160 - 160/8 = 140
		t.Fatalf("expected Disguise to bust with 1/8 chip (140 HP), got busted=%v hp=%d", mimikyu.DisguiseBusted, mimikyu.HP)
	}
	mimikyu.ClearSwitchVolatiles()
	if !mimikyu.DisguiseBusted {
		t.Fatal("expected DisguiseBusted to persist across switches")
	}
	ExecuteMoveTurnWithField(cat, field, plainMon, mimikyu, "opponent", "player", cat.Moves["MOVE_SURF"], rng)
	if mimikyu.HP >= 140 {
		t.Fatalf("expected 2nd hit after Disguise busted to deal real damage, hp=%d", mimikyu.HP)
	}
}

func TestHighImpactHeldItemsBatch(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(17))
	field := NewBattleField()

	atk := makeBlock3Mon(cat, 260, "Swampert", "ABILITY_TORRENT", "", 200, []string{"TYPE_WATER", "TYPE_GROUND"})
	def := makeBlock3Mon(cat, 248, "Tyranitar", "ABILITY_NONE", "ITEM_AIR_BALLOON", 300, []string{"TYPE_ROCK", "TYPE_DARK"})

	// 1. Air Balloon: immune to Earthquake, pops on Tackle, then Earthquake hits!
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", cat.Moves["MOVE_EARTHQUAKE"], rng)
	if def.HP != 300 || def.HeldItemID != "ITEM_AIR_BALLOON" {
		t.Fatalf("expected Air Balloon to block Earthquake, hp=%d item=%q", def.HP, def.HeldItemID)
	}
	popEvs := ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", cat.Moves["MOVE_TACKLE"], rng)
	if def.HeldItemID != "" {
		t.Fatalf("expected Air Balloon to pop on direct hit, item=%q evs=%+v", def.HeldItemID, popEvs)
	}
	hpAfterPop := def.HP
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", cat.Moves["MOVE_EARTHQUAKE"], rng)
	if def.HP >= hpAfterPop {
		t.Fatalf("expected Earthquake to hit after Air Balloon popped, hp=%d", def.HP)
	}

	// 2. Weakness Policy: +2 Atk / +2 SpAtk and consumed on surviving SE hit.
	def.HP = 300
	def.HeldItemID = "ITEM_WEAKNESS_POLICY"
	def.Stages.Reset()
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", cat.Moves["MOVE_SURF"], rng)
	if def.HeldItemID != "" || def.Stages.Atk != 2 || def.Stages.SpAtk != 2 {
		t.Fatalf("expected Weakness Policy +2/+2 and consume on SE hit, item=%q atk=%d spAtk=%d",
			def.HeldItemID, def.Stages.Atk, def.Stages.SpAtk)
	}

	// 3. Shell Bell: heals totalDmg/8 on direct hit.
	atk.HP = 100
	atk.HeldItemID = "ITEM_SHELL_BELL"
	def.HP = 300
	ExecuteMoveTurnWithField(cat, field, atk, def, "player", "opponent", cat.Moves["MOVE_SURF"], rng)
	dmgDealt := 300 - def.HP
	wantHP := 100 + max(1, dmgDealt/8)
	if atk.HP != wantHP {
		t.Fatalf("expected Shell Bell to heal %d -> %d (dmg=%d), got %d", 100, wantHP, dmgDealt, atk.HP)
	}

	// 4. Light Clay: Reflect, Light Screen, Aurora Veil last 8 turns.
	clayMon := makeBlock3Mon(cat, 282, "Gardevoir", "ABILITY_SYNCHRONIZE", "ITEM_LIGHT_CLAY", 200, []string{"TYPE_PSYCHIC", "TYPE_FAIRY"})
	field.Weather = "hail"
	ExecuteMoveTurnWithField(cat, field, clayMon, def, "player", "opponent", cat.Moves["MOVE_REFLECT"], rng)
	ExecuteMoveTurnWithField(cat, field, clayMon, def, "player", "opponent", cat.Moves["MOVE_LIGHT_SCREEN"], rng)
	ExecuteMoveTurnWithField(cat, field, clayMon, def, "player", "opponent", cat.Moves["MOVE_AURORA_VEIL"], rng)
	if field.PlayerSide.ReflectTurns != 8 || field.PlayerSide.LightScreenTurns != 8 || field.PlayerSide.AuroraVeilTurns != 8 {
		t.Fatalf("expected Light Clay screens to last 8 turns, got reflect=%d ls=%d veil=%d",
			field.PlayerSide.ReflectTurns, field.PlayerSide.LightScreenTurns, field.PlayerSide.AuroraVeilTurns)
	}

	// 5. White Herb restores negative stages after Shell Smash and is consumed.
	herbMon := makeBlock3Mon(cat, 91, "Cloyster", "ABILITY_SKILL_LINK", "ITEM_WHITE_HERB", 200, []string{"TYPE_WATER", "TYPE_ICE"})
	ExecuteMoveTurnWithField(cat, field, herbMon, def, "player", "opponent", cat.Moves["MOVE_SHELL_SMASH"], rng)
	if herbMon.HeldItemID != "" || herbMon.Stages.Def != 0 || herbMon.Stages.SpDef != 0 || herbMon.Stages.Atk != 2 {
		t.Fatalf("expected White Herb to clear Shell Smash drops while keeping +2 boosts, item=%q stages=%+v", herbMon.HeldItemID, herbMon.Stages)
	}

	// 6. Quick Claw lets slower combatant move first ~20% of the time.
	slowQC := makeBlock3Mon(cat, 143, "Snorlax", "ABILITY_NONE", "ITEM_QUICK_CLAW", 200, []string{"TYPE_NORMAL"})
	slowQC.Spd = 30
	fast := makeBlock3Mon(cat, 277, "Swellow", "ABILITY_NONE", "", 200, []string{"TYPE_NORMAL", "TYPE_FLYING"})
	fast.Spd = 200
	qcProcs := 0
	qcRng := rand.New(rand.NewSource(123))
	for i := 0; i < 100; i++ {
		if PlayerGoesFirstWithField(cat, nil, slowQC, fast, cat.Moves["MOVE_TACKLE"], cat.Moves["MOVE_TACKLE"], qcRng) {
			qcProcs++
		}
	}
	if qcProcs < 8 || qcProcs > 35 {
		t.Fatalf("expected Quick Claw ~20%% first-strike procs out of 100, got %d", qcProcs)
	}

	// 7. Scope Lens (+1 crit stage -> 1/8 vs 1/24 base, or 100% with Focus Energy +2 + high-crit +1? With +2 critStage -> +3 = 100%!).
	scopeMon := makeBlock3Mon(cat, 359, "Absol", "ABILITY_NONE", "ITEM_SCOPE_LENS", 200, []string{"TYPE_DARK"})
	scopeMon.CritBoosted = true // +2 + Scope Lens (+1) = 3 -> 100% crit!
	for i := 0; i < 10; i++ {
		_, _, crit := ComputeDamage(cat, scopeMon, def, cat.Moves["MOVE_TACKLE"], rand.New(rand.NewSource(int64(i))))
		if !crit {
			t.Fatalf("expected Scope Lens (+1) + CritBoosted (+2) to guarantee crit (stage 3)")
		}
	}

	// 8. Wide Lens multiplies accuracy by 1.1x (91% * 1.1 = 100%).
	wideMon := makeBlock3Mon(cat, 257, "Blaziken", "ABILITY_BLAZE", "ITEM_WIDE_LENS", 200, []string{"TYPE_FIRE", "TYPE_FIGHTING"})
	mv91 := gamedata.Move{Name: "Test91", Type: "TYPE_FIRE", Category: "physical", Accuracy: 91}
	for i := 0; i < 20; i++ {
		if !CheckAccuracyWithCatalog(cat, wideMon, def, mv91, rand.New(rand.NewSource(int64(i)))) {
			t.Fatalf("expected Wide Lens to boost 91%% accuracy to 100%%")
		}
	}

	// 9. Safety Goggles blocks powder moves (Spore) and Sandstorm damage.
	gogglesMon := makeBlock3Mon(cat, 143, "Snorlax", "ABILITY_NONE", "ITEM_SAFETY_GOGGLES", 200, []string{"TYPE_NORMAL"})
	ExecuteMoveTurnWithField(cat, field, atk, gogglesMon, "player", "opponent", cat.Moves["MOVE_SPORE"], rng)
	if gogglesMon.Status != "none" {
		t.Fatalf("expected Safety Goggles to block Spore, got status=%s", gogglesMon.Status)
	}
	field.Weather = "sand"
	field.WeatherTurns = 5
	TickFieldEndOfTurn(field, gogglesMon, def)
	if gogglesMon.HP != 200 {
		t.Fatalf("expected Safety Goggles to prevent Sandstorm damage, got hp=%d", gogglesMon.HP)
	}
}
