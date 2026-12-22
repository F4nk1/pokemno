package realtime

import (
	"sync"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
)

// PvpAction buffers one player's chosen action until both sides commit for the turn.
type PvpAction struct {
	Kind       string // "move" | "switch" | "run"
	MoveSlot   int
	MegaEvolve bool
	SwitchID   string
}

type PvpMatch struct {
	Mu            sync.Mutex
	ID            string
	RoomID        string
	MapID         string
	Turn          int
	TurnStartedAt time.Time
	Field         *battle.BattleField
	PlayerA       *Client
	PlayerB       *Client
	PartyA        []*battle.Combatant
	PartyB        []*battle.Combatant
	ActiveA       int
	ActiveB       int
	MegaUsedA     bool
	MegaUsedB     bool
	NeedsSwitchA  bool
	NeedsSwitchB  bool
	PendingA      *PvpAction
	PendingB      *PvpAction
	Finished      bool
}

func (m *PvpMatch) IsPlayerA(charID string) bool {
	return m.PlayerA != nil && m.PlayerA.CharacterID == charID
}

func (m *PvpMatch) ActivePair(isA bool) (self, opp *battle.Combatant, selfParty []*battle.Combatant, oppParty []*battle.Combatant) {
	if isA {
		return m.PartyA[m.ActiveA], m.PartyB[m.ActiveB], m.PartyA, m.PartyB
	}
	return m.PartyB[m.ActiveB], m.PartyA[m.ActiveA], m.PartyB, m.PartyA
}

func (m *PvpMatch) AliveCount(party []*battle.Combatant) int {
	n := 0
	for _, c := range party {
		if c.HP > 0 {
			n++
		}
	}
	return n
}

func (m *PvpMatch) NextAliveIndex(party []*battle.Combatant, skip int) int {
	for i, c := range party {
		if i != skip && c.HP > 0 {
			return i
		}
	}
	return -1
}
