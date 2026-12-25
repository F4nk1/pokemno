package battle

import "time"

// ActiveBattle tracks one live wild or trainer encounter with the player's full party in memory.
type ActiveBattle struct {
	ID                   string
	RoomID               string
	CharacterID          string
	MapID                string
	EncounterKind        string // "land" | "water" | "fish" | "rock_smash" | "static"
	StaticDefeatedFlag   string
	PendingStoryEventID  string
	LastActivityAt       time.Time
	IsTrainer            bool
	IsGymLeader          bool
	TrainerID            string
	TrainerName          string
	RewardMoney          int
	BadgeID              string
	BadgeName            string
	TrainerParty         []*Combatant
	TrainerIdx           int
	TrainerItems         []string
	TrainerItemsUsed     int
	AITier               int
	AISwitchStreak       int
	Field                *BattleField
	RouteLocked          bool
	ShinyClauseActive    bool
	Turn                 int
	EscapeAttempts       int
	PlayerParty          []*Combatant
	ActiveIdx            int
	Participants         map[string]bool
	PlayerMegaUsed       bool
	OpponentMegaUsed     bool
	AwaitingForcedSwitch bool
	PlayerMon            *Combatant
	WildMon              *Combatant
	IntroFX              string
	IntroX               int
	IntroY               int
	// Legacy PvP flags
	IsPvP      bool
	PeerUserID string
	PeerCharID string
}

func (b *ActiveBattle) NextAlivePlayerIndex(skip int) int {
	for i, c := range b.PlayerParty {
		if i != skip && c != nil && c.HP > 0 {
			return i
		}
	}
	return -1
}
