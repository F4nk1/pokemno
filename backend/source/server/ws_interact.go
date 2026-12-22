package server

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/randomizer"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

func (s *Server) handleInteract(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, dir pb.Direction, rng *rand.Rand) {
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		return
	}
	if dir != pb.Direction_DIRECTION_UNSPECIFIED {
		_, _, ch.Facing = directionDelta(dir)
	}
	dx, dy, _ := directionDelta(toProtoDir(ch.Facing))
	fx, fy := ch.X+dx, ch.Y+dy

	behAhead := s.Catalog.BehaviorAt(ch.MapID, fx, fy)
	if behAhead == gamedata.MBPC || behAhead == gamedata.MBPlayerRoomPCOn {
		s.pushPcState(ctx, c, ch.ID)
		return
	}

	if sign := s.Catalog.SignAt(ch.MapID, fx, fy); sign != nil {
		sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Cartel", Text: sign.Text}}})
		return
	}

	collectedFlags := s.collectedFlagSet(ctx, ch.ID)
	if hid := s.Catalog.HiddenItemAt(ch.MapID, fx, fy, collectedFlags); hid != nil {
		s.collectHiddenItem(ctx, c, room, ch, hid, fx, fy)
		return
	}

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
		s.interactWithNPC(ctx, c, room, ch, npc, flags, rng)
		return
	}

	if !c.Surfing && s.Catalog.IsSurfWater(ch.MapID, fx, fy) {
		s.tryStartSurf(ctx, c, room, ch, fx, fy, true)
	}
}

func (s *Server) collectHiddenItem(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, hid *gamedata.MapHiddenItem, fx, fy int) {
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
}

func (s *Server) interactWithNPC(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, npc *gamedata.MapNPC, flags map[string]int, rng *rand.Rand) {
	switch npc.Action {
	case "starter":
		if !ch.HasStarter {
			if opts, err := s.Service.GetOrCreateStarters(ctx, room, ch.ID); err == nil {
				sendProto(c, &pb.ServerEnvelope{
					Payload: &pb.ServerEnvelope_StarterOptions{StarterOptions: &pb.StarterOptions{Choices: s.toStarterViews(opts)}},
				})
				return
			}
		}
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: "¡Cuida bien de tu compañero! Explora Hoenn y desafía los gimnasios.", NpcId: npc.ID},
			},
		})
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
	case "shop":
		s.openShop(c, ch, npc)
	case "obstacle":
		s.interactWithObstacle(ctx, c, room, ch, npc, rng)
	case "item_ball":
		actualItem := randomizer.RollGroundItem(s.Catalog, room.Seed, ch.MapID, npc.FlagKey, npc.ItemID, room.Rules)
		qty := max(1, npc.Quantity)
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
					FerryPrompt: &pb.FerryPrompt{NpcId: npc.ID, CaptainName: npc.Name, DestMapId: destID, DestName: destName, Vessel: vessel},
				},
			})
		}
	case "trainer":
		if !ch.HasStarter {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: "Primero elige tu Pokémon inicial con el Prof. Abedul."}},
			})
			return
		}
		if flags["trainer:"+npc.TrainerID] > 0 {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: "¡Ya me derrotaste! Sigue entrenando tu equipo.", NpcId: npc.ID}},
			})
			return
		}
		s.startTrainerBattle(ctx, c, room, ch, npc.TrainerID, npc.X, npc.Y, rng)
	default:
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: npc.Dialog, NpcId: npc.ID}},
		})
	}
}

func (s *Server) interactWithObstacle(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, npc *gamedata.MapNPC, rng *rand.Rand) {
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
		return
	}
	reqTxt := map[string]string{
		"cut":        "Este árbol puede cortarse con la MO01 (Corte).",
		"rock_smash": "Esta roca puede romperse con la MO06 (Golpe Roca).",
		"strength":   "Esta roca pesada puede moverse con la MO04 (Fuerza).",
	}[npc.HMRequired]
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: npc.Name, Text: reqTxt, NpcId: npc.ID}},
	})
}

func (s *Server) tryStartSurf(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, fx, fy int, dialogOnFail bool) {
	if !s.hasFieldHM(ctx, ch.ID, "surf") {
		if dialogOnFail {
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Agua", Text: "El agua es profunda. Necesitas la MO03 (Surf) para navegar."}},
			})
		} else {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Necesitas Surf o la MO03."))
		}
		return
	}
	c.Surfing, c.Biking = true, false
	ch.X, ch.Y, c.X, c.Y = fx, fy, fx, fy
	_ = s.Service.SaveCharacterPosition(ctx, ch)
	wm := s.Catalog.World.Maps[ch.MapID]
	locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
	s.sendMoveAck(ctx, c, ch, wm, 0, true, false, false, true, locked)
	if b, err := proto.Marshal(&pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
	}); err == nil {
		s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
	}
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
				Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Pesca", Text: "Acércate al borde del agua y mira hacia ella para pescar."}},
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
		if !c.Surfing && s.Catalog.IsSurfWater(ch.MapID, fx, fy) {
			s.tryStartSurf(ctx, c, room, ch, fx, fy, false)
		}
	case "unstuck":
		destMap, destX, destY := ch.RespawnMapID, ch.RespawnX, ch.RespawnY
		if _, ok := s.Catalog.World.Maps[destMap]; !ok || destMap == "" {
			destMap, destX, destY = "MAP_LITTLEROOT_TOWN", 10, 9
		}
		oldMap := ch.MapID
		c.Surfing, c.Biking = false, false
		ch.MapID, ch.X, ch.Y, ch.Facing = destMap, destX, destY, "down"
		s.applyMapTransfer(ctx, c, room, ch, oldMap, true, 0)
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{Dialog: &pb.DialogMessage{Speaker: "Asistencia", Text: "Te hemos llevado de vuelta a tu punto seguro más reciente."}},
		})
	}
}
