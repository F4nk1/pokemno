package realtime

import (
	"time"

	"github.com/F4nk1/pokemno/backend/internal/world"
)

func (c *Client) SessionUserID() string      { return c.UserID }
func (c *Client) SessionUsername() string    { return c.Username }
func (c *Client) SessionCharacterID() string { return c.CharacterID }

func (c *Client) Position() (string, int, int, string) {
	return c.MapID, c.X, c.Y, c.Facing
}

func (c *Client) SetPosition(mapID string, x, y int, facing string) {
	c.MapID = mapID
	c.X = x
	c.Y = y
	c.Facing = facing
}

func (c *Client) MovementFlags() (bool, bool, bool) {
	return c.Surfing, c.Biking, c.Running
}

func (c *Client) SetMovementFlags(surfing, biking, running bool) {
	c.Surfing = surfing
	c.Biking = biking
	c.Running = running
}

func (c *Client) StepTiming() (time.Time, uint64) {
	return c.LastStepAt, c.StepNonce
}

func (c *Client) RecordStep(at time.Time) uint64 {
	c.LastStepAt = at
	c.StepNonce++
	return c.StepNonce
}

func (c *Client) AppendPendingMove(pokemonID, moveID string) {
	c.PendingMoves = append(c.PendingMoves, PendingMoveLearn{PokemonID: pokemonID, MoveID: moveID})
}

func (c *Client) ConsumePendingMove(pokemonID, moveID string) bool {
	for i, pm := range c.PendingMoves {
		if pm.PokemonID == pokemonID && pm.MoveID == moveID {
			c.PendingMoves = append(c.PendingMoves[:i], c.PendingMoves[i+1:]...)
			return true
		}
	}
	return false
}

func (c *Client) CachedFlags() (map[string]bool, bool) {
	if !c.flagsCached {
		return nil, false
	}
	return c.cachedFlags, true
}

func (c *Client) SetCachedFlags(flags map[string]bool) {
	c.cachedFlags = flags
	c.flagsCached = true
}

func (c *Client) InvalidateFlagsCache() {
	c.flagsCached = false
	c.cachedFlags = nil
}

func (c *Client) CachedRouteLock(zone string) (bool, bool) {
	if c.routeLocks == nil {
		return false, false
	}
	v, ok := c.routeLocks[zone]
	return v, ok
}

func (c *Client) SetCachedRouteLock(zone string, locked bool) {
	if c.routeLocks == nil {
		c.routeLocks = make(map[string]bool)
	}
	c.routeLocks[zone] = locked
}

func (c *Client) InvalidateRouteLockCache() {
	c.routeLocks = nil
}

func (c *Client) PositionDirty() (bool, time.Time) {
	return c.posDirty, c.lastPosSavedAt
}

func (c *Client) MarkPositionDirty() {
	c.posDirty = true
}

func (c *Client) MarkPositionSaved(at time.Time) {
	c.posDirty = false
	c.lastPosSavedAt = at
}

func (c *Client) GymState() *world.GymSessionState {
	if c.gymState == nil {
		c.gymState = &world.GymSessionState{MapID: c.MapID}
	}
	return c.gymState
}

// InAnyBattle reports whether the character is currently in a PvE or PvP battle.
func (h *Hub) InAnyBattle(characterID string) bool {
	return h.GetBattle(characterID) != nil || h.GetPvpMatch(characterID) != nil
}
