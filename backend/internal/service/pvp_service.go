package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
)

// PvpChallengeResult holds the created challenge and target client.
type PvpChallengeResult struct {
	Challenge *realtime.PendingChallenge
	Target    *realtime.Client
	Dialog    *DialogNotice
	Err       *ServiceError
}

// PvpSnapshot captures a synchronized dual-player PvP state broadcast.
type PvpSnapshot struct {
	Match    *realtime.PvpMatch
	OutcomeA string
	OutcomeB string
	EventsA  []battle.Event
	EventsB  []battle.Event
	Feed     *FeedNotice
}

// PvpActionResult captures the outcome of submitting a PvP battle command.
type PvpActionResult struct {
	Handled       bool
	Snapshot      *PvpSnapshot
	WaitingDialog *DialogNotice
	Err           *ServiceError
}

// PvpService orchestrates PvP challenges, match startup, simultaneous turns, and forfeits.
type PvpService struct {
	repo Service
	cat  *gamedata.Catalog
	hub  *realtime.Hub
}

func NewPvpService(repo Service, cat *gamedata.Catalog, hub *realtime.Hub) *PvpService {
	return &PvpService{repo: repo, cat: cat, hub: hub}
}

func (ps *PvpService) Challenge(c *realtime.Client, room *model.Room, targetUserID string) PvpChallengeResult {
	target := ps.hub.FindClient(room.ID, targetUserID)
	if target == nil || target.UserID == c.UserID {
		return PvpChallengeResult{Err: &ServiceError{Code: common.NOT_FOUND_ERROR, Message: "Jugador no disponible"}}
	}
	if ps.hub.GetBattle(target.CharacterID) != nil || ps.hub.GetBattle(c.CharacterID) != nil ||
		ps.hub.GetPvpMatch(target.CharacterID) != nil || ps.hub.GetPvpMatch(c.CharacterID) != nil {
		return PvpChallengeResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "Uno de los jugadores ya está en combate"}}
	}
	chal := &realtime.PendingChallenge{
		ID: uuid.NewString(), RoomID: room.ID, FromUserID: c.UserID, FromUsername: c.Username, ToUserID: target.UserID,
		CreatedAt: time.Now(),
	}
	ps.hub.SetChallenge(chal)
	return PvpChallengeResult{
		Challenge: chal,
		Target:    target,
		Dialog:    &DialogNotice{Speaker: "Duelo PvP", Text: "Desafío enviado a " + target.Username + "."},
	}
}

func (ps *PvpService) Respond(ctx context.Context, c *realtime.Client, room *model.Room, challengeID string, accept bool) (from *realtime.Client, declined *DialogNotice, snap *PvpSnapshot, err *ServiceError) {
	chal := ps.hub.PopChallenge(challengeID)
	if chal == nil || chal.ToUserID != c.UserID {
		return nil, nil, nil, nil
	}
	from = ps.hub.FindClient(room.ID, chal.FromUserID)
	if from == nil {
		return nil, nil, nil, nil
	}
	if !accept {
		return from, &DialogNotice{Speaker: "Duelo PvP", Text: c.Username + " rechazó el desafío."}, nil, nil
	}
	if ps.hub.GetBattle(from.CharacterID) != nil || ps.hub.GetBattle(c.CharacterID) != nil ||
		ps.hub.GetPvpMatch(from.CharacterID) != nil || ps.hub.GetPvpMatch(c.CharacterID) != nil {
		return from, nil, nil, &ServiceError{Code: common.CONFLICT_ERROR, Message: "Uno de los jugadores ya está en combate."}
	}

	partyA, _ := ps.repo.ListParty(ctx, from.CharacterID)
	partyB, _ := ps.repo.ListParty(ctx, c.CharacterID)
	if len(partyA) == 0 || len(partyB) == 0 {
		return from, nil, nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Ambos jugadores necesitan al menos 1 Pokémon."}
	}
	cA := battle.BuildFullHealPvpParty(ps.cat, partyA)
	cB := battle.BuildFullHealPvpParty(ps.cat, partyB)
	if len(cA) == 0 || len(cB) == 0 {
		return from, nil, nil, nil
	}

	match := &realtime.PvpMatch{
		ID: uuid.NewString(), RoomID: room.ID, MapID: from.MapID, Turn: 1,
		TurnStartedAt: time.Now(), Field: battle.NewBattleField(),
		PlayerA: from, PlayerB: c, PartyA: cA, PartyB: cB, ActiveA: 0, ActiveB: 0,
	}
	ps.hub.SetPvpMatch(match)
	evA := []battle.Event{{Kind: "intro", Text: "¡Combate PvP contra " + c.Username + "! Elige tu jugada."}}
	evB := []battle.Event{{Kind: "intro", Text: "¡Combate PvP contra " + from.Username + "! Elige tu jugada."}}
	abA := battle.ApplySwitchInHazardsAndAbilities(ps.cat, match.Field, cA[0], cB[0], "player", "opponent")
	abB := battle.ApplySwitchInHazardsAndAbilities(ps.cat, match.Field, cB[0], cA[0], "opponent", "player")
	evA = append(evA, abA...)
	evA = append(evA, abB...)
	evB = append(evB, battle.MirrorEvents(abA)...)
	evB = append(evB, battle.MirrorEvents(abB)...)
	return from, nil, &PvpSnapshot{
		Match: match, OutcomeA: OutcomeOngoing, OutcomeB: OutcomeOngoing, EventsA: evA, EventsB: evB,
	}, nil
}

func (ps *PvpService) ExecuteAction(c *realtime.Client, room *model.Room, in BattleActionInput, rng *rand.Rand) PvpActionResult {
	m := ps.hub.GetPvpMatch(c.CharacterID)
	if m == nil || m.ID != in.BattleID {
		return PvpActionResult{Handled: false}
	}
	m.Mu.Lock()
	defer m.Mu.Unlock()
	if m.Finished {
		return PvpActionResult{Handled: true}
	}

	isA := m.IsPlayerA(c.CharacterID)
	selfMon, _, selfParty, _ := m.ActivePair(isA)

	if m.NeedsSwitchA || m.NeedsSwitchB {
		needsMe := (isA && m.NeedsSwitchA) || (!isA && m.NeedsSwitchB)
		if !needsMe {
			return PvpActionResult{Handled: true, WaitingDialog: &DialogNotice{Speaker: "Duelo PvP", Text: "Esperando a que el rival elija su relevo..."}}
		}
		if in.Kind == "switch" {
			newIdx := -1
			for i, cm := range selfParty {
				if cm.ID == in.SwitchPokemonID && cm.HP > 0 {
					newIdx = i
					break
				}
			}
			if newIdx < 0 {
				return PvpActionResult{Handled: true, Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Elige un Pokémon con PS > 0."}}
			}
			evA, evB := m.ResolveForcedSwitch(ps.cat, isA, newIdx)
			return PvpActionResult{Handled: true, Snapshot: &PvpSnapshot{Match: m, OutcomeA: OutcomeOngoing, OutcomeB: OutcomeOngoing, EventsA: evA, EventsB: evB}}
		}
		if in.Kind != "run" {
			return PvpActionResult{Handled: true, Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Debes elegir un Pokémon vivo de tu equipo para continuar."}}
		}
	}

	act, err := parsePvpInput(ps.cat, selfMon, selfParty, in)
	if err != nil {
		return PvpActionResult{Handled: true, Err: err}
	}
	if act.Kind == "run" {
		return PvpActionResult{Handled: true, Snapshot: ps.forfeitLocked(room, m, isA)}
	}

	if isA {
		m.PendingA = act
	} else {
		m.PendingB = act
	}
	if m.PendingA == nil || m.PendingB == nil {
		return PvpActionResult{Handled: true, WaitingDialog: &DialogNotice{Speaker: "Duelo PvP", Text: "Esperando la jugada del rival..."}}
	}

	aAct, bAct := m.PendingA, m.PendingB
	m.PendingA, m.PendingB = nil, nil
	res := m.ResolveSimultaneousTurn(ps.cat, aAct, bAct, room.Rules.MegaEnabled, rng)

	snap := &PvpSnapshot{Match: m, OutcomeA: res.OutcomeA, OutcomeB: res.OutcomeB, EventsA: res.EventsA, EventsB: res.EventsB}
	if res.OutcomeA != OutcomeOngoing {
		m.Finished = true
		ps.hub.ClearPvpMatch(m)
		if res.OutcomeA == OutcomeWon {
			snap.Feed = &FeedNotice{RoomID: room.ID, CharacterID: m.PlayerA.CharacterID, Kind: "pvp", Message: fmt.Sprintf("¡%s venció a %s en un duelo PvP!", m.PlayerA.Username, m.PlayerB.Username)}
		} else {
			snap.Feed = &FeedNotice{RoomID: room.ID, CharacterID: m.PlayerB.CharacterID, Kind: "pvp", Message: fmt.Sprintf("¡%s venció a %s en un duelo PvP!", m.PlayerB.Username, m.PlayerA.Username)}
		}
	}
	return PvpActionResult{Handled: true, Snapshot: snap}
}

func (ps *PvpService) ForfeitOnDisconnect(c *realtime.Client) *PvpSnapshot {
	m := ps.hub.GetPvpMatch(c.CharacterID)
	if m == nil {
		return nil
	}
	m.Mu.Lock()
	defer m.Mu.Unlock()
	if m.Finished {
		return nil
	}
	m.Finished = true
	ps.hub.ClearPvpMatch(m)
	other := m.PlayerB
	if !m.IsPlayerA(c.CharacterID) {
		other = m.PlayerA
	}
	if other == nil {
		return nil
	}
	winEv := []battle.Event{{Kind: "win", Text: "¡El rival se desconectó! ¡Ganaste el duelo!"}}
	return &PvpSnapshot{Match: m, OutcomeA: OutcomeWon, OutcomeB: OutcomeWon, EventsA: winEv, EventsB: winEv}
}

func (ps *PvpService) forfeitLocked(room *model.Room, m *realtime.PvpMatch, isA bool) *PvpSnapshot {
	m.Finished = true
	ps.hub.ClearPvpMatch(m)
	winner, loser := m.PlayerB, m.PlayerA
	if !isA {
		winner, loser = m.PlayerA, m.PlayerB
	}
	feed := &FeedNotice{RoomID: room.ID, CharacterID: winner.CharacterID, Kind: "pvp", Message: fmt.Sprintf("¡%s venció a %s en un duelo PvP!", winner.Username, loser.Username)}
	if isA {
		return &PvpSnapshot{
			Match: m, OutcomeA: OutcomeFled, OutcomeB: OutcomeWon,
			EventsA: []battle.Event{{Kind: "flee", Text: "Te rendiste del duelo PvP."}},
			EventsB: []battle.Event{{Kind: "win", Text: "¡" + loser.Username + " se rindió! ¡Ganaste el duelo!"}},
			Feed:    feed,
		}
	}
	return &PvpSnapshot{
		Match: m, OutcomeA: OutcomeWon, OutcomeB: OutcomeFled,
		EventsA: []battle.Event{{Kind: "win", Text: "¡" + loser.Username + " se rindió! ¡Ganaste el duelo!"}},
		EventsB: []battle.Event{{Kind: "flee", Text: "Te rendiste del duelo PvP."}},
		Feed:    feed,
	}
}

func parsePvpInput(cat *gamedata.Catalog, selfMon *battle.Combatant, selfParty []*battle.Combatant, in BattleActionInput) (*realtime.PvpAction, *ServiceError) {
	switch in.Kind {
	case "run":
		return &realtime.PvpAction{Kind: "run"}, nil
	case "ball":
		return nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes usar Poké Balls en un duelo PvP."}
	case "item":
		return nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No se permiten objetos en duelo PvP amistoso."}
	case "switch":
		for _, cm := range selfParty {
			if cm.ID == in.SwitchPokemonID && cm.ID != selfMon.ID && cm.HP > 0 {
				return &realtime.PvpAction{Kind: "switch", SwitchID: in.SwitchPokemonID}, nil
			}
		}
		return nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes cambiar a ese Pokémon."}
	case "move":
		if selfMon.HasUsablePP(cat) {
			if in.MoveSlot < 0 || in.MoveSlot >= len(selfMon.Moves) || selfMon.Moves[in.MoveSlot].PP <= 0 {
				return nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "¡No quedan PP para ese movimiento!"}
			}
			if selfMon.HasChoiceItem(cat) && selfMon.LockedMoveID != "" && selfMon.Moves[in.MoveSlot].MoveID != selfMon.LockedMoveID {
				lockedName := cat.Moves[selfMon.LockedMoveID].Name
				if lockedName == "" {
					lockedName = selfMon.LockedMoveID
				}
				return nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: fmt.Sprintf("Tu objeto Elección solo te permite usar %s hasta cambiar de Pokémon.", lockedName)}
			}
		}
		return &realtime.PvpAction{Kind: "move", MoveSlot: in.MoveSlot, MegaEvolve: in.MegaEvolve}, nil
	default:
		return nil, &ServiceError{Code: common.INVALID_REQUEST_ERROR, Message: "Acción PvP inválida."}
	}
}
