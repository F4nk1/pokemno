package model

import (
	"fmt"
	"time"
)

// RoomRules defines authoritative Randomlocke and generation settings for a room.
type RoomRules struct {
	MaxGeneration      int  `json:"maxGeneration"`
	MegaEnabled        bool `json:"megaEnabled"`
	Permadeath         bool `json:"permadeath"`
	FirstEncounterOnly bool `json:"firstEncounterOnly"`
	DupesClause        bool `json:"dupesClause"`
	ShinyClause        bool `json:"shinyClause"`
	LevelCapByBadge    bool `json:"levelCapByBadge"`
	UniqueStarters     bool `json:"uniqueStarters"`
	ScaleByZoneBST     bool `json:"scaleByZoneBst"`
	RandomizeStarters  bool `json:"randomizeStarters"`
	RandomizeWild      bool `json:"randomizeWild"`
	RandomizeTrainers  bool `json:"randomizeTrainers"`
	RandomizeItems     bool `json:"randomizeItems"`
}

func DefaultRoomRules() RoomRules {
	return RoomRules{
		MaxGeneration:      9,
		MegaEnabled:        true,
		Permadeath:         false,
		FirstEncounterOnly: true,
		DupesClause:        true,
		ShinyClause:        true,
		LevelCapByBadge:    false,
		UniqueStarters:     true,
		ScaleByZoneBST:     true,
		RandomizeStarters:  true,
		RandomizeWild:      true,
		RandomizeTrainers:  true,
		RandomizeItems:     true,
	}
}

func (r RoomRules) Validate() error {
	if r.MaxGeneration < 1 || r.MaxGeneration > 9 {
		return fmt.Errorf("maxGeneration must be between 1 and 9")
	}
	return nil
}

type Room struct {
	ID         string    `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Seed       string    `json:"seed"`
	Rules      RoomRules `json:"rules"`
	MaxPlayers int       `json:"maxPlayers"`
	Status     string    `json:"status"`
	CreatedBy  *string   `json:"createdBy,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}
