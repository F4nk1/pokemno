package service

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/world"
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
	gymState       *world.GymSessionState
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
func (s *stubSession) GymState() *world.GymSessionState {
	if s.gymState == nil {
		s.gymState = &world.GymSessionState{MapID: s.mapID}
	}
	return s.gymState
}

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
	party              []model.PokemonInstance
	flags              map[string]int
	items              map[string]int
	badges             []string
	routeLocked        map[string]bool
	seenSpecies        map[int]bool
	savedPos           int
	savedStates        int
	consumedItems      map[string]int
	denyConsume        bool
	listFlagsCalls     int
	isRouteLockedCalls int
	evolvedSpecies     map[string]int
	friendshipUpdates  map[string]int
	hofRecords         []string
	moneyDelta         int
	repelSaves         int
}

func newStubRepo(party []model.PokemonInstance) *stubRepo {
	return &stubRepo{
		party:             party,
		flags:             map[string]int{},
		items:             map[string]int{},
		routeLocked:       map[string]bool{},
		seenSpecies:       map[int]bool{},
		consumedItems:     map[string]int{},
		evolvedSpecies:    map[string]int{},
		friendshipUpdates: map[string]int{},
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
func (r *stubRepo) SaveCharacterRepel(ctx context.Context, ch *model.Character) error {
	r.repelSaves++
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
func (r *stubRepo) UpdatePokemonFriendship(ctx context.Context, pokemonID string, friendship int) error {
	if r.friendshipUpdates == nil {
		r.friendshipUpdates = map[string]int{}
	}
	r.friendshipUpdates[pokemonID] = friendship
	for i := range r.party {
		if r.party[i].ID == pokemonID {
			r.party[i].Friendship = friendship
		}
	}
	return nil
}
func (r *stubRepo) EvolvePokemon(ctx context.Context, charID, pokemonID, oldSpeciesName string, newSpeciesID int, newName, newAbility string, isShiny bool, newMaxHP, newHP int) error {
	if r.evolvedSpecies == nil {
		r.evolvedSpecies = map[string]int{}
	}
	r.evolvedSpecies[pokemonID] = newSpeciesID
	return nil
}
func (r *stubRepo) HasItem(ctx context.Context, charID, itemID string) (bool, error) {
	return r.items[itemID] > 0, nil
}
func (r *stubRepo) GrantItem(ctx context.Context, charID, itemID string, qty int) error {
	if r.items == nil {
		r.items = map[string]int{}
	}
	r.items[itemID] += qty
	return nil
}
func (r *stubRepo) AddMoney(ctx context.Context, ch *model.Character, delta int) error {
	r.moneyDelta += delta
	ch.Money += delta
	return nil
}
func (r *stubRepo) RecordHallOfFame(ctx context.Context, roomID, charID, partySnapshotJSON string) (string, error) {
	r.hofRecords = append(r.hofRecords, partySnapshotJSON)
	return "hof-1", nil
}
func (r *stubRepo) LearnMove(ctx context.Context, pokemonID, moveID string, pp int) (bool, error) {
	return false, nil
}
func (r *stubRepo) ListBadges(ctx context.Context, charID string) ([]string, error) {
	return append([]string(nil), r.badges...), nil
}
func (r *stubRepo) SaveCaughtPokemon(ctx context.Context, charID, mapID string, mon *model.PokemonInstance) error {
	r.party = append(r.party, *mon)
	return nil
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

func TestUseEvolutionStoneRespectsGenderAndTimeOfDay(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	repo := newStubRepo(nil)
	reg := newStubBattleRegistry()
	social := NewSocialService(repo, cat, reg)
	room := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.DefaultRoomRules()}
	ch := &model.Character{ID: "char-1", UserID: "user-1", RoomID: room.ID}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1"}

	// Female Kirlia (#281) must NOT evolve with ITEM_DAWN_STONE.
	femaleKirlia := &model.PokemonInstance{
		ID: "kirlia-f", CharacterID: ch.ID, SpeciesID: 281, Nickname: "Kirlia",
		Level: 25, HP: 60, MaxHP: 60, Gender: "female", AbilityID: "ABILITY_SYNCHRONIZE", Nature: "Seria",
	}
	resF := social.useEvolutionStoneAt(context.Background(), sess, room, ch, femaleKirlia, "ITEM_DAWN_STONE", time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	if resF.Err == nil {
		t.Fatalf("expected female Kirlia to reject ITEM_DAWN_STONE, got dialog=%+v", resF.Dialog)
	}
	if repo.evolvedSpecies["kirlia-f"] != 0 || repo.consumedItems["ITEM_DAWN_STONE"] != 0 {
		t.Fatalf("female Kirlia must not evolve or consume stone: evolved=%v consumed=%v", repo.evolvedSpecies, repo.consumedItems)
	}

	// Male Kirlia (#281) MUST evolve into Gallade (#475) with ITEM_DAWN_STONE.
	maleKirlia := &model.PokemonInstance{
		ID: "kirlia-m", CharacterID: ch.ID, SpeciesID: 281, Nickname: "Kirlia",
		Level: 25, HP: 60, MaxHP: 60, Gender: "male", AbilityID: "ABILITY_SYNCHRONIZE", Nature: "Seria",
	}
	resM := social.useEvolutionStoneAt(context.Background(), sess, room, ch, maleKirlia, "ITEM_DAWN_STONE", time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	if resM.Err != nil || repo.evolvedSpecies["kirlia-m"] != 475 {
		t.Fatalf("expected male Kirlia to evolve into Gallade (#475), got err=%v evolved=%d", resM.Err, repo.evolvedSpecies["kirlia-m"])
	}

	// Night-only EVO_ITEM (Gligar #207 + ITEM_RAZOR_FANG -> Gliscor #472): blocked during day, succeeds at night.
	gligar := &model.PokemonInstance{
		ID: "gligar-1", CharacterID: ch.ID, SpeciesID: 207, Nickname: "Gligar",
		Level: 30, HP: 80, MaxHP: 80, Gender: "male", AbilityID: "ABILITY_HYPER_CUTTER", Nature: "Seria",
	}
	resDay := social.useEvolutionStoneAt(context.Background(), sess, room, ch, gligar, "ITEM_RAZOR_FANG", time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC))
	if resDay.Err == nil || repo.evolvedSpecies["gligar-1"] != 0 {
		t.Fatalf("expected Gligar + ITEM_RAZOR_FANG to fail during daytime, got err=%v evolved=%d", resDay.Err, repo.evolvedSpecies["gligar-1"])
	}
	resNight := social.useEvolutionStoneAt(context.Background(), sess, room, ch, gligar, "ITEM_RAZOR_FANG", time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC))
	if resNight.Err != nil || repo.evolvedSpecies["gligar-1"] != 472 {
		t.Fatalf("expected Gligar + ITEM_RAZOR_FANG to evolve into Gliscor (#472) at night, got err=%v evolved=%d", resNight.Err, repo.evolvedSpecies["gligar-1"])
	}
}

func TestDefeatingWallaceRecordsHallOfFameAndPersistsFriendship(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	spPlayer := cat.SpeciesByID[254] // Sceptile
	spOpp := cat.SpeciesByID[350]    // Milotic

	repo := newStubRepo(nil)
	reg := newStubBattleRegistry()
	bs := NewBattleService(repo, cat, reg)

	neededExp := battle.ExpForNextLevelCurve(cat, spPlayer.GrowthRate, 50)
	playerMon := &battle.Combatant{
		ID: "mon-champ", Species: spPlayer, Nickname: "Sceptile", Level: 50,
		Exp: neededExp - 1, HP: 180, MaxHP: 180, Friendship: 80,
		Atk: 150, Def: 100, SpAtk: 180, SpDef: 100, Spd: 180,
		Status: "none",
		Moves:  []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_LEAF_BLADE", PP: 15, MaxPP: 15}},
	}
	wallaceLast := &battle.Combatant{
		ID: "wallace-milotic", Species: spOpp, Nickname: "Milotic", Level: 58,
		HP: 1, MaxHP: 200, Atk: 60, Def: 80, SpAtk: 100, SpDef: 100, Spd: 50,
		Status: "none",
		Moves:  []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_SPLASH", PP: 40, MaxPP: 40}},
	}
	b := &battle.ActiveBattle{
		ID: "battle-wallace", RoomID: "room-1", CharacterID: "char-1", MapID: "MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM",
		LastActivityAt: time.Now(), Turn: 1, IsTrainer: true,
		TrainerID: "TRAINER_WALLACE", TrainerName: "Campeón Plubio", RewardMoney: 11600,
		TrainerParty: []*battle.Combatant{wallaceLast}, TrainerIdx: 0,
		Field: battle.NewBattleField(), PlayerParty: []*battle.Combatant{playerMon}, ActiveIdx: 0,
		Participants: map[string]bool{playerMon.ID: true},
		PlayerMon: playerMon, WildMon: wallaceLast,
	}
	reg.SetBattle(b)

	room := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.RoomRules{LevelCapByBadge: false}}
	ch := &model.Character{ID: "char-1", UserID: "user-1", RoomID: room.ID, MapID: "MAP_EVER_GRANDE_CITY_CHAMPIONS_ROOM"}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID}
	rng := rand.New(rand.NewSource(5))

	res := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "move", MoveSlot: 0,
	}, rng)
	if res.Err != nil || res.Outcome != OutcomeWon {
		t.Fatalf("expected victory against Wallace, got outcome=%q err=%v", res.Outcome, res.Err)
	}

	if len(repo.hofRecords) != 1 {
		t.Fatalf("expected RecordHallOfFame called once, got %d", len(repo.hofRecords))
	}
	var snap []map[string]any
	if err := json.Unmarshal([]byte(repo.hofRecords[0]), &snap); err != nil || len(snap) != 1 {
		t.Fatalf("expected JSON array snapshot with 1 mon, got %q err=%v", repo.hofRecords[0], err)
	}
	if int(snap[0]["speciesId"].(float64)) != 254 {
		t.Fatalf("expected Sceptile (#254) in HoF snapshot, got %+v", snap[0])
	}
	sawChampionFeed := false
	for _, f := range res.Feeds {
		if f.Kind == "champion" && strings.Contains(f.Message, "Campeón") {
			sawChampionFeed = true
		}
	}
	if !sawChampionFeed {
		t.Fatalf("expected champion feed notice, got %+v", res.Feeds)
	}

	if got := repo.friendshipUpdates["mon-champ"]; got != 95 {
		t.Fatalf("expected UpdatePokemonFriendship(mon-champ, 95), got %d", got)
	}
	if _, leaked := repo.flags["friendship:mon-champ"]; leaked {
		t.Fatalf("friendship must not be written to character_flags anymore, flags=%+v", repo.flags)
	}
}

func TestFishingFieldActionSelectsRodKind(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	md := cat.Maps["MAP_DEWFORD_TOWN"]
	wx, wy, facing := -1, -1, ""
	for y := 1; y < md.Height-1 && wx < 0; y++ {
		for x := 1; x < md.Width-1; x++ {
			if cat.IsWalkable("MAP_DEWFORD_TOWN", x, y) && cat.IsSurfWater("MAP_DEWFORD_TOWN", x+1, y) {
				wx, wy, facing = x, y, "right"
				break
			}
		}
	}
	if wx < 0 {
		t.Fatal("could not find shoreline tile in MAP_DEWFORD_TOWN")
	}

	var biteSeed int64 = 1
	for ; biteSeed < 100; biteSeed++ {
		if rand.New(rand.NewSource(biteSeed)).Intn(100) < 75 {
			break
		}
	}

	cases := []struct {
		rods []string
		want string
	}{
		{[]string{"ITEM_OLD_ROD"}, "fish_old"},
		{[]string{"ITEM_OLD_ROD", "ITEM_GOOD_ROD"}, "fish_good"},
		{[]string{"ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD"}, "fish_super"},
	}
	for _, tc := range cases {
		repo := newStubRepo(nil)
		for _, r := range tc.rods {
			repo.items[r] = 1
		}
		ws := NewWorldService(repo, cat, newStubBattleRegistry())
		ch := &model.Character{ID: "c1", MapID: "MAP_DEWFORD_TOWN", X: wx, Y: wy, Facing: facing, HasStarter: true}
		sess := &stubSession{charID: "c1", mapID: ch.MapID, x: wx, y: wy, facing: facing}
		res := ws.ExecuteFieldAction(context.Background(), sess, ch, "fish", rand.New(rand.NewSource(biteSeed)))
		if res.SpecialWildKind != tc.want {
			t.Fatalf("rods=%v expected SpecialWildKind=%q, got %q (err=%v)", tc.rods, tc.want, res.SpecialWildKind, res.Err)
		}
	}
}

func TestPivotMovesTriggerSwitchWithBenchAndSkipWithoutBench(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	spLead := cat.SpeciesByID[212]  // Scizor
	spBench := cat.SpeciesByID[254] // Sceptile
	spOpp := cat.SpeciesByID[143]   // Snorlax

	// 1. Player U-turn with alive bench mon triggers AwaitingForcedSwitch & switch_prompt.
	repo := newStubRepo(nil)
	reg := newStubBattleRegistry()
	bs := NewBattleService(repo, cat, reg)
	lead := &battle.Combatant{
		ID: "mon-1", Species: spLead, Nickname: "Scizor", Level: 50,
		HP: 160, MaxHP: 160, Atk: 120, Def: 100, Spd: 100, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_U_TURN", PP: 20, MaxPP: 20}},
	}
	bench := &battle.Combatant{
		ID: "mon-2", Species: spBench, Nickname: "Sceptile", Level: 50,
		HP: 150, MaxHP: 150, Atk: 90, Def: 80, Spd: 120, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_LEAF_BLADE", PP: 15, MaxPP: 15}},
	}
	opp := &battle.Combatant{
		ID: "wild-1", Species: spOpp, Nickname: "Snorlax", Level: 50,
		HP: 300, MaxHP: 300, Atk: 50, Def: 100, Spd: 40, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_SPLASH", PP: 40, MaxPP: 40}},
	}
	b := &battle.ActiveBattle{
		ID: "b-pivot", RoomID: "room-1", CharacterID: "char-1", MapID: "MAP_ROUTE101",
		LastActivityAt: time.Now(), Turn: 1, Field: battle.NewBattleField(),
		PlayerParty: []*battle.Combatant{lead, bench}, ActiveIdx: 0,
		Participants: map[string]bool{lead.ID: true},
		PlayerMon: lead, WildMon: opp,
	}
	reg.SetBattle(b)

	room := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.DefaultRoomRules()}
	ch := &model.Character{ID: "char-1", UserID: "user-1", RoomID: room.ID, MapID: "MAP_ROUTE101"}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID}

	res := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "move", MoveSlot: 0,
	}, rand.New(rand.NewSource(1)))
	if res.Err != nil || res.Outcome != OutcomeOngoing {
		t.Fatalf("unexpected U-turn result: outcome=%q err=%v", res.Outcome, res.Err)
	}
	if opp.HP >= 300 {
		t.Fatalf("expected U-turn to deal damage, opp.HP=%d", opp.HP)
	}
	if !b.AwaitingForcedSwitch {
		t.Fatal("expected U-turn with alive bench mon to trigger AwaitingForcedSwitch")
	}

	// Completing pivot switch brings in Sceptile without giving opponent a free turn.
	sw := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b.ID, Kind: "switch", SwitchPokemonID: bench.ID,
	}, rand.New(rand.NewSource(2)))
	if sw.Err != nil || b.PlayerMon.ID != bench.ID || b.AwaitingForcedSwitch {
		t.Fatalf("pivot switch failed: err=%v active=%s awaiting=%v", sw.Err, b.PlayerMon.ID, b.AwaitingForcedSwitch)
	}

	// 2. Solo mon (no alive bench) using Volt Switch does NOT trigger AwaitingForcedSwitch.
	solo := &battle.Combatant{
		ID: "mon-solo", Species: cat.SpeciesByID[25], Nickname: "Pikachu", Level: 50,
		HP: 140, MaxHP: 140, SpAtk: 100, Def: 70, Spd: 120, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_VOLT_SWITCH", PP: 20, MaxPP: 20}},
	}
	opp2 := &battle.Combatant{
		ID: "wild-2", Species: spOpp, Nickname: "Snorlax", Level: 50,
		HP: 300, MaxHP: 300, SpDef: 100, Spd: 30, Status: "none",
		Moves: []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_SPLASH", PP: 40, MaxPP: 40}},
	}
	b2 := &battle.ActiveBattle{
		ID: "b-pivot-solo", RoomID: "room-1", CharacterID: "char-1", MapID: "MAP_ROUTE101",
		LastActivityAt: time.Now(), Turn: 1, Field: battle.NewBattleField(),
		PlayerParty: []*battle.Combatant{solo}, ActiveIdx: 0,
		Participants: map[string]bool{solo.ID: true},
		PlayerMon: solo, WildMon: opp2,
	}
	reg.SetBattle(b2)
	res2 := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: b2.ID, Kind: "move", MoveSlot: 0,
	}, rand.New(rand.NewSource(3)))
	if res2.Err != nil || b2.AwaitingForcedSwitch {
		t.Fatalf("solo Volt Switch must not prompt switch: err=%v awaiting=%v", res2.Err, b2.AwaitingForcedSwitch)
	}
}

func TestRepelActivationStepCountdownAndWildFilter(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	highLead := []model.PokemonInstance{{
		ID: "lead-50", CharacterID: "char-1", SpeciesID: 254, Nickname: "Sceptile",
		Level: 50, HP: 150, MaxHP: 150, AbilityID: "ABILITY_OVERGROW", Nature: "Seria", Gender: "male", Status: "none",
		Moves: []model.PokemonMove{{Slot: 0, MoveID: "MOVE_POUND", PP: 35, MaxPP: 35}},
	}}
	repo := newStubRepo(highLead)
	reg := newStubBattleRegistry()
	social := NewSocialService(repo, cat, reg)
	ws := NewWorldService(repo, cat, reg)
	bs := NewBattleService(repo, cat, reg)

	room := &model.Room{ID: "room-1", Seed: "SEED", Rules: model.RoomRules{RandomizeWild: false, MaxGeneration: 9}}
	ch := &model.Character{
		ID: "char-1", UserID: "user-1", RoomID: room.ID,
		MapID: "MAP_LITTLEROOT_TOWN", X: 10, Y: 9, Facing: "down", HasStarter: true,
	}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID, x: ch.X, y: ch.Y, facing: ch.Facing}

	// 1. Activating ITEM_REPEL consumes 1 item, sets 100 steps, and persists.
	useRes := social.UseOverworldItem(context.Background(), sess, room, ch, "ITEM_REPEL", "")
	if useRes.Err != nil || ch.RepelSteps != 100 || repo.consumedItems["ITEM_REPEL"] != 1 || repo.repelSaves != 1 {
		t.Fatalf("expected ITEM_REPEL to activate 100 steps: err=%v steps=%d consumed=%d saves=%d", useRes.Err, ch.RepelSteps, repo.consumedItems["ITEM_REPEL"], repo.repelSaves)
	}
	// Rejects overlapping repel while active.
	dupRes := social.UseOverworldItem(context.Background(), sess, room, ch, "ITEM_SUPER_REPEL", "")
	if dupRes.Err == nil {
		t.Fatal("expected activating a second Repel while active to fail")
	}

	// 2. Active Repel blocks Route 101 land wilds (Lv 2-4) when lead is Lv 50.
	ch.MapID = "MAP_ROUTE101"
	if started := bs.StartWildBattle(context.Background(), sess, room, ch, "land", rand.New(rand.NewSource(7))); started != nil {
		t.Fatalf("expected Repel to block Lv %d wild against Lv 50 lead", started.Battle.WildMon.Level)
	}

	// Active Repel ALLOWS wild encounter when lead level <= wild level (Lv 1 lead vs Route 101 Lv 2-4).
	repo.party[0].Level = 1
	if started := bs.StartWildBattle(context.Background(), sess, room, ch, "land", rand.New(rand.NewSource(7))); started == nil {
		t.Fatal("expected Repel to allow wild encounter with level >= party[0].Level")
	}
	reg.ClearBattle(ch.ID)

	// 3. Stepping decrements RepelSteps and emits expiration dialog when reaching 0.
	ch.MapID, ch.X, ch.Y = "MAP_LITTLEROOT_TOWN", 10, 9
	sess.SetPosition(ch.MapID, ch.X, ch.Y, "down")
	ch.RepelSteps = 1
	stepRes := ws.ProcessMoveStep(context.Background(), sess, ch, 0, 1, "down", false, time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC), rand.New(rand.NewSource(1)))
	if !stepRes.Accepted || ch.RepelSteps != 0 || ch.RepelItemID != nil {
		t.Fatalf("expected repel to expire to 0 after final step: accepted=%v steps=%d item=%v", stepRes.Accepted, ch.RepelSteps, ch.RepelItemID)
	}
	if stepRes.Dialog == nil || !strings.Contains(stepRes.Dialog.Text, "repelente") {
		t.Fatalf("expected repel expiration notice, got %+v", stepRes.Dialog)
	}
}

func TestDiveFieldActionSubmergeEmergeAndRejection(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	md := cat.Maps["MAP_ROUTE124"]
	if md.DiveMap != "MAP_UNDERWATER_ROUTE124" {
		t.Fatalf("expected MAP_ROUTE124 DiveMap=MAP_UNDERWATER_ROUTE124, got %q", md.DiveMap)
	}

	// Locate a real deep water tile in MAP_ROUTE124.
	dx, dy := -1, -1
	for y := 0; y < md.Height && dx < 0; y++ {
		for x := 0; x < md.Width; x++ {
			if cat.IsDeepWater("MAP_ROUTE124", x, y) {
				dx, dy = x, y
				break
			}
		}
	}
	if dx < 0 {
		t.Fatal("could not find deep water tile in MAP_ROUTE124")
	}

	repo := newStubRepo(nil)
	ws := NewWorldService(repo, cat, newStubBattleRegistry())
	ch := &model.Character{ID: "c1", MapID: "MAP_ROUTE124", X: dx, Y: dy, Facing: "down", Surfing: true, HasStarter: true}
	sess := &stubSession{charID: "c1", mapID: ch.MapID, x: dx, y: dy, facing: "down", surfing: true}

	// 1. Without Dive / HM08 -> rejected.
	noDive := ws.ExecuteFieldAction(context.Background(), sess, ch, "dive", rand.New(rand.NewSource(1)))
	if noDive.Err == nil {
		t.Fatal("expected dive without HM08/MOVE_DIVE to fail")
	}

	// 2. With ITEM_HM_DIVE on deep water -> submerges into MAP_UNDERWATER_ROUTE124.
	repo.items["ITEM_HM_DIVE"] = 1
	sub := ws.ExecuteFieldAction(context.Background(), sess, ch, "dive", rand.New(rand.NewSource(1)))
	if sub.Err != nil || !sub.MapChanged || ch.MapID != "MAP_UNDERWATER_ROUTE124" {
		t.Fatalf("expected dive into MAP_UNDERWATER_ROUTE124, got map=%q changed=%v err=%v dialog=%+v", ch.MapID, sub.MapChanged, sub.Err, sub.Dialog)
	}

	// 3. Using dive again while underwater -> emerges back to MAP_ROUTE124 surfing.
	emerge := ws.ExecuteFieldAction(context.Background(), sess, ch, "dive", rand.New(rand.NewSource(1)))
	if emerge.Err != nil || !emerge.MapChanged || ch.MapID != "MAP_ROUTE124" || !ch.Surfing {
		t.Fatalf("expected emerge back to MAP_ROUTE124 surfing, got map=%q surfing=%v changed=%v err=%v", ch.MapID, ch.Surfing, emerge.MapChanged, emerge.Err)
	}
}

func TestStaticEncounterInteractionAndDefeatedFlag(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}

	lead := model.PokemonInstance{
		ID: "mon-lead", CharacterID: "char-1", SpeciesID: 254, Nickname: "Sceptile",
		Level: 80, HP: 240, MaxHP: 240, AbilityID: "ABILITY_OVERGROW", Nature: "Seria", Gender: "male", Status: "none",
		Moves: []model.PokemonMove{{Slot: 0, MoveID: "MOVE_LEAF_BLADE", PP: 15, MaxPP: 15}},
	}
	repo := newStubRepo([]model.PokemonInstance{lead})
	reg := newStubBattleRegistry()
	ws := NewWorldService(repo, cat, reg)
	bs := NewBattleService(repo, cat, reg)
	room := &model.Room{ID: "room-1", Seed: "STATICSEED", Rules: model.DefaultRoomRules()}
	rng := rand.New(rand.NewSource(42))

	// 1. Kecleon on MAP_ROUTE120 (12, 16) without ITEM_DEVON_SCOPE returns MissingItemText and does NOT start battle.
	kecCh := &model.Character{ID: "char-1", UserID: "user-1", RoomID: room.ID, MapID: "MAP_ROUTE120", X: 12, Y: 17, Facing: "up", HasStarter: true}
	kecSess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: kecCh.MapID, x: kecCh.X, y: kecCh.Y, facing: "up"}
	resNoScope := ws.Interact(context.Background(), kecSess, room, kecCh, "up", rng)
	if resNoScope.StartStaticEncounter != nil {
		t.Fatal("Kecleon without ITEM_DEVON_SCOPE must NOT start battle")
	}
	if resNoScope.Dialog == nil || resNoScope.Dialog.Text != "Algo invisible corta el paso..." {
		t.Fatalf("expected Kecleon MissingItemText, got %+v", resNoScope.Dialog)
	}

	// With ITEM_DEVON_SCOPE, Kecleon starts static encounter.
	repo.items["ITEM_DEVON_SCOPE"] = 1
	resWithScope := ws.Interact(context.Background(), kecSess, room, kecCh, "up", rng)
	if resWithScope.StartStaticEncounter == nil || resWithScope.StartStaticEncounter.StaticEncounter.SpeciesID != 352 {
		t.Fatalf("expected Kecleon static encounter with ITEM_DEVON_SCOPE, got %+v", resWithScope)
	}

	// 2. Rayquaza on MAP_SKY_PILLAR_TOP (14, 6) with < 8 badges does NOT start battle.
	rayCh := &model.Character{ID: "char-1", UserID: "user-1", RoomID: room.ID, MapID: "MAP_SKY_PILLAR_TOP", X: 14, Y: 7, Facing: "up", HasStarter: true}
	raySess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: rayCh.MapID, x: rayCh.X, y: rayCh.Y, facing: "up"}
	repo.badges = []string{"b1", "b2", "b3", "b4", "b5", "b6", "b7"}
	res7 := ws.Interact(context.Background(), raySess, room, rayCh, "up", rng)
	if res7.StartStaticEncounter != nil || res7.Dialog == nil {
		t.Fatalf("Rayquaza with 7 badges must return dialog and NOT start battle, got %+v", res7)
	}

	// With 8 badges, Rayquaza starts static battle with >=3 IVs at 31.
	repo.badges = append(repo.badges, "b8")
	res8 := ws.Interact(context.Background(), raySess, room, rayCh, "up", rng)
	if res8.StartStaticEncounter == nil || res8.StartStaticEncounter.StaticEncounter.SpeciesID != 384 {
		t.Fatalf("expected Rayquaza static encounter with 8 badges, got %+v", res8)
	}
	started := bs.StartStaticBattle(context.Background(), raySess, room, rayCh, res8.StartStaticEncounter, rng)
	if started == nil || started.Battle == nil {
		t.Fatal("StartStaticBattle returned nil for Rayquaza")
	}
	iv31 := 0
	for _, v := range []int{
		started.Battle.WildMon.IVs.HP, started.Battle.WildMon.IVs.Atk, started.Battle.WildMon.IVs.Def,
		started.Battle.WildMon.IVs.SpAtk, started.Battle.WildMon.IVs.SpDef, started.Battle.WildMon.IVs.Spd,
	} {
		if v == 31 {
			iv31++
		}
	}
	if iv31 < 3 {
		t.Fatalf("expected Rayquaza to have >=3 IVs at 31, got %d (%+v)", iv31, started.Battle.WildMon.IVs)
	}

	// 3. Fleeing must NOT mark DefeatedFlag (player can retry).
	started.Battle.PlayerMon.Spd = 999 // guarantee clean wild flee
	fleeRes := bs.ExecuteAction(context.Background(), raySess, room, rayCh, BattleActionInput{
		BattleID: started.Battle.ID, Kind: "run",
	}, rng)
	if fleeRes.Err != nil || fleeRes.Outcome != OutcomeFled {
		t.Fatalf("expected clean flee from Rayquaza, outcome=%q err=%v", fleeRes.Outcome, fleeRes.Err)
	}
	if repo.flags["static:rayquaza"] != 0 {
		t.Fatalf("fleeing must NOT set static:rayquaza flag, got %d", repo.flags["static:rayquaza"])
	}
	if !gamedata.IsNPCVisible(res8.StartStaticEncounter, repo.flags, 8, nil) {
		t.Fatal("Rayquaza must remain visible after fleeing")
	}

	// 4. Defeating Rayquaza sets DefeatedFlag and hides NPC.
	started2 := bs.StartStaticBattle(context.Background(), raySess, room, rayCh, res8.StartStaticEncounter, rng)
	started2.Battle.WildMon.HP = 1
	winRes := bs.ExecuteAction(context.Background(), raySess, room, rayCh, BattleActionInput{
		BattleID: started2.Battle.ID, Kind: "move", MoveSlot: 0,
	}, rng)
	if winRes.Err != nil || winRes.Outcome != OutcomeWon {
		t.Fatalf("expected victory over Rayquaza, outcome=%q err=%v", winRes.Outcome, winRes.Err)
	}
	if repo.flags["static:rayquaza"] != 1 {
		t.Fatalf("defeating Rayquaza must set static:rayquaza=1, got %d", repo.flags["static:rayquaza"])
	}
	if gamedata.IsNPCVisible(res8.StartStaticEncounter, repo.flags, 8, nil) {
		t.Fatal("Rayquaza must be hidden (!IsNPCVisible) after being defeated")
	}

	// 5. Capturing Kecleon sets DefeatedFlag and hides NPC.
	kecStarted := bs.StartStaticBattle(context.Background(), kecSess, room, kecCh, resWithScope.StartStaticEncounter, rng)
	catchRes := bs.ExecuteAction(context.Background(), kecSess, room, kecCh, BattleActionInput{
		BattleID: kecStarted.Battle.ID, Kind: "ball", ItemID: "ITEM_MASTER_BALL",
	}, rng)
	if catchRes.Err != nil || catchRes.Outcome != OutcomeCaught {
		t.Fatalf("expected Master Ball capture of Kecleon, outcome=%q err=%v", catchRes.Outcome, catchRes.Err)
	}
	if repo.flags["static:kecleon_r120"] != 1 {
		t.Fatalf("capturing Kecleon must set static:kecleon_r120=1, got %d", repo.flags["static:kecleon_r120"])
	}
	if gamedata.IsNPCVisible(resWithScope.StartStaticEncounter, repo.flags, 8, func(id string) bool { return repo.items[id] > 0 }) {
		t.Fatal("Kecleon must be hidden (!IsNPCVisible) after being caught")
	}
}

func TestMapTriggerFiresStoryEventOnceAndGrantsRewards(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	repo := newStubRepo(nil)
	repo.flags["story:weather_institute"] = 1
	ws := NewWorldService(repo, cat, newStubBattleRegistry())

	// Trigger trig_steven_devon_scope is at (11, 15..16) on MAP_ROUTE120; step from (10, 15) right into (11, 15).
	ch := &model.Character{
		ID: "char-1", UserID: "user-1", RoomID: "room-1",
		MapID: "MAP_ROUTE120", X: 10, Y: 15, Facing: "right", HasStarter: true,
	}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID, x: ch.X, y: ch.Y, facing: "right"}
	t0 := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

	step1 := ws.ProcessMoveStep(context.Background(), sess, ch, 1, 0, "right", false, t0, rand.New(rand.NewSource(1)))
	if !step1.Accepted || ch.X != 11 || ch.Y != 15 {
		t.Fatalf("expected valid step onto (11,15), got accepted=%v pos=(%d,%d)", step1.Accepted, ch.X, ch.Y)
	}
	if !step1.InventoryUpdated || step1.Dialog == nil {
		t.Fatalf("expected trigger to fire story_steven_devon_scope with dialog & inventory update, got %+v", step1)
	}
	if repo.items["ITEM_DEVON_SCOPE"] != 1 || repo.flags["story:devon_scope"] != 1 {
		t.Fatalf("expected ITEM_DEVON_SCOPE=1 and story:devon_scope=1, got items=%v flags=%v", repo.items, repo.flags)
	}

	// Stepping off and back onto the trigger must NOT fire or duplicate ITEM_DEVON_SCOPE.
	_ = ws.ProcessMoveStep(context.Background(), sess, ch, -1, 0, "left", false, t0.Add(300*time.Millisecond), rand.New(rand.NewSource(2)))
	stepAgain := ws.ProcessMoveStep(context.Background(), sess, ch, 1, 0, "right", false, t0.Add(600*time.Millisecond), rand.New(rand.NewSource(3)))
	if stepAgain.InventoryUpdated || stepAgain.StoryEvent != nil {
		t.Fatalf("expected trigger NOT to re-fire once story:devon_scope is set, got %+v", stepAgain)
	}
	if repo.items["ITEM_DEVON_SCOPE"] != 1 {
		t.Fatalf("expected ITEM_DEVON_SCOPE count to stay 1, got %d", repo.items["ITEM_DEVON_SCOPE"])
	}
}

func TestStoryEventBattleGrantsPokemonAndItemsOnWinOnly(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	lead := model.PokemonInstance{
		ID: "mon-lead", CharacterID: "char-1", SpeciesID: 254, Nickname: "Sceptile",
		Level: 60, HP: 180, MaxHP: 180, AbilityID: "ABILITY_OVERGROW", Nature: "Seria", Gender: "male", Status: "none",
		Moves: []model.PokemonMove{{Slot: 0, MoveID: "MOVE_LEAF_BLADE", PP: 15, MaxPP: 15}},
	}
	repo := newStubRepo([]model.PokemonInstance{lead})
	repo.badges = []string{"b1", "b2", "b3", "b4", "b5"}
	reg := newStubBattleRegistry()
	ws := NewWorldService(repo, cat, reg)
	bs := NewBattleService(repo, cat, reg)

	room := &model.Room{ID: "room-1", Seed: "STORYSEED", Rules: model.RoomRules{LevelCapByBadge: false, MaxGeneration: 9}}
	ch := &model.Character{
		ID: "char-1", UserID: "user-1", RoomID: room.ID,
		MapID: "MAP_ROUTE119_WEATHER_INSTITUTE_2F", X: 4, Y: 7, Facing: "up", HasStarter: true,
		RespawnMapID: "MAP_LITTLEROOT_TOWN", RespawnX: 10, RespawnY: 9,
	}
	sess := &stubSession{userID: "user-1", username: "Bruno", charID: "char-1", mapID: ch.MapID, x: ch.X, y: ch.Y, facing: "up"}
	rng := rand.New(rand.NewSource(9))

	// Interacting with Shelly starts story_weather_institute battle.
	ires := ws.Interact(context.Background(), sess, room, ch, "up", rng)
	if ires.StartStoryEvent == nil || ires.StartStoryEvent.EventID != "story_weather_institute" {
		t.Fatalf("expected Shelly to trigger story_weather_institute, got %+v", ires)
	}

	// 1. Losing the story battle must NOT grant Castform or set story:weather_institute.
	lostStart := bs.StartStoryTrainerBattle(context.Background(), room, ch, ires.StartStoryEvent, 4, 6)
	if lostStart == nil || lostStart.Battle.PendingStoryEventID != "story_weather_institute" {
		t.Fatalf("expected PendingStoryEventID=story_weather_institute, got %+v", lostStart)
	}
	lostStart.Battle.PlayerMon.HP = 1
	lostStart.Battle.PlayerMon.Spd = 1
	lostStart.Battle.WildMon.Spd = 999
	lostStart.Battle.WildMon.Atk = 999
	lostStart.Battle.WildMon.Moves = []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_TACKLE", PP: 35, MaxPP: 35}}
	lossRes := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: lostStart.Battle.ID, Kind: "move", MoveSlot: 0,
	}, rng)
	if lossRes.Outcome != OutcomeLost {
		t.Fatalf("expected OutcomeLost, got %q (err=%v)", lossRes.Outcome, lossRes.Err)
	}
	if repo.flags["story:weather_institute"] != 0 || len(repo.party) != 1 {
		t.Fatalf("losing must not set flags or grant Castform: flags=%v partyLen=%d", repo.flags, len(repo.party))
	}

	// 2. Winning grants Castform (#351, Lv 25) and sets story:weather_institute=1.
	ch.MapID = "MAP_ROUTE119_WEATHER_INSTITUTE_2F"
	winStart := bs.StartStoryTrainerBattle(context.Background(), room, ch, ires.StartStoryEvent, 4, 6)
	for i := 0; i < len(winStart.Battle.TrainerParty)-1; i++ {
		winStart.Battle.TrainerParty[i].HP = 0
	}
	winStart.Battle.TrainerIdx = len(winStart.Battle.TrainerParty) - 1
	winStart.Battle.WildMon = winStart.Battle.TrainerParty[winStart.Battle.TrainerIdx]
	winStart.Battle.WildMon.HP = 1
	winStart.Battle.WildMon.Moves = []battle.MoveSlot{{Slot: 0, MoveID: "MOVE_SPLASH", PP: 40, MaxPP: 40}}
	winRes := bs.ExecuteAction(context.Background(), sess, room, ch, BattleActionInput{
		BattleID: winStart.Battle.ID, Kind: "move", MoveSlot: 0,
	}, rng)
	if winRes.Err != nil || winRes.Outcome != OutcomeWon {
		t.Fatalf("expected OutcomeWon, got %q err=%v", winRes.Outcome, winRes.Err)
	}
	if repo.flags["story:weather_institute"] != 1 {
		t.Fatalf("expected story:weather_institute=1 after winning, got %d", repo.flags["story:weather_institute"])
	}
	if len(repo.party) != 2 || repo.party[1].SpeciesID != 351 || repo.party[1].Level != 25 {
		t.Fatalf("expected Castform (#351) Lv 25 granted to party, got %+v", repo.party)
	}

	// 3. Re-running CompleteStoryEvent is idempotent and must NOT duplicate Castform.
	_, grantedAgain := CompleteStoryEvent(context.Background(), repo, cat, sess, ch, ires.StartStoryEvent, rng)
	if grantedAgain || len(repo.party) != 2 {
		t.Fatalf("CompleteStoryEvent must be idempotent: grantedAgain=%v partyLen=%d", grantedAgain, len(repo.party))
	}
}

func TestResolveRivalTrainerIDMatchesStarterAndFallback(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	brendan := &model.Character{AvatarStyle: model.AvatarStyle{Base: "brendan"}}
	may := &model.Character{AvatarStyle: model.AvatarStyle{Base: "may"}}

	cases := []struct {
		raw     string
		ch      *model.Character
		starter int
		want    string
	}{
		{"RIVAL_ROUTE_103", brendan, 252, "TRAINER_MAY_ROUTE_103_TREECKO"},
		{"RIVAL_ROUTE_110", brendan, 255, "TRAINER_MAY_ROUTE_110_TORCHIC"},
		{"RIVAL_ROUTE_119", brendan, 258, "TRAINER_MAY_ROUTE_119_MUDKIP"},
		{"RIVAL_LILYCOVE", may, 252, "TRAINER_BRENDAN_LILYCOVE_TREECKO"},
		{"RIVAL_ROUTE_103", may, 255, "TRAINER_BRENDAN_ROUTE_103_TORCHIC"},
		{"RIVAL_ROUTE_110", may, 258, "TRAINER_BRENDAN_ROUTE_110_MUDKIP"},
		{"TRAINER_WALLY_MAUVILLE", brendan, 252, "TRAINER_WALLY_MAUVILLE"},
	}
	for _, tc := range cases {
		got := ResolveStoryTrainerID(cat, tc.raw, tc.ch, tc.starter)
		if got != tc.want {
			t.Fatalf("ResolveStoryTrainerID(%q, base=%q, starter=%d) = %q, want %q", tc.raw, tc.ch.AvatarStyle.Base, tc.starter, got, tc.want)
		}
		if _, exists := cat.Trainers[got]; !exists {
			t.Fatalf("resolved trainer %q does not exist in catalog", got)
		}
	}

	// Randomized non-Hoenn starter (e.g. Pikachu #25, Mewtwo #150) falls back deterministically to a valid trainer.
	for _, randStarter := range []int{25, 150, 445} {
		got1 := ResolveStoryTrainerID(cat, "RIVAL_ROUTE_119", brendan, randStarter)
		got2 := ResolveStoryTrainerID(cat, "RIVAL_ROUTE_119", brendan, randStarter)
		if got1 != got2 {
			t.Fatalf("fallback must be deterministic for starter %d: %q vs %q", randStarter, got1, got2)
		}
		if _, exists := cat.Trainers[got1]; !exists {
			t.Fatalf("fallback trainer %q for randomized starter %d missing from catalog", got1, randStarter)
		}
	}
}
