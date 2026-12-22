package server

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
	"github.com/F4nk1/pokemno/backend/source/world"
)

func (s *Server) handleMoveStep(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.MoveStep, rng *rand.Rand) {
	wm := s.Catalog.World.Maps[ch.MapID]
	locked, _ := s.Service.IsRouteLocked(ctx, ch.ID, ch.MapID)
	if s.Hub.GetBattle(ch.ID) != nil || s.Hub.GetPvpMatch(ch.ID) != nil {
		s.sendMoveAck(ctx, c, ch, wm, req.Seq, false, false, false, false, locked)
		return
	}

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
	oldMap := ch.MapID
	collectedFlags := s.collectedFlagSet(ctx, ch.ID)

	badgeCount := 0
	if warp := s.Catalog.WarpAt(ch.MapID, ch.X+dx, ch.Y+dy); warp != nil && s.Catalog.RequiredBadgesForMap(warp.DestMap) > 0 {
		badges, _ := s.Service.ListBadges(ctx, ch.ID)
		badgeCount = len(badges)
	}

	res := world.ResolveStep(s.Catalog, world.StepInput{
		MapID: ch.MapID, X: ch.X, Y: ch.Y, DX: dx, DY: dy, Facing: facing,
		Surfing: c.Surfing, Biking: c.Biking, BadgeCount: badgeCount, CollectedFlags: collectedFlags,
	})
	if res.RequiredBadges > 0 {
		sendProto(c, &pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_Dialog{
				Dialog: &pb.DialogMessage{
					Speaker: "Liga Pokémon",
					Text:    fmt.Sprintf("Necesitas las %d medallas de Hoenn para desafiar al Alto Mando (tienes %d).", res.RequiredBadges, badgeCount),
				},
			},
		})
		s.sendMoveAck(ctx, c, ch, wm, req.Seq, false, false, false, false, locked)
		return
	}

	ch.MapID, ch.X, ch.Y, ch.Facing = res.MapID, res.X, res.Y, res.Facing
	c.MapID, c.X, c.Y, c.Facing = res.MapID, res.X, res.Y, res.Facing
	c.Surfing, c.Biking = res.Surfing, res.Biking
	c.Running = req.Running && res.Accepted && !c.Surfing && !c.Biking
	wm = s.Catalog.World.Maps[ch.MapID]

	if res.Accepted {
		c.LastStepAt = now
		c.StepNonce++
		_ = s.Service.SaveCharacterPosition(ctx, ch)
		if res.MapChanged {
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

	s.sendMoveAck(ctx, c, ch, wm, req.Seq, res.Accepted, res.Warped, res.MapChanged, res.Jumped, locked)

	if res.Accepted {
		if b, err := proto.Marshal(&pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
		}); err == nil {
			s.Hub.BroadcastMap(room.ID, ch.MapID, b, c.UserID)
		}
	}

	if !res.Accepted || res.MapChanged || !ch.HasStarter {
		return
	}

	if spotted := world.FindSpottingTrainer(s.Catalog, ch.MapID, ch.X, ch.Y, collectedFlags); spotted != nil {
		s.startTrainerBattle(ctx, c, room, ch, spotted.TrainerID, spotted.X, spotted.Y, rng)
		return
	}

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
			dx, dy := ch.X-n.X, ch.Y-n.Y
			if dx < 0 {
				dx = -dx
			}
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
	c.Surfing, c.Biking = false, false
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
			Dialog: &pb.DialogMessage{Speaker: target.Name, Text: fmt.Sprintf("¡Hemos llegado a %s! ¡Disfruta tu aventura en tierra firme!", destName)},
		},
	})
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
	c.Surfing, c.Biking = false, false
	ch.MapID, ch.X, ch.Y, ch.Facing = destMD.MapID, destMD.FlySpot.X, destMD.FlySpot.Y, "down"
	s.applyMapTransfer(ctx, c, room, ch, oldMap, true, 0)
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
		Surfing:     c.Surfing, Biking: c.Biking, Running: c.Running,
		GroundFx: groundFX, DayPhase: world.DayPhase(time.Now()),
	}
	if mapChanged {
		ack.PlayersInMap = s.peerViewsInMap(c.RoomID, ch.MapID, c.UserID)
		ack.HiddenFlags = s.hiddenItemFlags(ctx, ch.ID)
		ack.VisitedMaps = s.visitedMapsList(ctx, ch.ID)
	}
	sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_MoveAck{MoveAck: ack}})
}
