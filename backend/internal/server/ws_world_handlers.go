package server

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	pb "github.com/F4nk1/pokemno/backend/internal/proto"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
	"github.com/F4nk1/pokemno/backend/internal/service"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

func (s *Server) handleMoveStep(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.MoveStep, rng *rand.Rand) {
	dx, dy, facing := directionDelta(req.Direction)
	res := s.World.ProcessMoveStep(ctx, c, ch, dx, dy, facing, req.Running, time.Now(), rng)
	if res.Dialog != nil {
		sendDialogNotice(c, res.Dialog)
	}
	if res.Accepted && res.MapChanged && res.OldMapID != "" && res.OldMapID != ch.MapID {
		s.broadcastPlayerLeft(room.ID, res.OldMapID, c.UserID)
	}
	wm := s.Catalog.World.Maps[ch.MapID]
	s.sendMoveAck(ctx, c, ch, wm, req.Seq, res.Accepted, res.Warped, res.MapChanged, res.Jumped, res.RouteLocked)
	if res.Accepted {
		s.broadcastPlayerMoved(room.ID, ch.MapID, c)
	}
	if res.InventoryUpdated {
		s.pushInventoryUpdate(ctx, c, ch)
	}
	if res.StoryEvent != nil {
		s.startStoryTrainerBattle(ctx, c, room, ch, res.StoryEvent, ch.X, ch.Y)
		return
	}
	if res.SpottedTrainer != nil {
		pose := gamedata.NpcPoseAt(res.SpottedTrainer, time.Now().UnixMilli())
		s.startTrainerBattle(ctx, c, room, ch, res.SpottedTrainer.TrainerID, pose.X, pose.Y)
		return
	}
	if res.WildKind != "" {
		s.startWildBattle(ctx, c, room, ch, res.WildKind, rng)
	}
}

func (s *Server) handleInteract(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, dir pb.Direction, rng *rand.Rand) {
	facing := ""
	if dir != pb.Direction_DIRECTION_UNSPECIFIED {
		_, _, facing = directionDelta(dir)
	}
	res := s.World.Interact(ctx, c, room, ch, facing, rng)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	if res.OpenPC {
		s.pushPcState(ctx, c, ch.ID)
		return
	}
	if len(res.StarterChoices) > 0 {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_StarterOptions{StarterOptions: &pb.StarterOptions{Choices: s.toStarterViews(res.StarterChoices)}},
		})
		return
	}
	if res.ShopNPC != nil {
		s.openShop(c, ch, res.ShopNPC)
		return
	}
	if res.Ferry != nil {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_FerryPrompt{
				FerryPrompt: &pb.FerryPrompt{
					NpcId: res.Ferry.NpcID, CaptainName: res.Ferry.CaptainName,
					DestMapId: res.Ferry.DestMapID, DestName: res.Ferry.DestName, Vessel: res.Ferry.Vessel,
				},
			},
		})
		return
	}
	if res.InventoryUpdated {
		s.pushInventoryUpdate(ctx, c, ch)
	}
	if res.Dialog != nil {
		sendDialogNotice(c, res.Dialog)
	}
	if res.SurfMoved {
		wm := s.Catalog.World.Maps[ch.MapID]
		s.sendMoveAck(ctx, c, ch, wm, 0, true, false, false, true, res.RouteLocked)
		s.broadcastPlayerMoved(room.ID, ch.MapID, c)
	}
	if res.StartTrainer != nil {
		pose := gamedata.NpcPoseAt(res.StartTrainer, time.Now().UnixMilli())
		s.startTrainerBattle(ctx, c, room, ch, res.StartTrainer.TrainerID, pose.X, pose.Y)
		return
	}
	if res.StartStaticEncounter != nil {
		s.startStaticBattle(ctx, c, room, ch, res.StartStaticEncounter, rng)
		return
	}
	if res.StartStoryEvent != nil {
		s.startStoryTrainerBattle(ctx, c, room, ch, res.StartStoryEvent, ch.X, ch.Y)
		return
	}
	if res.SpecialWildKind != "" {
		s.startWildBattle(ctx, c, room, ch, res.SpecialWildKind, rng)
	}
}

func (s *Server) handleFieldAction(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, action string, rng *rand.Rand) {
	res := s.World.ExecuteFieldAction(ctx, c, ch, action, rng)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	if res.SendMoveAck {
		if res.MapChanged && res.OldMapID != "" && res.OldMapID != ch.MapID {
			s.broadcastPlayerLeft(room.ID, res.OldMapID, c.UserID)
		}
		wm := s.Catalog.World.Maps[ch.MapID]
		s.sendMoveAck(ctx, c, ch, wm, 0, true, res.Warped, res.MapChanged, res.Jumped, res.RouteLocked)
		s.broadcastPlayerMoved(room.ID, ch.MapID, c)
	}
	if res.Dialog != nil {
		sendDialogNotice(c, res.Dialog)
	}
	if res.SpecialWildKind != "" {
		s.startWildBattle(ctx, c, room, ch, res.SpecialWildKind, rng)
	}
}

func (s *Server) handleConfirmFerry(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.ConfirmFerry) {
	res := s.World.ConfirmFerry(ctx, c, ch, req.NpcId)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	if res.Transferred {
		s.broadcastMapTransfer(ctx, c, room, ch, res.OldMapID)
	}
	if res.Dialog != nil {
		sendDialogNotice(c, res.Dialog)
	}
}

func (s *Server) handleFlyToMap(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.FlyToMap) {
	res := s.World.FlyToMap(ctx, c, ch, req.MapId)
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	if res.Transferred {
		s.broadcastMapTransfer(ctx, c, room, ch, res.OldMapID)
	}
}

func (s *Server) handleChooseStarter(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, slot int) {
	mon, svcErr := s.Social.ChooseStarter(ctx, room, ch, slot)
	if svcErr != nil {
		sendServiceError(c, svcErr)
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
	if svcErr := s.Social.UpdateAvatar(ctx, ch, fromProtoAvatar(req.Avatar)); svcErr != nil {
		sendServiceError(c, svcErr)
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

func (s *Server) handleUseOverworldItem(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.UseItem, rng *rand.Rand) {
	res := s.Social.UseOverworldItem(ctx, c, room, ch, req.ItemId, req.PokemonId)
	if res.DelegateFieldAction != "" {
		s.handleFieldAction(ctx, c, room, ch, res.DelegateFieldAction, rng)
		return
	}
	s.applyItemActionResult(ctx, c, ch, res)
}

func (s *Server) handleEquipItem(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.EquipItem) {
	s.applyItemActionResult(ctx, c, ch, s.Social.EquipItem(ctx, ch, req.PokemonId, req.ItemId))
}

func (s *Server) handleLearnMoveChoice(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.LearnMoveChoice) {
	s.applyItemActionResult(ctx, c, ch, s.Social.LearnMoveChoice(ctx, c, ch, req.PokemonId, req.MoveId, int(req.ReplaceSlot)))
}

func (s *Server) handleReorderParty(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.ReorderParty) {
	if svcErr := s.Social.ReorderParty(ctx, ch, int(req.FromSlot), int(req.ToSlot)); svcErr != nil {
		sendServiceError(c, svcErr)
		return
	}
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) handleBuyItem(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.BuyItem) {
	s.applyItemActionResult(ctx, c, ch, s.Social.BuyItem(ctx, ch, req.ItemId, int(req.Quantity)))
}

func (s *Server) handleSellItem(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.SellItem) {
	s.applyItemActionResult(ctx, c, ch, s.Social.SellItem(ctx, ch, req.ItemId, int(req.Quantity)))
}

func (s *Server) handleRenamePokemon(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.RenamePokemon) {
	s.applyItemActionResult(ctx, c, ch, s.Social.RenamePokemon(ctx, ch, req.PokemonId, req.Nickname))
}

func (s *Server) handleReleasePokemon(ctx context.Context, c *realtime.Client, ch *model.Character, req *pb.ReleasePokemon) {
	if svcErr := s.Social.ReleasePokemon(ctx, ch, req.PokemonId); svcErr != nil {
		sendServiceError(c, svcErr)
		return
	}
	s.pushPcState(ctx, c, ch.ID)
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) handleDepositPokemon(ctx context.Context, c *realtime.Client, ch *model.Character, pokemonID string) {
	if svcErr := s.Social.DepositPokemon(ctx, ch, pokemonID); svcErr != nil {
		sendServiceError(c, svcErr)
		return
	}
	s.pushPcState(ctx, c, ch.ID)
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) handleWithdrawPokemon(ctx context.Context, c *realtime.Client, ch *model.Character, pokemonID string) {
	if svcErr := s.Social.WithdrawPokemon(ctx, ch, pokemonID); svcErr != nil {
		sendServiceError(c, svcErr)
		return
	}
	s.pushPcState(ctx, c, ch.ID)
	s.pushInventoryUpdate(ctx, c, ch)
}

func (s *Server) pushPcState(ctx context.Context, c *realtime.Client, characterID string) {
	snap := s.Social.LoadPCState(ctx, characterID)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PcState{
			PcState: &pb.PcState{
				Party:     s.toPartyViews(snap.Party),
				Boxes:     s.toPartyViews(snap.Boxes),
				Graveyard: s.toPartyViews(snap.Graveyard),
			},
		},
	})
}

func (s *Server) pushPokedexState(ctx context.Context, c *realtime.Client, characterID string) {
	sum := s.Social.GetPokedexSummary(ctx, characterID)
	entries := make([]*pb.PokedexEntry, 0, len(sum.Rows))
	for _, r := range sum.Rows {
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
				TotalSeen: int32(sum.TotalSeen), TotalCaught: int32(sum.TotalCaught), TotalShiny: int32(sum.TotalShiny), Entries: entries,
			},
		},
	})
}

func (s *Server) pushTrainerProfile(ctx context.Context, c *realtime.Client, ch *model.Character) {
	prof := s.Social.GetTrainerProfile(ctx, ch)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_TrainerProfile{
			TrainerProfile: &pb.TrainerProfile{
				Username: c.Username, Money: int32(ch.Money), Badges: s.toBadgeViews(prof.Badges),
				SeenCount: int32(prof.SeenCount), CaughtCount: int32(prof.CaughtCount), ShinyCount: int32(prof.ShinyCount),
				Avatar: toProtoAvatar(ch.AvatarStyle),
			},
		},
	})
}

func (s *Server) handleSendChat(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, raw string) {
	text, ok := s.Social.SaveChat(ctx, room.ID, ch.ID, ch.MapID, raw)
	if !ok {
		return
	}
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

func (s *Server) applyItemActionResult(ctx context.Context, c *realtime.Client, ch *model.Character, res service.ItemActionResult) {
	if res.Err != nil {
		sendServiceError(c, res.Err)
		return
	}
	if res.InventoryUpdated {
		s.pushInventoryUpdate(ctx, c, ch)
	}
	if res.ShopNPC != nil {
		s.openShop(c, ch, res.ShopNPC)
	}
	if res.Feed != nil {
		s.broadcastFeed(ctx, res.Feed.RoomID, res.Feed.CharacterID, res.Feed.Kind, res.Feed.Message)
	}
	if res.Dialog != nil {
		sendDialogNotice(c, res.Dialog)
	}
	if res.MovePrompt != nil {
		s.sendMoveLearnPrompt(c, *res.MovePrompt)
	}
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

func (s *Server) broadcastMapTransfer(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, oldMap string) {
	if oldMap != "" && oldMap != ch.MapID {
		s.broadcastPlayerLeft(room.ID, oldMap, c.UserID)
	}
	wm := s.Catalog.World.Maps[ch.MapID]
	locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
	s.sendMoveAck(ctx, c, ch, wm, 0, true, true, true, false, locked)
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
		Surfing:     c.Surfing, Biking: c.Biking, Running: c.Running,
		GroundFx: groundFX, DayPhase: world.DayPhase(time.Now()),
	}
	if mapChanged {
		ack.PlayersInMap = s.peerViewsInMap(c.RoomID, ch.MapID, c.UserID)
		ack.HiddenFlags = s.World.HiddenItemFlagsForSession(ctx, ch.ID, ch.MapID, c.GymState())
		ack.VisitedMaps = s.World.VisitedMaps(ctx, ch.ID)
	} else if ch.MapID == world.MapMauvilleGym || ch.MapID == world.MapSootopolisGym1F {
		ack.HiddenFlags = s.World.HiddenItemFlagsForSession(ctx, ch.ID, ch.MapID, c.GymState())
	}
	sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_MoveAck{MoveAck: ack}})
}

func (s *Server) broadcastPlayerLeft(roomID, mapID, userID string) {
	if raw, err := proto.Marshal(&pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PlayerLeft{PlayerLeft: &pb.PlayerLeft{UserId: userID}},
	}); err == nil {
		s.Hub.BroadcastMap(roomID, mapID, raw, userID)
	}
}

func (s *Server) broadcastPlayerMoved(roomID, mapID string, c *realtime.Client) {
	if raw, err := proto.Marshal(&pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
	}); err == nil {
		s.Hub.BroadcastMap(roomID, mapID, raw, c.UserID)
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
