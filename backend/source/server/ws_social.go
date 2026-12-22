package server

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

func (s *Server) toBadgeViews(ids []string) []*pb.BadgeView {
	out := make([]*pb.BadgeView, 0, len(ids))
	for _, id := range ids {
		out = append(out, &pb.BadgeView{BadgeId: id, Name: s.Catalog.BadgeName(id)})
	}
	return out
}

// openShop builds the shop catalog dynamically from the specific Mart NPC's vendor pokemart list + items_es.json prices!
func (s *Server) openShop(c *realtime.Client, ch *model.Character, shopNPC *gamedata.MapNPC) {
	stock := shopNPC.ShopItems
	if len(stock) == 0 {
		stock = []string{"ITEM_POKE_BALL", "ITEM_POTION", "ITEM_ANTIDOTE"}
	}
	items := make([]*pb.ShopItem, 0, len(stock))
	for _, itemID := range stock {
		def, ok := s.Catalog.Items[itemID]
		if !ok || def.Price <= 0 {
			continue
		}
		items = append(items, &pb.ShopItem{ItemId: itemID, Name: def.Name, Price: int32(def.Price)})
	}
	shopTitle := s.Catalog.World.Maps[ch.MapID].Name
	if shopTitle == "" {
		shopTitle = "Tienda Pokémon"
	}
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_ShopOpened{
			ShopOpened: &pb.ShopOpened{ShopName: shopTitle, Money: int32(ch.Money), Items: items},
		},
	})
}

func (s *Server) handleEquipItem(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.EquipItem) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes cambiar objetos equipados en combate."))
		return
	}
	if req.ItemId != "" {
		def, ok := s.Catalog.Items[req.ItemId]
		if !ok || !def.Equippable {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Ese objeto no se puede equipar."))
			return
		}
	}
	// Atomic bag <-> held_item swap prevents cloning items!
	if err := s.Service.EquipHeldItem(ctx, ch.ID, req.PokemonId, req.ItemId); err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.pushInventoryUpdate(ctx, c, ch)
	label := "devuelto a la mochila"
	if req.ItemId != "" {
		name := req.ItemId
		if def, ok := s.Catalog.Items[req.ItemId]; ok && def.Name != "" {
			name = def.Name
		}
		label = "equipado: " + name
	}
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{Speaker: "Mochila", Text: "Objeto " + label + "."},
		},
	})
}

func (s *Server) handleLearnMoveChoice(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.LearnMoveChoice) {
	// Strictly authorize against server-issued PendingMoves queue!
	matchIdx := -1
	for i, pm := range c.PendingMoves {
		if pm.PokemonID == req.PokemonId && pm.MoveID == req.MoveId {
			matchIdx = i
			break
		}
	}
	if matchIdx < 0 {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No hay ninguna solicitud pendiente para aprender ese movimiento."))
		return
	}
	c.PendingMoves = append(c.PendingMoves[:matchIdx], c.PendingMoves[matchIdx+1:]...)

	if req.ReplaceSlot < 0 || req.ReplaceSlot > 3 {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: "Movimiento", Text: "Se conservó el repertorio actual."},
			},
		})
		return
	}
	def, ok := s.Catalog.Moves[req.MoveId]
	if !ok {
		return
	}
	if err := s.Service.ReplaceMove(ctx, ch.ID, req.PokemonId, int(req.ReplaceSlot), req.MoveId, def.PP); err != nil {
		sendProto(c, protoError(common.DATABASE_ERROR, "No se pudo aprender el movimiento."))
		return
	}
	// Also sync live combatant moves if player is still in a trainer battle!
	if b := s.Hub.GetBattle(ch.ID); b != nil {
		for _, cm := range b.PlayerParty {
			if cm != nil && cm.ID == req.PokemonId && int(req.ReplaceSlot) < len(cm.Moves) {
				cm.Moves[req.ReplaceSlot].MoveID = req.MoveId
				cm.Moves[req.ReplaceSlot].PP = def.PP
				cm.Moves[req.ReplaceSlot].MaxPP = def.PP
			}
		}
	}
	s.pushInventoryUpdate(ctx, c, ch)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{Speaker: "Movimiento", Text: "¡Aprendió " + def.Name + "!"},
		},
	})
}

func (s *Server) handleReorderParty(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.ReorderParty) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes reordenar el equipo durante un combate."))
		return
	}
	if err := s.Service.SwapPartySlots(ctx, ch.ID, int(req.FromSlot), int(req.ToSlot)); err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No se pudo cambiar el orden del equipo."))
		return
	}
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) handleBuyItem(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.BuyItem) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes comprar durante un combate."))
		return
	}
	shopNPC := s.Catalog.NearbyShopNPC(ch.MapID, ch.X, ch.Y)
	if shopNPC == nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "Debes estar junto al mostrador de una Tienda Pokémon."))
		return
	}
	inStock := false
	for _, iid := range shopNPC.ShopItems {
		if iid == req.ItemId {
			inStock = true
			break
		}
	}
	def, exists := s.Catalog.Items[req.ItemId]
	qty := int(req.Quantity)
	if !inStock || !exists || def.Price <= 0 || qty <= 0 || qty > 50 {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Objeto o cantidad inválida en esta tienda."))
		return
	}
	ok, err := s.Service.BuyShopItem(ctx, ch, req.ItemId, qty, def.Price)
	if err != nil {
		sendProto(c, protoError(common.DATABASE_ERROR, "No se pudo completar la compra"))
		return
	}
	if !ok {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No tienes suficiente dinero"))
		return
	}
	s.pushInventoryUpdate(ctx, c, ch)
	s.openShop(c, ch, shopNPC)
}

func (s *Server) handleSellItem(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.SellItem) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes vender durante un combate."))
		return
	}
	shopNPC := s.Catalog.NearbyShopNPC(ch.MapID, ch.X, ch.Y)
	if shopNPC == nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "Debes estar junto al mostrador de una Tienda Pokémon."))
		return
	}
	def, exists := s.Catalog.Items[req.ItemId]
	qty := int(req.Quantity)
	sellPrice := def.Price / 2
	if !exists || sellPrice <= 0 || def.Category == "key" || qty <= 0 || qty > 99 {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Ese objeto no se puede vender."))
		return
	}
	ok, err := s.Service.SellShopItem(ctx, ch, req.ItemId, qty, sellPrice)
	if err != nil {
		sendProto(c, protoError(common.DATABASE_ERROR, "No se pudo completar la venta."))
		return
	}
	if !ok {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No tienes suficientes unidades."))
		return
	}
	s.pushInventoryUpdate(ctx, c, ch)
	s.openShop(c, ch, shopNPC)
}

func (s *Server) handleFlyToMap(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.FlyToMap) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes usar Vuelo durante un combate."))
		return
	}
	if src, ok := s.Catalog.Maps[ch.MapID]; ok && src.IsInterior {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Sal al exterior para usar Vuelo."))
		return
	}
	if !s.hasFieldHM(ctx, ch.ID, "fly") {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Necesitas un Pokémon con Vuelo o la MO02."))
		return
	}
	destMD, ok := s.Catalog.Maps[req.MapId]
	if !ok || destMD.FlySpot == nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Destino de Vuelo no válido."))
		return
	}
	if req.MapId != "MAP_LITTLEROOT_TOWN" {
		visited, _ := s.Service.HasFlag(ctx, ch.ID, "visited:"+req.MapId)
		if !visited {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Aún no has visitado "+destMD.Name+"."))
			return
		}
	}
	oldMap := ch.MapID
	c.Surfing = false
	c.Biking = false
	ch.MapID = destMD.MapID
	ch.X = destMD.FlySpot.X
	ch.Y = destMD.FlySpot.Y
	ch.Facing = "down"
	s.applyMapTransfer(ctx, c, room, ch, oldMap, true, 0)
}

func (s *Server) handleRenamePokemon(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.RenamePokemon) {
	nick := strings.TrimSpace(req.Nickname)
	if err := s.Service.RenamePokemon(ctx, ch.ID, req.PokemonId, nick); err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.pushInventoryUpdate(ctx, c, ch)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{Speaker: "Apodo", Text: "¡Apodo actualizado a " + nick + "!"},
		},
	})
}

func (s *Server) handleReleasePokemon(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.ReleasePokemon) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		sendProto(c, protoError(common.CONFLICT_ERROR, "No puedes liberar Pokémon en combate."))
		return
	}
	if err := s.Service.ReleasePokemon(ctx, ch.ID, req.PokemonId); err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.pushPcState(ctx, c, ch.ID)
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) handleFieldAction(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.FieldAction, rng *rand.Rand) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		return
	}
	dx, dy, _ := directionDelta(toProtoDir(ch.Facing))
	fx, fy := ch.X+dx, ch.Y+dy
	switch req.Action {
	case "bike":
		if md, ok := s.Catalog.Maps[ch.MapID]; ok && md.IsInterior {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes usar la Bicicleta en interiores."))
			return
		}
		if c.Surfing {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes usar la Bicicleta sobre el agua."))
			return
		}
		hasMach, _ := s.Service.HasItem(ctx, ch.ID, "ITEM_MACH_BIKE")
		hasAcro, _ := s.Service.HasItem(ctx, ch.ID, "ITEM_ACRO_BIKE")
		if !hasMach && !hasAcro {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Necesitas una Bicicleta en tu mochila."))
			return
		}
		c.Biking = !c.Biking
		wm := s.Catalog.World.Maps[ch.MapID]
		locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
		s.sendMoveAck(ctx, c, ch, wm, 0, true, false, false, false, locked)
		if b, err := proto.Marshal(&pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
		}); err == nil {
			s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
		}
	case "fish":
		if !ch.HasStarter {
			return
		}
		if !s.Catalog.IsSurfWater(ch.MapID, fx, fy) && !c.Surfing {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: "Pesca", Text: "Acércate al borde del agua y mira hacia ella para pescar."},
				},
			})
			return
		}
		hasOld, _ := s.Service.HasItem(ctx, ch.ID, "ITEM_OLD_ROD")
		hasGood, _ := s.Service.HasItem(ctx, ch.ID, "ITEM_GOOD_ROD")
		hasSuper, _ := s.Service.HasItem(ctx, ch.ID, "ITEM_SUPER_ROD")
		if !hasOld && !hasGood && !hasSuper {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Necesitas una Caña de Pescar en tu mochila."))
			return
		}
		if rng.Intn(100) < 75 {
			s.tryStartSpecialWild(ctx, c, room, ch, "fish", rng)
		} else {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{
					Dialog: &pb.DialogMessage{Speaker: "Pesca", Text: "Ni un solo mordisco... ¡Inténtalo de nuevo!", FxKind: "fish_fail", FxX: int32(fx), FxY: int32(fy)},
				},
			})
		}
	case "surf":
		if c.Surfing || !s.Catalog.IsSurfWater(ch.MapID, fx, fy) {
			return
		}
		if !s.hasFieldHM(ctx, ch.ID, "surf") {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Necesitas Surf o la MO03."))
			return
		}
		c.Surfing = true
		c.Biking = false
		ch.X, ch.Y = fx, fy
		c.X, c.Y = fx, fy
		_ = s.Service.SaveCharacterPosition(ctx, ch)
		wm := s.Catalog.World.Maps[ch.MapID]
		locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
		s.sendMoveAck(ctx, c, ch, wm, 0, true, false, false, true, locked)
	case "unstuck":
		destMap := ch.RespawnMapID
		destX, destY := ch.RespawnX, ch.RespawnY
		if _, ok := s.Catalog.World.Maps[destMap]; !ok || destMap == "" {
			destMap = "MAP_LITTLEROOT_TOWN"
			destX, destY = 10, 9
		}
		oldMap := ch.MapID
		c.Surfing = false
		c.Biking = false
		ch.MapID = destMap
		ch.X, ch.Y = destX, destY
		ch.Facing = "down"
		s.applyMapTransfer(ctx, c, room, ch, oldMap, true, 0)
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: "Asistencia", Text: "Te hemos llevado de vuelta a tu punto seguro más reciente."},
			},
		})
	}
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
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: "Desafío enviado a " + target.Username + "."},
		},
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
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: "Duelo PvP", Text: c.Username + " rechazó el desafío."},
			},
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
