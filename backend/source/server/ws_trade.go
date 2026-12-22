package server

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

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
		Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Intercambio", Text: "Solicitud enviada a " + target.Username + "."}},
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
				Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Intercambio", Text: c.Username + " rechazó el intercambio."}},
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
	if !completed {
		return
	}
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
