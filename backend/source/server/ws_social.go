package server

import (
	"context"
	"fmt"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
	"github.com/F4nk1/pokemno/backend/source/world"
)

func (s *Server) canUsePC(ch *model.Character) bool {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		return false
	}
	return world.CanUsePCAt(s.Catalog, ch.MapID, ch.X, ch.Y)
}

func (s *Server) toBadgeViews(ids []string) []*pb.BadgeView {
	out := make([]*pb.BadgeView, 0, len(ids))
	for _, id := range ids {
		out = append(out, &pb.BadgeView{BadgeId: id, Name: s.Catalog.BadgeName(id)})
	}
	return out
}

func (s *Server) pushPcState(ctx context.Context, c *realtime.Client, characterID string) {
	party, _ := s.Service.ListParty(ctx, characterID)
	boxes, _ := s.Service.ListPC(ctx, characterID)
	grave, _ := s.Service.ListGraveyard(ctx, characterID)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PcState{
			PcState: &pb.PcState{
				Party:     s.toPartyViews(party),
				Boxes:     s.toPartyViews(boxes),
				Graveyard: s.toPartyViews(grave),
			},
		},
	})
}

func (s *Server) handleDepositPokemon(ctx context.Context, c *realtime.Client, ch *model.Character, pokemonID string) {
	if err := s.Service.DepositToPC(ctx, ch.ID, pokemonID); err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.pushPcState(ctx, c, ch.ID)
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) handleWithdrawPokemon(ctx context.Context, c *realtime.Client, ch *model.Character, pokemonID string) {
	if err := s.Service.WithdrawFromPC(ctx, ch.ID, pokemonID); err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.pushPcState(ctx, c, ch.ID)
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) pushPokedexState(ctx context.Context, c *realtime.Client, characterID string) {
	rows, _ := s.Service.GetPokedex(ctx, characterID)
	seen, caught, shiny := 0, 0, 0
	entries := make([]*pb.PokedexEntry, 0, len(rows))
	for _, r := range rows {
		if r.Seen {
			seen++
		}
		if r.Caught {
			caught++
		}
		if r.ShinyCaught {
			shiny++
		}
		name := fmt.Sprintf("#%d", r.SpeciesID)
		var typesEs []string
		if sp := s.Catalog.SpeciesByID[r.SpeciesID]; sp != nil {
			name = sp.Name
			for _, t := range sp.Types {
				typesEs = append(typesEs, s.Catalog.TypeName(t))
			}
		}
		entries = append(entries, &pb.PokedexEntry{
			SpeciesId: int32(r.SpeciesID), Name: name, Seen: r.Seen, Caught: r.Caught, ShinyCaught: r.ShinyCaught, Types: typesEs,
		})
	}
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PokedexState{
			PokedexState: &pb.PokedexState{
				TotalSeen: int32(seen), TotalCaught: int32(caught), TotalShiny: int32(shiny), Entries: entries,
			},
		},
	})
}

func (s *Server) pushTrainerProfile(ctx context.Context, c *realtime.Client, ch *model.Character) {
	badges, _ := s.Service.ListBadges(ctx, ch.ID)
	rows, _ := s.Service.GetPokedex(ctx, ch.ID)
	seen, caught, shiny := 0, 0, 0
	for _, r := range rows {
		if r.Seen {
			seen++
		}
		if r.Caught {
			caught++
		}
		if r.ShinyCaught {
			shiny++
		}
	}
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_TrainerProfile{
			TrainerProfile: &pb.TrainerProfile{
				Username: c.Username, Money: int32(ch.Money), Badges: s.toBadgeViews(badges),
				SeenCount: int32(seen), CaughtCount: int32(caught), ShinyCount: int32(shiny),
				Avatar: toProtoAvatar(ch.AvatarStyle),
			},
		},
	})
}

func (s *Server) handleSendChat(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, raw string) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return
	}
	if len([]rune(text)) > 200 {
		text = string([]rune(text)[:200])
	}
	_ = s.Service.SaveChatMessage(ctx, room.ID, ch.ID, "global", ch.MapID, text)
	env := &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_ChatBroadcast{
			ChatBroadcast: &pb.ChatBroadcast{
				UserId: c.UserID, Username: c.Username, Text: text, Ts: time.Now().Unix(),
			},
		},
	}
	if b, err := proto.Marshal(env); err == nil {
		s.Hub.BroadcastRoom(room.ID, b, "")
	}
}

func (s *Server) broadcastFeed(ctx context.Context, roomID, characterID, kind, message string) {
	_ = s.Service.SaveFeedEvent(ctx, roomID, characterID, kind, message)
	env := &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_FeedBroadcast{
			FeedBroadcast: &pb.FeedBroadcast{EventType: kind, Message: message, Ts: time.Now().Unix()},
		},
	}
	if b, err := proto.Marshal(env); err == nil {
		s.Hub.BroadcastRoom(roomID, b, "")
	}
}
