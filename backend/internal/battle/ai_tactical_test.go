package battle

import (
	"math/rand"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

func TestResolveTrainerAITier(t *testing.T) {
	if got := ResolveTrainerAITier(nil); got != AITierWild {
		t.Fatalf("expected AITierWild for nil trainer, got %d", got)
	}
	if got := ResolveTrainerAITier(&gamedata.TrainerDef{TrainerID: "TRAINER_YOUNGSTER_JOEY"}); got != AITierBasic {
		t.Fatalf("expected AITierBasic for route trainer, got %d", got)
	}
	for _, tr := range []*gamedata.TrainerDef{
		{TrainerID: "TRAINER_ROXANNE_1", IsGymLeader: true},
		{TrainerID: "TRAINER_SIDNEY"},
		{TrainerID: "TRAINER_WALLACE"},
		{TrainerID: "TRAINER_MAY_ROUTE_110_MUDKIP"},
		{TrainerID: "TRAINER_WALLY_VR_1"},
		{TrainerID: "TRAINER_MAXIE_MT_CHIMNEY"},
		{TrainerID: "TRAINER_SHELLY_WEATHER_INSTITUTE"},
		{TrainerID: "TRAINER_MATT"},
	} {
		if got := ResolveTrainerAITier(tr); got != AITierSmart {
			t.Fatalf("expected AITierSmart for %s, got %d", tr.TrainerID, got)
		}
	}
}

func TestAIRefusesTypeAbilityAndStatusImmunities(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(10))
	field := NewBattleField()

	// 1. Avoids Earthquake against Levitate and Air Balloon, choosing Tackle instead.
	ai := makeBlock3Mon(cat, 260, "Swampert", "ABILITY_TORRENT", "", 200, []string{"TYPE_WATER", "TYPE_GROUND"})
	ai.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_EARTHQUAKE", PP: 10, MaxPP: 10},
		{Slot: 1, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35},
	}
	levTarget := makeBlock3Mon(cat, 330, "Flygon", "ABILITY_LEVITATE", "", 200, []string{"TYPE_GROUND", "TYPE_DRAGON"})
	if slot := ChooseAIMoveWithContext(cat, field, ai, levTarget, AITierBasic, 0, rng); slot != 1 {
		t.Fatalf("expected AI to avoid Earthquake vs Levitate and pick slot 1 (Tackle), got %d", slot)
	}
	balloonTarget := makeBlock3Mon(cat, 248, "Tyranitar", "ABILITY_NONE", "ITEM_AIR_BALLOON", 200, []string{"TYPE_ROCK", "TYPE_DARK"})
	if slot := ChooseAIMoveWithContext(cat, field, ai, balloonTarget, AITierSmart, 0, rng); slot != 1 {
		t.Fatalf("expected AI to avoid Earthquake vs Air Balloon and pick slot 1 (Tackle), got %d", slot)
	}

	// 2. Avoids Will-O-Wisp against Fire type.
	ghost := makeBlock3Mon(cat, 356, "Dusclops", "ABILITY_PRESSURE", "", 200, []string{"TYPE_GHOST"})
	ghost.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_WILL_O_WISP", PP: 15, MaxPP: 15},
		{Slot: 1, MoveID: "MOVE_SHADOW_BALL", PP: 15, MaxPP: 15},
	}
	fireTarget := makeBlock3Mon(cat, 257, "Blaziken", "ABILITY_BLAZE", "", 200, []string{"TYPE_FIRE", "TYPE_FIGHTING"})
	if slot := ChooseAIMoveWithContext(cat, field, ghost, fireTarget, AITierSmart, 0, rng); slot != 1 {
		t.Fatalf("expected AI to avoid Will-O-Wisp vs Fire type and pick Shadow Ball, got %d", slot)
	}

	// 3. Avoids Spore against Grass type and Overcoat.
	shroom := makeBlock3Mon(cat, 286, "Breloom", "ABILITY_EFFECT_SPORE", "", 200, []string{"TYPE_GRASS", "TYPE_FIGHTING"})
	shroom.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_SPORE", PP: 15, MaxPP: 15},
		{Slot: 1, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35},
	}
	grassTarget := makeBlock3Mon(cat, 254, "Sceptile", "ABILITY_OVERGROW", "", 200, []string{"TYPE_GRASS"})
	if slot := ChooseAIMoveWithContext(cat, field, shroom, grassTarget, AITierSmart, 0, rng); slot != 1 {
		t.Fatalf("expected AI to avoid Spore vs Grass type, got %d", slot)
	}
	overcoatTarget := makeBlock3Mon(cat, 205, "Forretress", "ABILITY_OVERCOAT", "", 200, []string{"TYPE_BUG", "TYPE_STEEL"})
	if slot := ChooseAIMoveWithContext(cat, field, shroom, overcoatTarget, AITierSmart, 0, rng); slot != 1 {
		t.Fatalf("expected AI to avoid Spore vs Overcoat, got %d", slot)
	}

	// 4. Avoids Prankster status move against Dark type.
	prankster := makeBlock3Mon(cat, 302, "Sableye", "ABILITY_PRANKSTER", "", 200, []string{"TYPE_DARK", "TYPE_GHOST"})
	prankster.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_THUNDER_WAVE", PP: 20, MaxPP: 20},
		{Slot: 1, MoveID: "MOVE_SHADOW_BALL", PP: 15, MaxPP: 15},
	}
	darkTarget := makeBlock3Mon(cat, 359, "Absol", "ABILITY_PRESSURE", "", 200, []string{"TYPE_DARK"})
	if slot := ChooseAIMoveWithContext(cat, field, prankster, darkTarget, AITierSmart, 0, rng); slot != 1 {
		t.Fatalf("expected Prankster AI to avoid Thunder Wave vs Dark type, got %d", slot)
	}
}

func TestAISmartPrioritizesGuaranteedKOAndPriority(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(21))
	field := NewBattleField()

	ai := makeBlock3Mon(cat, 277, "Swellow", "ABILITY_GUTS", "", 200, []string{"TYPE_NORMAL", "TYPE_FLYING"})
	ai.Atk = 150
	ai.Spd = 90
	ai.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_SWORDS_DANCE", PP: 20, MaxPP: 20},
		{Slot: 1, MoveID: "MOVE_QUICK_ATTACK", PP: 30, MaxPP: 30}, // Priority KO when target is low HP
		{Slot: 2, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35},
	}
	lowTarget := makeBlock3Mon(cat, 254, "Sceptile", "ABILITY_OVERGROW", "", 200, []string{"TYPE_GRASS"})
	lowTarget.HP = 20
	lowTarget.Spd = 180 // faster than AI, so Quick Attack priority KO must win!

	slot := ChooseAIMoveWithContext(cat, field, ai, lowTarget, AITierSmart, 1, rng)
	if slot != 1 {
		t.Fatalf("expected Smart AI to pick priority KO Quick Attack (slot 1) instead of setup/non-priority, got %d", slot)
	}

	// Stronger non-priority KO beats weak chip move that doesn't KO.
	ai2 := makeBlock3Mon(cat, 260, "Swampert", "ABILITY_TORRENT", "", 200, []string{"TYPE_WATER", "TYPE_GROUND"})
	ai2.Atk = 160
	ai2.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_SWORDS_DANCE", PP: 20, MaxPP: 20},
		{Slot: 1, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35},
		{Slot: 2, MoveID: "MOVE_EARTHQUAKE", PP: 10, MaxPP: 10},
	}
	fireLow := makeBlock3Mon(cat, 257, "Blaziken", "ABILITY_BLAZE", "", 200, []string{"TYPE_FIRE", "TYPE_FIGHTING"})
	fireLow.HP = 120
	slot2 := ChooseAIMoveWithContext(cat, field, ai2, fireLow, AITierSmart, 1, rng)
	if slot2 != 2 {
		t.Fatalf("expected Smart AI to pick guaranteed KO Earthquake (slot 2), got %d", slot2)
	}
}

func TestAISmartSetupAndHealDiscipline(t *testing.T) {
	cat := loadTestCatalog(t)
	rng := rand.New(rand.NewSource(33))
	field := NewBattleField()

	// Setup: high HP + stage < 2 + non-lethal neutral target -> picks Swords Dance over weak Tackle.
	ai := makeBlock3Mon(cat, 212, "Scizor", "ABILITY_TECHNICIAN", "", 200, []string{"TYPE_BUG", "TYPE_STEEL"})
	ai.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_SWORDS_DANCE", PP: 20, MaxPP: 20},
		{Slot: 1, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35},
	}
	neutralTank := makeBlock3Mon(cat, 143, "Snorlax", "ABILITY_IMMUNITY", "", 400, []string{"TYPE_NORMAL"})
	if slot := ChooseAIMoveWithContext(cat, field, ai, neutralTank, AITierSmart, 1, rng); slot != 0 {
		t.Fatalf("expected Smart AI to use Swords Dance at full HP with Atk stage 0, got slot %d", slot)
	}

	// Once stage >= 2, stops setting up and attacks!
	ai.Stages.Atk = 2
	if slot := ChooseAIMoveWithContext(cat, field, ai, neutralTank, AITierSmart, 1, rng); slot != 1 {
		t.Fatalf("expected Smart AI to stop setting up at Atk stage >= 2 and attack, got slot %d", slot)
	}

	// With low HP (< 60%), stops setting up even at stage 0!
	ai.Stages.Atk = 0
	ai.HP = 80 // 40%
	if slot := ChooseAIMoveWithContext(cat, field, ai, neutralTank, AITierSmart, 1, rng); slot != 1 {
		t.Fatalf("expected Smart AI to avoid setup at 40%% HP, got slot %d", slot)
	}

	// Heal discipline: heals at < 50% HP, refuses to heal at full HP.
	healer := makeBlock3Mon(cat, 350, "Milotic", "ABILITY_MARVEL_SCALE", "", 200, []string{"TYPE_WATER"})
	healer.Moves = []MoveSlot{
		{Slot: 0, MoveID: "MOVE_RECOVER", PP: 10, MaxPP: 10},
		{Slot: 1, MoveID: "MOVE_SURF", PP: 15, MaxPP: 15},
	}
	healer.HP = 200
	if slot := ChooseAIMoveWithContext(cat, field, healer, neutralTank, AITierSmart, 1, rng); slot != 1 {
		t.Fatalf("expected Smart AI not to use Recover at full HP, got slot %d", slot)
	}
	healer.HP = 70 // 35% HP
	if slot := ChooseAIMoveWithContext(cat, field, healer, neutralTank, AITierSmart, 1, rng); slot != 0 {
		t.Fatalf("expected Smart AI to use Recover at 35%% HP, got slot %d", slot)
	}
}

func TestAISmartSwitchesOutOfBadMatchupWithoutInfiniteLoop(t *testing.T) {
	cat := loadTestCatalog(t)
	field := NewBattleField()

	// Active Blaziken (Fire/Fighting) vs Swampert (Water/Ground): bad matchup; bench Sceptile (Grass) crushes Swampert!
	blaziken := makeBlock3Mon(cat, 257, "Blaziken", "ABILITY_BLAZE", "", 200, []string{"TYPE_FIRE", "TYPE_FIGHTING"})
	blaziken.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_FLAMETHROWER", PP: 15, MaxPP: 15}}
	sceptile := makeBlock3Mon(cat, 254, "Sceptile", "ABILITY_OVERGROW", "", 200, []string{"TYPE_GRASS"})
	sceptile.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_LEAF_BLADE", PP: 15, MaxPP: 15}}
	swampert := makeBlock3Mon(cat, 260, "Swampert", "ABILITY_TORRENT", "", 250, []string{"TYPE_WATER", "TYPE_GROUND"})

	party := []*Combatant{blaziken, sceptile}
	if sw := ChooseAITacticalSwitch(cat, field, party, 0, swampert, AITierSmart, 0); sw != 1 {
		t.Fatalf("expected Smart AI to switch Blaziken -> Sceptile (idx 1) vs Swampert, got %d", sw)
	}

	// Switch streak cap (>= 2) prevents infinite switching loops!
	if sw := ChooseAITacticalSwitch(cat, field, party, 0, swampert, AITierSmart, 2); sw != -1 {
		t.Fatalf("expected switchStreak=2 to block further tactical switches, got %d", sw)
	}

	// Shadow Tag traps active mon and prevents voluntary switch!
	trapper := makeBlock3Mon(cat, 202, "Wobbuffet", "ABILITY_SHADOW_TAG", "", 300, []string{"TYPE_WATER", "TYPE_GROUND"})
	if sw := ChooseAITacticalSwitch(cat, field, party, 0, trapper, AITierSmart, 0); sw != -1 {
		t.Fatalf("expected Shadow Tag to prevent tactical switch, got %d", sw)
	}

	// Choice-locked into Earthquake vs Levitate -> switches out to viable bench teammate!
	choiceGround := makeBlock3Mon(cat, 330, "Flygon", "ABILITY_LEVITATE", "ITEM_CHOICE_BAND", 200, []string{"TYPE_GROUND", "TYPE_DRAGON"})
	choiceGround.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_EARTHQUAKE", PP: 10, MaxPP: 10}}
	choiceGround.LockedMoveID = "MOVE_EARTHQUAKE"
	iceAlly := makeBlock3Mon(cat, 365, "Walrein", "ABILITY_THICK_FAT", "", 200, []string{"TYPE_ICE", "TYPE_WATER"})
	iceAlly.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_ICE_BEAM", PP: 10, MaxPP: 10}}
	levOpp := makeBlock3Mon(cat, 330, "Flygon", "ABILITY_LEVITATE", "", 200, []string{"TYPE_GROUND", "TYPE_DRAGON"})
	if sw := ChooseAITacticalSwitch(cat, field, []*Combatant{choiceGround, iceAlly}, 0, levOpp, AITierSmart, 0); sw != 1 {
		t.Fatalf("expected Choice-locked AI immune vs Levitate to switch to Walrein (idx 1), got %d", sw)
	}
}

func TestAISmartChoosesBestSwitchAfterKO(t *testing.T) {
	cat := loadTestCatalog(t)
	field := NewBattleField()

	fainted := makeBlock3Mon(cat, 263, "Zigzagoon", "ABILITY_NONE", "", 100, []string{"TYPE_NORMAL"})
	fainted.HP = 0
	// Index 1: Fire mon (weak to player's Water Swampert!)
	badNext := makeBlock3Mon(cat, 324, "Torkoal", "ABILITY_WHITE_SMOKE", "", 200, []string{"TYPE_FIRE"})
	badNext.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_FLAMETHROWER", PP: 15, MaxPP: 15}}
	// Index 2: Grass mon (4x super effective vs Swampert!)
	bestNext := makeBlock3Mon(cat, 254, "Sceptile", "ABILITY_OVERGROW", "", 200, []string{"TYPE_GRASS"})
	bestNext.Moves = []MoveSlot{{Slot: 0, MoveID: "MOVE_LEAF_BLADE", PP: 15, MaxPP: 15}}

	playerMon := makeBlock3Mon(cat, 260, "Swampert", "ABILITY_TORRENT", "", 200, []string{"TYPE_WATER", "TYPE_GROUND"})
	party := []*Combatant{fainted, badNext, bestNext}

	// Smart AI picks Sceptile (index 2) instead of blindly sending index 1 (Torkoal).
	if got := ChooseBestTrainerSwitchAfterKO(cat, field, party, 0, playerMon, AITierSmart); got != 2 {
		t.Fatalf("expected Smart AI after KO to send Sceptile (idx 2), got %d", got)
	}
	// Basic route trainer keeps sequential order (index 1).
	if got := ChooseBestTrainerSwitchAfterKO(cat, field, party, 0, playerMon, AITierBasic); got != 1 {
		t.Fatalf("expected Basic AI after KO to send sequential idx 1, got %d", got)
	}
}
