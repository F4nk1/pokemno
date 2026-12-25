package service

import (
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

// PlayerSession abstracts the in-memory gameplay state of a connected player
// without coupling domain services to WebSocket connections or realtime.Client.
type PlayerSession interface {
	SessionUserID() string
	SessionUsername() string
	SessionCharacterID() string
	Position() (mapID string, x, y int, facing string)
	SetPosition(mapID string, x, y int, facing string)
	MovementFlags() (surfing, biking, running bool)
	SetMovementFlags(surfing, biking, running bool)
	StepTiming() (lastStepAt time.Time, stepNonce uint64)
	RecordStep(at time.Time) uint64
	AppendPendingMove(pokemonID, moveID string)
	ConsumePendingMove(pokemonID, moveID string) bool

	// Session-level read caches & throttled position persistence state.
	CachedFlags() (flags map[string]bool, ok bool)
	SetCachedFlags(flags map[string]bool)
	InvalidateFlagsCache()
	CachedRouteLock(zone string) (locked bool, ok bool)
	SetCachedRouteLock(zone string, locked bool)
	InvalidateRouteLockCache()
	PositionDirty() (dirty bool, lastSavedAt time.Time)
	MarkPositionDirty()
	MarkPositionSaved(at time.Time)
	GymState() *world.GymSessionState
}

// BattleRegistry abstracts active battle state storage without coupling domain
// services to realtime.Hub.
type BattleRegistry interface {
	InAnyBattle(characterID string) bool
	GetBattle(characterID string) *battle.ActiveBattle
	SetBattle(b *battle.ActiveBattle)
	ClearBattle(characterID string)
}
