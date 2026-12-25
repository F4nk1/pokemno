package server

import (
	"context"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/model"
	pb "github.com/F4nk1/pokemno/backend/internal/proto"
	"github.com/F4nk1/pokemno/backend/internal/randomizer"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
	"github.com/F4nk1/pokemno/backend/internal/service"
)

func (s *Server) pushInventoryUpdate(ctx context.Context, c *realtime.Client, ch *model.Character) {
	items, _ := s.Service.ListItems(ctx, ch.ID)
	party, _ := s.Service.ListParty(ctx, ch.ID)
	hiddenFlags := s.World.HiddenItemFlagsForSession(ctx, ch.ID, ch.MapID, c.GymState())
	prevSpecies, prevShiny := c.LeadSpeciesID, c.LeadIsShiny
	syncClientLead(c, party)
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_InventoryUpdate{
			InventoryUpdate: &pb.InventoryUpdate{
				Bag:         s.toItemViews(items),
				Party:       s.toPartyViews(party),
				Money:       int32(ch.Money),
				HiddenFlags: hiddenFlags,
			},
		},
	})
	if c.LeadSpeciesID != prevSpecies || c.LeadIsShiny != prevShiny {
		if b, err := proto.Marshal(&pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
		}); err == nil {
			s.Hub.BroadcastMap(c.RoomID, c.MapID, b, c.UserID)
		}
	}
}

func syncClientLead(c *realtime.Client, party []model.PokemonInstance) {
	if len(party) == 0 {
		c.LeadSpeciesID = 0
		c.LeadIsShiny = false
		return
	}
	c.LeadSpeciesID = party[0].SpeciesID
	c.LeadIsShiny = party[0].IsShiny
}

func (s *Server) peerViewsInMap(roomID, mapID, excludeUserID string) []*pb.CharacterView {
	peers := s.Hub.PlayersInMap(roomID, mapID, excludeUserID)
	out := make([]*pb.CharacterView, 0, len(peers))
	for _, pr := range peers {
		out = append(out, &pb.CharacterView{
			Id:            pr.CharacterID,
			UserId:        pr.UserID,
			Username:      pr.Username,
			MapId:         pr.MapID,
			X:             int32(pr.X),
			Y:             int32(pr.Y),
			Facing:        toProtoDir(pr.Facing),
			HasStarter:    pr.HasStarter,
			Avatar:        toProtoAvatar(pr.Avatar),
			Running:       pr.Running,
			Surfing:       pr.Surfing,
			Biking:        pr.Biking,
			InBattle:      pr.InBattle,
			LeadSpeciesId: int32(pr.LeadSpeciesID),
			LeadIsShiny:   pr.LeadIsShiny,
		})
	}
	return out
}

func (s *Server) toBadgeViews(ids []string) []*pb.BadgeView {
	out := make([]*pb.BadgeView, 0, len(ids))
	for _, id := range ids {
		out = append(out, &pb.BadgeView{BadgeId: id, Name: s.Catalog.BadgeName(id)})
	}
	return out
}

func (s *Server) toItemViews(items []model.InventoryItem) []*pb.ItemView {
	out := make([]*pb.ItemView, 0, len(items))
	for _, it := range items {
		v := &pb.ItemView{
			ItemId: it.ItemID, Name: it.ItemID, Quantity: int32(it.Quantity),
			Pocket: "POCKET_ITEMS", Category: "other",
		}
		if def, ok := s.Catalog.Items[it.ItemID]; ok {
			if def.Name != "" {
				v.Name = def.Name
			}
			v.Pocket = def.Pocket
			v.Category = def.Category
			v.IsBall = def.IsBall
			v.UsableInBattle = def.UsableInBattle
			v.UsableOverworld = def.UsableOverworld
			v.Equippable = def.Equippable
			v.IsRevive = def.Revive
			v.IsEvoStone = def.IsEvoStone
			v.IsMegaStone = def.IsMegaStone
			v.Description = def.Description
			v.SellPrice = int32(def.Price / 2)
			v.BuyPrice = int32(def.Price)
			v.CatchMult = float32(def.BallMult)
			v.IsTm = def.Category == "tm"
			v.PpRestore = int32(def.PPRestore)
			v.PpAll = def.PPAll
			v.BattleStatBoost = def.BattleStatBoost
		}
		out = append(out, v)
	}
	return out
}

func (s *Server) toStarterViews(opts []randomizer.StarterOption) []*pb.StarterChoice {
	out := make([]*pb.StarterChoice, 0, len(opts))
	for _, opt := range opts {
		sp := s.Catalog.SpeciesByID[opt.SpeciesID]
		if sp == nil {
			continue
		}
		typesEs := make([]string, 0, len(sp.Types))
		for _, t := range sp.Types {
			typesEs = append(typesEs, s.Catalog.TypeName(t))
		}
		out = append(out, &pb.StarterChoice{
			Slot: uint32(opt.Slot), SpeciesId: int32(sp.SpeciesID),
			Name: sp.Name, Level: int32(opt.Level), Bst: int32(sp.BST), Types: typesEs,
		})
	}
	return out
}

func (s *Server) toPartyViews(party []model.PokemonInstance) []*pb.PokemonView {
	out := make([]*pb.PokemonView, 0, len(party))
	for i := range party {
		out = append(out, s.toPokemonViewFromModel(&party[i]))
	}
	return out
}

func (s *Server) toPokemonViewFromModel(m *model.PokemonInstance) *pb.PokemonView {
	growth := "GROWTH_MEDIUM_FAST"
	sp := s.Catalog.SpeciesByID[m.SpeciesID]
	if sp != nil && sp.GrowthRate != "" {
		growth = sp.GrowthRate
	}
	abDesc := ""
	if ab, ok := s.Catalog.Abilities[m.AbilityID]; ok {
		abDesc = ab.Description
	}
	caughtName := ""
	if m.CaughtMapID != nil && *m.CaughtMapID != "" {
		if wm, ok := s.Catalog.World.Maps[*m.CaughtMapID]; ok && wm.Name != "" {
			caughtName = wm.Name
		} else {
			caughtName = *m.CaughtMapID
		}
	}
	var st battle.ComputedStats
	if sp != nil {
		st = battle.ComputeModelStats(s.Catalog, sp, m)
	}
	friendship := m.Friendship
	if friendship <= 0 {
		friendship = 70
	}
	v := &pb.PokemonView{
		Id: m.ID, SpeciesId: int32(m.SpeciesID), Nickname: m.Nickname,
		Level: int32(m.Level), Hp: int32(m.HP), MaxHp: int32(m.MaxHP),
		Status: m.Status, IsShiny: m.IsShiny,
		Exp: int32(m.Exp), ExpToNext: int32(battle.ExpForNextLevelCurve(s.Catalog, growth, m.Level)),
		AbilityName: s.Catalog.AbilityName(m.AbilityID), AbilityDescription: abDesc,
		Nature: m.Nature, Gender: m.Gender,
		IvHp: int32(m.IVHP), IvAtk: int32(m.IVAtk), IvDef: int32(m.IVDef),
		IvSpAtk: int32(m.IVSpAtk), IvSpDef: int32(m.IVSpDef), IvSpd: int32(m.IVSpd),
		EvHp: int32(m.EVHP), EvAtk: int32(m.EVAtk), EvDef: int32(m.EVDef),
		EvSpAtk: int32(m.EVSpAtk), EvSpDef: int32(m.EVSpDef), EvSpd: int32(m.EVSpd),
		StatAtk: int32(st.Atk), StatDef: int32(st.Def), StatSpAtk: int32(st.SpAtk),
		StatSpDef: int32(st.SpDef), StatSpd: int32(st.Spd),
		Friendship: int32(friendship), CaughtMapName: caughtName,
	}
	if m.HeldItemID != nil && *m.HeldItemID != "" {
		v.HeldItemId = *m.HeldItemID
		if def, ok := s.Catalog.Items[*m.HeldItemID]; ok && def.Name != "" {
			v.HeldItemName = def.Name
		} else {
			v.HeldItemName = *m.HeldItemID
		}
	}
	if sp != nil {
		v.Name = sp.Name
		for _, t := range sp.Types {
			v.Types = append(v.Types, s.Catalog.TypeName(t))
		}
	}
	for _, mv := range m.Moves {
		def := s.Catalog.Moves[mv.MoveID]
		v.Moves = append(v.Moves, &pb.MoveView{
			Slot: int32(mv.Slot), MoveId: mv.MoveID, Name: def.Name,
			MoveType: s.Catalog.TypeName(def.Type), Category: def.Category,
			Power: int32(def.Power), Pp: int32(mv.PP), MaxPp: int32(mv.MaxPP),
			Description: def.Description, Accuracy: int32(def.Accuracy),
		})
	}
	return v
}

func (s *Server) sendMoveLearnPrompt(c *realtime.Client, offer service.MoveLearnOffer) {
	mv := s.Catalog.Moves[offer.MoveID]
	curViews := make([]*pb.MoveView, 0, len(offer.CurrentMoves))
	for _, cur := range offer.CurrentMoves {
		cd := s.Catalog.Moves[cur.MoveID]
		curViews = append(curViews, &pb.MoveView{
			Slot: int32(cur.Slot), MoveId: cur.MoveID, Name: cd.Name,
			MoveType: s.Catalog.TypeName(cd.Type), Category: cd.Category,
			Power: int32(cd.Power), Pp: int32(cur.PP), MaxPp: int32(cur.MaxPP),
			Description: cd.Description, Accuracy: int32(cd.Accuracy),
		})
	}
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_MoveLearnPrompt{
			MoveLearnPrompt: &pb.MoveLearnPrompt{
				PokemonId: offer.PokemonID, PokemonName: offer.PokemonName,
				MoveId: offer.MoveID, MoveName: mv.Name, MoveType: s.Catalog.TypeName(mv.Type),
				Power: int32(mv.Power), CurrentMoves: curViews,
			},
		},
	})
}

func (s *Server) toBattleState(b *realtime.ActiveBattle, outcome pb.BattleOutcome, events []battle.Event) *pb.BattleState {
	kind, musicID := pb.BattleKind_BATTLE_KIND_WILD, "MUS_VS_WILD"
	if b.IsPvP {
		kind, musicID = pb.BattleKind_BATTLE_KIND_PVP, "MUS_VS_TRAINER"
	} else if b.IsTrainer {
		kind = pb.BattleKind_BATTLE_KIND_TRAINER
		if b.IsGymLeader {
			musicID = "MUS_VS_GYM_LEADER"
		} else {
			musicID = "MUS_VS_TRAINER"
		}
	}
	remaining := 0
	if b.IsTrainer {
		remaining = len(b.TrainerParty) - b.TrainerIdx
	}
	pView := s.toCombatantView(b.PlayerMon)
	if b.PlayerMegaUsed {
		pView.CanMegaEvolve = false
	}
	st := &pb.BattleState{
		BattleId: b.ID, Kind: kind, Outcome: outcome, MapId: b.MapID,
		CanCatch: !b.IsTrainer && (!b.RouteLocked || b.ShinyClauseActive),
		RouteLocked: b.RouteLocked, ShinyClauseActive: b.ShinyClauseActive, Turn: int32(b.Turn),
		PlayerMon: pView, OpponentMon: s.toCombatantView(b.WildMon),
		Events: toProtoBattleEvents(events), TrainerName: b.TrainerName, OpponentRemaining: int32(remaining),
		NeedsSwitch: b.AwaitingForcedSwitch, MegaAlreadyUsed: b.PlayerMegaUsed, MusicId: musicID,
		IntroFx: b.IntroFX, IntroX: int32(b.IntroX), IntroY: int32(b.IntroY),
	}
	b.IntroFX = ""
	if b.Field != nil {
		st.Weather, st.Terrain = b.Field.Weather, b.Field.Terrain
		st.PlayerHazards = battle.HazardLabels(b.Field.PlayerSide)
		st.OpponentHazards = battle.HazardLabels(b.Field.OpponentSide)
	}
	return st
}

func (s *Server) toCombatantView(c *battle.Combatant) *pb.PokemonView {
	typesEs := make([]string, 0, len(c.EffectiveTypes()))
	for _, t := range c.EffectiveTypes() {
		typesEs = append(typesEs, s.Catalog.TypeName(t))
	}
	formID := ""
	if c.ActiveMega != nil {
		formID = c.ActiveMega.FormConst
	}
	heldName := ""
	if c.HeldItemID != "" {
		if def, ok := s.Catalog.Items[c.HeldItemID]; ok && def.Name != "" {
			heldName = def.Name
		} else {
			heldName = c.HeldItemID
		}
	}
	growth := "GROWTH_MEDIUM_FAST"
	if c.Species != nil && c.Species.GrowthRate != "" {
		growth = c.Species.GrowthRate
	}
	cFriendship := c.Friendship
	if cFriendship <= 0 {
		cFriendship = 70
	}
	v := &pb.PokemonView{
		Id: c.ID, SpeciesId: int32(c.Species.SpeciesID), FormId: formID,
		Name: c.EffectiveName(), Nickname: c.Nickname,
		Level: int32(c.Level), Hp: int32(c.HP), MaxHp: int32(c.MaxHP), Status: c.Status,
		IsShiny: c.IsShiny, Types: typesEs, HeldItemId: c.HeldItemID, HeldItemName: heldName,
		CanMegaEvolve: c.CanMegaEvolve() != nil, IsMega: c.ActiveMega != nil,
		Exp: int32(c.Exp), ExpToNext: int32(battle.ExpForNextLevelCurve(s.Catalog, growth, c.Level)),
		AbilityName: s.Catalog.AbilityName(c.EffectiveAbility()), Nature: c.Nature, Gender: c.Gender,
		Friendship: int32(cFriendship),
		StatAtk: int32(c.Atk), StatDef: int32(c.Def), StatSpAtk: int32(c.SpAtk),
		StatSpDef: int32(c.SpDef), StatSpd: int32(c.Spd),
		StageAtk: int32(c.Stages.Atk), StageDef: int32(c.Stages.Def),
		StageSpAtk: int32(c.Stages.SpAtk), StageSpDef: int32(c.Stages.SpDef),
		StageSpd: int32(c.Stages.Spd), StageAcc: int32(c.Stages.Acc), StageEva: int32(c.Stages.Eva),
	}
	for _, mv := range c.Moves {
		def := s.Catalog.Moves[mv.MoveID]
		v.Moves = append(v.Moves, &pb.MoveView{
			Slot: int32(mv.Slot), MoveId: mv.MoveID, Name: def.Name,
			MoveType: s.Catalog.TypeName(def.Type), Category: def.Category,
			Power: int32(def.Power), Pp: int32(mv.PP), MaxPp: int32(mv.MaxPP),
			Description: def.Description, Accuracy: int32(def.Accuracy),
		})
	}
	return v
}

func toProtoBattleEvents(events []battle.Event) []*pb.BattleEvent {
	out := make([]*pb.BattleEvent, 0, len(events))
	for _, e := range events {
		out = append(out, &pb.BattleEvent{
			Kind: e.Kind, Text: e.Text, HpAfter: int32(e.HPAfter), Side: e.Side,
			Caught: e.Caught, Shakes: int32(e.Shakes),
			MoveType: e.MoveType, MoveCategory: e.MoveCategory,
			Effectiveness: int32(e.Effectiveness), MaxHp: int32(e.MaxHP),
			ItemId: e.ItemID,
		})
	}
	return out
}

func toProtoOutcome(outcome string) pb.BattleOutcome {
	switch outcome {
	case service.OutcomeWon:
		return pb.BattleOutcome_BATTLE_OUTCOME_WON
	case service.OutcomeLost:
		return pb.BattleOutcome_BATTLE_OUTCOME_LOST
	case service.OutcomeFled:
		return pb.BattleOutcome_BATTLE_OUTCOME_FLED
	case service.OutcomeCaught:
		return pb.BattleOutcome_BATTLE_OUTCOME_CAUGHT
	default:
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING
	}
}

func sendDialogNotice(c *realtime.Client, d *service.DialogNotice) {
	if d == nil {
		return
	}
	sendProto(c, &pb.ServerEnvelope{
		Payload: &pb.ServerEnvelope_Dialog{
			Dialog: &pb.DialogMessage{
				Speaker: d.Speaker, Text: d.Text,
				FxKind: d.FxKind, FxX: int32(d.FxX), FxY: int32(d.FxY), NpcId: d.NpcID,
			},
		},
	})
}

func sendServiceError(c *realtime.Client, err *service.ServiceError) {
	if err == nil {
		return
	}
	sendProto(c, protoError(err.Code, err.Message))
}

func toProtoAvatar(st model.AvatarStyle) *pb.AvatarStyle {
	return &pb.AvatarStyle{
		Base: st.Base, Skin: int32(st.Skin), Hair: int32(st.Hair),
		Outfit: int32(st.Outfit), Accent: int32(st.Accent), Pants: int32(st.Pants),
	}
}

func fromProtoAvatar(st *pb.AvatarStyle) model.AvatarStyle {
	if st == nil {
		return model.DefaultAvatarStyle()
	}
	return model.AvatarStyle{
		Base: st.Base, Skin: int(st.Skin), Hair: int(st.Hair),
		Outfit: int(st.Outfit), Accent: int(st.Accent), Pants: int(st.Pants),
	}
}

func toCharacterView(ch *model.Character, username string, leadSpeciesID int, leadIsShiny bool) *pb.CharacterView {
	return &pb.CharacterView{
		Id: ch.ID, UserId: ch.UserID, Username: username, MapId: ch.MapID,
		X: int32(ch.X), Y: int32(ch.Y), Facing: toProtoDir(ch.Facing),
		Money: int32(ch.Money), HasStarter: ch.HasStarter,
		Avatar: toProtoAvatar(ch.AvatarStyle), LeadSpeciesId: int32(leadSpeciesID), LeadIsShiny: leadIsShiny,
	}
}

func clientToCharacterView(c *realtime.Client) *pb.CharacterView {
	return &pb.CharacterView{
		Id: c.CharacterID, UserId: c.UserID, Username: c.Username, MapId: c.MapID,
		X: int32(c.X), Y: int32(c.Y), Facing: toProtoDir(c.Facing),
		HasStarter: c.HasStarter, Avatar: toProtoAvatar(c.Avatar),
		LeadSpeciesId: int32(c.LeadSpeciesID), LeadIsShiny: c.LeadIsShiny,
		Surfing: c.Surfing, Biking: c.Biking, Running: c.Running, InBattle: c.InBattle,
	}
}

func directionDelta(d pb.Direction) (dx, dy int, facing string) {
	switch d {
	case pb.Direction_DIRECTION_UP:
		return 0, -1, "up"
	case pb.Direction_DIRECTION_LEFT:
		return -1, 0, "left"
	case pb.Direction_DIRECTION_RIGHT:
		return 1, 0, "right"
	default:
		return 0, 1, "down"
	}
}

func toProtoDir(f string) pb.Direction {
	switch f {
	case "up":
		return pb.Direction_DIRECTION_UP
	case "left":
		return pb.Direction_DIRECTION_LEFT
	case "right":
		return pb.Direction_DIRECTION_RIGHT
	default:
		return pb.Direction_DIRECTION_DOWN
	}
}

func firstAbility(list []string) string {
	return battle.FirstAbility(list)
}

func protoError(code int, msg string) *pb.ServerEnvelope {
	return &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_Error{Error: &pb.ErrorMessage{Code: int32(code), Message: msg}}}
}

func sendProto(c *realtime.Client, env *pb.ServerEnvelope) {
	raw, err := proto.Marshal(env)
	if err != nil {
		return
	}
	select {
	case c.Send <- raw:
	default:
	}
}
