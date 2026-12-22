package battle

import (
	"math/rand"
	"testing"
)

func TestBattleFieldWeatherTerrainHazardsAndTrickRoom(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(123))
	field := NewBattleField()

	// 1. Stealth Rock deals 50% HP to 4x Rock-weak Charizard (#6)
	field.OpponentSide.StealthRock = true
	zard := &Combatant{
		ID: "z1", Species: cat.SpeciesByID[6], Nickname: "Charizard", Level: 50,
		HP: 160, MaxHP: 160, Atk: 100, Def: 100, SpAtk: 130, SpDef: 100, Spd: 120,
	}
	opp := &Combatant{
		ID: "b1", Species: cat.SpeciesByID[9], Nickname: "Blastoise", Level: 50,
		HP: 160, MaxHP: 160, Atk: 90, Def: 110, SpAtk: 100, SpDef: 110, Spd: 80,
		AbilityID: "ABILITY_DRIZZLE",
	}
	ApplySwitchInHazardsAndAbilities(cat, field, zard, opp, "opponent", "player")
	if zard.HP != 80 {
		t.Fatalf("expected Stealth Rock to deal 50%% (80 dmg) to Charizard, got HP=%d", zard.HP)
	}

	// 2. Drizzle sets rain & Rain boosts Water moves and weakens Fire moves
	ApplySwitchInHazardsAndAbilities(cat, field, opp, zard, "player", "opponent")
	if field.Weather != "rain" {
		t.Fatalf("expected Drizzle to set rain, got %q", field.Weather)
	}
	rainFireMult := FieldDamageModifier(field, zard, opp, cat.Moves["MOVE_FLAMETHROWER"], "player", false)
	rainWaterMult := FieldDamageModifier(field, opp, zard, cat.Moves["MOVE_SURF"], "opponent", false)
	if rainFireMult >= 1.0 || rainWaterMult <= 1.0 {
		t.Fatalf("unexpected rain multipliers fire=%v water=%v", rainFireMult, rainWaterMult)
	}

	// 3. Trick Room inverts speed order
	field.TrickRoomTurns = 4
	tackle := cat.Moves["MOVE_TACKLE"]
	// opp (Spd 80) vs zard (Spd 120) -> slower opp must go FIRST under Trick Room!
	if !PlayerGoesFirstWithField(cat, field, opp, zard, tackle, tackle, rng) {
		t.Fatal("slower Pokemon must act first under Trick Room")
	}

	// 4. Toxic Spikes absorbed by grounded Poison-type (Bulbasaur #1)
	field.PlayerSide.ToxicSpikes = 2
	bulba := &Combatant{
		ID: "bu", Species: cat.SpeciesByID[1], Nickname: "Bulbasaur", Level: 20,
		HP: 60, MaxHP: 60, Status: "none",
	}
	ApplySwitchInHazardsAndAbilities(cat, field, bulba, zard, "player", "opponent")
	if field.PlayerSide.ToxicSpikes != 0 || bulba.Status != "none" {
		t.Fatalf("grounded Poison type must absorb Toxic Spikes without being poisoned: layers=%d status=%s", field.PlayerSide.ToxicSpikes, bulba.Status)
	}

	// 5. Rapid Spin clears attacker's side hazards
	field.PlayerSide.StealthRock = true
	field.PlayerSide.Spikes = 2
	ExecuteMoveTurnWithField(cat, field, opp, zard, "player", "opponent", cat.Moves["MOVE_RAPID_SPIN"], rng)
	if field.PlayerSide.StealthRock || field.PlayerSide.Spikes != 0 {
		t.Fatal("Rapid Spin must clear player side hazards")
	}

	// 6. Regenerator heals 1/3 MaxHP on switch out
	regen := &Combatant{
		ID: "rg", Species: cat.SpeciesByID[80], Nickname: "Slowbro", Level: 50,
		HP: 60, MaxHP: 180, AbilityID: "ABILITY_REGENERATOR",
	}
	regen.ClearSwitchVolatiles()
	if regen.HP != 120 {
		t.Fatalf("Regenerator must heal 1/3 MaxHP (60 -> 120), got %d", regen.HP)
	}

	// 7. Speed Boost raises Speed at end of turn
	sb := &Combatant{
		ID: "sb", Species: cat.SpeciesByID[257], Nickname: "Blaziken", Level: 50,
		HP: 150, MaxHP: 150, AbilityID: "ABILITY_SPEED_BOOST",
	}
	ApplyEndOfTurnEffects(cat, sb, zard, "player", "opponent")
	if sb.Stages.Spd != 1 {
		t.Fatalf("Speed Boost must raise Spd stage to +1, got %d", sb.Stages.Spd)
	}

	// 8. CheckLevelEvolutionFull supports gender-specific evolution (Combee #415 female Lv21 -> Vespiquen #416)
	combee := cat.SpeciesByID[415]
	if evoM := CheckLevelEvolutionFull(cat, combee, 21, "male", "", nil, 70, "day"); evoM != nil {
		t.Fatalf("male Combee must not evolve, got %s", evoM.Name)
	}
	if evoF := CheckLevelEvolutionFull(cat, combee, 21, "female", "", nil, 70, "day"); evoF == nil || evoF.SpeciesID != 416 {
		t.Fatalf("female Combee Lv21 must evolve into Vespiquen (#416), got %v", evoF)
	}
}
