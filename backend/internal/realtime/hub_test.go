package realtime

import (
	"testing"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
)

func TestHubRegisterBroadcastEvictionAndMapScope(t *testing.T) {
	hub := NewHub()
	c1 := &Client{UserID: "u1", Username: "a", RoomID: "r1", MapID: "MAP_LITTLEROOT_TOWN", Send: make(chan []byte, 4)}
	c2 := &Client{UserID: "u2", Username: "b", RoomID: "r1", MapID: "MAP_LITTLEROOT_TOWN", Send: make(chan []byte, 4)}
	c3 := &Client{UserID: "u4", Username: "d", RoomID: "r1", MapID: "MAP_ROUTE101", Send: make(chan []byte, 4)}
	cOther := &Client{UserID: "u3", Username: "c", RoomID: "r2", MapID: "MAP_LITTLEROOT_TOWN", Send: make(chan []byte, 4)}

	hub.Register(c1)
	hub.Register(c2)
	hub.Register(c3)
	hub.Register(cOther)
	if got := hub.RoomCount("r1"); got != 3 {
		t.Fatalf("expected 3 clients in r1, got %d", got)
	}

	// Room broadcast reaches c2 & c3, not c1 (excluded) or cOther (different room)
	hub.BroadcastRoom("r1", []byte(`ping`), "u1")
	if len(c1.Send) != 0 || len(c2.Send) != 1 || len(c3.Send) != 1 || len(cOther.Send) != 0 {
		t.Fatalf("unexpected room broadcast counts: c1=%d c2=%d c3=%d cOther=%d", len(c1.Send), len(c2.Send), len(c3.Send), len(cOther.Send))
	}

	// Map broadcast reaches only c2 (same map), NOT c3 (different map)
	hub.BroadcastMap("r1", "MAP_LITTLEROOT_TOWN", []byte(`step`), "u1")
	if len(c2.Send) != 2 || len(c3.Send) != 1 {
		t.Fatalf("expected map-scoped broadcast: c2=%d c3=%d", len(c2.Send), len(c3.Send))
	}

	// Re-registering same user sets Replaced=true on evicted client
	c1New := &Client{UserID: "u1", Username: "a", RoomID: "r1", MapID: "MAP_LITTLEROOT_TOWN", Send: make(chan []byte, 4)}
	evicted := hub.Register(c1New)
	if evicted != c1 || !c1.Replaced.Load() {
		t.Fatalf("evicted client must be returned and flagged Replaced=%v", c1.Replaced.Load())
	}

	hub.Unregister(c1) // stale unregister must NOT remove c1New
	if hub.FindClient("r1", "u1") != c1New {
		t.Fatal("stale Unregister must not remove replacement session")
	}

	hub.Unregister(c1New)
	if got := hub.RoomCount("r1"); got != 2 {
		t.Fatalf("expected 2 clients remaining in r1, got %d", got)
	}
}

func TestActiveBattlePartyHelpers(t *testing.T) {
	ab := &ActiveBattle{
		PlayerParty: []*battle.Combatant{
			{ID: "p1", HP: 0, MaxHP: 30},
			{ID: "p2", HP: 25, MaxHP: 30},
		},
		ActiveIdx: 0,
	}
	if idx := ab.NextAlivePlayerIndex(-1); idx != 1 {
		t.Fatalf("expected next alive index 1, got %d", idx)
	}
	ab.PlayerParty[1].HP = 0
	if idx := ab.NextAlivePlayerIndex(-1); idx != -1 {
		t.Fatalf("expected no alive Pokemon (-1), got %d", idx)
	}
}

func TestHubExpiresStaleBattles(t *testing.T) {
	hub := NewHub()
	fresh := &ActiveBattle{ID: "b-fresh", CharacterID: "char-fresh", LastActivityAt: time.Now()}
	stale := &ActiveBattle{ID: "b-stale", CharacterID: "char-stale", LastActivityAt: time.Now().Add(-StaleBattleTTL - time.Minute)}
	hub.SetBattle(fresh)
	hub.SetBattle(stale)

	if got := hub.GetBattle("char-fresh"); got == nil {
		t.Fatalf("expected fresh battle to remain active")
	}
	if got := hub.GetBattle("char-stale"); got != nil {
		t.Fatalf("expected stale battle older than StaleBattleTTL to be expired, got %v", got)
	}
	if hub.InAnyBattle("char-stale") {
		t.Fatalf("expected InAnyBattle to return false for expired battle")
	}

	// Verify explicit batch sweep via CleanupStaleBattles.
	hub.SetBattle(&ActiveBattle{ID: "b-old", CharacterID: "char-old", LastActivityAt: time.Now().Add(-30 * time.Minute)})
	if removed := hub.CleanupStaleBattles(StaleBattleTTL); removed != 1 {
		t.Fatalf("expected CleanupStaleBattles to remove 1 battle, removed %d", removed)
	}
	if hub.GetBattle("char-fresh") == nil {
		t.Fatalf("expected fresh battle to survive CleanupStaleBattles")
	}
}
