package server

import (
	"context"
	"math/rand"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
	"github.com/F4nk1/pokemno/backend/source/tracer"
	"github.com/F4nk1/pokemno/backend/source/world"
)

const (
	wsWriteTimeout = 5 * time.Second
	wsPingInterval = 25 * time.Second
	minWalkStep    = 155 * time.Millisecond
	minRunStep     = 80 * time.Millisecond
	minBikeStep    = 48 * time.Millisecond
)

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	roomId := r.URL.Query().Get("roomId")
	if token == "" || roomId == "" {
		common.WriteErrorMessage(w, common.MISSING_FIELDS_ERROR, "token and roomId are required")
		return
	}
	claims, err := s.Auth.ValidateAccessToken(token)
	if err != nil {
		common.WriteErrorResponse(w, common.INVALID_CREDENTIALS_ERROR)
		return
	}
	room, ch, err := s.Service.JoinRoom(r.Context(), claims.UserId, roomId)
	if err != nil {
		writeServiceError(w, r, err, "Room not found")
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: s.Config.IsDev(),
		OriginPatterns:     s.Config.Server.AllowedOrigins,
	})
	if err != nil {
		tracer.Warnf(r.Context(), "ws accept failed: %v", err)
		return
	}
	defer conn.Close(websocket.StatusNormalClosure, "bye")

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	client := &realtime.Client{
		UserID:      claims.UserId,
		Username:    claims.Username,
		CharacterID: ch.ID,
		RoomID:      room.ID,
		MapID:       ch.MapID,
		X:           ch.X,
		Y:           ch.Y,
		Facing:      ch.Facing,
		HasStarter:  ch.HasStarter,
		Avatar:      ch.AvatarStyle,
		Cancel:      cancel,
		Send:        make(chan []byte, 48),
	}
	if evicted := s.Hub.Register(client); evicted != nil {
		tracer.Infof(r.Context(), "evicting previous ws session for user %s in room %s", claims.UserId, room.ID)
		if evicted.Cancel != nil {
			evicted.Cancel()
		}
	}
	defer func() {
		if !client.Replaced.Load() {
			discCtx, discCancel := context.WithTimeout(context.Background(), 3*time.Second)
			s.forfeitPvpOnDisconnect(discCtx, client)
			discCancel()
			s.Hub.Unregister(client)
			if b, err := proto.Marshal(&pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_PlayerLeft{PlayerLeft: &pb.PlayerLeft{UserId: client.UserID}},
			}); err == nil {
				s.Hub.BroadcastMap(room.ID, client.MapID, b, client.UserID)
			}
		} else {
			s.Hub.Unregister(client)
		}
	}()

	s.sendWelcomeSnapshot(ctx, client, room, ch)

	if b, err := proto.Marshal(&pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: toCharacterView(ch, client.Username, client.LeadSpeciesID, client.LeadIsShiny)}},
	}); err == nil {
		s.Hub.BroadcastMap(room.ID, ch.MapID, b, client.UserID)
	}

	go s.wsWriter(ctx, cancel, conn, client)
	s.wsReader(ctx, conn, client, room, ch)
}

func (s *Server) sendWelcomeSnapshot(ctx context.Context, client *realtime.Client, room *model.Room, ch *model.Character) {
	starters, _ := s.Service.GetOrCreateStarters(ctx, room, ch.ID)
	party, _ := s.Service.ListParty(ctx, ch.ID)
	syncClientLead(client, party)
	items, _ := s.Service.ListItems(ctx, ch.ID)
	badges, _ := s.Service.ListBadges(ctx, ch.ID)
	recentChat, _ := s.Service.ListRecentChat(ctx, room.ID, 20)
	recentFeed, _ := s.Service.ListRecentFeed(ctx, room.ID, 12)
	hiddenFlags := s.hiddenItemFlags(ctx, ch.ID)
	wm := s.Catalog.World.Maps[ch.MapID]
	routeLocked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)

	peerViews := s.peerViewsInMap(room.ID, ch.MapID, client.UserID)
	chatViews := make([]*pb.ChatBroadcast, 0, len(recentChat))
	for _, cm := range recentChat {
		chatViews = append(chatViews, &pb.ChatBroadcast{UserId: cm.UserID, Username: cm.Username, Text: cm.Text, Ts: cm.TS.Unix()})
	}
	feedViews := make([]*pb.FeedBroadcast, 0, len(recentFeed))
	for _, fe := range recentFeed {
		feedViews = append(feedViews, &pb.FeedBroadcast{EventType: fe.EventType, Message: fe.Message, Ts: fe.TS.Unix()})
	}

	sendProto(client, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Welcome{
			Welcome: &pb.Welcome{
				RoomId:       room.ID,
				RoomName:     room.Name,
				Seed:         room.Seed,
				Self:         toCharacterView(ch, client.Username, client.LeadSpeciesID, client.LeadIsShiny),
				OnlineCount:  int32(s.Hub.RoomCount(room.ID)),
				Starters:     s.toStarterViews(starters),
				Party:        s.toPartyViews(party),
				Bag:          s.toItemViews(items),
				PlayersInMap: peerViews,
				MapName:      wm.Name,
				MapWidth:     int32(wm.Width),
				MapHeight:    int32(wm.Height),
				RouteLocked:  routeLocked,
				BattleEnv:    s.Catalog.BattleEnv(ch.MapID),
				RecentChat:   chatViews,
				RecentFeed:   feedViews,
				Badges:       s.toBadgeViews(badges),
				Money:        int32(ch.Money),
				MusicId:      s.Catalog.MusicID(ch.MapID),
				HiddenFlags:  hiddenFlags,
				VisitedMaps:  s.visitedMapsList(ctx, ch.ID),
				DayPhase:     world.DayPhase(time.Now()),
			},
		},
	})
}

func (s *Server) wsWriter(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, c *realtime.Client) {
	ticker := time.NewTicker(wsPingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-c.Send:
			if !ok {
				return
			}
			wCtx, wCancel := context.WithTimeout(ctx, wsWriteTimeout)
			err := conn.Write(wCtx, websocket.MessageBinary, msg)
			wCancel()
			if err != nil {
				cancel()
				return
			}
		case <-ticker.C:
			pCtx, pCancel := context.WithTimeout(ctx, wsWriteTimeout)
			err := conn.Ping(pCtx)
			pCancel()
			if err != nil {
				cancel()
				return
			}
		}
	}
}

func (s *Server) wsReader(ctx context.Context, conn *websocket.Conn, c *realtime.Client, room *model.Room, ch *model.Character) {
	conn.SetReadLimit(64 * 1024)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	for {
		msgType, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if msgType != websocket.MessageBinary {
			continue
		}
		var env pb.ClientEnvelope
		if err := proto.Unmarshal(data, &env); err != nil {
			sendProto(c, protoError(common.INVALID_REQUEST_ERROR, "Mensaje protobuf inválido"))
			continue
		}
		s.dispatchClientEnvelope(ctx, c, room, ch, &env, rng)
	}
}

func (s *Server) dispatchClientEnvelope(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, env *pb.ClientEnvelope, rng *rand.Rand) {
	switch p := env.Payload.(type) {
	case *pb.ClientEnvelope_Ping:
		sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_Pong{Pong: &pb.Pong{}}})
	case *pb.ClientEnvelope_RequestStarters:
		opts, err := s.Service.GetOrCreateStarters(ctx, room, ch.ID)
		if err != nil {
			sendProto(c, protoError(common.CONFLICT_ERROR, err.Error()))
			return
		}
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_StarterOptions{StarterOptions: &pb.StarterOptions{Choices: s.toStarterViews(opts)}},
		})
	case *pb.ClientEnvelope_ChooseStarter:
		s.handleChooseStarter(ctx, c, room, ch, int(p.ChooseStarter.Slot))
	case *pb.ClientEnvelope_UpdateAvatar:
		s.handleUpdateAvatar(ctx, c, room, ch, p.UpdateAvatar)
	case *pb.ClientEnvelope_UseItem:
		s.handleUseOverworldItem(ctx, c, room, ch, p.UseItem)
	case *pb.ClientEnvelope_EquipItem:
		s.handleEquipItem(ctx, c, ch, p.EquipItem)
	case *pb.ClientEnvelope_LearnMoveChoice:
		s.handleLearnMoveChoice(ctx, c, ch, p.LearnMoveChoice)
	case *pb.ClientEnvelope_ReorderParty:
		s.handleReorderParty(ctx, c, ch, p.ReorderParty)
	case *pb.ClientEnvelope_BuyItem:
		s.handleBuyItem(ctx, c, ch, p.BuyItem)
	case *pb.ClientEnvelope_SellItem:
		s.handleSellItem(ctx, c, ch, p.SellItem)
	case *pb.ClientEnvelope_FlyToMap:
		s.handleFlyToMap(ctx, c, room, ch, p.FlyToMap)
	case *pb.ClientEnvelope_RenamePokemon:
		s.handleRenamePokemon(ctx, c, ch, p.RenamePokemon)
	case *pb.ClientEnvelope_ReleasePokemon:
		s.handleReleasePokemon(ctx, c, ch, p.ReleasePokemon)
	case *pb.ClientEnvelope_FieldAction:
		s.handleFieldAction(ctx, c, room, ch, p.FieldAction, rng)
	case *pb.ClientEnvelope_ConfirmFerry:
		s.handleConfirmFerry(ctx, c, room, ch, p.ConfirmFerry)
	case *pb.ClientEnvelope_RequestPc:
		if !s.canUsePC(ch) {
			sendProto(c, protoError(common.CONFLICT_ERROR, "Debes estar en un Centro Pokémon, tu casa o frente a un PC."))
			return
		}
		s.pushPcState(ctx, c, ch.ID)
	case *pb.ClientEnvelope_DepositPokemon:
		if !s.canUsePC(ch) {
			sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes usar el PC aquí o durante un combate."))
			return
		}
		s.handleDepositPokemon(ctx, c, ch, p.DepositPokemon.PokemonId)
	case *pb.ClientEnvelope_WithdrawPokemon:
		if !s.canUsePC(ch) {
			sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes usar el PC aquí o durante un combate."))
			return
		}
		s.handleWithdrawPokemon(ctx, c, ch, p.WithdrawPokemon.PokemonId)
	case *pb.ClientEnvelope_RequestPokedex:
		s.pushPokedexState(ctx, c, ch.ID)
	case *pb.ClientEnvelope_RequestProfile:
		s.pushTrainerProfile(ctx, c, ch)
	case *pb.ClientEnvelope_SendChat:
		s.handleSendChat(ctx, c, room, ch, p.SendChat.Text)
	case *pb.ClientEnvelope_ChallengePvp:
		s.handleChallengePvp(ctx, c, room, p.ChallengePvp)
	case *pb.ClientEnvelope_RespondPvp:
		s.handleRespondPvp(ctx, c, room, ch, p.RespondPvp)
	case *pb.ClientEnvelope_TradeRequest:
		s.handleTradeRequest(ctx, c, room, p.TradeRequest)
	case *pb.ClientEnvelope_TradeRespond:
		s.handleTradeRespond(ctx, c, room, p.TradeRespond)
	case *pb.ClientEnvelope_TradeSelectMon:
		s.handleTradeSelectMon(ctx, c, room, p.TradeSelectMon)
	case *pb.ClientEnvelope_TradeConfirm:
		s.handleTradeConfirm(ctx, c, room, p.TradeConfirm)
	case *pb.ClientEnvelope_TradeCancel:
		s.handleTradeCancel(ctx, c, room, p.TradeCancel)
	case *pb.ClientEnvelope_MoveStep:
		s.handleMoveStep(ctx, c, room, ch, p.MoveStep, rng)
	case *pb.ClientEnvelope_Interact:
		s.handleInteract(ctx, c, room, ch, p.Interact.Direction, rng)
	case *pb.ClientEnvelope_BattleAction:
		if !s.handlePvpAction(ctx, c, room, p.BattleAction, rng) {
			s.handleBattleAction(ctx, c, room, ch, p.BattleAction, rng)
		}
	}
}

func (s *Server) handleChooseStarter(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, slot int) {
	mon, err := s.Service.ChooseStarter(ctx, room, ch, slot)
	if err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	c.HasStarter = true
	c.LeadSpeciesID = mon.SpeciesID
	c.LeadIsShiny = mon.IsShiny
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_StarterChosen{StarterChosen: &pb.StarterChosen{Pokemon: s.toPokemonViewFromModel(mon)}},
	})
	if b, err := proto.Marshal(&pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: toCharacterView(ch, c.Username, c.LeadSpeciesID, c.LeadIsShiny)}},
	}); err == nil {
		s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
	}
	s.broadcastFeed(ctx, room.ID, ch.ID, "starter", c.Username+" eligió a "+mon.Nickname+" como inicial.")
}

func (s *Server) handleUpdateAvatar(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.UpdateAvatar) {
	if req.Avatar == nil {
		return
	}
	st := fromProtoAvatar(req.Avatar)
	if err := s.Service.UpdateAvatarStyle(ctx, ch, st); err != nil {
		sendProto(c, protoError(common.DATABASE_ERROR, "No se pudo guardar el avatar"))
		return
	}
	c.Avatar = ch.AvatarStyle
	envOut := &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_AvatarUpdated{AvatarUpdated: &pb.AvatarUpdated{UserId: c.UserID, Avatar: toProtoAvatar(ch.AvatarStyle)}},
	}
	sendProto(c, envOut)
	if b, err := proto.Marshal(envOut); err == nil {
		s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
	}
}
