package server

import (
	"context"
	"math/rand"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	pb "github.com/F4nk1/pokemno/backend/internal/proto"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
	"github.com/F4nk1/pokemno/backend/internal/service"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

func (s *Server) startWildBattle(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, kind string, rng *rand.Rand) {
	started := s.Battle.StartWildBattle(ctx, c, room, ch, kind, rng)
	if started == nil {
		return
	}
	s.pushBattleState(ctx, c, ch, started.Battle, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, started.Events)
}

func (s *Server) startStaticBattle(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, npc *gamedata.MapNPC, rng *rand.Rand) {
	s.World.FlushPosition(ctx, c, ch)
	started := s.Battle.StartStaticBattle(ctx, c, room, ch, npc, rng)
	if started == nil {
		return
	}
	s.pushBattleState(ctx, c, ch, started.Battle, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, started.Events)
}

func (s *Server) startStoryTrainerBattle(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, ev *gamedata.StoryEventSpec, trainerX, trainerY int) {
	s.World.FlushPosition(ctx, c, ch)
	started := s.Battle.StartStoryTrainerBattle(ctx, room, ch, ev, trainerX, trainerY)
	if started == nil {
		return
	}
	s.pushBattleState(ctx, c, ch, started.Battle, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, started.Events)
}

func (s *Server) startTrainerBattle(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, trainerID string, trainerX, trainerY int) {
	s.World.FlushPosition(ctx, c, ch)
	started := s.Battle.StartTrainerBattle(ctx, room, ch, trainerID, trainerX, trainerY)
	if started == nil {
		return
	}
	s.pushBattleState(ctx, c, ch, started.Battle, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, started.Events)
}

func (s *Server) handleBattleAction(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.BattleAction, rng *rand.Rand) {
	res := s.Battle.ExecuteAction(ctx, c, room, ch, decodeBattleAction(req), rng)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	for _, f := range res.Feeds {
		s.broadcastFeed(ctx, f.RoomID, f.CharacterID, f.Kind, f.Message)
	}
	for _, prompt := range res.MovePrompts {
		s.sendMoveLearnPrompt(c, prompt)
	}
	s.pushBattleState(ctx, c, ch, res.Battle, toProtoOutcome(res.Outcome), res.Events)
	isGymVisualMap := ch.MapID == world.MapDewfordGym || ch.MapID == world.MapMauvilleGym || ch.MapID == world.MapSootopolisGym1F
	if res.Battle != nil && ((res.Battle.StaticDefeatedFlag != "" && (res.Outcome == service.OutcomeWon || res.Outcome == service.OutcomeCaught)) || (res.Battle.PendingStoryEventID != "" && res.Outcome == service.OutcomeWon) || (isGymVisualMap && res.Outcome == service.OutcomeWon)) {
		s.pushInventoryUpdate(ctx, c, ch)
	}
	if res.Respawned {
		s.broadcastMapTransfer(ctx, c, room, ch, res.OldMapID)
	}
}

func (s *Server) pushBattleState(ctx context.Context, c *realtime.Client, ch *model.Character, b *realtime.ActiveBattle, outcome pb.BattleOutcome, events []battle.Event) {
	state := s.toBattleState(b, outcome, events)
	if outcome == pb.BattleOutcome_BATTLE_OUTCOME_ONGOING {
		liveParty := make([]*pb.PokemonView, 0, len(b.PlayerParty))
		for _, cm := range b.PlayerParty {
			if cm != nil {
				liveParty = append(liveParty, s.toCombatantView(cm))
			}
		}
		state.Party = liveParty
	} else {
		party, _ := s.Service.ListParty(ctx, ch.ID)
		syncClientLead(c, party)
		state.Party = s.toPartyViews(party)
	}
	items, _ := s.Service.ListItems(ctx, ch.ID)
	badges, _ := s.Service.ListBadges(ctx, ch.ID)
	state.Bag = s.toItemViews(items)
	state.BattleEnv = s.Catalog.BattleEnv(b.MapID)
	state.Money = int32(ch.Money)
	state.Badges = s.toBadgeViews(badges)
	if !b.IsTrainer && !b.IsPvP && b.WildMon != nil && b.WildMon.Species != nil {
		if ownedRoots, err := s.Service.ListOwnedFamilyRoots(ctx, ch.ID); err == nil {
			rootID := b.WildMon.Species.FamilyRootID
			if rootID <= 0 {
				rootID = b.WildMon.Species.SpeciesID
			}
			state.AlreadyCaught = ownedRoots[rootID]
		}
	}
	nowInBattle := outcome == pb.BattleOutcome_BATTLE_OUTCOME_ONGOING
	if c.InBattle != nowInBattle {
		c.InBattle = nowInBattle
		s.broadcastPlayerMoved(c.RoomID, c.MapID, c)
	}
	sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_BattleState{BattleState: state}})
}

func (s *Server) handleChallengePvp(c *realtime.Client, room *model.Room, req *pb.ChallengePvp) {
	res := s.Pvp.Challenge(c, room, req.TargetUserId)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	sendProto(res.Target, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PvpChallenge{
			PvpChallenge: &pb.PvpChallenge{ChallengeId: res.Challenge.ID, FromUserId: c.UserID, FromUsername: c.Username},
		},
	})
	if res.Dialog != nil {
		sendDialogNotice(c, res.Dialog)
	}
}

func (s *Server) handleRespondPvp(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.RespondPvp) {
	from, declined, snap, svcErr := s.Pvp.Respond(ctx, c, room, req.ChallengeId, req.Accept)
	if svcErr != nil {
		sendServiceError(c, svcErr)
		if from != nil && from != c {
			sendServiceError(from, svcErr)
		}
		return
	}
	if declined != nil && from != nil {
		sendDialogNotice(from, declined)
		return
	}
	if snap != nil {
		s.sendPvpSnapshot(ctx, snap)
	}
}

func (s *Server) handlePvpAction(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.BattleAction, rng *rand.Rand) bool {
	res := s.Pvp.ExecuteAction(c, room, decodeBattleAction(req), rng)
	if !res.Handled {
		return false
	}
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return true
	}
	if res.WaitingDialog != nil {
		sendDialogNotice(c, res.WaitingDialog)
		return true
	}
	if res.Snapshot != nil {
		s.sendPvpSnapshot(ctx, res.Snapshot)
	}
	return true
}

func (s *Server) forfeitPvpOnDisconnect(c *realtime.Client) {
	if snap := s.Pvp.ForfeitOnDisconnect(c); snap != nil {
		s.sendPvpSnapshot(context.Background(), snap)
	}
}

func (s *Server) sendPvpSnapshot(ctx context.Context, snap *service.PvpSnapshot) {
	m := snap.Match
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
					BattleId: m.ID, Kind: pb.BattleKind_BATTLE_KIND_PVP, Outcome: toProtoOutcome(snap.OutcomeA), MapId: m.MapID,
					Turn: int32(m.Turn), PlayerMon: pView,
					OpponentMon: s.toCombatantView(m.PartyB[m.ActiveB]), Events: toProtoBattleEvents(snap.EventsA),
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
					BattleId: m.ID, Kind: pb.BattleKind_BATTLE_KIND_PVP, Outcome: toProtoOutcome(snap.OutcomeB), MapId: m.MapID,
					Turn: int32(m.Turn), PlayerMon: pView,
					OpponentMon: s.toCombatantView(m.PartyA[m.ActiveA]), Events: toProtoBattleEvents(snap.EventsB),
					Party: toPartyViews(m.PartyB), BattleEnv: envName, TrainerName: "PvP: " + m.PlayerA.Username,
					OpponentRemaining: int32(m.AliveCount(m.PartyA)),
					NeedsSwitch: m.NeedsSwitchB, MegaAlreadyUsed: m.MegaUsedB, MusicId: "MUS_VS_GYM_LEADER",
					Weather: wStr, Terrain: tStr, PlayerHazards: oHazA, OpponentHazards: pHazA, TurnDeadlineSec: 60,
				},
			},
		})
	}
	if snap.Feed != nil {
		s.broadcastFeed(ctx, snap.Feed.RoomID, snap.Feed.CharacterID, snap.Feed.Kind, snap.Feed.Message)
	}
}

func (s *Server) handleTradeRequest(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeRequest) {
	res := s.Trade.Request(ctx, c, room, req.TargetUserId)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	sendProto(res.Target, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_TradeInvite{
			TradeInvite: &pb.TradeInvite{TradeId: res.Trade.ID, FromUserId: c.UserID, FromUsername: c.Username},
		},
	})
	if res.Dialog != nil {
		sendDialogNotice(c, res.Dialog)
	}
}

func (s *Server) handleTradeRespond(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeRespond) {
	tr, initiator, declined := s.Trade.Respond(ctx, c, room, req.TradeId, req.Accept)
	if declined != nil {
		if initiator != nil {
			sendDialogNotice(initiator, declined)
		}
		return
	}
	if tr != nil {
		s.broadcastTradeState(ctx, room.ID, tr)
	}
}

func (s *Server) handleTradeSelectMon(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeSelectMon) {
	tr, svcErr := s.Trade.SelectMon(ctx, c, req.TradeId, req.PokemonId)
	if svcErr != nil {
		sendServiceError(c, svcErr)
		return
	}
	s.broadcastTradeState(ctx, room.ID, tr)
}

func (s *Server) handleTradeConfirm(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeConfirm) {
	res := s.Trade.Confirm(ctx, c, room, req.TradeId)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	s.broadcastTradeState(ctx, room.ID, res.Trade)
	if !res.Completed {
		return
	}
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
	syncPartyAfterTrade(res.ClientA)
	syncPartyAfterTrade(res.ClientB)
	if res.Feed != nil {
		s.broadcastFeed(ctx, res.Feed.RoomID, res.Feed.CharacterID, res.Feed.Kind, res.Feed.Message)
	}
	for _, evoMsg := range res.Evolutions {
		s.broadcastFeed(ctx, room.ID, c.CharacterID, "evolve", evoMsg)
		evoDialog := &service.DialogNotice{Speaker: "Evolución", Text: evoMsg}
		if res.ClientA != nil {
			sendDialogNotice(res.ClientA, evoDialog)
		}
		if res.ClientB != nil {
			sendDialogNotice(res.ClientB, evoDialog)
		}
	}
}

func (s *Server) handleTradeCancel(ctx context.Context, c *realtime.Client, room *model.Room, req *pb.TradeCancel) {
	if tr := s.Trade.Cancel(ctx, c, req.TradeId); tr != nil {
		s.broadcastTradeState(ctx, room.ID, tr)
	}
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

func decodeBattleAction(req *pb.BattleAction) service.BattleActionInput {
	in := service.BattleActionInput{BattleID: req.BattleId}
	switch act := req.Action.(type) {
	case *pb.BattleAction_Run:
		in.Kind = "run"
	case *pb.BattleAction_SwitchPokemon:
		in.Kind = "switch"
		in.SwitchPokemonID = act.SwitchPokemon.PokemonId
	case *pb.BattleAction_UseItem:
		in.Kind = "item"
		in.ItemID = act.UseItem.ItemId
		in.TargetPokemonID = act.UseItem.TargetPokemonId
		in.TargetMoveSlot = int(act.UseItem.MoveSlot)
	case *pb.BattleAction_ThrowBall:
		in.Kind = "ball"
		in.ItemID = act.ThrowBall.ItemId
	case *pb.BattleAction_Move:
		in.Kind = "move"
		in.MoveSlot = int(act.Move.Slot)
		in.MegaEvolve = act.Move.MegaEvolve
	}
	return in
}
