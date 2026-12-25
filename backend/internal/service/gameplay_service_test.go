package service

import (
	"context"
	"errors"
	"math/rand"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

// stubSession implements PlayerSession purely in memory without WebSockets or realtime.Client.
type stubSession struct {
	userID       string
	username     string
	charID       string
	mapID        string
	x, y         int
	facing       string
	surfing      bool
	biking       bool
	running      bool
	lastStepAt     time.Time
	stepNonce      uint64
	pendingMoves   [][2]string
	cachedFlags    map[string]bool
	flagsCached    bool
	routeLocks     map[string]bool
	posDirty       bool
	lastPosSavedAt time.Time
}

func (s *stubSession) SessionUserID() string                      { return s.userID }
func (s *stubSession) SessionUsername() string                    { return s.username }
func (s *stubSession) SessionCharacterID() string                 { return s.charID }
func (s *stubSession) Position() (string, int, int, string)       { return s.mapID, s.x, s.y, s.facing }
func (s *stubSession) SetPosition(m string, x, y int, f string)   { s.mapID, s.x, s.y, s.facing = m, x, y, f }
func (s *stubSession) MovementFlags() (bool, bool, bool)          { return s.surfing, s.biking, s.running }
func (s *stubSession) SetMovementFlags(su, bi, ru bool)           { s.surfing, s.biking, s.running = su, bi, ru }
func (s *stubSession) StepTiming() (time.Time, uint64)            { return s.lastStepAt, s.stepNonce }
func (s *stubSession) RecordStep(at time.Time) uint64             { s.lastStepAt = at; s.stepNonce++; return s.stepNonce }
func (s *stubSession) AppendPendingMove(pokemonID, moveID string) { s.pendingMoves = append(s.pendingMoves, [2]string{pokemonID, moveID}) }
func (s *stubSession) ConsumePendingMove(pokemonID, moveID string) bool {
	for i, pm := range s.pendingMoves {
		if pm[0] == pokemonID && pm[1] == moveID {
			s.pendingMoves = append(s.pendingMoves[:i], s.pendingMoves[i+1:]...)
			return true
		}
	}
	return false
}
func (s *stubSession) CachedFlags() (map[string]bool, bool) {
	if !s.flagsCached {
		return nil, false
	}
	return s.cachedFlags, true
}
func (s *stubSession) SetCachedFlags(flags map[string]bool) {
	s.cachedFlags = flags
	s.flagsCached = true
}
func (s *stubSession) InvalidateFlagsCache() {
	s.flagsCached = false
	s.cachedFlags = nil
}
func (s *stubSession) CachedRouteLock(zone string) (bool, bool) {
	if s.routeLocks == nil {
		return false, false
	}
	v, ok := s.routeLocks[zone]
	return v, ok
}
func (s *stubSession) SetCachedRouteLock(zone string, locked bool) {
	if s.routeLocks == nil {
		s.routeLocks = make(map[string]bool)
	}
	s.routeLocks[zone] = locked
}
func (s *stubSession) InvalidateRouteLockCache()        { s.routeLocks = nil }
func (s *stubSession) PositionDirty() (bool, time.Time) { return s.posDirty, s.lastPosSavedAt }
func (s *stubSession) MarkPositionDirty()               { s.posDirty = true }
func (s *stubSession) MarkPositionSaved(at time.Time)   { s.posDirty = false; s.lastPosSavedAt = at }

// stubBattleRegistry implements BattleRegistry purely in memory without realtime.Hub.
type stubBattleRegistry struct {
	battles map[string]*battle.ActiveBattle
}

func newStubBattleRegistry() *stubBattleRegistry {
	return &stubBattleRegistry{battles: make(map[string]*battle.ActiveBattle)}
}

func (r *stubBattleRegistry) InAnyBattle(charID string) bool            { return r.battles[charID] != nil }
func (r *stubBattleRegistry) GetBattle(charID string) *battle.ActiveBattle { return r.battles[charID] }
func (r *stubBattleRegistry) SetBattle(b *battle.ActiveBattle)          { r.battles[b.CharacterID] = b }
func (r *stubBattleRegistry) ClearBattle(charID string)                 { delete(r.battles, charID) }

// stubRepo implements the Service methods exercised by WorldService and BattleService tests.
type stubRepo struct {
	Service
	party       []model.PokemonInstance
	flags       map[string]int
	routeLocked map[string]bool
	seenSpecies map[int]bool
	savedPos           int
	savedStates        int
	consumedItems      map[string]int
	denyConsume        bool
	listFlagsCalls     int
	isRouteLockedCalls int
}

func newStubRepo(party []model.PokemonInstance) *stubRepo {
	return &stubRepo{
		party:         party,
		flags:         map[string]int{},
		routeLocked:   map[string]bool{},
		seenSpecies:   map[int]bool{},
		consumedItems: map[string]int{},
	}
}

func (r *stubRepo) ConsumeItem(ctx context.Context, charID, itemID string, qty int) (bool, error) {
	if r.denyConsume {
		return false, nil
	}
	if r.consumedItems == nil {
		r.consumedItems = map[string]int{}
	}
	r.consumedItems[itemID] += qty
	return true, nil
}

func (r *stubRepo) ListFlags(ctx context.Context, charID string) (map[string]int, error) {
	r.listFlagsCalls++
	out := make(map[string]int, len(r.flags))
	for k, v := range r.flags {
		out[k] = v
	}
	return out, nil
}
func (r *stubRepo) SetFlag(ctx context.Context, charID, key string, val int) error {
	r.flags[key] = val
	return nil
}
func (r *stubRepo) IsRouteLocked(ctx context.Context, charID, mapID string) (bool, error) {
	r.isRouteLockedCalls++
	return r.routeLocked[mapID], nil
}
func (r *stubRepo) LockRouteEncounter(ctx context.Context, charID, mapID string, speciesID int, outcome string) error {
	r.routeLocked[mapID] = true
	return nil
}
func (r *stubRepo) SaveCharacterPosition(ctx context.Context, ch *model.Character) error {
	r.savedPos++
	return nil
}
func (r *stubRepo) ListOwnedFamilyRoots(ctx context.Context, charID string) (map[int]bool, error) {
	return map[int]bool{}, nil
}
func (r *stubRepo) ListParty(ctx context.Context, charID string) ([]model.PokemonInstance, error) {
	return append([]model.PokemonInstance(nil), r.party...), nil
}
func (r *stubRepo) MarkPokedexSeen(ctx context.Context, charID string, speciesID int) error {
	r.seenSpecies[speciesID] = true
	return nil
}
func (r *stubRepo) SavePokemonBattleState(ctx context.Context, pokemonID string, hp int, status string, moves []model.PokemonMove) error {
	r.savedStates++
	return nil
}
func (r *stubRepo) SavePokemonExpLevelAndEVs(ctx context.Context, pokemonID string, exp, level, maxHP, hp int, evs gamedata.BaseStats) error {
	return nil
}
func (r *stubRepo) ListBadges(ctx context.Context, charID string) ([]string, error) {
	return nil, nil
}
func (r *stubRepo) HealParty(ctx context.Context, charID string) error { return nil }

func TestWorldServiceProcessMoveStepWithStubSession(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	repo := newStubRepo(nil)
	reg := newStubBattleRegistry()
	ws := NewWorldService(repo, cat, reg)

	ch := &model.Character{
		ID: "char-1", UserID: "user-1", RoomID: "room-1",
		MapID: "MAP_LITTLEROOT_TOWN", X: 10, Y: 9, Facing: "down",
		RespawnMapID: "MAP_LITTLEROOT_TOWN", RespawnX: 10, RespawnY: 9,
	}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID, x: ch.X, y: ch.Y, facing: ch.Facing}
	rng := rand.New(rand.NewSource(42))
	t0 := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

	res := ws.ProcessMoveStep(context.Background(), sess, ch, 0, 1, "down", false, t0, rng)
	if !res.Accepted {
		t.Fatalf("expected valid step down from (10,9) in Littleroot Town to be accepted")
	}
	if ch.X != 10 || ch.Y != 10 {
		t.Fatalf("expected character at (10,10), got (%d,%d)", ch.X, ch.Y)
	}
	_, sx, sy, sf := sess.Position()
	if sx != 10 || sy != 10 || sf != "down" {
		t.Fatalf("expected session synced to (10,10,down), got (%d,%d,%s)", sx, sy, sf)
	}
	if _, nonce := sess.StepTiming(); nonce != 1 {
		t.Fatalf("expected StepNonce=1 after 1 accepted step, got %d", nonce)
	}
	if repo.savedPos != 1 {
		t.Fatalf("expected SaveCharacterPosition called once, got %d", repo.savedPos)
	}

	// Rapid step within MinWalkStep must be rejected by server rate-limit without touching DB.
	flagsBefore := repo.listFlagsCalls
	locksBefore := repo.isRouteLockedCalls
	tooFast := ws.ProcessMoveStep(context.Background(), sess, ch, 0, 1, "down", false, t0.Add(20*time.Millisecond), rng)
	if tooFast.Accepted {
		t.Fatalf("expected step within MinWalkStep to be rejected")
	}
	if repo.listFlagsCalls != flagsBefore || repo.isRouteLockedCalls != locksBefore {
		t.Fatalf("expected 0 DB calls on rate-limited step, got flags=%d locks=%d", repo.listFlagsCalls-flagsBefore, repo.isRouteLockedCalls-locksBefore)
	}

	// Next valid step within PositionFlushInterval must reuse session caches and throttle SaveCharacterPosition.
	step2 := ws.ProcessMoveStep(context.Background(), sess, ch, 0, -1, "up", false, t0.Add(200*time.Millisecond), rng)
	if !step2.Accepted {
		t.Fatalf("expected step back up to (10,9) to be accepted")
	}
	if repo.listFlagsCalls != 1 || repo.isRouteLockedCalls != 1 {
		t.Fatalf("expected session caches to prevent repeat ListFlags/IsRouteLocked calls, got flags=%d locks=%d", repo.listFlagsCalls, repo.isRouteLockedCalls)
	}
	if repo.savedPos != 1 {
		t.Fatalf("expected SaveCharacterPosition throttled (still 1), got %d", repo.savedPos)
	}
	if dirty, _ := sess.PositionDirty(); !dirty {
		t.Fatalf("expected session position marked dirty after throttled step")
	}

	// FlushPosition persists the dirty coordinate and clears the dirty flag.
	ws.FlushPosition(context.Background(), sess, ch)
	if repo.savedPos != 2 {
		t.Fatalf("expected FlushPosition to persist dirty position (savedPos=2), got %d", repo.savedPos)
	}
	if dirty, _ := sess.PositionDirty(); dirty {
		t.Fatalf("expected dirty flag cleared after FlushPosition")
	}
}

func TestBattleServiceStartWildAndExecuteActionWithStubSession(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	sp := cat.SpeciesByID[252] // Treecko
	if sp == nil {
		t.Fatalf("expected Treecko (#252) in catalog")
	}
	st := battle.ComputeStats(sp.BaseStats, 12)
	party := []model.PokemonInstance{{
		ID: "mon-1", CharacterID: "char-1", SpeciesID: sp.SpeciesID, Nickname: sp.Name,
		Level: 12, HP: st.MaxHP, MaxHP: st.MaxHP, AbilityID: battle.FirstAbility(sp.Abilities),
		Nature: "Seria", Gender: "male", Status: "none", Location: "party", SlotIndex: 0,
		Moves: []model.PokemonMove{{Slot: 0, MoveID: "MOVE_POUND", PP: 35, MaxPP: 35}},
	}}
	repo := newStubRepo(party)
	reg := newStubBattleRegistry()
	bs := NewBattleService(repo, cat, reg)

	room := &model.Room{ID: "room-1", Seed: "UNITSEED", Rules: model.DefaultRoomRules()}
	ch := &model.Character{
		ID: "char-1", UserID: "user-1", RoomID: room.ID,
		MapID: "MAP_ROUTE101", X: 10, Y: 10, Facing: "up", HasStarter: true,
		RespawnMapID: "MAP_LITTLEROOT_TOWN", RespawnX: 10, RespawnY: 9,
	}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID, x: ch.X, y: ch.Y, facing: ch.Facing}
	rng := rand.New(rand.NewSource(7))

	started := bs.StartWildBattle(context.Background(), sess, room, ch, "land", rng)
	if started == nil || started.Battle == nil {
		t.Fatalf("expected wild battle to start on MAP_ROUTE101")
	}
	if !reg.InAnyBattle(ch.ID) {
		t.Fatalf("expected battle registered in BattleRegistry")
	}
	if !repo.seenSpecies[started.Battle.WildMon.Species.SpeciesID] {
		t.Fatalf("expected wild species marked seen in Pokedex")
	}

	turnRes := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: started.Battle.ID,
		Kind:     "move",
		MoveSlot: 0,
	}, rng)
	if turnRes.Err != nil {
		t.Fatalf("unexpected error executing move: %v", turnRes.Err)
	}
	if len(turnRes.Events) == 0 {
		t.Fatalf("expected non-empty battle events after executing a move")
	}

	if turnRes.Outcome == OutcomeOngoing {
		// Verify disconnect persistence saves active PvE battle HP/status/PP before leaving.
		beforeSave := repo.savedStates
		bs.PersistActiveBattleOnDisconnect(context.Background(), ch.ID)
		if repo.savedStates <= beforeSave {
			t.Fatalf("expected PersistActiveBattleOnDisconnect to persist party battle state")
		}

		fleeRes := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
			BattleID: started.Battle.ID,
			Kind:     "run",
		}, rng)
		if fleeRes.Err != nil || fleeRes.Outcome != OutcomeFled {
			t.Fatalf("expected clean flee outcome, got outcome=%q err=%v", fleeRes.Outcome, fleeRes.Err)
		}
		if reg.InAnyBattle(ch.ID) {
			t.Fatalf("expected battle cleared from BattleRegistry after fleeing")
		}
		if repo.savedStates == 0 {
			t.Fatalf("expected combatant state persisted after battle end")
		}
	}
}

func TestClassifyDBErrorAndEncounterZones(t *testing.T) {
	if err := classifyDBError(&pgconn.PgError{Code: "P0001", Message: "Equipo lleno"}); !errors.Is(err, ErrConflict) || err.Error() != "Equipo lleno" {
		t.Fatalf("expected BusinessError wrapping ErrConflict for P0001, got %v", err)
	}
	if err := classifyDBError(&pgconn.PgError{Code: "P0002"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for P0002, got %v", err)
	}
	if err := classifyDBError(&pgconn.PgError{Code: "23505"}); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists for 23505, got %v", err)
	}
	if err := classifyDBError(&pgconn.PgError{Code: "23514"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for 23514, got %v", err)
	}

	cat := &gamedata.Catalog{}
	if got := cat.EncounterZone("MAP_GRANITE_CAVE_B2F"); got != "MAP_GRANITE_CAVE" {
		t.Fatalf("expected MAP_GRANITE_CAVE, got %q", got)
	}
	if got := cat.EncounterZone("MAP_VICTORY_ROAD_1F"); got != "MAP_VICTORY_ROAD" {
		t.Fatalf("expected MAP_VICTORY_ROAD, got %q", got)
	}
	if got := cat.EncounterZone("MAP_ROUTE101"); got != "MAP_ROUTE101" {
		t.Fatalf("expected MAP_ROUTE101, got %q", got)
	}
}

func TestBattleServiceChoiceLockTurnIncrementAndFailedFlee(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	sp1 := cat.SpeciesByID[143] // Snorlax (slow, high HP)
	sp2 := cat.SpeciesByID[252] // Treecko (second party member for switch)
	wildSp := cat.SpeciesByID[291] // Ninjask (very fast wild mon)

	repo := newStubRepo(nil)
	reg := newStubBattleRegistry()
	bs := NewBattleService(repo, cat, reg)

	mon1 := &battle.Combatant{
		ID: "mon-1", Species: sp1, Nickname: "Snorlax", Level: 30,
		HP: 200, MaxHP: 200, Atk: 90, Def: 90, SpAtk: 50, SpDef: 90, Spd: 15,
		HeldItemID: "ITEM_CHOICE_BAND", Status: "none",
		Moves: []battle.MoveSlot{
			{Slot: 0, MoveID: "MOVE_GROWL", PP: 40, MaxPP: 40},
			{Slot: 1, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35},
		},
	}
	mon2 := &battle.Combatant{
		ID: "mon-2", Species: sp2, Nickname: "Treecko", Level: 30,
		HP: 120, MaxHP: 120, Atk: 60, Def: 60, SpAtk: 60, SpDef: 60, Spd: 80,
		Status: "none",
		Moves:  []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_POUND", PP: 35, MaxPP: 35}},
	}
	wild := &battle.Combatant{
		ID: "wild-1", Species: wildSp, Nickname: "Ninjask", Level: 30,
		HP: 150, MaxHP: 150, Atk: 30, Def: 80, SpAtk: 30, SpDef: 80, Spd: 200,
		Status: "none",
		Moves:  []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_GROWL", PP: 40, MaxPP: 40}},
	}
	b := &battle.ActiveBattle{
		ID: "battle-1", RoomID: "room-1", CharacterID: "char-1", MapID: "MAP_ROUTE101",
		LastActivityAt: time.Now(), Turn: 1, Field: battle.NewBattleField(),
		PlayerParty: []*battle.Combatant{mon1, mon2}, ActiveIdx: 0,
		Participants: map[string]bool{"mon-1": true},
		PlayerMon: mon1, WildMon: wild,
	}
	reg.SetBattle(b)

	room := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.DefaultRoomRules()}
	ch := &model.Character{ID: "char-1", UserID: "user-1", RoomID: room.ID, MapID: "MAP_ROUTE101"}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID}
	rng := rand.New(rand.NewSource(11))

	// 1. Choice Band locks into slot 0 (MOVE_GROWL) after using it.
	r1 := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "move", MoveSlot: 0,
	}, rng)
	if r1.Err != nil || mon1.LockedMoveID != "MOVE_GROWL" {
		t.Fatalf("expected Choice Band to lock MOVE_GROWL, err=%v locked=%q", r1.Err, mon1.LockedMoveID)
	}
	if b.Turn != 2 {
		t.Fatalf("expected Turn=2 after move turn, got %d", b.Turn)
	}

	// Attempting slot 1 (MOVE_TACKLE) while Choice-locked must be rejected.
	rBlocked := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "move", MoveSlot: 1,
	}, rng)
	if rBlocked.Err == nil {
		t.Fatal("expected Choice Band to reject selecting a different move")
	}

	// 2. Failed wild flee executes opponent turn AND increments b.Turn.
	// Pick a deterministic seed where rng.Intn(256) >= (15*128)/200 + 30 = 39.
	var failSeed int64 = 1
	for ; failSeed < 500; failSeed++ {
		if rand.New(rand.NewSource(failSeed)).Intn(256) >= 39 {
			break
		}
	}
	rFleeFail := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "run",
	}, rand.New(rand.NewSource(failSeed)))
	if rFleeFail.Err != nil || rFleeFail.Outcome != OutcomeOngoing {
		t.Fatalf("expected failed flee to stay ongoing, outcome=%q err=%v", rFleeFail.Outcome, rFleeFail.Err)
	}
	if len(rFleeFail.Events) < 2 || rFleeFail.Events[0].Kind != "flee_fail" {
		t.Fatalf("expected flee_fail followed by opponent turn events, got %+v", rFleeFail.Events)
	}
	if b.Turn != 3 {
		t.Fatalf("expected Turn=3 after failed flee opponent turn, got %d", b.Turn)
	}

	// 3. Switching clears Choice lock AND increments b.Turn via performOpponentTurn.
	rSwitch := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "switch", SwitchPokemonID: "mon-2",
	}, rng)
	if rSwitch.Err != nil {
		t.Fatalf("unexpected switch error: %v", rSwitch.Err)
	}
	if mon1.LockedMoveID != "" {
		t.Fatalf("expected switching out to clear LockedMoveID, still %q", mon1.LockedMoveID)
	}
	if b.Turn != 4 {
		t.Fatalf("expected Turn=4 after voluntary switch opponent turn, got %d", b.Turn)
	}
}

func TestBattleServiceTargetedItemsRevivePermadeathAndEther(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	sp := cat.SpeciesByID[252]
	repo := newStubRepo(nil)
	reg := newStubBattleRegistry()
	bs := NewBattleService(repo, cat, reg)

	active := &battle.Combatant{
		ID: "mon-active", Species: sp, Nickname: "Treecko", Level: 20,
		HP: 60, MaxHP: 60, Atk: 40, Def: 40, SpAtk: 40, SpDef: 40, Spd: 50, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_POUND", PP: 10, MaxPP: 35}},
	}
	fainted := &battle.Combatant{
		ID: "mon-bench", Species: sp, Nickname: "Torchic", Level: 20,
		HP: 0, MaxHP: 60, Atk: 40, Def: 40, SpAtk: 40, SpDef: 40, Spd: 40, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_SCRATCH", PP: 35, MaxPP: 35}},
	}
	wild := &battle.Combatant{
		ID: "wild-1", Species: sp, Nickname: "Zigzagoon", Level: 5,
		HP: 80, MaxHP: 80, Atk: 5, Def: 40, SpAtk: 5, SpDef: 40, Spd: 10, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_SPLASH", PP: 40, MaxPP: 40}},
	}
	b := &battle.ActiveBattle{
		ID: "battle-items", RoomID: "room-1", CharacterID: "char-1", MapID: "MAP_ROUTE101",
		LastActivityAt: time.Now(), Turn: 1, Field: battle.NewBattleField(),
		PlayerParty: []*battle.Combatant{active, fainted}, ActiveIdx: 0,
		Participants: map[string]bool{"mon-active": true},
		PlayerMon: active, WildMon: wild,
	}
	reg.SetBattle(b)

	permaRoom := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.RoomRules{Permadeath: true}}
	normalRoom := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.RoomRules{Permadeath: false}}
	ch := &model.Character{ID: "char-1", UserID: "user-1", RoomID: "room-1", MapID: "MAP_ROUTE101"}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID}
	rng := rand.New(rand.NewSource(3))

	// Permadeath strictly blocks Revive.
	rBlocked := bs.ExecuteAction(context.Background(), sess, permaRoom, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_REVIVE", TargetPokemonID: "mon-bench",
	}, rng)
	if rBlocked.Err == nil {
		t.Fatal("expected Permadeath to block ITEM_REVIVE")
	}

	// Normal rules allow Revive on benched fainted mon without touching active HP bar (HPAfter == -1).
	rRev := bs.ExecuteAction(context.Background(), sess, normalRoom, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_REVIVE", TargetPokemonID: "mon-bench",
	}, rng)
	if rRev.Err != nil || fainted.HP != 30 {
		t.Fatalf("expected benched Revive to restore 30 HP, got hp=%d err=%v", fainted.HP, rRev.Err)
	}
	if rRev.Events[0].HPAfter != -1 {
		t.Fatalf("expected HPAfter=-1 for benched heal event, got %d", rRev.Events[0].HPAfter)
	}

	// X Attack boosts active Atk stage by +2.
	rXAtk := bs.ExecuteAction(context.Background(), sess, normalRoom, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_X_ATTACK",
	}, rng)
	if rXAtk.Err != nil || active.Stages.Atk != 2 {
		t.Fatalf("expected ITEM_X_ATTACK to raise Atk stage to +2, got %d err=%v", active.Stages.Atk, rXAtk.Err)
	}

	// Ether restores PP on selected move slot.
	rEther := bs.ExecuteAction(context.Background(), sess, normalRoom, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_ETHER", TargetPokemonID: "mon-active", TargetMoveSlot: 0,
	}, rng)
	if rEther.Err != nil || active.Moves[0].PP != 20 {
		t.Fatalf("expected ITEM_ETHER to restore PP 10->20, got %d err=%v", active.Moves[0].PP, rEther.Err)
	}
}

func TestActionUseItemZeroInventoryDoesNotMutateState(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	sp := cat.SpeciesByID[252]
	repo := newStubRepo(nil)
	repo.denyConsume = true
	reg := newStubBattleRegistry()
	bs := NewBattleService(repo, cat, reg)

	active := &battle.Combatant{
		ID: "mon-active", Species: sp, Nickname: "Treecko", Level: 20,
		HP: 60, MaxHP: 60, Atk: 40, Def: 40, SpAtk: 40, SpDef: 40, Spd: 50, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_POUND", PP: 10, MaxPP: 35}},
	}
	wild := &battle.Combatant{
		ID: "wild-1", Species: sp, Nickname: "Zigzagoon", Level: 5,
		HP: 80, MaxHP: 80, Atk: 5, Def: 40, SpAtk: 5, SpDef: 40, Spd: 10, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_SPLASH", PP: 40, MaxPP: 40}},
	}
	b := &battle.ActiveBattle{
		ID: "battle-zero-inv", RoomID: "room-1", CharacterID: "char-1", MapID: "MAP_ROUTE101",
		LastActivityAt: time.Now(), Turn: 1, Field: battle.NewBattleField(),
		PlayerParty: []*battle.Combatant{active}, ActiveIdx: 0,
		Participants: map[string]bool{"mon-active": true},
		PlayerMon: active, WildMon: wild,
	}
	reg.SetBattle(b)

	room := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.DefaultRoomRules()}
	ch := &model.Character{ID: "char-1", UserID: "user-1", RoomID: "room-1", MapID: "MAP_ROUTE101"}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID}
	rng := rand.New(rand.NewSource(9))

	// X Attack with 0 inventory must error and leave Stages untouched.
	resXAtk := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_X_ATTACK",
	}, rng)
	if resXAtk.Err == nil || active.Stages.Atk != 0 {
		t.Fatalf("expected 0-inventory ITEM_X_ATTACK to fail without mutating Stages.Atk, got stage=%d err=%v", active.Stages.Atk, resXAtk.Err)
	}

	// Dire Hit with 0 inventory must error and leave CritBoosted false.
	resDire := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_DIRE_HIT",
	}, rng)
	if resDire.Err == nil || active.CritBoosted {
		t.Fatalf("expected 0-inventory ITEM_DIRE_HIT to fail without mutating CritBoosted, got crit=%v err=%v", active.CritBoosted, resDire.Err)
	}

	// Guard Spec with 0 inventory must error and leave MistTurns == 0.
	resGuard := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_GUARD_SPEC",
	}, rng)
	if resGuard.Err == nil || b.Field.PlayerSide.MistTurns != 0 {
		t.Fatalf("expected 0-inventory ITEM_GUARD_SPEC to fail without mutating MistTurns, got mist=%d err=%v", b.Field.PlayerSide.MistTurns, resGuard.Err)
	}

	// Ether with 0 inventory must error and leave Move PP untouched.
	resEther := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "item", ItemID: "ITEM_ETHER", TargetPokemonID: "mon-active", TargetMoveSlot: 0,
	}, rng)
	if resEther.Err == nil || active.Moves[0].PP != 10 {
		t.Fatalf("expected 0-inventory ITEM_ETHER to fail without mutating PP, got pp=%d err=%v", active.Moves[0].PP, resEther.Err)
	}
}
