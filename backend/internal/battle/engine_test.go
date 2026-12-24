package battle

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

func loadBattleCatalog(t *testing.T) *gamedata.Catalog {
	t.Helper()
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return cat
}

func TestStrictRouteLockBreaksOutOfPokeball(t *testing.T) {
	cat := loadBattleCatalog(t)
	sp := cat.SpeciesByID[25]
	wild := &Combatant{ID: "w1", Species: sp, Nickname: sp.Name, Level: 5, HP: 1, MaxHP: 20, Status: "slp"}
	rng := rand.New(rand.NewSource(42))

	// Even a Master Ball cannot catch a non-shiny when the route is already locked.
	res := ResolvePokeball(cat, wild, "ITEM_MASTER_BALL", true, false, 1, rng)
	if res.Caught {
		t.Fatal("expected locked route encounter to escape Poké Ball")
	}
	if !strings.Contains(res.Event.Text, "agotaste") {
		t.Fatalf("expected clear route-locked message, got: %s", res.Event.Text)
	}

	// Shiny clause overrides route lock!
	shinyRes := ResolvePokeball(cat, wild, "ITEM_MASTER_BALL", true, true, 1, rng)
	if !shinyRes.Caught {
		t.Fatal("expected shiny clause to allow capture even on locked route")
	}

	// Quick Ball on turn 1 has elevated catch rate; Master Ball always catches unlocked
	masterRes := ResolvePokeball(cat, wild, "ITEM_MASTER_BALL", false, false, 1, rng)
	if !masterRes.Caught {
		t.Fatal("expected Master Ball to catch unlocked wild Pokemon")
	}
}

func TestMegaEvolutionAndDamageFormula(t *testing.T) {
	cat := loadBattleCatalog(t)
	zard := cat.SpeciesByID[6]
	bulba := cat.SpeciesByID[1]

	p := &Combatant{
		ID: "p1", Species: zard, Nickname: zard.Name, Level: 50,
		HP: 150, MaxHP: 150, HeldItemID: "ITEM_CHARIZARDITE_X",
	}
	st := ComputeStats(zard.BaseStats, 50)
	p.Atk, p.Def, p.SpAtk, p.SpDef, p.Spd = st.Atk, st.Def, st.SpAtk, st.SpDef, st.Spd

	mega := p.CanMegaEvolve()
	if mega == nil {
		t.Fatal("Charizard holding Charizardite X must be able to Mega Evolve")
	}
	p.ApplyMega(mega, cat)
	if !p.HasMegaEvolved || !strings.Contains(p.EffectiveName(), "Mega") {
		t.Fatalf("unexpected mega state: %s", p.EffectiveName())
	}

	def := &Combatant{ID: "d1", Species: bulba, Nickname: bulba.Name, Level: 50, HP: 120, MaxHP: 120, Def: 80, SpDef: 80}
	mv := cat.Moves["MOVE_TACKLE"]
	if mv.Name != "Placaje" {
		t.Fatalf("expected Spanish move name 'Placaje', got %q", mv.Name)
	}
	dmg, eff, _ := ComputeDamage(cat, p, def, mv, rand.New(rand.NewSource(1)))
	if dmg <= 0 || eff != 1.0 {
		t.Fatalf("unexpected damage=%d eff=%v", dmg, eff)
	}
}

func TestTurnOrderPriorityAndParalysis(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(7))
	slow := &Combatant{ID: "a", Species: cat.SpeciesByID[1], Nickname: "Bulbasaur", Spd: 30, Status: "none"}
	fast := &Combatant{ID: "b", Species: cat.SpeciesByID[25], Nickname: "Pikachu", Spd: 90, Status: "none"}

	tackle := cat.Moves["MOVE_TACKLE"]
	quick := cat.Moves["MOVE_QUICK_ATTACK"]
	if PlayerGoesFirst(cat, slow, fast, tackle, tackle, rng) {
		t.Fatal("faster opponent should go first with equal priority")
	}
	if !PlayerGoesFirst(cat, slow, fast, quick, tackle, rng) {
		t.Fatal("priority +1 move must act before priority 0 move regardless of speed")
	}
	fast.Status = "par" // 90 * 0.5 = 45 > 30
	slow.Spd = 60       // 60 > 45
	if !PlayerGoesFirst(cat, slow, fast, tackle, tackle, rng) {
		t.Fatal("paralysis must halve opponent effective speed")
	}
}

func TestStatStagesDrainStatusAndEvolution(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(3))
	bulba := &Combatant{
		ID: "p", Species: cat.SpeciesByID[1], Nickname: "Bulbasaur", Level: 16,
		HP: 20, MaxHP: 45, Atk: 30, Def: 30, SpAtk: 40, SpDef: 40, Spd: 30, Status: "none",
	}
	squirtle := &Combatant{
		ID: "o", Species: cat.SpeciesByID[7], Nickname: "Squirtle", Level: 16,
		HP: 45, MaxHP: 45, Atk: 30, Def: 35, SpAtk: 30, SpDef: 35, Spd: 25, Status: "none",
	}

	// Growl reduces Atk stage
	ExecuteMoveTurn(cat, bulba, squirtle, "player", "opponent", cat.Moves["MOVE_GROWL"], rng)
	if squirtle.Stages.Atk != -1 {
		t.Fatalf("expected Atk stage -1 after Gruñido, got %d", squirtle.Stages.Atk)
	}

	// Megaagotar heals user
	ExecuteMoveTurn(cat, bulba, squirtle, "player", "opponent", cat.Moves["MOVE_MEGA_DRAIN"], rng)
	if bulba.HP <= 20 {
		t.Fatalf("expected Megaagotar to restore HP above 20, got %d", bulba.HP)
	}

	// End of turn poison damage
	squirtle.Status = "psn"
	hpBefore := squirtle.HP
	ev := ApplyEndOfTurnStatus(squirtle, "opponent")
	if ev == nil || squirtle.HP >= hpBefore {
		t.Fatal("expected poison residual damage at end of turn")
	}

	// Escalating Toxic damage
	squirtle.HP = 160
	squirtle.MaxHP = 160
	squirtle.Status = "tox"
	squirtle.ToxicTurns = 0
	ApplyEndOfTurnStatus(squirtle, "opponent")
	d1 := 160 - squirtle.HP
	ApplyEndOfTurnStatus(squirtle, "opponent")
	d2 := (160 - d1) - squirtle.HP
	if d2 <= d1 {
		t.Fatalf("expected escalating toxic damage (d1=%d, d2=%d)", d1, d2)
	}

	// Evolution check (Bulbasaur Lv.16 -> Ivysaur #2)
	evo := CheckLevelEvolution(cat, bulba.Species, 16)
	if evo == nil || evo.SpeciesID != 2 {
		t.Fatalf("expected Bulbasaur to evolve into Ivysaur at Lv.16, got %v", evo)
	}
}

func TestFullStatsIVsEVsNatureAndShedinja(t *testing.T) {
	cat := loadBattleCatalog(t)
	adamant := cat.NatureByName["Firme"] // +Atk, -SpAtk
	garchomp := cat.SpeciesByID[445]
	st := ComputeStatsFull(
		garchomp.SpeciesID,
		garchomp.BaseStats,
		gamedata.BaseStats{HP: 31, Atk: 31, Def: 31, SpAtk: 31, SpDef: 31, Spd: 31},
		gamedata.BaseStats{Atk: 252, Spd: 252},
		adamant,
		50,
	)
	// Lv50 Garchomp (base 130 Atk, 31 IV, 252 EV, Adamant): ((260+31+63)*50/100 + 5)*1.1 = 182*1.1 = 200
	if st.Atk != 200 {
		t.Fatalf("expected Lv50 Adamant 252 Atk Garchomp to have 200 Atk, got %d", st.Atk)
	}

	shedinja := cat.SpeciesByID[292]
	shSt := ComputeStatsFull(
		shedinja.SpeciesID,
		shedinja.BaseStats,
		gamedata.BaseStats{HP: 31, Atk: 31, Def: 31, SpAtk: 31, SpDef: 31, Spd: 31},
		gamedata.BaseStats{HP: 252},
		adamant,
		50,
	)
	if shSt.MaxHP != 1 {
		t.Fatalf("Shedinja must always have 1 MaxHP, got %d", shSt.MaxHP)
	}
}

func TestMedicineRulesBlockPotionOnFaintedAndAllowRevive(t *testing.T) {
	cat := loadBattleCatalog(t)
	potion := cat.Items["ITEM_POTION"]
	revive := cat.Items["ITEM_REVIVE"]
	antidote := cat.Items["ITEM_ANTIDOTE"]

	hp, status, msg, ok := ApplyMedicineEffect(potion, 0, 50, "none")
	if ok || hp != 0 {
		t.Fatalf("Potion must not heal 0 HP Pokemon: ok=%v hp=%d msg=%s", ok, hp, msg)
	}
	hp, status, msg, ok = ApplyMedicineEffect(revive, 0, 50, "psn")
	if !ok || hp != 25 || status != "none" {
		t.Fatalf("Revive must restore 50%% HP and clear status: ok=%v hp=%d status=%s msg=%s", ok, hp, status, msg)
	}
	hp, status, msg, ok = ApplyMedicineEffect(antidote, 30, 50, "psn")
	if !ok || status != "none" {
		t.Fatalf("Antidote must cure poison: ok=%v status=%s msg=%s", ok, status, msg)
	}
}

func TestAbilitiesHeldItemsProtectAndStruggle(t *testing.T) {
	cat := loadBattleCatalog(t)
	rng := rand.New(rand.NewSource(99))

	// Levitate grants Ground immunity
	gengar := &Combatant{
		ID: "g", Species: cat.SpeciesByID[94], Nickname: "Gengar", Level: 50,
		HP: 120, MaxHP: 120, Def: 80, SpDef: 80, AbilityID: "ABILITY_LEVITATE",
	}
	atk := &Combatant{
		ID: "a", Species: cat.SpeciesByID[445], Nickname: "Garchomp", Level: 50,
		HP: 180, MaxHP: 180, Atk: 150, Def: 100, SpAtk: 80, SpDef: 80, Spd: 120,
	}
	eq := cat.Moves["MOVE_EARTHQUAKE"]
	dmg, eff, _ := ComputeDamage(cat, atk, gengar, eq, rng)
	if dmg != 0 || eff != 0 {
		t.Fatalf("Levitate must grant Ground immunity, got dmg=%d eff=%v", dmg, eff)
	}

	// Protect blocks incoming attack
	gengar.Protected = true
	ev := ExecuteMoveTurn(cat, atk, gengar, "player", "opponent", cat.Moves["MOVE_TACKLE"], rng)
	if len(ev) == 0 || gengar.HP != 120 {
		t.Fatalf("Protect must negate incoming attack, HP=%d", gengar.HP)
	}

	// Sturdy leaves full-HP defender at 1 HP
	magnemite := &Combatant{
		ID: "m", Species: cat.SpeciesByID[81], Nickname: "Magnemite", Level: 5,
		HP: 20, MaxHP: 20, Def: 10, SpDef: 10, AbilityID: "ABILITY_STURDY",
	}
	ExecuteMoveTurn(cat, atk, magnemite, "player", "opponent", cat.Moves["MOVE_EARTHQUAKE"], rng)
	if magnemite.HP != 1 {
		t.Fatalf("Sturdy must leave full-HP target at 1 HP, got %d", magnemite.HP)
	}

	// Leftovers heals 1/16 at end of turn
	atk.HP = 100
	atk.MaxHP = 160
	atk.HeldItemID = "ITEM_LEFTOVERS"
	evLeft := ApplyEndOfTurnEffects(cat, atk, gengar, "player", "opponent")
	if len(evLeft) == 0 || atk.HP != 110 {
		t.Fatalf("Leftovers must heal 10 HP (1/16 of 160), got HP=%d", atk.HP)
	}

	// Struggle fallback exists
	str := StruggleMove(cat)
	if str.Name == "" || str.Power <= 0 {
		t.Fatalf("invalid StruggleMove: %+v", str)
	}
}

func TestPPRestoreAndBattleStatItems(t *testing.T) {
	cat := loadBattleCatalog(t)
	ether := cat.Items["ITEM_ETHER"]
	maxEther := cat.Items["ITEM_MAX_ETHER"]
	elixir := cat.Items["ITEM_ELIXIR"]
	xAtk := cat.Items["ITEM_X_ATTACK"]
	direHit := cat.Items["ITEM_DIRE_HIT"]
	guardSpec := cat.Items["ITEM_GUARD_SPEC"]

	mon := &Combatant{
		ID: "p1", Species: cat.SpeciesByID[25], Nickname: "Pikachu", Level: 25,
		HP: 60, MaxHP: 60, Status: "none",
		Moves: []MoveSlot{
			{Slot: 0, MoveID: "MOVE_THUNDERSHOCK", PP: 5, MaxPP: 30},
			{Slot: 1, MoveID: "MOVE_QUICK_ATTACK", PP: 20, MaxPP: 30},
		},
	}

	if _, ok := ApplyPPRestoreItem(ether, mon, 0); !ok || mon.Moves[0].PP != 15 {
		t.Fatalf("expected Ether to restore 10 PP (5->15), got %d ok=%v", mon.Moves[0].PP, ok)
	}
	if _, ok := ApplyPPRestoreItem(maxEther, mon, 0); !ok || mon.Moves[0].PP != 30 {
		t.Fatalf("expected Max Ether to fill PP to 30, got %d ok=%v", mon.Moves[0].PP, ok)
	}
	if _, ok := ApplyPPRestoreItem(maxEther, mon, 0); ok {
		t.Fatal("expected Max Ether to reject already-full move")
	}
	mon.Moves[0].PP = 10
	if _, ok := ApplyPPRestoreItem(elixir, mon, 0); !ok || mon.Moves[0].PP != 20 || mon.Moves[1].PP != 30 {
		t.Fatalf("expected Elixir to restore both moves, got %d / %d", mon.Moves[0].PP, mon.Moves[1].PP)
	}

	side := &SideConditions{}
	if ev, ok := ApplyBattleStatItem(xAtk, mon, side); !ok || mon.Stages.Atk != 2 || ev.Kind != "stat" {
		t.Fatalf("expected X Attack +2 Atk stage, got stage=%d ok=%v ev=%+v", mon.Stages.Atk, ok, ev)
	}
	mon.Stages.Atk = 6
	if _, ok := ApplyBattleStatItem(xAtk, mon, side); ok {
		t.Fatal("expected X Attack to reject when Atk stage is already +6")
	}
	if _, ok := ApplyBattleStatItem(direHit, mon, side); !ok || !mon.CritBoosted {
		t.Fatal("expected Dire Hit to enable CritBoosted")
	}
	if _, ok := ApplyBattleStatItem(direHit, mon, side); ok {
		t.Fatal("expected second Dire Hit to be rejected while active")
	}
	if _, ok := ApplyBattleStatItem(guardSpec, mon, side); !ok || side.MistTurns != 5 {
		t.Fatalf("expected Guard Spec to set MistTurns=5, got %d ok=%v", side.MistTurns, ok)
	}
	if _, ok := ApplyBattleStatItem(guardSpec, mon, side); ok {
		t.Fatal("expected second Guard Spec to be rejected while Mist active")
	}
}
