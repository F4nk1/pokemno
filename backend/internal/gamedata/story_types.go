package gamedata

// StoryCondition expresses declarative flag/badge/item requirements persisted on character_flags.
type StoryCondition struct {
	RequireFlags []string `json:"requireFlags,omitempty"` // all > 0
	ForbidFlags  []string `json:"forbidFlags,omitempty"`  // none > 0
	MinBadges    int      `json:"minBadges,omitempty"`
	RequireItems []string `json:"requireItems,omitempty"` // at least 1 unit in bag
}

// StaticEncounterSpec describes an overworld static Pokémon encounter (legendaries, Kecleon, Voltorb traps).
type StaticEncounterSpec struct {
	SpeciesID       int    `json:"speciesId"`
	Level           int    `json:"level"`
	DefeatedFlag    string `json:"defeatedFlag"`
	GuaranteedIV31  int    `json:"guaranteedIv31,omitempty"`
	AllowRandomize  bool   `json:"allowRandomize,omitempty"`
	IntroDialog     string `json:"introDialog,omitempty"`
	MissingItemText string `json:"missingItemText,omitempty"`
}

// StoryEventSpec describes a declarative Hoenn story milestone (rival/Wally/Aqua/Magma battle or key item gift).
type StoryEventSpec struct {
	EventID       string         `json:"eventId"`
	Condition     StoryCondition `json:"condition"`
	DialogBefore  string         `json:"dialogBefore,omitempty"`
	TrainerID     string         `json:"trainerId,omitempty"`
	RewardItems   map[string]int `json:"rewardItems,omitempty"`
	RewardSpecies int            `json:"rewardSpecies,omitempty"`
	RewardLevel   int            `json:"rewardLevel,omitempty"`
	SetFlags      []string       `json:"setFlags,omitempty"`
	DialogAfter   string         `json:"dialogAfter,omitempty"`
}

// MapTrigger defines an axis-aligned walkable rectangle on a map that fires a StoryEventSpec when stepped on.
type MapTrigger struct {
	ID      string `json:"id"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	W       int    `json:"w"`
	H       int    `json:"h"`
	EventID string `json:"eventId"`
}

// ContainsTile reports whether (x, y) lies inside the trigger rectangle (treating W/H < 1 as 1).
func (t MapTrigger) ContainsTile(x, y int) bool {
	w := t.W
	if w < 1 {
		w = 1
	}
	h := t.H
	if h < 1 {
		h = 1
	}
	return x >= t.X && x < t.X+w && y >= t.Y && y < t.Y+h
}

// EvalStoryCondition evaluates cond against a player's flags, badge count, and bag lookup.
// A nil condition is always satisfied.
func EvalStoryCondition(cond *StoryCondition, flags map[string]int, badgeCount int, hasItem func(string) bool) bool {
	if cond == nil {
		return true
	}
	if cond.MinBadges > 0 && badgeCount < cond.MinBadges {
		return false
	}
	for _, f := range cond.RequireFlags {
		if flags[f] <= 0 {
			return false
		}
	}
	for _, f := range cond.ForbidFlags {
		if flags[f] > 0 {
			return false
		}
	}
	for _, itemID := range cond.RequireItems {
		if hasItem == nil || !hasItem(itemID) {
			return false
		}
	}
	return true
}

// IsNPCVisible reports whether npc should be visible and solid for a specific player.
func IsNPCVisible(npc *MapNPC, flags map[string]int, badgeCount int, hasItem func(string) bool) bool {
	if npc == nil {
		return false
	}
	if (npc.Action == "item_ball" || npc.Action == "obstacle") && npc.FlagKey != "" && flags[npc.FlagKey] > 0 {
		return false
	}
	if npc.StaticEncounter != nil && npc.StaticEncounter.DefeatedFlag != "" && flags[npc.StaticEncounter.DefeatedFlag] > 0 {
		return false
	}
	if npc.ShowIf != nil && !EvalStoryCondition(npc.ShowIf, flags, badgeCount, hasItem) {
		return false
	}
	return true
}
