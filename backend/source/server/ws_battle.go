package server

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/google/uuid"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/randomizer"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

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
	playerParty, leadIdx := battle.BuildPlayerParty(s.Catalog, party)
	if leadIdx < 0 {
		return
	}
	playerC := playerParty[leadIdx]
	wildC := battle.NewWildCombatant(s.Catalog, roll.Species, roll.Level, roll.IsShiny, rng)
	_ = s.Service.MarkPokedexSeen(ctx, ch.ID, roll.Species.SpeciesID)

	introFX := "wild"
	if kind == "fish" {
		introFX = "fishing"
	}
	b := &realtime.ActiveBattle{
		ID: uuid.NewString(), RoomID: room.ID, CharacterID: ch.ID, MapID: ch.MapID,
		RouteLocked: locked, ShinyClauseActive: room.Rules.ShinyClause && roll.IsShiny, Turn: 1,
		Field: battle.NewBattleField(), PlayerParty: playerParty, ActiveIdx: leadIdx,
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
	playerParty, leadIdx := battle.BuildPlayerParty(s.Catalog, party)
	if leadIdx < 0 {
		return
	}
	playerC := playerParty[leadIdx]

	wm := s.Catalog.World.Maps[ch.MapID]
	rolledParty := randomizer.BuildTrainerParty(s.Catalog, room.Seed, wm, tr, room.Rules)
	oppMons := make([]*battle.Combatant, 0, len(rolledParty))
	for _, mem := range rolledParty {
		cm := battle.NewTrainerCombatant(s.Catalog, battle.TrainerMonSpec{
			Species: mem.Species, Level: mem.Level, IVs: mem.IVs, EVs: mem.EVs,
			Nature: mem.Nature, AbilityID: mem.AbilityID, HeldItemID: mem.HeldItemID,
			IsShiny: mem.IsShiny, Moves: mem.Moves,
		})
		if cm != nil {
			oppMons = append(oppMons, cm)
		}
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

func (s *Server) handleBattleAction(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.BattleAction, rng *rand.Rand) {
	b := s.Hub.GetBattle(ch.ID)
	if b == nil || b.ID != req.BattleId {
		sendProto(c, protoError(common.NOT_FOUND_ERROR, "Combate no encontrado"))
		return
	}

	if b.AwaitingForcedSwitch {
		switch req.Action.(type) {
		case *pb.BattleAction_SwitchPokemon:
		case *pb.BattleAction_Run:
			if b.IsTrainer {
				sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Elige otro Pokémon de tu equipo para continuar el combate."))
				return
			}
		default:
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Tu Pokémon se debilitó. Debes elegir un relevo de tu equipo."))
			return
		}
	}

	b.PlayerMon.ClearTurnVolatiles()
	b.WildMon.ClearTurnVolatiles()

	var events []battle.Event
	outcome := pb.BattleOutcome_BATTLE_OUTCOME_ONGOING
	handled := true

	switch act := req.Action.(type) {
	case *pb.BattleAction_Run:
		outcome, events, handled = s.battleActionRun(ctx, c, room, ch, b)
	case *pb.BattleAction_SwitchPokemon:
		outcome, events, handled = s.battleActionSwitch(ctx, c, room, ch, b, act.SwitchPokemon.PokemonId, rng)
	case *pb.BattleAction_UseItem:
		outcome, events, handled = s.battleActionUseItem(ctx, c, room, ch, b, act.UseItem.ItemId, rng)
	case *pb.BattleAction_ThrowBall:
		outcome, events, handled = s.battleActionThrowBall(ctx, c, room, ch, b, act.ThrowBall.ItemId, rng)
	case *pb.BattleAction_Move:
		outcome, events, handled = s.battleActionMove(ctx, c, room, ch, b, act.Move, rng)
	}
	if !handled {
		return
	}

	respawned := false
	oldMap := ch.MapID
	if outcome != pb.BattleOutcome_BATTLE_OUTCOME_ONGOING {
		if outcome == pb.BattleOutcome_BATTLE_OUTCOME_LOST && !b.IsPvP {
			if !room.Rules.Permadeath {
				_ = s.Service.HealParty(ctx, ch.ID)
			}
			ch.MapID, ch.X, ch.Y, ch.Facing = ch.RespawnMapID, ch.RespawnX, ch.RespawnY, "down"
			respawned = true
		} else if !b.IsPvP {
			for _, pm := range b.PlayerParty {
				if pm != nil {
					s.persistCombatantState(ctx, pm)
				}
			}
		}
		s.Hub.ClearBattle(ch.ID)
	}

	s.pushBattleState(ctx, c, ch, b, outcome, events)
	if respawned {
		s.applyMapTransfer(ctx, c, room, ch, oldMap, true, 0)
	}
}

func (s *Server) battleActionRun(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle) (pb.BattleOutcome, []battle.Event, bool) {
	if b.IsTrainer && !b.IsPvP {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes huir de un combate contra un entrenador."))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	if !b.IsTrainer && room.Rules.FirstEncounterOnly && !b.RouteLocked && !b.ShinyClauseActive {
		_ = s.Service.LockRouteEncounter(ctx, ch.ID, b.MapID, b.WildMon.Species.SpeciesID, "fled")
	}
	return pb.BattleOutcome_BATTLE_OUTCOME_FLED, []battle.Event{{Kind: "flee", Text: "¡Escapaste sin problemas!"}}, true
}

func (s *Server) battleActionSwitch(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, pokemonID string, rng *rand.Rand) (pb.BattleOutcome, []battle.Event, bool) {
	nextIdx := -1
	for i, cm := range b.PlayerParty {
		if cm.ID == pokemonID {
			nextIdx = i
			break
		}
	}
	if nextIdx < 0 || nextIdx == b.ActiveIdx {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes cambiar a ese Pokémon"))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	next := b.PlayerParty[nextIdx]
	if next.HP <= 0 {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, next.EffectiveName()+" no tiene PS para combatir"))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	wasForced := b.AwaitingForcedSwitch
	b.PlayerMon.ClearSwitchVolatiles()
	s.persistCombatantState(ctx, b.PlayerMon)
	b.ActiveIdx = nextIdx
	b.PlayerMon = next
	b.AwaitingForcedSwitch = false
	if b.Participants == nil {
		b.Participants = make(map[string]bool)
	}
	b.Participants[next.ID] = true
	events := []battle.Event{{Kind: "switch", Side: "player", Text: "¡Adelante, " + next.EffectiveName() + "!"}}
	events = append(events, battle.ApplySwitchInHazardsAndAbilities(s.Catalog, b.Field, next, b.WildMon, "player", "opponent")...)
	if next.HP <= 0 {
		out, evs := s.resolvePostTurnFaints(ctx, c, room, ch, b, events)
		return out, evs, true
	}
	if !wasForced {
		out, evs := s.performOpponentTurn(ctx, c, room, ch, b, rng, events)
		return out, evs, true
	}
	return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, events, true
}

func (s *Server) battleActionUseItem(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, itemID string, rng *rand.Rand) (pb.BattleOutcome, []battle.Event, bool) {
	it, exists := s.Catalog.Items[itemID]
	if !exists || !it.UsableInBattle || it.IsBall {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Objeto no válido en combate"))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	newHP, newStatus, msgVerb, canApply := battle.ApplyMedicineEffect(it, b.PlayerMon.HP, b.PlayerMon.MaxHP, b.PlayerMon.Status)
	if !canApply {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, msgVerb))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	ok, err := s.Service.ConsumeItem(ctx, ch.ID, itemID, 1)
	if err != nil || !ok {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No te quedan unidades de ese objeto"))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	b.PlayerMon.HP, b.PlayerMon.Status = newHP, newStatus
	events := []battle.Event{{
		Kind: "heal", Side: "player", HPAfter: b.PlayerMon.HP,
		Text: fmt.Sprintf("¡Usaste %s! %s %s.", it.Name, b.PlayerMon.EffectiveName(), msgVerb),
	}}
	out, evs := s.performOpponentTurn(ctx, c, room, ch, b, rng, events)
	return out, evs, true
}

func (s *Server) battleActionThrowBall(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, itemID string, rng *rand.Rand) (pb.BattleOutcome, []battle.Event, bool) {
	if b.IsTrainer {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes lanzar Poké Balls en un combate de entrenador."))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	if itemID == "" {
		itemID = "ITEM_POKE_BALL"
	}
	it, exists := s.Catalog.Items[itemID]
	if !exists || !it.IsBall {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Ese objeto no es una Poké Ball."))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	ok, err := s.Service.ConsumeItem(ctx, ch.ID, itemID, 1)
	if err != nil || !ok {
		sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "¡No te quedan "+it.Name+"!"))
		return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
	}
	res := battle.ResolvePokeball(s.Catalog, b.WildMon, itemID, b.RouteLocked, b.ShinyClauseActive, b.Turn, rng)
	events := []battle.Event{res.Event}
	if res.Caught {
		caught := &model.PokemonInstance{
			SpeciesID: b.WildMon.Species.SpeciesID, Nickname: b.WildMon.Nickname,
			Level: b.WildMon.Level, HP: b.WildMon.HP, MaxHP: b.WildMon.MaxHP,
			IVHP: b.WildMon.IVs.HP, IVAtk: b.WildMon.IVs.Atk, IVDef: b.WildMon.IVs.Def,
			IVSpAtk: b.WildMon.IVs.SpAtk, IVSpDef: b.WildMon.IVs.SpDef, IVSpd: b.WildMon.IVs.Spd,
			AbilityID: b.WildMon.AbilityID, Nature: b.WildMon.Nature, Gender: b.WildMon.Gender,
			IsShiny: b.WildMon.IsShiny, Status: b.WildMon.Status,
		}
		for _, mv := range b.WildMon.Moves {
			caught.Moves = append(caught.Moves, model.PokemonMove{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
		}
		_ = s.Service.SaveCaughtPokemon(ctx, ch.ID, b.MapID, caught)
		if room.Rules.FirstEncounterOnly && !b.RouteLocked {
			_ = s.Service.LockRouteEncounter(ctx, ch.ID, b.MapID, b.WildMon.Species.SpeciesID, "caught")
		}
		wm := s.Catalog.World.Maps[b.MapID]
		if b.WildMon.IsShiny {
			s.broadcastFeed(ctx, room.ID, ch.ID, "shiny", fmt.Sprintf("¡%s capturó un %s variocolor en %s!", c.Username, b.WildMon.EffectiveName(), wm.Name))
		} else {
			s.broadcastFeed(ctx, room.ID, ch.ID, "catch", fmt.Sprintf("%s capturó a %s en %s.", c.Username, b.WildMon.EffectiveName(), wm.Name))
		}
		return pb.BattleOutcome_BATTLE_OUTCOME_CAUGHT, events, true
	}
	out, evs := s.performOpponentTurn(ctx, c, room, ch, b, rng, events)
	return out, evs, true
}

func (s *Server) battleActionMove(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, mvReq *pb.UseMove, rng *rand.Rand) (pb.BattleOutcome, []battle.Event, bool) {
	var events []battle.Event
	if mvReq.MegaEvolve && room.Rules.MegaEnabled && !b.PlayerMegaUsed {
		if mega := b.PlayerMon.CanMegaEvolve(); mega != nil {
			b.PlayerMon.ApplyMega(mega, s.Catalog)
			b.PlayerMegaUsed = true
			events = append(events, battle.Event{Kind: "mega_evolve", Side: "player", Text: fmt.Sprintf("¡%s ha megaevolucionado en %s!", b.PlayerMon.Nickname, b.PlayerMon.EffectiveName())})
		}
	}

	var pMv gamedata.Move
	if !b.PlayerMon.HasAnyPP() {
		pMv = battle.StruggleMove(s.Catalog)
	} else {
		mvSlot := int(mvReq.Slot)
		if mvSlot < 0 || mvSlot >= len(b.PlayerMon.Moves) {
			mvSlot = 0
		}
		if b.PlayerMon.Moves[mvSlot].PP <= 0 {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "¡No quedan PP para ese movimiento!"))
			return pb.BattleOutcome_BATTLE_OUTCOME_ONGOING, nil, false
		}
		b.PlayerMon.Moves[mvSlot].PP--
		pMv = s.Catalog.Moves[b.PlayerMon.Moves[mvSlot].MoveID]
	}

	trainerHealed := false
	if b.IsTrainer && b.TrainerItemsUsed < len(b.TrainerItems) && b.WildMon.HP > 0 && b.WildMon.HP*4 <= b.WildMon.MaxHP {
		itemID := b.TrainerItems[b.TrainerItemsUsed]
		if it, ok := s.Catalog.Items[itemID]; ok && it.UsableInBattle && !it.IsBall {
			newHP, newSt, verb, can := battle.ApplyMedicineEffect(it, b.WildMon.HP, b.WildMon.MaxHP, b.WildMon.Status)
			if can {
				b.WildMon.HP, b.WildMon.Status = newHP, newSt
				b.TrainerItemsUsed++
				trainerHealed = true
				events = append(events, battle.Event{
					Kind: "heal", Side: "opponent", HPAfter: b.WildMon.HP,
					Text: fmt.Sprintf("¡%s usó %s! %s %s.", b.TrainerName, it.Name, b.WildMon.EffectiveName(), verb),
				})
			}
		}
	}

	if trainerHealed {
		events = append(events, battle.ExecuteMoveTurnWithField(s.Catalog, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
	} else {
		var oMv gamedata.Move
		wSlot := battle.ChooseAIMove(s.Catalog, b.WildMon, b.PlayerMon, b.IsTrainer, rng)
		if wSlot < 0 {
			oMv = battle.StruggleMove(s.Catalog)
		} else {
			if b.WildMon.Moves[wSlot].PP > 0 {
				b.WildMon.Moves[wSlot].PP--
			}
			oMv = s.Catalog.Moves[b.WildMon.Moves[wSlot].MoveID]
		}
		if battle.PlayerGoesFirstWithField(s.Catalog, b.Field, b.PlayerMon, b.WildMon, pMv, oMv, rng) {
			events = append(events, battle.ExecuteMoveTurnWithField(s.Catalog, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
			if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
				events = append(events, battle.ExecuteMoveTurnWithField(s.Catalog, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", oMv, rng)...)
			}
		} else {
			events = append(events, battle.ExecuteMoveTurnWithField(s.Catalog, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", oMv, rng)...)
			if b.PlayerMon.HP > 0 && b.WildMon.HP > 0 {
				events = append(events, battle.ExecuteMoveTurnWithField(s.Catalog, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
			}
		}
	}

	if b.PlayerMon.HP > 0 && b.WildMon.HP > 0 {
		events = append(events, battle.ApplyEndOfTurnEffects(s.Catalog, b.PlayerMon, b.WildMon, "player", "opponent")...)
	}
	if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
		events = append(events, battle.ApplyEndOfTurnEffects(s.Catalog, b.WildMon, b.PlayerMon, "opponent", "player")...)
	}
	events = append(events, battle.TickFieldEndOfTurn(b.Field, b.PlayerMon, b.WildMon)...)
	out, evs := s.resolvePostTurnFaints(ctx, c, room, ch, b, events)
	b.Turn++
	return out, evs, true
}

func (s *Server) performOpponentTurn(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, rng *rand.Rand, events []battle.Event) (pb.BattleOutcome, []battle.Event) {
	wSlot := battle.ChooseAIMove(s.Catalog, b.WildMon, b.PlayerMon, b.IsTrainer, rng)
	var wMv gamedata.Move
	if wSlot < 0 {
		wMv = battle.StruggleMove(s.Catalog)
	} else {
		if b.WildMon.Moves[wSlot].PP > 0 {
			b.WildMon.Moves[wSlot].PP--
		}
		wMv = s.Catalog.Moves[b.WildMon.Moves[wSlot].MoveID]
	}
	events = append(events, battle.ExecuteMoveTurnWithField(s.Catalog, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", wMv, rng)...)
	if b.PlayerMon.HP > 0 && b.WildMon.HP > 0 {
		events = append(events, battle.ApplyEndOfTurnEffects(s.Catalog, b.PlayerMon, b.WildMon, "player", "opponent")...)
	}
	if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
		events = append(events, battle.ApplyEndOfTurnEffects(s.Catalog, b.WildMon, b.PlayerMon, "opponent", "player")...)
	}
	events = append(events, battle.TickFieldEndOfTurn(b.Field, b.PlayerMon, b.WildMon)...)
	return s.resolvePostTurnFaints(ctx, c, room, ch, b, events)
}

func (s *Server) persistCombatantState(ctx context.Context, c *battle.Combatant) {
	mvModels := make([]model.PokemonMove, 0, len(c.Moves))
	for _, mv := range c.Moves {
		mvModels = append(mvModels, model.PokemonMove{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
	}
	_ = s.Service.SavePokemonBattleState(ctx, c.ID, c.HP, c.Status, mvModels)
}
