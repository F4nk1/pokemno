package server

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

func (s *Server) handleChallengePvp(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.ChallengePvp) {
	target := s.Hub.FindClient(room.ID, req.TargetUserId)
	if target == nil || target.UserID == c.UserID {
		sendProto(c, protoError(common.NOT_FOUND_ERROR, "Jugador no disponible"))
		return
	}
	if s.Hub.GetBattle(target.CharacterID) != nil || s.Hub.GetBattle(c.CharacterID) != nil ||
		s.Hub.GetPvpMatch(target.CharacterID) != nil || s.Hub.GetPvpMatch(c.CharacterID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "Uno de los jugadores ya está en combate"))
		return
	}
	chal := &realtime.PendingChallenge{
		ID: uuid.NewString(), RoomID: room.ID, FromUserID: c.UserID, FromUsername: c.Username, ToUserID: target.UserID,
		CreatedAt: time.Now(),
	}
	s.Hub.SetChallenge(chal)
	sendProto(target, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PvpChallenge{
			PvpChallenge: &pb.PvpChallenge{ChallengeId: chal.ID, FromUserId: c.UserID, FromUsername: c.Username},
		},
	})
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: "Desafío enviado a " + target.Username + "."}},
	})
}

func (s *Server) handleRespondPvp(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.RespondPvp) {
	chal := s.Hub.PopChallenge(req.ChallengeId)
	if chal == nil || chal.ToUserID != c.UserID {
		return
	}
	from := s.Hub.FindClient(room.ID, chal.FromUserID)
	if from == nil {
		return
	}
	if !req.Accept {
		sendProto(from, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: c.Username + " rechazó el desafío."}},
		})
		return
	}
	if s.Hub.GetBattle(from.CharacterID) != nil || s.Hub.GetBattle(c.CharacterID) != nil ||
		s.Hub.GetPvpMatch(from.CharacterID) != nil || s.Hub.GetPvpMatch(c.CharacterID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "Uno de los jugadores ya está en combate."))
		return
	}
	s.startRealPvpMatch(ctx, room, from, c)
}

func (s *Server) startRealPvpMatch(ctx context.Context, room *model.Room, a, b *realtime.Client) {
	partyA, _ := s.Service.ListParty(ctx, a.CharacterID)
	partyB, _ := s.Service.ListParty(ctx, b.CharacterID)
	if len(partyA) == 0 || len(partyB) == 0 {
		sendProto(a, protoError(common.UNPROCESSABLE_ERROR, "Ambos jugadores necesitan al menos 1 Pokémon."))
		sendProto(b, protoError(common.UNPROCESSABLE_ERROR, "Ambos jugadores necesitan al menos 1 Pokémon."))
		return
	}
	cA := battle.BuildFullHealPvpParty(s.Catalog, partyA)
	cB := battle.BuildFullHealPvpParty(s.Catalog, partyB)
	if len(cA) == 0 || len(cB) == 0 {
		return
	}

	match := &realtime.PvpMatch{
		ID: uuid.NewString(), RoomID: room.ID, MapID: a.MapID, Turn: 1,
		TurnStartedAt: time.Now(), Field: battle.NewBattleField(),
		PlayerA: a, PlayerB: b, PartyA: cA, PartyB: cB, ActiveA: 0, ActiveB: 0,
	}
	s.Hub.SetPvpMatch(match)
	evA := []battle.Event{{Kind: "intro", Text: "¡Combate PvP contra " + b.Username + "! Elige tu jugada."}}
	evB := []battle.Event{{Kind: "intro", Text: "¡Combate PvP contra " + a.Username + "! Elige tu jugada."}}
	abA := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, match.Field, cA[0], cB[0], "player", "opponent")
	abB := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, match.Field, cB[0], cA[0], "opponent", "player")
	evA = append(evA, abA...)
	evA = append(evA, abB...)
	evB = append(evB, battle.MirrorEvents(abA)...)
	evB = append(evB, battle.MirrorEvents(abB)...)
	s.sendPvpSnapshots(match, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, evA, evB)
}

func (s *Server) handlePvpAction(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.BattleAction, rng *rand.Rand) bool {
	m := s.Hub.GetPvpMatch(c.CharacterID)
	if m == nil || m.ID != req.BattleId {
		return false
	}
	m.Mu.Lock()
	defer m.Mu.Unlock()
	if m.Finished {
		return true
	}

	isA := m.IsPlayerA(c.CharacterID)
	selfMon, _, selfParty, _ := m.ActivePair(isA)

	if m.NeedsSwitchA || m.NeedsSwitchB {
		needsMe := (isA && m.NeedsSwitchA) || (!isA && m.NeedsSwitchB)
		if !needsMe {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: "Esperando a que el rival elija su relevo..."}},
			})
			return true
		}
		if sw, ok := req.Action.(*pb.BattleAction_SwitchPokemon); ok {
			newIdx := -1
			for i, cm := range selfParty {
				if cm.ID == sw.SwitchPokemon.PokemonId && cm.HP > 0 {
					newIdx = i
					break
				}
			}
			if newIdx < 0 {
				sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Elige un Pokémon con PS > 0."))
				return true
			}
			evA, evB := m.ResolveForcedSwitch(s.Catalog, isA, newIdx)
			s.sendPvpSnapshots(m, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, evA, evB)
			return true
		}
		if _, isRun := req.Action.(*pb.BattleAction_Run); !isRun {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Debes elegir un Pokémon vivo de tu equipo para continuar."))
			return true
		}
	}

	act, ok := parsePvpAction(c, selfMon, selfParty, req)
	if !ok {
		return true
	}
	if act.Kind == "run" {
		s.forfeitPvpMatch(ctx, room, m, isA)
		return true
	}

	if isA {
		m.PendingA = act
	} else {
		m.PendingB = act
	}
	if m.PendingA == nil || m.PendingB == nil {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: "Esperando la jugada del rival..."}},
		})
		return true
	}

	aAct, bAct := m.PendingA, m.PendingB
	m.PendingA, m.PendingB = nil, nil
	res := m.ResolveSimultaneousTurn(s.Catalog, aAct, bAct, room.Rules.MegaEnabled, rng)

	outA, outB := mapPvpOutcome(res.OutcomeA), mapPvpOutcome(res.OutcomeB)
	if outA != pb.BattleOutcome_BATTLE_OUTCOME_ONGOING {
		m.Finished = true
		s.Hub.ClearPvpMatch(m)
		if outA == pb.BattleOutcome_BATTLE_OUTCOME_WON {
			s.broadcastFeed(ctx, room.ID, m.PlayerA.CharacterID, "pvp", fmt.Sprintf("¡%s venció a %s en un duelo PvP!", m.PlayerA.Username, m.PlayerB.Username))
		} else {
			s.broadcastFeed(ctx, room.ID, m.PlayerB.CharacterID, "pvp", fmt.Sprintf("¡%s venció a %s en un duelo PvP!", m.PlayerB.Username, m.PlayerA.Username))
		}
	}
	s.sendPvpSnapshots(m, outA, outB, res.EventsA, res.EventsB)
	return true
}

func parsePvpAction(c *realtime.Client, selfMon *battle.Combatant, selfParty []*battle.Combatant, req *pb.BattleAction) (*realtime.PvpAction, bool) {
	switch x := req.Action.(type) {
	case *pb.BattleAction_Run:
		return &realtime.PvpAction{Kind: "run"}, true
	case *pb.BattleAction_ThrowBall:
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes usar Poké Balls en un duelo PvP."))
		return nil, false
	case *pb.BattleAction_UseItem:
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No se permiten objetos en duelo PvP amistoso."))
		return nil, false
	case *pb.BattleAction_SwitchPokemon:
		for _, cm := range selfParty {
			if cm.ID == x.SwitchPokemon.PokemonId && cm.ID != selfMon.ID && cm.HP > 0 {
				return &realtime.PvpAction{Kind: "switch", SwitchID: x.SwitchPokemon.PokemonId}, true
			}
		}
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes cambiar a ese Pokémon."))
		return nil, false
	case *pb.BattleAction_Move:
		slot := int(x.Move.Slot)
		if selfMon.HasAnyPP() && (slot < 0 || slot >= len(selfMon.Moves) || selfMon.Moves[slot].PP <= 0) {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "¡No quedan PP para ese movimiento!"))
			return nil, false
		}
		return &realtime.PvpAction{Kind: "move", MoveSlot: slot, MegaEvolve: x.Move.MegaEvolve}, true
	default:
		return nil, false
	}
}

func (s *Server) forfeitPvpMatch(ctx context.Context, room *model.Room, m *realtime.PvpMatch, isA bool) {
	m.Finished = true
	s.Hub.ClearPvpMatch(m)
	winner, loser := m.PlayerB, m.PlayerA
	if !isA {
		winner, loser = m.PlayerA, m.PlayerB
	}
	if isA {
		s.sendPvpSnapshots(m, pb.BattleOutcome_BATTLE_OUTCOME_FLED, pb.BattleOutcome_BATTLE_OUTCOME_WON,
			[]battle.Event{{Kind: "flee", Text: "Te rendiste del duelo PvP."}},
			[]battle.Event{{Kind: "win", Text: "¡" + loser.Username + " se rindió! ¡Ganaste el duelo!"}},
		)
	} else {
		s.sendPvpSnapshots(m, pb.BattleOutcome_BATTLE_OUTCOME_WON, pb.BattleOutcome_BATTLE_OUTCOME_FLED,
			[]battle.Event{{Kind: "win", Text: "¡" + loser.Username + " se rindió! ¡Ganaste el duelo!"}},
			[]battle.Event{{Kind: "flee", Text: "Te rendiste del duelo PvP."}},
		)
	}
	s.broadcastFeed(ctx, room.ID, winner.CharacterID, "pvp", fmt.Sprintf("¡%s venció a %s en un duelo PvP!", winner.Username, loser.Username))
}

func (s *Server) forfeitPvpOnDisconnect(ctx context.Context, c *realtime.Client) {
	m := s.Hub.GetPvpMatch(c.CharacterID)
	if m == nil {
		return
	}
	m.Mu.Lock()
	defer m.Mu.Unlock()
	if m.Finished {
		return
	}
	m.Finished = true
	s.Hub.ClearPvpMatch(m)
	other := m.PlayerB
	if !m.IsPlayerA(c.CharacterID) {
		other = m.PlayerA
	}
	if other != nil {
		winEv := []battle.Event{{Kind: "win", Text: "¡El rival se desconectó! ¡Ganaste el duelo!"}}
		s.sendPvpSnapshots(m, pb.BattleOutcome_BATTLE_OUTCOME_WON, pb.BattleOutcome_BATTLE_OUTCOME_WON, winEv, winEv)
	}
}

func mapPvpOutcome(s string) pb.BattleOutcome {
	switch s {
	case "won":
		return pb.BattleOutcome_BATTLE_OUTCOME_WON
	case "lost":
		return pb.BattleOutcome_BATTLE_OUTCOME_LOST
	default:
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING
	}
}

func (s *Server) sendPvpSnapshots(m *realtime.PvpMatch, outA, outB pb.BattleOutcome, evA, evB []battle.Event) {
	toEvents := func(in []battle.Event) []*pb.BattleEvent {
		out := make([]*pb.BattleEvent, 0, len(in))
		for _, e := range in {
			out = append(out, &pb.BattleEvent{
				Kind: e.Kind, Text: e.Text, HpAfter: int32(e.HPAfter), Side: e.Side,
				Caught: e.Caught, Shakes: int32(e.Shakes),
				MoveType: e.MoveType, MoveCategory: e.MoveCategory,
				Effectiveness: int32(e.Effectiveness), MaxHp: int32(e.MaxHP),
			})
		}
		return out
	}
	toPartyViews := func(list []*battle.Combatant) []*pb.PokemonView {
		out := make([]*pb.PokemonView, 0, len(list))
		for _, c := range list {
			out = append(out, s.toCombatantView(c))
		}
		return out
	}
	envName := s.Catalog.BattleEnv(m.MapID)
	wStr, tStr := "none", "none"
	var pHazA, oHazA []string
	if m.Field != nil {
		wStr, tStr = m.Field.Weather, m.Field.Terrain
		pHazA = battle.HazardLabels(m.Field.PlayerSide)
		oHazA = battle.HazardLabels(m.Field.OpponentSide)
	}
	if m.PlayerA != nil {
		pView := s.toCombatantView(m.PartyA[m.ActiveA])
		if m.MegaUsedA {
			pView.CanMegaEvolve = false
		}
		sendProto(m.PlayerA, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_BattleState{
				BattleState: &pb.BattleState{
					BattleId: m.ID, Kind: pb.BattleKind_BATTLE_KIND_PVP, Outcome: outA, MapId: m.MapID,
					Turn: int32(m.Turn), PlayerMon: pView,
					OpponentMon: s.toCombatantView(m.PartyB[m.ActiveB]), Events: toEvents(evA),
					Party: toPartyViews(m.PartyA), BattleEnv: envName, TrainerName: "PvP: " + m.PlayerB.Username,
					OpponentRemaining: int32(m.AliveCount(m.PartyB)),
					NeedsSwitch: m.NeedsSwitchA, MegaAlreadyUsed: m.MegaUsedA, MusicId: "MUS_VS_GYM_LEADER",
					Weather: wStr, Terrain: tStr, PlayerHazards: pHazA, OpponentHazards: oHazA, TurnDeadlineSec: 60,
				},
			},
		})
	}
	if m.PlayerB != nil {
		pView := s.toCombatantView(m.PartyB[m.ActiveB])
		if m.MegaUsedB {
			pView.CanMegaEvolve = false
		}
		sendProto(m.PlayerB, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_BattleState{
				BattleState: &pb.BattleState{
					BattleId: m.ID, Kind: pb.BattleKind_BATTLE_KIND_PVP, Outcome: outB, MapId: m.MapID,
					Turn: int32(m.Turn), PlayerMon: pView,
					OpponentMon: s.toCombatantView(m.PartyA[m.ActiveA]), Events: toEvents(evB),
					Party: toPartyViews(m.PartyB), BattleEnv: envName, TrainerName: "PvP: " + m.PlayerA.Username,
					OpponentRemaining: int32(m.AliveCount(m.PartyA)),
					NeedsSwitch: m.NeedsSwitchB, MegaAlreadyUsed: m.MegaUsedB, MusicId: "MUS_VS_GYM_LEADER",
					Weather: wStr, Terrain: tStr, PlayerHazards: oHazA, OpponentHazards: pHazA, TurnDeadlineSec: 60,
				},
			},
		})
	}
}
