package server

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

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

	if it.Category == "tm" {
		s.useTMItem(ctx, c, ch, target, req.ItemId, it)
		return
	}
	if it.IsEvoStone {
		s.useEvolutionStone(ctx, c, room, ch, target, req.ItemId)
		return
	}

	newHP, newStatus, msgVerb, canApply := battle.ApplyMedicineEffect(it, target.HP, target.MaxHP, target.Status)
	if !canApply {
		sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Mochila", Text: msgVerb}}})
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
		Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Mochila", Text: "¡" + target.Nickname + " " + msgVerb + "!"}},
	})
}

func (s *Server) useTMItem(ctx context.Context, c *realtime.Client, ch *model.Character, target *model.PokemonInstance, itemID string, it gamedata.Item) {
	mvID, canLearn := s.Catalog.CanLearnTM(target.SpeciesID, itemID)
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
	isHM := strings.HasPrefix(itemID, "ITEM_HM")
	if len(target.Moves) < 4 {
		if !isHM {
			if ok, err := s.Service.ConsumeItem(ctx, ch.ID, itemID, 1); err != nil || !ok {
				sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No te queda esa MT."))
				return
			}
		}
		_, _ = s.Service.LearnMove(ctx, target.ID, mvID, mvDef.PP)
		s.pushInventoryUpdate(ctx, c, ch)
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "MT/MO", Text: fmt.Sprintf("¡%s aprendió %s!", target.Nickname, mvDef.Name)}},
		})
		return
	}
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
}

func (s *Server) useEvolutionStone(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, target *model.PokemonInstance, itemID string) {
	sp := s.Catalog.SpeciesByID[target.SpeciesID]
	if sp != nil {
		for _, ev := range sp.Evolutions {
			if ev.Method != "EVO_ITEM" || ev.Item != itemID {
				continue
			}
			evolved := s.Catalog.SpeciesByID[ev.TargetID]
			if evolved == nil {
				continue
			}
			ok, err := s.Service.ConsumeItem(ctx, ch.ID, itemID, 1)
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
				Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Evolución", Text: "¡" + oldName + " ha evolucionado en " + evolved.Name + "!"}},
			})
			return
		}
	}
	sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Esa piedra no tiene efecto sobre "+target.Nickname+"."))
}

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
		Payload: &pb.ServerEnvelope_ShopOpened{ShopOpened: &pb.ShopOpened{ShopName: shopTitle, Money: int32(ch.Money), Items: items}},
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
		Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Mochila", Text: "Objeto " + label + "."}},
	})
}

func (s *Server) handleLearnMoveChoice(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.LearnMoveChoice) {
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
			Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Movimiento", Text: "Se conservó el repertorio actual."}},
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
		Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Movimiento", Text: "¡Aprendió " + def.Name + "!"}},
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

func (s *Server) handleRenamePokemon(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.RenamePokemon) {
	nick := strings.TrimSpace(req.Nickname)
	if err := s.Service.RenamePokemon(ctx, ch.ID, req.PokemonId, nick); err != nil {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, err.Error()))
		return
	}
	s.pushInventoryUpdate(ctx, c, ch)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Apodo", Text: "¡Apodo actualizado a " + nick + "!"}},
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
