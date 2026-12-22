package server

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/randomizer"
	"github.com/F4nk1/pokemno/backend/source/realtime"
	"github.com/F4nk1/pokemno/backend/source/tracer"
)

const (
	wsWriteTimeout = 5 * time.Second
	wsPingInterval = 25 * time.Second
	minWalkStep    = 155 * time.Millisecond
	minRunStep     = 80 * time.Millisecond
	minBikeStep    = 48 * time.Millisecond
)

func currentDayPhase() string {
	h := time.Now().Hour()
	switch {
	case h >= 6 && h < 18:
		return "day"
	case h >= 18 && h < 20:
		return "dusk"
	default:
		return "night"
	}
}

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
		// If this session was cleanly replaced by a newer session for the same user, do NOT broadcast PlayerLeft or forfeit PvP!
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
				DayPhase:     currentDayPhase(),
			},
		},
	})

	if b, err := proto.Marshal(&pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: toCharacterView(ch, client.Username, client.LeadSpeciesID, client.LeadIsShiny)}},
	}); err == nil {
		s.Hub.BroadcastMap(room.ID, ch.MapID, b, client.UserID)
	}

	go s.wsWriter(ctx, cancel, conn, client)
	s.wsReader(ctx, conn, client, room, ch)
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

		switch p := env.Payload.(type) {
		case *pb.ClientEnvelope_Ping:
			sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_Pong{Pong: &pb.Pong{}}})

		case *pb.ClientEnvelope_RequestStarters:
			opts, err := s.Service.GetOrCreateStarters(ctx, room, ch.ID)
			if err != nil {
				sendProto(c, protoError(common.CONFLICT_ERROR, err.Error()))
				continue
			}
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_StarterOptions{
					StarterOptions: &pb.StarterOptions{Choices: s.toStarterViews(opts)},
				},
			})

		case *pb.ClientEnvelope_ChooseStarter:
			mon, err := s.Service.ChooseStarter(ctx, room, ch, int(p.ChooseStarter.Slot))
			if err != nil {
				sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
				continue
			}
			c.HasStarter = true
			c.LeadSpeciesID = mon.SpeciesID
			c.LeadIsShiny = mon.IsShiny
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_StarterChosen{
					StarterChosen: &pb.StarterChosen{Pokemon: s.toPokemonViewFromModel(mon)},
				},
			})
			if b, err := proto.Marshal(&pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: toCharacterView(ch, c.Username, c.LeadSpeciesID, c.LeadIsShiny)}},
			}); err == nil {
				s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
			}
			s.broadcastFeed(ctx, room.ID, ch.ID, "starter", c.Username+" eligió a "+mon.Nickname+" como inicial.")

		case *pb.ClientEnvelope_UpdateAvatar:
			if p.UpdateAvatar.Avatar != nil {
				st := fromProtoAvatar(p.UpdateAvatar.Avatar)
				if err := s.Service.UpdateAvatarStyle(ctx, ch, st); err != nil {
					sendProto(c, protoError(common.DATABASE_ERROR, "No se pudo guardar el avatar"))
					continue
				}
				c.Avatar = ch.AvatarStyle
				envOut := &pb.ServerEnvelope{
					Payload: &pb.ServerEnvelope_AvatarUpdated{
						AvatarUpdated: &pb.AvatarUpdated{UserId: c.UserID, Avatar: toProtoAvatar(ch.AvatarStyle)},
					},
				}
				sendProto(c, envOut)
				if b, err := proto.Marshal(envOut); err == nil {
					s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
				}
			}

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
				continue
			}
			s.pushPcState(ctx, c, ch.ID)

		case *pb.ClientEnvelope_DepositPokemon:
			if !s.canUsePC(ch) {
				sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes usar el PC aquí o durante un combate."))
				continue
			}
			s.handleDepositPokemon(ctx, c, ch, p.DepositPokemon.PokemonId)

		case *pb.ClientEnvelope_WithdrawPokemon:
			if !s.canUsePC(ch) {
				sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes usar el PC aquí o durante un combate."))
				continue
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
}

func (s *Server) canUsePC(ch *model.Character) bool {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		return false
	}
	if s.Catalog.IsNearPC(ch.MapID, ch.X, ch.Y) {
		return true
	}
	// Allow PC access inside safe Pokémon Centers and player houses, block in wild routes/gyms/marts.
	return strings.Contains(ch.MapID, "POKEMON_CENTER") || strings.Contains(ch.MapID, "HOUSE_")
}

func (s *Server) handleUseOverworldItem(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.UseItem) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes usar objetos de mochila fuera de combate ahora."))
		return
	}
	it, exists := s.Catalog.Items[req.ItemId]
	if !exists || !it.UsableOverworld {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Este objeto no se puede usar aquí."))
		return
	}

	// Field key items usable without selecting a Pokémon: Fishing Rods & Bicycles
	if req.ItemId == "ITEM_OLD_ROD" || req.ItemId == "ITEM_GOOD_ROD" || req.ItemId == "ITEM_SUPER_ROD" {
		s.handleFieldAction(ctx, c, room, ch, &pb.FieldAction{Action: "fish"}, rand.New(rand.NewSource(time.Now().UnixNano())))
		return
	}
	if req.ItemId == "ITEM_MACH_BIKE" || req.ItemId == "ITEM_ACRO_BIKE" {
		s.handleFieldAction(ctx, c, room, ch, &pb.FieldAction{Action: "bike"}, rand.New(rand.NewSource(time.Now().UnixNano())))
		return
	}

	party, err := s.Service.ListParty(ctx, ch.ID)
	if err != nil {
		return
	}
	var target *model.PokemonInstance
	for i := range party {
		if party[i].ID == req.PokemonId {
			target = &party[i]
			break
		}
	}
	if target == nil {
		sendProto(c, protoError(common.NOT_FOUND_ERROR, "Pokémon no encontrado"))
		return
	}

	// Data-driven TMs and HMs via teachable_learnsets.json
	if it.Category == "tm" {
		mvID, canLearn := s.Catalog.CanLearnTM(target.SpeciesID, req.ItemId)
		if mvID == "" {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "MT/MO no reconocida."))
			return
		}
		if !canLearn {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, target.Nickname+" no es compatible con "+it.Name+"."))
			return
		}
		for _, cur := range target.Moves {
			if cur.MoveID == mvID {
				sendProto(c, protoError(common.CONFLICT_ERROR, target.Nickname+" ya conoce ese movimiento."))
				return
			}
		}
		mvDef := s.Catalog.Moves[mvID]
		isHM := strings.HasPrefix(req.ItemId, "ITEM_HM")
		if len(target.Moves) < 4 {
			if !isHM {
				if ok, err := s.Service.ConsumeItem(ctx, ch.ID, req.ItemId, 1); err != nil || !ok {
					sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No te queda esa MT."))
					return
				}
			}
			_, _ = s.Service.LearnMove(ctx, target.ID, mvID, mvDef.PP)
			s.pushInventoryUpdate(ctx, c, ch)
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: "MT/MO", Text: fmt.Sprintf("¡%s aprendió %s!", target.Nickname, mvDef.Name)},
				},
			})
			return
		}
		// 4 moves already known -> open authoritative MoveLearnPrompt
		c.PendingMoves = append(c.PendingMoves, realtime.PendingMoveLearn{PokemonID: target.ID, MoveID: mvID})
		curViews := make([]*pb.MoveView, 0, len(target.Moves))
		for _, cm := range target.Moves {
			def := s.Catalog.Moves[cm.MoveID]
			curViews = append(curViews, &pb.MoveView{
				Slot: int32(cm.Slot), MoveId: cm.MoveID, Name: def.Name,
				MoveType: s.Catalog.TypeName(def.Type), Category: def.Category,
				Power: int32(def.Power), Pp: int32(cm.PP), MaxPp: int32(cm.MaxPP),
				Description: def.Description, Accuracy: int32(def.Accuracy),
			})
		}
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_MoveLearnPrompt{
				MoveLearnPrompt: &pb.MoveLearnPrompt{
					PokemonId: target.ID, PokemonName: target.Nickname,
					MoveId: mvID, MoveName: mvDef.Name, MoveType: s.Catalog.TypeName(mvDef.Type),
					Power: int32(mvDef.Power), CurrentMoves: curViews,
				},
			},
		})
		return
	}

	// Data-driven Evolution Stones (EVO_ITEM)
	if it.IsEvoStone {
		sp := s.Catalog.SpeciesByID[target.SpeciesID]
		if sp != nil {
			for _, ev := range sp.Evolutions {
				if ev.Method == "EVO_ITEM" && ev.Item == req.ItemId {
					evolved := s.Catalog.SpeciesByID[ev.TargetID]
					if evolved == nil {
						continue
					}
					ok, err := s.Service.ConsumeItem(ctx, ch.ID, req.ItemId, 1)
					if err != nil || !ok {
						sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No te quedan unidades de esa piedra."))
						return
					}
					oldName := target.Nickname
					newAbility := battle.EvolvedAbility(sp, evolved, target.AbilityID)
					st := battle.ComputeModelStats(s.Catalog, evolved, target)
					newHP := min(st.MaxHP, max(1, target.HP+(st.MaxHP-target.MaxHP)))
					_ = s.Service.EvolvePokemon(ctx, ch.ID, target.ID, sp.Name, evolved.SpeciesID, evolved.Name, newAbility, target.IsShiny, st.MaxHP, newHP)
					s.pushInventoryUpdate(ctx, c, ch)
					s.broadcastFeed(ctx, room.ID, ch.ID, "evolve", "¡El "+oldName+" de "+c.Username+" evolucionó en "+evolved.Name+"!")
					sendProto(c, &pb.ServerEnvelope{
						Payload: &pb.ServerEnvelope_Dialog{
							Dialog: &pb.DialogMessage{Speaker: "Evolución", Text: "¡" + oldName + " ha evolucionado en " + evolved.Name + "!"},
						},
					})
					return
				}
			}
		}
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Esa piedra no tiene efecto sobre "+target.Nickname+"."))
		return
	}

	// Data-driven Medicine (item_effects.h): potions, status heals, full restore, revives
	newHP, newStatus, msgVerb, canApply := battle.ApplyMedicineEffect(it, target.HP, target.MaxHP, target.Status)
	if !canApply {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: "Mochila", Text: msgVerb},
			},
		})
		return
	}
	ok, err := s.Service.ConsumeItem(ctx, ch.ID, req.ItemId, 1)
	if err != nil || !ok {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No te quedan unidades de ese objeto."))
		return
	}
	_ = s.Service.SavePokemonBattleState(ctx, target.ID, newHP, newStatus, target.Moves)
	s.pushInventoryUpdate(ctx, c, ch)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{Speaker: "Mochila", Text: "¡" + target.Nickname + " " + msgVerb + "!"},
		},
	})
}

func (s *Server) handleInteract(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, dir pb.Direction, rng *rand.Rand) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		return
	}
	if dir != pb.Direction_DIRECTION_UNSPECIFIED {
		_, _, ch.Facing = directionDelta(dir)
	}
	dx, dy, _ := directionDelta(toProtoDir(ch.Facing))
	fx, fy := ch.X+dx, ch.Y+dy

	// 1. Check PC tile directly ahead (MB_PC / MB_PLAYER_ROOM_PC_ON)
	behAhead := s.Catalog.BehaviorAt(ch.MapID, fx, fy)
	if behAhead == gamedata.MBPC || behAhead == gamedata.MBPlayerRoomPCOn {
		s.pushPcState(ctx, c, ch.ID)
		return
	}

	// 2. Check Signpost directly ahead (from vendor map.json bg_events + scripts.inc)
	if sign := s.Catalog.SignAt(ch.MapID, fx, fy); sign != nil {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: "Cartel", Text: sign.Text},
			},
		})
		return
	}

	// 2b. Check Hidden Item directly ahead (bg_events type=hidden_item)
	collectedFlags := s.collectedFlagSet(ctx, ch.ID)
	if hid := s.Catalog.HiddenItemAt(ch.MapID, fx, fy, collectedFlags); hid != nil {
		actualItem := randomizer.RollGroundItem(s.Catalog, room.Seed, ch.MapID, hid.FlagKey, hid.ItemID, room.Rules)
		if hid.FlagKey != "" {
			_ = s.Service.SetFlag(ctx, ch.ID, hid.FlagKey, 1)
		}
		_ = s.Service.GrantItem(ctx, ch.ID, actualItem, 1)
		itemName := actualItem
		if def, ok := s.Catalog.Items[actualItem]; ok && def.Name != "" {
			itemName = def.Name
		}
		s.pushInventoryUpdate(ctx, c, ch)
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: "Objeto oculto", Text: fmt.Sprintf("¡Encontraste un objeto oculto: %s!", itemName), FxKind: "item_found", FxX: int32(fx), FxY: int32(fy)},
			},
		})
		return
	}

	// 3. Check NPCs (dist=1 for all NPCs; dist=2 only across counters for Nurse/Shop)
	flags, _ := s.Service.ListFlags(ctx, ch.ID)
	for dist := 1; dist <= 2; dist++ {
		npc := s.Catalog.NpcAt(ch.MapID, ch.X+dx*dist, ch.Y+dy*dist)
		if npc == nil {
			continue
		}
		if dist == 2 && npc.Action != "heal" && npc.Action != "shop" {
			continue
		}
		if (npc.Action == "item_ball" || npc.Action == "obstacle") && npc.FlagKey != "" && flags[npc.FlagKey] > 0 {
			continue
		}
		switch npc.Action {
		case "starter":
			if !ch.HasStarter {
				opts, err := s.Service.GetOrCreateStarters(ctx, room, ch.ID)
				if err == nil {
					sendProto(c, &pb.ServerEnvelope{
						Payload: &pb.ServerEnvelope_StarterOptions{
							StarterOptions: &pb.StarterOptions{Choices: s.toStarterViews(opts)},
						},
					})
					return
				}
			}
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: "¡Cuida bien de tu compañero! Explora Hoenn y desafía los gimnasios.", NpcId: npc.ID},
				},
			})
			return
		case "heal":
			if err := s.Service.HealParty(ctx, ch.ID); err != nil {
				sendProto(c, protoError(common.DATABASE_ERROR, "No se pudo curar al equipo"))
				return
			}
			_ = s.Service.SaveRespawnPoint(ctx, ch, ch.MapID, ch.X, ch.Y)
			s.pushInventoryUpdate(ctx, c, ch)
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: npc.Dialog, FxKind: "heal_center", FxX: int32(npc.X), FxY: int32(npc.Y), NpcId: npc.ID},
				},
			})
			return
		case "shop":
			s.openShop(c, ch, npc)
			return
		case "obstacle":
			if s.hasFieldHM(ctx, ch.ID, npc.HMRequired) {
				if npc.FlagKey != "" {
					_ = s.Service.SetFlag(ctx, ch.ID, npc.FlagKey, 1)
				}
				s.pushInventoryUpdate(ctx, c, ch)
				verb := map[string]string{
					"cut":        "¡Cortaste el árbol con Corte!",
					"rock_smash": "¡Destrozaste la roca con Golpe Roca!",
					"strength":   "¡Apartaste la roca pesada con Fuerza!",
				}[npc.HMRequired]
				if verb == "" {
					verb = "¡Despejaste el obstáculo!"
				}
				sendProto(c, &pb.ServerEnvelope{
					Payload: &pb.ServerEnvelope_Dialog{
						Dialog: &pb.DialogMessage{Speaker: "MO", Text: verb, FxKind: "hm_" + npc.HMRequired, FxX: int32(npc.X), FxY: int32(npc.Y)},
					},
				})
				if npc.HMRequired == "rock_smash" && ch.HasStarter && rng.Intn(100) < 35 {
					s.tryStartSpecialWild(ctx, c, room, ch, "rock_smash", rng)
				}
			} else {
				reqTxt := map[string]string{
					"cut":        "Este árbol puede cortarse con la MO01 (Corte).",
					"rock_smash": "Esta roca puede romperse con la MO06 (Golpe Roca).",
					"strength":   "Esta roca pesada puede moverse con la MO04 (Fuerza).",
				}[npc.HMRequired]
				sendProto(c, &pb.ServerEnvelope{
					Payload: &pb.ServerEnvelope_Dialog{
						Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: reqTxt, NpcId: npc.ID},
					},
				})
			}
			return
		case "item_ball":
			actualItem := randomizer.RollGroundItem(s.Catalog, room.Seed, ch.MapID, npc.FlagKey, npc.ItemID, room.Rules)
			qty := npc.Quantity
			if qty < 1 {
				qty = 1
			}
			if npc.FlagKey != "" {
				_ = s.Service.SetFlag(ctx, ch.ID, npc.FlagKey, 1)
			}
			_ = s.Service.GrantItem(ctx, ch.ID, actualItem, qty)
			itemName := actualItem
			if def, ok := s.Catalog.Items[actualItem]; ok && def.Name != "" {
				itemName = def.Name
			}
			s.pushInventoryUpdate(ctx, c, ch)
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: "Objeto", Text: fmt.Sprintf("¡Encontraste %s (x%d) y lo guardaste en la mochila!", itemName, qty), FxKind: "item_found", FxX: int32(npc.X), FxY: int32(npc.Y)},
				},
			})
			return
		case "ferry":
			parts := strings.Split(npc.Dialog, ":")
			if len(parts) >= 3 {
				destID := parts[0]
				vessel := "boat"
				if len(parts) >= 4 && parts[3] != "" {
					vessel = parts[3]
				}
				destName := destID
				if len(parts) >= 5 && parts[4] != "" {
					destName = parts[4]
				} else if dest, ok := s.Catalog.World.Maps[destID]; ok && dest.Name != "" {
					destName = dest.Name
				}
				sendProto(c, &pb.ServerEnvelope{
					Payload: &pb.ServerEnvelope_FerryPrompt{
						FerryPrompt: &pb.FerryPrompt{
							NpcId:       npc.ID,
							CaptainName: npc.Name,
							DestMapId:   destID,
							DestName:    destName,
							Vessel:      vessel,
						},
					},
				})
			}
			return
		case "trainer":
			if !ch.HasStarter {
				sendProto(c, &pb.ServerEnvelope{
					Payload: &pb.ServerEnvelope_Dialog{
						Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: "Primero elige tu Pokémon inicial con el Prof. Abedul."},
					},
				})
				return
			}
			if flags["trainer:"+npc.TrainerID] > 0 {
				sendProto(c, &pb.ServerEnvelope{
					Payload: &pb.ServerEnvelope_Dialog{
						Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: "¡Ya me derrotaste! Sigue entrenando tu equipo.", NpcId: npc.ID},
					},
				})
				return
			}
			s.startTrainerBattle(ctx, c, room, ch, npc.TrainerID, npc.X, npc.Y, rng)
			return
		default:
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: npc.Dialog, NpcId: npc.ID},
				},
			})
			return
		}
	}

	// 4. Water ahead -> Offer/start Surf if player knows Surf or holds HM03!
	if !c.Surfing && s.Catalog.IsSurfWater(ch.MapID, fx, fy) {
		if s.hasFieldHM(ctx, ch.ID, "surf") {
			c.Surfing = true
			c.Biking = false
			ch.X, ch.Y = fx, fy
			c.X, c.Y = fx, fy
			_ = s.Service.SaveCharacterPosition(ctx, ch)
			wm := s.Catalog.World.Maps[ch.MapID]
			locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
			s.sendMoveAck(ctx, c, ch, wm, 0, true, false, false, true, locked)
			if b, err := proto.Marshal(&pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
			}); err == nil {
				s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
			}
		} else {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: "Agua", Text: "El agua es profunda. Necesitas la MO03 (Surf) para navegar."},
				},
			})
		}
		return
	}
}

func (s *Server) handleMoveStep(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.MoveStep, rng *rand.Rand) {
	wm := s.Catalog.World.Maps[ch.MapID]
	locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		s.sendMoveAck(ctx, c, ch, wm, req.Seq, false, false, false, false, locked)
		return
	}

	// Server-authoritative step rate-limiting (prevents speed-hack & instant shiny farming)
	minDelay := minWalkStep
	if c.Biking {
		minDelay = minBikeStep
	} else if req.Running || c.Surfing {
		minDelay = minRunStep
	}
	now := time.Now()
	if !c.LastStepAt.IsZero() && now.Sub(c.LastStepAt) < minDelay {
		s.sendMoveAck(ctx, c, ch, wm, req.Seq, false, false, false, false, locked)
		return
	}

	dx, dy, facing := directionDelta(req.Direction)
	ch.Facing = facing
	nx, ny := ch.X+dx, ch.Y+dy
	oldMap := ch.MapID
	accepted := false
	mapChanged := false
	warped := false
	jumped := false

	collectedFlags := s.collectedFlagSet(ctx, ch.ID)

	// Directional impassable edge checks from current tile
	curBeh := s.Catalog.BehaviorAt(ch.MapID, ch.X, ch.Y)
	dirBlocked := (facing == "east" || facing == "right") && curBeh == gamedata.MBImpassableEast ||
		(facing == "left") && curBeh == gamedata.MBImpassableWest ||
		(facing == "up") && curBeh == gamedata.MBImpassableNorth ||
		(facing == "down") && curBeh == gamedata.MBImpassableSouth

	if !dirBlocked && nx >= 0 && ny >= 0 && nx < wm.Width && ny < wm.Height {
		nextBeh := s.Catalog.BehaviorAt(ch.MapID, nx, ny)
		// 1. Check one-way ledge jump (MB_JUMP_SOUTH / NORTH / EAST / WEST)
		isMatchingLedge := (facing == "down" && nextBeh == gamedata.MBJumpSouth) ||
			(facing == "up" && nextBeh == gamedata.MBJumpNorth) ||
			(facing == "right" && nextBeh == gamedata.MBJumpEast) ||
			(facing == "left" && nextBeh == gamedata.MBJumpWest)
		if isMatchingLedge {
			lx, ly := nx+dx, ny+dy
			if s.Catalog.IsWalkableWithFlags(ch.MapID, lx, ly, collectedFlags) {
				ch.X, ch.Y = lx, ly
				accepted = true
				jumped = true
			}
		} else if warp := s.Catalog.WarpAt(ch.MapID, nx, ny); warp != nil {
			// 2. Warp transition (doors, stairs, outdoor forest portals) + badge gate check
			if reqB := s.Catalog.RequiredBadgesForMap(warp.DestMap); reqB > 0 {
				badges, _ := s.Service.ListBadges(ctx, ch.ID)
				if len(badges) < reqB {
					sendProto(c, &pb.ServerEnvelope{
						Payload: &pb.ServerEnvelope_Dialog{
							Dialog: &pb.DialogMessage{
								Speaker: "Liga Pokémon",
								Text:    fmt.Sprintf("Necesitas las %d medallas de Hoenn para desafiar al Alto Mando (tienes %d).", reqB, len(badges)),
							},
						},
					})
					s.sendMoveAck(ctx, c, ch, wm, req.Seq, false, false, false, false, locked)
					return
				}
			}
			dest, ok := s.Catalog.World.Maps[warp.DestMap]
			if ok {
				destMD := s.Catalog.Maps[warp.DestMap]
				srcMD := s.Catalog.Maps[ch.MapID]
				tx, ty := warp.DestX, warp.DestY
				if !destMD.IsInterior && srcMD.IsInterior {
					// Stepping out of a building onto exterior door tile -> place 1 tile below door facing down
					if ty+1 < dest.Height && s.Catalog.IsWalkableWithFlags(dest.MapID, tx, ty+1, collectedFlags) {
						ty++
					}
					ch.Facing = "down"
				} else if destMD.IsInterior && !srcMD.IsInterior {
					// Stepping into a building -> place 1 tile above exit mat facing up
					if ty-1 >= 0 && s.Catalog.IsWalkableWithFlags(dest.MapID, tx, ty-1, collectedFlags) {
						ty--
					}
					ch.Facing = "up"
				} else if destMD.IsInterior && srcMD.IsInterior {
					// Interior-to-interior stairs (e.g. 1F <-> 2F): step off the stair warp horizontally or down
					if tx-1 >= 0 && s.Catalog.WarpAt(dest.MapID, tx-1, ty) == nil && s.Catalog.IsWalkableWithFlags(dest.MapID, tx-1, ty, collectedFlags) {
						tx--
						ch.Facing = "left"
					} else if tx+1 < dest.Width && s.Catalog.WarpAt(dest.MapID, tx+1, ty) == nil && s.Catalog.IsWalkableWithFlags(dest.MapID, tx+1, ty, collectedFlags) {
						tx++
						ch.Facing = "right"
					} else if ty+1 < dest.Height && s.Catalog.WarpAt(dest.MapID, tx, ty+1) == nil && s.Catalog.IsWalkableWithFlags(dest.MapID, tx, ty+1, collectedFlags) {
						ty++
						ch.Facing = "down"
					}
				} else {
					// Outdoor-to-outdoor portal (e.g. Route 104 <-> Petalburg Woods): step 1 tile away from the portal edge
					if ty+dy >= 0 && ty+dy < dest.Height && s.Catalog.WarpAt(dest.MapID, tx, ty+dy) == nil && s.Catalog.IsWalkableWithFlags(dest.MapID, tx, ty+dy, collectedFlags) {
						ty += dy
					}
				}
				ch.MapID = dest.MapID
				ch.X, ch.Y = tx, ty
				c.MapID = dest.MapID
				if destMD.IsInterior {
					c.Biking = false
					c.Surfing = false
				}
				wm = dest
				accepted = true
				mapChanged = true
				warped = true
			}
		} else {
			curElev := s.Catalog.ElevationAt(ch.MapID, ch.X, ch.Y)
			nextElev := s.Catalog.ElevationAt(ch.MapID, nx, ny)
			if gamedata.CanTransitionElevation(curElev, nextElev) && s.Catalog.IsWalkableOrSurfWithFlags(ch.MapID, nx, ny, c.Surfing, collectedFlags) {
				if c.Surfing && !s.Catalog.IsSurfWater(ch.MapID, nx, ny) {
					c.Surfing = false
				}
				ch.X, ch.Y = nx, ny
				accepted = true
			}
		}
	} else if !dirBlocked {
		// 3. Seamless edge map connection
		for _, conn := range wm.Connections {
			if conn.Direction != facing {
				continue
			}
			dest, ok := s.Catalog.World.Maps[conn.Map]
			if !ok {
				continue
			}
			tx, ty := ch.X, ch.Y
			switch facing {
			case "up":
				tx, ty = ch.X-conn.Offset, dest.Height-1
			case "down":
				tx, ty = ch.X-conn.Offset, 0
			case "left":
				tx, ty = dest.Width-1, ch.Y-conn.Offset
			case "right":
				tx, ty = 0, ch.Y-conn.Offset
			}
			if tx >= 0 && ty >= 0 && tx < dest.Width && ty < dest.Height {
				if !s.Catalog.IsWalkableWithFlags(dest.MapID, tx, ty, collectedFlags) {
					continue
				}
				ch.MapID = dest.MapID
				ch.X, ch.Y = tx, ty
				c.MapID = dest.MapID
				wm = dest
				accepted = true
				mapChanged = true
				break
			}
		}
	}

	c.X, c.Y, c.Facing = ch.X, ch.Y, ch.Facing
	c.Running = req.Running && accepted && !c.Surfing && !c.Biking

	if accepted {
		c.LastStepAt = now
		c.StepNonce++
		_ = s.Service.SaveCharacterPosition(ctx, ch)
		if mapChanged {
			if md, ok := s.Catalog.Maps[ch.MapID]; ok && md.FlySpot != nil {
				_ = s.Service.SetFlag(ctx, ch.ID, "visited:"+ch.MapID, 1)
			}
			locked, _ = s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
			if bLeft, err := proto.Marshal(&pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_PlayerLeft{PlayerLeft: &pb.PlayerLeft{UserId: c.UserID}},
			}); err == nil {
				s.Hub.BroadcastMap(room.ID, oldMap, bLeft, c.UserID)
			}
		}
	}

	s.sendMoveAck(ctx, c, ch, wm, req.Seq, accepted, warped, mapChanged, jumped, locked)

	if accepted {
		if b, err := proto.Marshal(&pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
		}); err == nil {
			s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
		}
	}

	if !accepted || mapChanged || !ch.HasStarter {
		return
	}

	// 4. Authentic Trainer Line-of-Sight Aggro!
	if spotted := s.findSpottingTrainer(ch, collectedFlags); spotted != nil {
		s.startTrainerBattle(ctx, c, room, ch, spotted.TrainerID, spotted.X, spotted.Y, rng)
		return
	}

	// 5. Wild Encounter Roll (Tall Grass or Surfing Water!)
	if c.Surfing && s.Catalog.IsSurfWater(ch.MapID, ch.X, ch.Y) {
		if rng.Intn(100) < 8 {
			s.tryStartSpecialWild(ctx, c, room, ch, "water", rng)
		}
		return
	}
	if wm.HasWild && s.Catalog.IsTallGrass(ch.MapID, ch.X, ch.Y) {
		chancePct := wm.EncounterRate
		if chancePct <= 0 {
			chancePct = 15
		}
		chancePct = max(6, min(22, (chancePct*4)/5))
		if rng.Intn(100) < chancePct {
			s.startWildBattle(ctx, c, room, ch, wm, rng)
		}
	}
}

// findSpottingTrainer returns an undefeated trainer on ch.MapID whose facing ray hits (ch.X, ch.Y) within SightRange.
func (s *Server) findSpottingTrainer(ch *model.Character, flags map[string]bool) *gamedata.MapNPC {
	md, ok := s.Catalog.Maps[ch.MapID]
	if !ok {
		return nil
	}
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.Action != "trainer" || n.TrainerID == "" || n.SightRange <= 0 {
			continue
		}
		if flags["trainer:"+n.TrainerID] {
			continue
		}
		dx, dy := 0, 0
		switch n.Facing {
		case "up":
			dy = -1
		case "down":
			dy = 1
		case "left":
			dx = -1
		case "right":
			dx = 1
		}
		for step := 1; step <= n.SightRange; step++ {
			rx, ry := n.X+dx*step, n.Y+dy*step
			if rx == ch.X && ry == ch.Y {
				return n
			}
			if !s.Catalog.IsWalkableWithFlags(ch.MapID, rx, ry, flags) {
				break
			}
		}
	}
	return nil
}

func (s *Server) handleConfirmFerry(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.ConfirmFerry) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		return
	}
	md, ok := s.Catalog.Maps[ch.MapID]
	if !ok {
		return
	}
	var target *gamedata.MapNPC
	for i := range md.NPCs {
		n := &md.NPCs[i]
		if n.Action == "ferry" && n.ID == req.NpcId {
			dx := ch.X - n.X
			if dx < 0 {
				dx = -dx
			}
			dy := ch.Y - n.Y
			if dy < 0 {
				dy = -dy
			}
			if dx+dy <= 3 {
				target = n
				break
			}
		}
	}
	if target == nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "Acércate al marinero para embarcar."))
		return
	}
	parts := strings.Split(target.Dialog, ":")
	if len(parts) < 3 {
		return
	}
	destID := parts[0]
	tx, _ := strconv.Atoi(parts[1])
	ty, _ := strconv.Atoi(parts[2])
	dest, ok := s.Catalog.World.Maps[destID]
	if !ok {
		return
	}
	destName := dest.Name
	if len(parts) >= 5 && parts[4] != "" {
		destName = parts[4]
	}
	oldMap := ch.MapID
	c.Surfing = false
	c.Biking = false
	ch.MapID = destID
	ch.X = max(0, min(dest.Width-1, tx))
	ch.Y = max(0, min(dest.Height-1, ty))
	ch.Facing = "down"
	if destMD, exists := s.Catalog.Maps[destID]; exists && destMD.FlySpot != nil {
		_ = s.Service.SetFlag(ctx, ch.ID, "visited:"+destID, 1)
	}
	s.applyMapTransfer(ctx, c, room, ch, oldMap, true, 0)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{
				Speaker: target.Name,
				Text:    fmt.Sprintf("¡Hemos llegado a %s! ¡Disfruta tu aventura en tierra firme!", destName),
			},
		},
	})
}

func (s *Server) applyMapTransfer(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, oldMap string, warped bool, seq uint32) {
	c.MapID, c.X, c.Y, c.Facing = ch.MapID, ch.X, ch.Y, ch.Facing
	_ = s.Service.SaveCharacterPosition(ctx, ch)
	if oldMap != "" && oldMap != ch.MapID {
		if bLeft, err := proto.Marshal(&pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_PlayerLeft{PlayerLeft: &pb.PlayerLeft{UserId: c.UserID}},
		}); err == nil {
			s.Hub.BroadcastMap(room.ID, oldMap, bLeft, c.UserID)
		}
	}
	wm := s.Catalog.World.Maps[ch.MapID]
	locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
	s.sendMoveAck(ctx, c, ch, wm, seq, true, warped, true, false, locked)
	if b, err := proto.Marshal(&pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: toCharacterView(ch, c.Username, c.LeadSpeciesID, c.LeadIsShiny)}},
	}); err == nil {
		s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
	}
}

func (s *Server) sendMoveAck(ctx context.Context, c *realtime.Client, ch *model.Character, wm gamedata.WorldMap, seq uint32, accepted, warped, mapChanged, jumped, routeLocked bool) {
	groundFX := ""
	if !accepted && seq > 0 {
		groundFX = "bump"
	} else if accepted && !warped {
		groundFX = s.Catalog.GroundFXAt(ch.MapID, ch.X, ch.Y, c.Biking, c.Surfing)
	}
	ack := &pb.MoveAck{
		Seq: seq, Accepted: accepted, MapId: ch.MapID, X: int32(ch.X), Y: int32(ch.Y),
		Facing: toProtoDir(ch.Facing), MapName: wm.Name, MapWidth: int32(wm.Width), MapHeight: int32(wm.Height),
		RouteLocked: routeLocked, BattleEnv: s.Catalog.BattleEnv(ch.MapID),
		Warped: warped, MapChanged: mapChanged, Jumped: jumped,
		OnlineCount: int32(s.Hub.RoomCount(c.RoomID)),
		MusicId:     s.Catalog.MusicID(ch.MapID),
		Surfing:     c.Surfing,
		Biking:      c.Biking,
		Running:     c.Running,
		GroundFx:    groundFX,
		DayPhase:    currentDayPhase(),
	}
	if mapChanged {
		ack.PlayersInMap = s.peerViewsInMap(c.RoomID, ch.MapID, c.UserID)
		ack.HiddenFlags = s.hiddenItemFlags(ctx, ch.ID)
		ack.VisitedMaps = s.visitedMapsList(ctx, ch.ID)
	}
	sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_MoveAck{MoveAck: ack}})
}

func (s *Server) visitedMapsList(ctx context.Context, charID string) []string {
	raw, _ := s.Service.ListFlags(ctx, charID)
	out := []string{"MAP_LITTLEROOT_TOWN"}
	seen := map[string]bool{"MAP_LITTLEROOT_TOWN": true}
	for k, v := range raw {
		if v > 0 && strings.HasPrefix(k, "visited:") {
			mid := strings.TrimPrefix(k, "visited:")
			if !seen[mid] {
				seen[mid] = true
				out = append(out, mid)
			}
		}
	}
	return out
}

func (s *Server) hasFieldHM(ctx context.Context, charID, hm string) bool {
	moveByHM := map[string]string{
		"cut":        "MOVE_CUT",
		"fly":        "MOVE_FLY",
		"surf":       "MOVE_SURF",
		"strength":   "MOVE_STRENGTH",
		"rock_smash": "MOVE_ROCK_SMASH",
	}
	itemsByHM := map[string][]string{
		"cut":        {"ITEM_HM_CUT", "ITEM_HM01"},
		"fly":        {"ITEM_HM_FLY", "ITEM_HM02"},
		"surf":       {"ITEM_HM_SURF", "ITEM_HM03"},
		"strength":   {"ITEM_HM_STRENGTH", "ITEM_HM04"},
		"rock_smash": {"ITEM_HM_ROCK_SMASH", "ITEM_HM06"},
	}
	for _, itemID := range itemsByHM[hm] {
		if ok, _ := s.Service.HasItem(ctx, charID, itemID); ok {
			return true
		}
	}
	if mvID := moveByHM[hm]; mvID != "" {
		party, _ := s.Service.ListParty(ctx, charID)
		for _, p := range party {
			for _, mv := range p.Moves {
				if mv.MoveID == mvID {
					return true
				}
			}
		}
	}
	return false
}

func (s *Server) tryStartSpecialWild(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, kind string, rng *rand.Rand) {
	wm := s.Catalog.World.Maps[ch.MapID]
	locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
	ownedRoots, _ := s.Service.ListOwnedFamilyRoots(ctx, ch.ID)
	enforceDupes := room.Rules.DupesClause && !locked
	roll := randomizer.RollSpecialEncounter(s.Catalog, room.Seed, ch.ID, wm, kind, c.StepNonce+uint64(rng.Intn(999)), ownedRoots, room.Rules, enforceDupes)
	if roll == nil {
		return
	}
	s.startWildBattleWithRoll(ctx, c, room, ch, wm, roll, locked, kind, rng)
}

func (s *Server) peerViewsInMap(roomID, mapID, excludeUserID string) []*pb.CharacterView {
	peers := s.Hub.PlayersInMap(roomID, mapID, excludeUserID)
	out := make([]*pb.CharacterView, 0, len(peers))
	for _, pr := range peers {
		out = append(out, clientToCharacterView(&pr))
	}
	return out
}

func (s *Server) collectedFlagSet(ctx context.Context, charID string) map[string]bool {
	raw, _ := s.Service.ListFlags(ctx, charID)
	out := make(map[string]bool, len(raw))
	for k, v := range raw {
		if v > 0 {
			out[k] = true
		}
	}
	return out
}

func (s *Server) hiddenItemFlags(ctx context.Context, charID string) []string {
	raw, _ := s.Service.ListFlags(ctx, charID)
	out := make([]string, 0, len(raw))
	for k, v := range raw {
		if v > 0 && !strings.HasPrefix(k, "trainer:") {
			out = append(out, k)
		}
	}
	return out
}

func (s *Server) startWildBattle(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, wm gamedata.WorldMap, rng *rand.Rand) {
	locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
	ownedRoots, _ := s.Service.ListOwnedFamilyRoots(ctx, ch.ID)
	enforceDupes := room.Rules.DupesClause && !locked
	roll := randomizer.RollWildEncounter(s.Catalog, room.Seed, ch.ID, wm, c.StepNonce, ownedRoots, room.Rules, enforceDupes)
	if roll == nil {
		return
	}
	s.startWildBattleWithRoll(ctx, c, room, ch, wm, roll, locked, "land", rng)
}

func (s *Server) startWildBattleWithRoll(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, wm gamedata.WorldMap, roll *randomizer.WildRoll, locked bool, kind string, rng *rand.Rand) {
	party, err := s.Service.ListParty(ctx, ch.ID)
	if err != nil || len(party) == 0 {
		return
	}
	playerParty, leadIdx := s.buildPlayerBattleParty(party)
	if leadIdx < 0 {
		return
	}
	playerC := playerParty[leadIdx]

	wIVs := battle.RollIVs(rng)
	wNature := battle.RollNature(s.Catalog, rng)
	wGender := battle.RollGender(roll.Species.GenderRatio, rng)
	wNatDef := s.Catalog.NatureByName[wNature]
	wStats := battle.ComputeStatsFull(roll.Species.SpeciesID, roll.Species.BaseStats, wIVs, gamedata.BaseStats{}, wNatDef, roll.Level)
	wAbility := firstAbility(roll.Species.Abilities)
	if len(roll.Species.Abilities) > 1 {
		wAbility = roll.Species.Abilities[rng.Intn(min(2, len(roll.Species.Abilities)))]
	}
	wildC := &battle.Combatant{
		ID: uuid.NewString(), Species: roll.Species, Nickname: roll.Species.Name, Level: roll.Level,
		HP: wStats.MaxHP, MaxHP: wStats.MaxHP, Atk: wStats.Atk, Def: wStats.Def,
		SpAtk: wStats.SpAtk, SpDef: wStats.SpDef, Spd: wStats.Spd,
		IVs: wIVs, Nature: wNature, AbilityID: wAbility, Gender: wGender,
		Status: "none", IsShiny: roll.IsShiny, Moves: battle.BuildStartingMoves(s.Catalog, roll.Species, roll.Level),
	}
	_ = s.Service.MarkPokedexSeen(ctx, ch.ID, roll.Species.SpeciesID)

	shinyClause := room.Rules.ShinyClause && roll.IsShiny
	introFX := "wild"
	if kind == "fish" {
		introFX = "fishing"
	}
	b := &realtime.ActiveBattle{
		ID: uuid.NewString(), RoomID: room.ID, CharacterID: ch.ID, MapID: ch.MapID,
		RouteLocked: locked, ShinyClauseActive: shinyClause, Turn: 1,
		Field:       battle.NewBattleField(),
		PlayerParty: playerParty, ActiveIdx: leadIdx,
		Participants: map[string]bool{playerC.ID: true},
		PlayerMon:    playerC, WildMon: wildC,
		IntroFX: introFX, IntroX: ch.X, IntroY: ch.Y,
	}
	s.Hub.SetBattle(b)

	introMsg := "¡Un " + wildC.EffectiveName() + " salvaje apareció!"
	if kind == "fish" {
		introMsg = "¡Picó un " + wildC.EffectiveName() + " salvaje!"
	} else if kind == "rock_smash" {
		introMsg = "¡Un " + wildC.EffectiveName() + " salió de entre las rocas!"
	}
	introEvs := []battle.Event{{Kind: "intro", Text: introMsg}}
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(s.Catalog, b.Field, playerC, wildC, "player", "opponent")...)
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(s.Catalog, b.Field, wildC, playerC, "opponent", "player")...)
	s.pushBattleState(ctx, c, ch, b, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, introEvs)
}

func (s *Server) startTrainerBattle(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, trainerID string, trainerX, trainerY int, rng *rand.Rand) {
	tr, ok := s.Catalog.Trainers[trainerID]
	if !ok || len(tr.Party) == 0 {
		return
	}
	party, err := s.Service.ListParty(ctx, ch.ID)
	if err != nil || len(party) == 0 {
		return
	}
	playerParty, leadIdx := s.buildPlayerBattleParty(party)
	if leadIdx < 0 {
		return
	}
	playerC := playerParty[leadIdx]

	wm := s.Catalog.World.Maps[ch.MapID]
	rolledParty := randomizer.BuildTrainerParty(s.Catalog, room.Seed, wm, tr, room.Rules)
	oppMons := make([]*battle.Combatant, 0, len(rolledParty))
	for _, mem := range rolledParty {
		sp := mem.Species
		if sp == nil {
			continue
		}
		ivs := gamedata.BaseStats{HP: 12, Atk: 12, Def: 12, SpAtk: 12, SpDef: 12, Spd: 12}
		if mem.IVs != nil {
			ivs = *mem.IVs
		}
		evs := gamedata.BaseStats{}
		if mem.EVs != nil {
			evs = *mem.EVs
		}
		natName := mem.Nature
		if natName == "" {
			natName = "Seria"
		}
		natDef := s.Catalog.NatureByName[natName]
		st := battle.ComputeStatsFull(sp.SpeciesID, sp.BaseStats, ivs, evs, natDef, mem.Level)
		ab := mem.AbilityID
		if ab == "" {
			ab = firstAbility(sp.Abilities)
		}
		mvs := battle.BuildStartingMoves(s.Catalog, sp, mem.Level)
		if len(mem.Moves) > 0 {
			custom := make([]battle.MoveSlot, 0, len(mem.Moves))
			for idx, mid := range mem.Moves {
				if mvDef, exists := s.Catalog.Moves[mid]; exists {
					custom = append(custom, battle.MoveSlot{Slot: idx, MoveID: mid, PP: mvDef.PP, MaxPP: mvDef.PP})
				}
			}
			if len(custom) > 0 {
				mvs = custom
			}
		}
		oppMons = append(oppMons, &battle.Combatant{
			ID: uuid.NewString(), Species: sp, Nickname: sp.Name, Level: mem.Level,
			HP: st.MaxHP, MaxHP: st.MaxHP, Atk: st.Atk, Def: st.Def,
			SpAtk: st.SpAtk, SpDef: st.SpDef, Spd: st.Spd,
			IVs: ivs, EVs: evs, Nature: natName, AbilityID: ab,
			HeldItemID: mem.HeldItemID, IsShiny: mem.IsShiny,
			Status: "none", Moves: mvs,
		})
	}
	if len(oppMons) == 0 {
		return
	}
	_ = s.Service.MarkPokedexSeen(ctx, ch.ID, oppMons[0].Species.SpeciesID)

	b := &realtime.ActiveBattle{
		ID: uuid.NewString(), RoomID: room.ID, CharacterID: ch.ID, MapID: ch.MapID,
		IsTrainer: true, IsGymLeader: tr.IsGymLeader, TrainerID: trainerID,
		TrainerName: tr.ClassName + " " + tr.Name,
		RewardMoney: tr.RewardMoney, BadgeID: tr.BadgeID, BadgeName: tr.BadgeName,
		TrainerParty: oppMons, TrainerIdx: 0, TrainerItems: tr.Items,
		Field: battle.NewBattleField(), Turn: 1,
		PlayerParty: playerParty, ActiveIdx: leadIdx,
		Participants: map[string]bool{playerC.ID: true},
		PlayerMon:    playerC, WildMon: oppMons[0],
		IntroFX: "trainer", IntroX: trainerX, IntroY: trainerY,
	}
	s.Hub.SetBattle(b)

	introEvs := []battle.Event{{Kind: "intro", Text: "¡" + b.TrainerName + " te desafía! Sacó a " + oppMons[0].EffectiveName() + "."}}
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(s.Catalog, b.Field, playerC, oppMons[0], "player", "opponent")...)
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(s.Catalog, b.Field, oppMons[0], playerC, "opponent", "player")...)
	s.pushBattleState(ctx, c, ch, b, pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, introEvs)
}

func (s *Server) buildPlayerBattleParty(party []model.PokemonInstance) ([]*battle.Combatant, int) {
	out := make([]*battle.Combatant, 0, len(party))
	leadIdx := -1
	for i := range party {
		cm := s.modelToCombatant(&party[i])
		if cm == nil {
			continue
		}
		if leadIdx < 0 && cm.HP > 0 {
			leadIdx = len(out)
		}
		out = append(out, cm)
	}
	return out, leadIdx
}
