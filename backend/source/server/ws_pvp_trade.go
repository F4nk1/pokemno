package server

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

func (s *Server) startRealPvpMatch(ctx context.Context, room *model.Room, a, b *realtime.Client) {
	partyA, _ := s.Service.ListParty(ctx, a.CharacterID)
	partyB, _ := s.Service.ListParty(ctx, b.CharacterID)
	if len(partyA) == 0 || len(partyB) == 0 {
		sendProto(a, protoError(common.UNPROCESSABLE_ERROR, "Ambos jugadores necesitan al menos 1 Pokémon."))
		sendProto(b, protoError(common.UNPROCESSABLE_ERROR, "Ambos jugadores necesitan al menos 1 Pokémon."))
		return
	}
	buildPvpParty := func(src []model.PokemonInstance) []*battle.Combatant {
		out := make([]*battle.Combatant, 0, len(src))
		for i := range src {
			c := s.modelToCombatant(&src[i])
			if c != nil {
				c.HP = c.MaxHP
				c.Status = "none"
				for j := range c.Moves {
					c.Moves[j].PP = c.Moves[j].MaxPP
				}
				out = append(out, c)
			}
		}
		return out
	}
	cA := buildPvpParty(partyA)
	cB := buildPvpParty(partyB)
	if len(cA) == 0 || len(cB) == 0 {
		return
	}

	match := &realtime.PvpMatch{
		ID: uuid.NewString(), RoomID: room.ID, MapID: a.MapID, Turn: 1,
		TurnStartedAt: time.Now(),
		Field:         battle.NewBattleField(),
		PlayerA: a, PlayerB: b, PartyA: cA, PartyB: cB, ActiveA: 0, ActiveB: 0,
	}
	s.Hub.SetPvpMatch(match)
	evA := []battle.Event{{Kind: "intro", Text: "¡Combate PvP contra " + b.Username + "! Elige tu jugada."}}
	evB := []battle.Event{{Kind: "intro", Text: "¡Combate PvP contra " + a.Username + "! Elige tu jugada."}}
	abA := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, match.Field, cA[0], cB[0], "player", "opponent")
	abB := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, match.Field, cB[0], cA[0], "opponent", "player")
	evA = append(evA, abA...)
	evA = append(evA, abB...)
	evB = append(evB, mirrorBattleEvents(abA)...)
	evB = append(evB, mirrorBattleEvents(abB)...)
	s.sendPvpSnapshots(match, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, evA, evB)
}

func mirrorBattleEvents(evs []battle.Event) []battle.Event {
	out := make([]battle.Event, len(evs))
	for i, e := range evs {
		mSide := e.Side
		if mSide == "player" {
			mSide = "opponent"
		} else if mSide == "opponent" {
			mSide = "player"
		}
		out[i] = battle.Event{Kind: e.Kind, Text: e.Text, HPAfter: e.HPAfter, Side: mSide}
	}
	return out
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

	// Handle forced replacement switches after a faint in 6v6 PvP!
	if m.NeedsSwitchA || m.NeedsSwitchB {
		needsMe := (isA && m.NeedsSwitchA) || (!isA && m.NeedsSwitchB)
		if !needsMe {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: "Esperando a que el rival elija su relevo..."},
				},
			})
			return true
		}
		sw, ok := req.Action.(*pb.BattleAction_SwitchPokemon)
		if !ok {
			if _, isRun := req.Action.(*pb.BattleAction_Run); !isRun {
				sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Debes elegir un Pokémon vivo de tu equipo para continuar."))
				return true
			}
		} else {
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
			var evA, evB []battle.Event
			if isA {
				m.ActiveA = newIdx
				m.NeedsSwitchA = false
				monA, monB := m.PartyA[m.ActiveA], m.PartyB[m.ActiveB]
				evA = append(evA, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monA.EffectiveName() + "!"})
				evB = append(evB, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerA.Username + " sacó a " + monA.EffectiveName() + "."})
				ab := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, m.Field, monA, monB, "player", "opponent")
				evA = append(evA, ab...)
				evB = append(evB, mirrorBattleEvents(ab)...)
			} else {
				m.ActiveB = newIdx
				m.NeedsSwitchB = false
				monA, monB := m.PartyA[m.ActiveA], m.PartyB[m.ActiveB]
				evB = append(evB, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monB.EffectiveName() + "!"})
				evA = append(evA, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerB.Username + " sacó a " + monB.EffectiveName() + "."})
				ab := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, m.Field, monB, monA, "opponent", "player")
				evA = append(evA, ab...)
				evB = append(evB, mirrorBattleEvents(ab)...)
			}
			m.TurnStartedAt = time.Now()
			s.sendPvpSnapshots(m, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, evA, evB)
			return true
		}
	}

	var act *realtime.PvpAction
	switch x := req.Action.(type) {
	case *pb.BattleAction_Run:
		act = &realtime.PvpAction{Kind: "run"}
	case *pb.BattleAction_ThrowBall:
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes usar Poké Balls en un duelo PvP."))
		return true
	case *pb.BattleAction_UseItem:
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No se permiten objetos en duelo PvP amistoso."))
		return true
	case *pb.BattleAction_SwitchPokemon:
		validSwitch := false
		for _, cm := range selfParty {
			if cm.ID == x.SwitchPokemon.PokemonId && cm.ID != selfMon.ID && cm.HP > 0 {
				validSwitch = true
				break
			}
		}
		if !validSwitch {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes cambiar a ese Pokémon."))
			return true
		}
		act = &realtime.PvpAction{Kind: "switch", SwitchID: x.SwitchPokemon.PokemonId}
	case *pb.BattleAction_Move:
		slot := int(x.Move.Slot)
		if selfMon.HasAnyPP() {
			if slot < 0 || slot >= len(selfMon.Moves) || selfMon.Moves[slot].PP <= 0 {
				sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "¡No quedan PP para ese movimiento!"))
				return true
			}
		}
		act = &realtime.PvpAction{Kind: "move", MoveSlot: slot, MegaEvolve: x.Move.MegaEvolve}
	default:
		return true
	}

	if act.Kind == "run" {
		m.Finished = true
		s.Hub.ClearPvpMatch(m)
		winner := m.PlayerB
		loser := m.PlayerA
		if !isA {
			winner = m.PlayerA
			loser = m.PlayerB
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
		return true
	}

	if isA {
		m.PendingA = act
	} else {
		m.PendingB = act
	}

	if m.PendingA == nil || m.PendingB == nil {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: "Esperando la jugada del rival..."},
			},
		})
		return true
	}

	aAct, bAct := m.PendingA, m.PendingB
	m.PendingA, m.PendingB = nil, nil
	var evA, evB []battle.Event

	monA, monB := m.PartyA[m.ActiveA], m.PartyB[m.ActiveB]
	monA.ClearTurnVolatiles()
	monB.ClearTurnVolatiles()

	// Voluntary switches before moves
	if aAct.Kind == "switch" {
		for i, cm := range m.PartyA {
			if cm.ID == aAct.SwitchID && cm.HP > 0 {
				monA.ClearSwitchVolatiles()
				m.ActiveA = i
				monA = cm
				evA = append(evA, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monA.EffectiveName() + "!"})
				evB = append(evB, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerA.Username + " sacó a " + monA.EffectiveName() + "."})
				ab := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, m.Field, monA, monB, "player", "opponent")
				evA = append(evA, ab...)
				evB = append(evB, mirrorBattleEvents(ab)...)
				break
			}
		}
	}
	if bAct.Kind == "switch" {
		for i, cm := range m.PartyB {
			if cm.ID == bAct.SwitchID && cm.HP > 0 {
				monB.ClearSwitchVolatiles()
				m.ActiveB = i
				monB = cm
				evB = append(evB, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monB.EffectiveName() + "!"})
				evA = append(evA, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerB.Username + " sacó a " + monB.EffectiveName() + "."})
				ab := battle.ApplySwitchInHazardsAndAbilities(s.Catalog, m.Field, monB, monA, "opponent", "player")
				evA = append(evA, ab...)
				evB = append(evB, mirrorBattleEvents(ab)...)
				break
			}
		}
	}

	// Authoritative 1 Mega Evolution per player per PvP match
	if aAct.Kind == "move" && aAct.MegaEvolve && room.Rules.MegaEnabled && !m.MegaUsedA {
		if mega := monA.CanMegaEvolve(); mega != nil {
			monA.ApplyMega(mega, s.Catalog)
			m.MegaUsedA = true
			txt := fmt.Sprintf("¡%s megaevolucionó en %s!", monA.Nickname, monA.EffectiveName())
			evA = append(evA, battle.Event{Kind: "mega_evolve", Side: "player", Text: txt})
			evB = append(evB, battle.Event{Kind: "mega_evolve", Side: "opponent", Text: txt})
		}
	}
	if bAct.Kind == "move" && bAct.MegaEvolve && room.Rules.MegaEnabled && !m.MegaUsedB {
		if mega := monB.CanMegaEvolve(); mega != nil {
			monB.ApplyMega(mega, s.Catalog)
			m.MegaUsedB = true
			txt := fmt.Sprintf("¡%s megaevolucionó en %s!", monB.Nickname, monB.EffectiveName())
			evB = append(evB, battle.Event{Kind: "mega_evolve", Side: "player", Text: txt})
			evA = append(evA, battle.Event{Kind: "mega_evolve", Side: "opponent", Text: txt})
		}
	}

	mirrorSide := func(evs []battle.Event) []battle.Event {
		out := make([]battle.Event, len(evs))
		for i, e := range evs {
			mSide := e.Side
			if mSide == "player" {
				mSide = "opponent"
			} else if mSide == "opponent" {
				mSide = "player"
			}
			out[i] = battle.Event{Kind: e.Kind, Text: e.Text, HPAfter: e.HPAfter, Side: mSide}
		}
		return out
	}

	pickMove := func(atk *battle.Combatant, act *realtime.PvpAction) gamedata.Move {
		if !atk.HasAnyPP() {
			return battle.StruggleMove(s.Catalog)
		}
		slot := act.MoveSlot
		if slot < 0 || slot >= len(atk.Moves) {
			slot = 0
		}
		if atk.Moves[slot].PP > 0 {
			atk.Moves[slot].PP--
		}
		return s.Catalog.Moves[atk.Moves[slot].MoveID]
	}

	runMove := func(atk, def *battle.Combatant, act *realtime.PvpAction, atkIsA bool) {
		if act.Kind != "move" || atk.HP <= 0 || def.HP <= 0 {
			return
		}
		mv := pickMove(atk, act)
		if atkIsA {
			raw := battle.ExecuteMoveTurnWithField(s.Catalog, m.Field, atk, def, "player", "opponent", mv, rng)
			evA = append(evA, raw...)
			evB = append(evB, mirrorSide(raw)...)
		} else {
			raw := battle.ExecuteMoveTurnWithField(s.Catalog, m.Field, atk, def, "opponent", "player", mv, rng)
			evA = append(evA, raw...)
			evB = append(evB, mirrorSide(raw)...)
		}
	}

	aGoesFirst := true
	if aAct.Kind == "move" && bAct.Kind == "move" {
		mvA := battle.StruggleMove(s.Catalog)
		if monA.HasAnyPP() && aAct.MoveSlot >= 0 && aAct.MoveSlot < len(monA.Moves) {
			mvA = s.Catalog.Moves[monA.Moves[aAct.MoveSlot].MoveID]
		}
		mvB := battle.StruggleMove(s.Catalog)
		if monB.HasAnyPP() && bAct.MoveSlot >= 0 && bAct.MoveSlot < len(monB.Moves) {
			mvB = s.Catalog.Moves[monB.Moves[bAct.MoveSlot].MoveID]
		}
		aGoesFirst = battle.PlayerGoesFirstWithField(s.Catalog, m.Field, monA, monB, mvA, mvB, rng)
	}
	if aGoesFirst {
		runMove(monA, monB, aAct, true)
		runMove(monB, monA, bAct, false)
	} else {
		runMove(monB, monA, bAct, false)
		runMove(monA, monB, aAct, true)
	}

	if monA.HP > 0 && monB.HP > 0 {
		rawA := battle.ApplyEndOfTurnEffects(s.Catalog, monA, monB, "player", "opponent")
		evA = append(evA, rawA...)
		evB = append(evB, mirrorSide(rawA)...)
	}
	if monB.HP > 0 && monA.HP > 0 {
		rawB := battle.ApplyEndOfTurnEffects(s.Catalog, monB, monA, "player", "opponent")
		evB = append(evB, rawB...)
		evA = append(evA, mirrorSide(rawB)...)
	}
	if fEvs := battle.TickFieldEndOfTurn(m.Field, monA, monB); len(fEvs) > 0 {
		evA = append(evA, fEvs...)
		evB = append(evB, mirrorSide(fEvs)...)
	}

	outA, outB := pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING
	aDead := monA.HP == 0
	bDead := monB.HP == 0
	if aDead {
		if m.NextAliveIndex(m.PartyA, m.ActiveA) < 0 {
			outA, outB = pb.BattleOutcome_BATTLE_OUTCOME_LOST, pb.BattleOutcome_BATTLE_OUTCOME_WON
		} else {
			m.NeedsSwitchA = true
			evA = append(evA, battle.Event{Kind: "switch_prompt", Side: "player", Text: "¡" + monA.EffectiveName() + " se debilitó! Elige tu relevo."})
			evB = append(evB, battle.Event{Kind: "faint", Side: "opponent", Text: "¡" + monA.EffectiveName() + " rival se debilitó!"})
		}
	}
	if bDead {
		if m.NextAliveIndex(m.PartyB, m.ActiveB) < 0 {
			if outA == pb.BattleOutcome_BATTLE_OUTCOME_LOST {
				// Simultaneous wipeout -> Player A (last attacker/tiebreak) loses or draw; give win to faster remaining
				outA, outB = pb.BattleOutcome_BATTLE_OUTCOME_WON, pb.BattleOutcome_BATTLE_OUTCOME_LOST
			} else {
				outA, outB = pb.BattleOutcome_BATTLE_OUTCOME_WON, pb.BattleOutcome_BATTLE_OUTCOME_LOST
			}
		} else if outA == pb.BattleOutcome_BATTLE_OUTCOME_ONGOING {
			m.NeedsSwitchB = true
			evB = append(evB, battle.Event{Kind: "switch_prompt", Side: "player", Text: "¡" + monB.EffectiveName() + " se debilitó! Elige tu relevo."})
			evA = append(evA, battle.Event{Kind: "faint", Side: "opponent", Text: "¡" + monB.EffectiveName() + " rival se debilitó!"})
		}
	}
	m.Turn++
	m.TurnStartedAt = time.Now()

	if outA != pb.BattleOutcome_BATTLE_OUTCOME_ONGOING {
		m.Finished = true
		s.Hub.ClearPvpMatch(m)
		if outA == pb.BattleOutcome_BATTLE_OUTCOME_WON {
			s.broadcastFeed(ctx, room.ID, m.PlayerA.CharacterID, "pvp", fmt.Sprintf("¡%s venció a %s en un duelo PvP!", m.PlayerA.Username, m.PlayerB.Username))
		} else {
			s.broadcastFeed(ctx, room.ID, m.PlayerB.CharacterID, "pvp", fmt.Sprintf("¡%s venció a %s en un duelo PvP!", m.PlayerB.Username, m.PlayerA.Username))
		}
	}
	s.sendPvpSnapshots(m, outA, outB, evA, evB)
	return true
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
		s.sendPvpSnapshots(m, pb.BattleOutcome_BATTLE_OUTCOME_WON, pb.BattleOutcome_BATTLE_OUTCOME_WON,
			[]battle.Event{{Kind: "win", Text: "¡El rival se desconectó! ¡Ganaste el duelo!"}},
			[]battle.Event{{Kind: "win", Text: "¡El rival se desconectó! ¡Ganaste el duelo!"}},
		)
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
		wStr = m.Field.Weather
		tStr = m.Field.Terrain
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

// --- Trades (double-confirmation atomic swap using PokeData `trades` table) ---

func (s *Server) handleTradeRequest(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeRequest) {
	target := s.Hub.FindClient(room.ID, req.TargetUserId)
	if target == nil || target.UserID == c.UserID {
		sendProto(c, protoError(common.NOT_FOUND_ERROR, "Jugador no disponible para intercambio."))
		return
	}
	if s.Hub.GetBattle(c.CharacterID) != nil || s.Hub.GetBattle(target.CharacterID) != nil ||
		s.Hub.GetPvpMatch(c.CharacterID) != nil || s.Hub.GetPvpMatch(target.CharacterID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No se puede intercambiar durante un combate."))
		return
	}
	tr, err := s.Service.CreateTrade(ctx, room.ID, c.CharacterID, target.CharacterID)
	if err != nil {
		sendProto(c, protoError(common.DATABASE_ERROR, "No se pudo crear el intercambio."))
		return
	}
	sendProto(target, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_TradeInvite{
			TradeInvite: &pb.TradeInvite{TradeId: tr.ID, FromUserId: c.UserID, FromUsername: c.Username},
		},
	})
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{Speaker: "Intercambio", Text: "Solicitud enviada a " + target.Username + "."},
		},
	})
}

func (s *Server) handleTradeRespond(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeRespond) {
	tr, err := s.Service.GetTrade(ctx, req.TradeId)
	if err != nil || tr.PartnerCharID != c.CharacterID || tr.Status != "pending" {
		return
	}
	initiator := s.Hub.FindClientByCharID(room.ID, tr.InitiatorCharID)
	if !req.Accept {
		_ = s.Service.UpdateTradeStatus(ctx, tr.ID, "cancelled")
		if initiator != nil {
			sendProto(initiator, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: "Intercambio", Text: c.Username + " rechazó el intercambio."},
				},
			})
		}
		return
	}
	if err := s.Service.UpdateTradeStatus(ctx, tr.ID, "open"); err != nil {
		return
	}
	tr.Status = "open"
	s.broadcastTradeState(ctx, room.ID, tr)
}

func (s *Server) handleTradeSelectMon(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeSelectMon) {
	tr, err := s.Service.SelectTradeMon(ctx, req.TradeId, c.CharacterID, req.PokemonId)
	if err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.broadcastTradeState(ctx, room.ID, tr)
}

func (s *Server) handleTradeConfirm(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeConfirm) {
	tr, completed, evolutions, err := s.Service.ConfirmTrade(ctx, req.TradeId, c.CharacterID)
	if err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.broadcastTradeState(ctx, room.ID, tr)
	if completed {
		a := s.Hub.FindClientByCharID(room.ID, tr.InitiatorCharID)
		b := s.Hub.FindClientByCharID(room.ID, tr.PartnerCharID)
		nameA, nameB := "Entrenador", "Entrenador"
		syncPartyAfterTrade := func(cl *realtime.Client) {
			if cl == nil {
				return
			}
			items, _ := s.Service.ListItems(ctx, cl.CharacterID)
			party, _ := s.Service.ListParty(ctx, cl.CharacterID)
			syncClientLead(cl, party)
			sendProto(cl, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_InventoryUpdate{
					InventoryUpdate: &pb.InventoryUpdate{Bag: s.toItemViews(items), Party: s.toPartyViews(party), Money: -1},
				},
			})
			if raw, err := proto.Marshal(&pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(cl)}},
			}); err == nil {
				s.Hub.BroadcastMap(room.ID, cl.MapID, raw, cl.UserID)
			}
		}
		if a != nil {
			nameA = a.Username
			syncPartyAfterTrade(a)
		}
		if b != nil {
			nameB = b.Username
			syncPartyAfterTrade(b)
		}
		s.broadcastFeed(ctx, room.ID, c.CharacterID, "trade", fmt.Sprintf("¡%s y %s completaron un intercambio!", nameA, nameB))
		for _, evoMsg := range evolutions {
			s.broadcastFeed(ctx, room.ID, c.CharacterID, "evolve", evoMsg)
			if a != nil {
				sendProto(a, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Evolución", Text: evoMsg}}})
			}
			if b != nil {
				sendProto(b, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Evolución", Text: evoMsg}}})
			}
		}
	}
}

func (s *Server) handleTradeCancel(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeCancel) {
	tr, err := s.Service.GetTrade(ctx, req.TradeId)
	if err != nil {
		return
	}
	if tr.InitiatorCharID != c.CharacterID && tr.PartnerCharID != c.CharacterID {
		return
	}
	_ = s.Service.UpdateTradeStatus(ctx, tr.ID, "cancelled")
	tr.Status = "cancelled"
	s.broadcastTradeState(ctx, room.ID, tr)
}

func (s *Server) broadcastTradeState(ctx context.Context, roomID string, tr *model.Trade) {
	a := s.Hub.FindClientByCharID(roomID, tr.InitiatorCharID)
	b := s.Hub.FindClientByCharID(roomID, tr.PartnerCharID)
	partyA, _ := s.Service.ListParty(ctx, tr.InitiatorCharID)
	partyB, _ := s.Service.ListParty(ctx, tr.PartnerCharID)

	findView := func(party []model.PokemonInstance, id *string) *pb.PokemonView {
		if id == nil {
			return nil
		}
		for i := range party {
			if party[i].ID == *id {
				return s.toPokemonViewFromModel(&party[i])
			}
		}
		return nil
	}
	offerA := findView(partyA, tr.InitiatorMonID)
	offerB := findView(partyB, tr.PartnerMonID)
	if a != nil {
		partnerName := "Rival"
		if b != nil {
			partnerName = b.Username
		}
		sendProto(a, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_TradeState{
				TradeState: &pb.TradeState{
					TradeId: tr.ID, Status: tr.Status, PartnerUsername: partnerName,
					MyOffer: offerA, PartnerOffer: offerB,
					MyConfirmed: tr.InitiatorConfirmed, PartnerConfirmed: tr.PartnerConfirmed,
					MyParty: s.toPartyViews(partyA),
				},
			},
		})
	}
	if b != nil {
		partnerName := "Rival"
		if a != nil {
			partnerName = a.Username
		}
		sendProto(b, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_TradeState{
				TradeState: &pb.TradeState{
					TradeId: tr.ID, Status: tr.Status, PartnerUsername: partnerName,
					MyOffer: offerB, PartnerOffer: offerA,
					MyConfirmed: tr.PartnerConfirmed, PartnerConfirmed: tr.InitiatorConfirmed,
					MyParty: s.toPartyViews(partyB),
				},
			},
		})
	}
}
