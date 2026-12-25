package realtime

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

// ActiveBattle aliases battle.ActiveBattle for realtime Hub storage and server transport callers.
type ActiveBattle = battle.ActiveBattle

type PendingChallenge struct {
	ID           string
	RoomID       string
	FromUserID   string
	FromUsername string
	ToUserID     string
	CreatedAt    time.Time
}

// PendingMoveLearn records an authoritative server-offered move replacement prompt.
type PendingMoveLearn struct {
	PokemonID string
	MoveID    string
}

// Client represents one live WebSocket session attached to a single room.
type Client struct {
	UserID        string
	Username      string
	CharacterID   string
	RoomID        string
	MapID         string
	X             int
	Y             int
	Facing        string
	HasStarter    bool
	Surfing       bool
	Biking        bool
	Running       bool
	InBattle      bool
	LeadSpeciesID int
	LeadIsShiny   bool
	Avatar        model.AvatarStyle
	StepNonce      uint64
	LastStepAt     time.Time
	PendingMoves   []PendingMoveLearn
	cachedFlags    map[string]bool
	flagsCached    bool
	routeLocks     map[string]bool
	posDirty       bool
	lastPosSavedAt time.Time
	gymState       *world.GymSessionState
	Cancel         context.CancelFunc
	Replaced      atomic.Bool
	Send          chan []byte
}

// Hub manages active WebSocket clients partitioned by roomID, battles, and PvP challenges.
type Hub struct {
	mu         sync.RWMutex
	rooms      map[string]map[string]*Client
	battles    map[string]*ActiveBattle
	pvpMatches map[string]*PvpMatch
	challenges map[string]*PendingChallenge
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[string]*Client),
		battles:    make(map[string]*ActiveBattle),
		pvpMatches: make(map[string]*PvpMatch),
		challenges: make(map[string]*PendingChallenge),
	}
}

func (h *Hub) Register(c *Client) (evicted *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	roomClients, ok := h.rooms[c.RoomID]
	if !ok {
		roomClients = make(map[string]*Client)
		h.rooms[c.RoomID] = roomClients
	}
	if prev, exists := roomClients[c.UserID]; exists && prev != c {
		prev.Replaced.Store(true)
		evicted = prev
	}
	roomClients[c.UserID] = c
	return evicted
}

// StaleBattleTTL is the inactivity window after which an orphaned PvE battle is automatically purged.
const StaleBattleTTL = 15 * time.Minute

func (h *Hub) Unregister(c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	// Clean up stale challenges and orphaned PvE battles that exceeded StaleBattleTTL.
	for id, ch := range h.challenges {
		if ch.FromUserID == c.UserID || ch.ToUserID == c.UserID || time.Since(ch.CreatedAt) > 2*time.Minute {
			delete(h.challenges, id)
		}
	}
	now := time.Now()
	for cid, b := range h.battles {
		if !b.LastActivityAt.IsZero() && now.Sub(b.LastActivityAt) > StaleBattleTTL {
			delete(h.battles, cid)
		}
	}
	roomClients, ok := h.rooms[c.RoomID]
	if !ok {
		return
	}
	if cur, exists := roomClients[c.UserID]; exists && cur == c {
		delete(roomClients, c.UserID)
		close(c.Send)
	}
	if len(roomClients) == 0 {
		delete(h.rooms, c.RoomID)
	}
}

func (h *Hub) RoomCount(roomID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms[roomID])
}

// Stats returns live operational counts for /metrics.
func (h *Hub) Stats() (rooms, clients, battles, pvpMatches int) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	rooms = len(h.rooms)
	for _, rm := range h.rooms {
		clients += len(rm)
	}
	battles = len(h.battles)
	pvpMatches = len(h.pvpMatches) / 2
	return
}

// CloseAll gracefully cancels all active WebSocket sessions on server shutdown.
func (h *Hub) CloseAll() {
	h.mu.RLock()
	cancels := make([]context.CancelFunc, 0)
	for _, rm := range h.rooms {
		for _, c := range rm {
			if c.Cancel != nil {
				cancels = append(cancels, c.Cancel)
			}
		}
	}
	h.mu.RUnlock()
	for _, fn := range cancels {
		fn()
	}
}

// PeerSnapshot is a lock-free value snapshot of a connected client in a map.
type PeerSnapshot struct {
	UserID        string
	Username      string
	CharacterID   string
	MapID         string
	X             int
	Y             int
	Facing        string
	HasStarter    bool
	Avatar        model.AvatarStyle
	Running       bool
	Surfing       bool
	Biking        bool
	InBattle      bool
	LeadSpeciesID int
	LeadIsShiny   bool
}

func (h *Hub) PlayersInMap(roomID, mapID, excludeUserID string) []PeerSnapshot {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]PeerSnapshot, 0)
	for uid, c := range h.rooms[roomID] {
		if uid == excludeUserID || c.MapID != mapID {
			continue
		}
		out = append(out, PeerSnapshot{
			UserID:        c.UserID,
			Username:      c.Username,
			CharacterID:   c.CharacterID,
			MapID:         c.MapID,
			X:             c.X,
			Y:             c.Y,
			Facing:        c.Facing,
			HasStarter:    c.HasStarter,
			Avatar:        c.Avatar,
			Running:       c.Running,
			Surfing:       c.Surfing,
			Biking:        c.Biking,
			InBattle:      c.InBattle,
			LeadSpeciesID: c.LeadSpeciesID,
			LeadIsShiny:   c.LeadIsShiny,
		})
	}
	return out
}

func (h *Hub) FindClient(roomID, userID string) *Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.rooms[roomID][userID]
}

func (h *Hub) FindClientByCharID(roomID, charID string) *Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, c := range h.rooms[roomID] {
		if c.CharacterID == charID {
			return c
		}
	}
	return nil
}

func (h *Hub) SetPvpMatch(m *PvpMatch) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.pvpMatches[m.PlayerA.CharacterID] = m
	h.pvpMatches[m.PlayerB.CharacterID] = m
}

func (h *Hub) GetPvpMatch(characterID string) *PvpMatch {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.pvpMatches[characterID]
}

func (h *Hub) ClearPvpMatch(m *PvpMatch) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if m.PlayerA != nil {
		delete(h.pvpMatches, m.PlayerA.CharacterID)
	}
	if m.PlayerB != nil {
		delete(h.pvpMatches, m.PlayerB.CharacterID)
	}
}

func (h *Hub) SetBattle(b *ActiveBattle) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if b.LastActivityAt.IsZero() {
		b.LastActivityAt = time.Now()
	}
	h.battles[b.CharacterID] = b
}

func (h *Hub) GetBattle(characterID string) *ActiveBattle {
	h.mu.RLock()
	b := h.battles[characterID]
	h.mu.RUnlock()
	if b != nil && !b.LastActivityAt.IsZero() && time.Since(b.LastActivityAt) > StaleBattleTTL {
		h.mu.Lock()
		if cur := h.battles[characterID]; cur == b && time.Since(cur.LastActivityAt) > StaleBattleTTL {
			delete(h.battles, characterID)
		}
		h.mu.Unlock()
		return nil
	}
	return b
}

// CleanupStaleBattles removes all orphaned battles inactive for longer than ttl.
func (h *Hub) CleanupStaleBattles(ttl time.Duration) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	removed := 0
	for cid, b := range h.battles {
		if !b.LastActivityAt.IsZero() && now.Sub(b.LastActivityAt) > ttl {
			delete(h.battles, cid)
			removed++
		}
	}
	return removed
}

func (h *Hub) ClearBattle(characterID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.battles, characterID)
}

func (h *Hub) SetChallenge(ch *PendingChallenge) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch.CreatedAt.IsZero() {
		ch.CreatedAt = time.Now()
	}
	h.challenges[ch.ID] = ch
}

func (h *Hub) PopChallenge(id string) *PendingChallenge {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := h.challenges[id]
	delete(h.challenges, id)
	if ch != nil && time.Since(ch.CreatedAt) > 2*time.Minute {
		return nil
	}
	return ch
}

func (h *Hub) BroadcastRoom(roomID string, payload []byte, excludeUserID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for uid, c := range h.rooms[roomID] {
		if uid == excludeUserID {
			continue
		}
		select {
		case c.Send <- payload:
		default:
		}
	}
}

func (h *Hub) BroadcastMap(roomID, mapID string, payload []byte, excludeUserID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for uid, c := range h.rooms[roomID] {
		if uid == excludeUserID || c.MapID != mapID {
			continue
		}
		select {
		case c.Send <- payload:
		default:
		}
	}
}
