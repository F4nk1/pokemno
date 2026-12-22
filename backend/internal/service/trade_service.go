package service

import (
	"context"
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
)

// TradeInviteResult holds a newly created trade and its target client.
type TradeInviteResult struct {
	Trade  *model.Trade
	Target *realtime.Client
	Dialog *DialogNotice
	Err    *ServiceError
}

// TradeConfirmResult holds trade confirmation and optional trade-evolution details.
type TradeConfirmResult struct {
	Trade      *model.Trade
	Completed  bool
	Evolutions []string
	ClientA    *realtime.Client
	ClientB    *realtime.Client
	Feed       *FeedNotice
	Err        *ServiceError
}

// TradeService orchestrates real-time player-to-player Pokémon trade flows.
type TradeService struct {
	repo Service
	hub  *realtime.Hub
}

func NewTradeService(repo Service, hub *realtime.Hub) *TradeService {
	return &TradeService{repo: repo, hub: hub}
}

func (ts *TradeService) Request(ctx context.Context, c *realtime.Client, room *model.Room, targetUserID string) TradeInviteResult {
	target := ts.hub.FindClient(room.ID, targetUserID)
	if target == nil || target.UserID == c.UserID {
		return TradeInviteResult{Err: &ServiceError{Code: common.NOT_FOUND_ERROR, Message: "Jugador no disponible para intercambio."}}
	}
	if ts.hub.GetBattle(c.CharacterID) != nil || ts.hub.GetBattle(target.CharacterID) != nil ||
		ts.hub.GetPvpMatch(c.CharacterID) != nil || ts.hub.GetPvpMatch(target.CharacterID) != nil {
		return TradeInviteResult{Err: &ServiceError{Code: common.CONFLICT_ERROR, Message: "No se puede intercambiar durante un combate."}}
	}
	tr, err := ts.repo.CreateTrade(ctx, room.ID, c.CharacterID, target.CharacterID)
	if err != nil {
		return TradeInviteResult{Err: &ServiceError{Code: common.DATABASE_ERROR, Message: "No se pudo crear el intercambio."}}
	}
	return TradeInviteResult{
		Trade:  tr,
		Target: target,
		Dialog: &DialogNotice{Speaker: "Intercambio", Text: "Solicitud enviada a " + target.Username + "."},
	}
}

func (ts *TradeService) Respond(ctx context.Context, c *realtime.Client, room *model.Room, tradeID string, accept bool) (tr *model.Trade, initiator *realtime.Client, declined *DialogNotice) {
	tr, err := ts.repo.GetTrade(ctx, tradeID)
	if err != nil || tr.PartnerCharID != c.CharacterID || tr.Status != "pending" {
		return nil, nil, nil
	}
	initiator = ts.hub.FindClientByCharID(room.ID, tr.InitiatorCharID)
	if !accept {
		_ = ts.repo.UpdateTradeStatus(ctx, tr.ID, "cancelled")
		return nil, initiator, &DialogNotice{Speaker: "Intercambio", Text: c.Username + " rechazó el intercambio."}
	}
	if err := ts.repo.UpdateTradeStatus(ctx, tr.ID, "open"); err != nil {
		return nil, nil, nil
	}
	tr.Status = "open"
	return tr, initiator, nil
}

func (ts *TradeService) SelectMon(ctx context.Context, c *realtime.Client, tradeID, pokemonID string) (*model.Trade, *ServiceError) {
	tr, err := ts.repo.SelectTradeMon(ctx, tradeID, c.CharacterID, pokemonID)
	if err != nil {
		return nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}
	}
	return tr, nil
}

func (ts *TradeService) Confirm(ctx context.Context, c *realtime.Client, room *model.Room, tradeID string) TradeConfirmResult {
	tr, completed, evolutions, err := ts.repo.ConfirmTrade(ctx, tradeID, c.CharacterID)
	if err != nil {
		return TradeConfirmResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}}
	}
	res := TradeConfirmResult{
		Trade:      tr,
		Completed:  completed,
		Evolutions: evolutions,
		ClientA:    ts.hub.FindClientByCharID(room.ID, tr.InitiatorCharID),
		ClientB:    ts.hub.FindClientByCharID(room.ID, tr.PartnerCharID),
	}
	if completed {
		nameA, nameB := "Entrenador", "Entrenador"
		if res.ClientA != nil {
			nameA = res.ClientA.Username
		}
		if res.ClientB != nil {
			nameB = res.ClientB.Username
		}
		res.Feed = &FeedNotice{
			RoomID: room.ID, CharacterID: c.CharacterID, Kind: "trade",
			Message: fmt.Sprintf("¡%s y %s completaron un intercambio!", nameA, nameB),
		}
	}
	return res
}

func (ts *TradeService) Cancel(ctx context.Context, c *realtime.Client, tradeID string) *model.Trade {
	tr, err := ts.repo.GetTrade(ctx, tradeID)
	if err != nil {
		return nil
	}
	if tr.InitiatorCharID != c.CharacterID && tr.PartnerCharID != c.CharacterID {
		return nil
	}
	_ = ts.repo.UpdateTradeStatus(ctx, tr.ID, "cancelled")
	tr.Status = "cancelled"
	return tr
}
