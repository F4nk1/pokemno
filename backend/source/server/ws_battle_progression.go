package server

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/realtime"
	"github.com/F4nk1/pokemno/backend/source/world"
)

func (s *Server) resolvePostTurnFaints(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, events []battle.Event) (pb.BattleOutcome, []battle.Event) {
	outcome := pb.BattleOutcome_BATTLE_OUTCOME_ONGOING

	playerFainted := b.PlayerMon.HP == 0
	if playerFainted {
		s.persistCombatantState(ctx, b.PlayerMon)
		if room.Rules.Permadeath && !b.IsPvP {
			_ = s.Service.SendToGraveyard(ctx, ch.ID, b.PlayerMon.ID)
			events = append(events, battle.Event{Kind: "faint", Side: "player", Text: fmt.Sprintf("¡%s ha caído para siempre (Permadeath)!", b.PlayerMon.EffectiveName())})
			s.broadcastFeed(ctx, room.ID, ch.ID, "death", fmt.Sprintf("El %s de %s cayó en combate (Permadeath).", b.PlayerMon.EffectiveName(), c.Username))
		} else {
			events = append(events, battle.Event{Kind: "faint", Side: "player", Text: fmt.Sprintf("¡%s se debilitó!", b.PlayerMon.EffectiveName())})
		}
	}

	if b.WildMon.HP == 0 {
		events = append(events, battle.Event{Kind: "faint", Side: "opponent", Text: fmt.Sprintf("¡%s se debilitó!", b.WildMon.EffectiveName())})
		if !b.IsPvP {
			events = s.awardBattleExpAndEvolve(ctx, c, room, ch, b, b.WildMon, events)
		}
		if b.IsTrainer && b.TrainerIdx+1 < len(b.TrainerParty) {
			b.TrainerIdx++
			b.WildMon = b.TrainerParty[b.TrainerIdx]
			b.Participants = map[string]bool{}
			if b.PlayerMon.HP > 0 {
				b.Participants[b.PlayerMon.ID] = true
			}
			_ = s.Service.MarkPokedexSeen(ctx, ch.ID, b.WildMon.Species.SpeciesID)
			events = append(events, battle.Event{Kind: "send_out", Side: "opponent", Text: fmt.Sprintf("¡%s sacó a %s!", b.TrainerName, b.WildMon.EffectiveName())})
			if b.PlayerMon.HP > 0 {
				events = append(events, battle.ApplySwitchInHazardsAndAbilities(s.Catalog, b.Field, b.WildMon, b.PlayerMon, "opponent", "player")...)
			}
		} else {
			outcome = pb.BattleOutcome_BATTLE_OUTCOME_WON
			events = s.grantBattleVictoryRewards(ctx, c, room, ch, b, events)
		}
	}

	if outcome == pb.BattleOutcome_BATTLE_OUTCOME_ONGOING && playerFainted {
		if b.NextAlivePlayerIndex(b.ActiveIdx) >= 0 {
			b.AwaitingForcedSwitch = true
			events = append(events, battle.Event{Kind: "switch_prompt", Side: "player", Text: "Elige el siguiente Pokémon de tu equipo."})
		} else {
			outcome = pb.BattleOutcome_BATTLE_OUTCOME_LOST
			events = append(events, battle.Event{Kind: "faint", Side: "player", Text: "¡No te quedan Pokémon para combatir! Regresando al Centro Pokémon..."})
		}
	}
	return outcome, events
}

func (s *Server) grantBattleVictoryRewards(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, events []battle.Event) []battle.Event {
	if b.IsTrainer && !b.IsPvP {
		_ = s.Service.SetFlag(ctx, ch.ID, "trainer:"+b.TrainerID, 1)
		if b.RewardMoney > 0 {
			_ = s.Service.AddMoney(ctx, ch, b.RewardMoney)
			events = append(events, battle.Event{Kind: "reward", Text: fmt.Sprintf("¡Ganaste $%d por vencer a %s!", b.RewardMoney, b.TrainerName)})
		}
		if b.BadgeID != "" {
			if newly, _ := s.Service.AwardBadge(ctx, ch.ID, b.BadgeID); newly {
				events = append(events, battle.Event{Kind: "badge", Text: fmt.Sprintf("¡Obtuviste la %s!", b.BadgeName)})
				s.broadcastFeed(ctx, room.ID, ch.ID, "badge", fmt.Sprintf("¡%s obtuvo la %s!", c.Username, b.BadgeName))
				if stoneID := battle.PickMegaStoneReward(s.Catalog, b.PlayerParty); stoneID != "" {
					if err := s.Service.GrantItem(ctx, ch.ID, stoneID, 1); err == nil {
						stoneName := stoneID
						if def, ok := s.Catalog.Items[stoneID]; ok && def.Name != "" {
							stoneName = def.Name
						}
						events = append(events, battle.Event{Kind: "reward", Text: fmt.Sprintf("¡%s te entregó una %s!", b.TrainerName, stoneName)})
					}
				}
			}
		}
	} else if !b.IsTrainer && room.Rules.FirstEncounterOnly && !b.RouteLocked && !b.ShinyClauseActive {
		_ = s.Service.LockRouteEncounter(ctx, ch.ID, b.MapID, b.WildMon.Species.SpeciesID, "defeated")
	}
	return events
}

func (s *Server) awardBattleExpAndEvolve(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, opp *battle.Combatant, events []battle.Event) []battle.Event {
	levelCap := 100
	if room.Rules.LevelCapByBadge {
		badges, _ := s.Service.ListBadges(ctx, ch.ID)
		levelCap = s.Catalog.LevelCapForBadges(len(badges))
	}

	recipients := make([]*battle.Combatant, 0, len(b.PlayerParty))
	for _, cm := range b.PlayerParty {
		if cm != nil && cm.HP > 0 && b.Participants[cm.ID] {
			recipients = append(recipients, cm)
		}
	}
	if len(recipients) == 0 {
		return events
	}

	gain := battle.ComputeExpGainFull(opp.Species.ExpYield, opp.Level, b.IsTrainer, len(recipients))
	for _, winner := range recipients {
		winner.EVs = battle.AddEVs(winner.EVs, opp.Species.EVYield)
		if winner.Level >= levelCap {
			events = append(events, battle.Event{Kind: "exp", Side: "player", Text: fmt.Sprintf("%s alcanzó el tope de nivel (%d) por medallas.", winner.EffectiveName(), levelCap)})
			winner.RecalculateStats(s.Catalog)
			_ = s.Service.SavePokemonExpLevelAndEVs(ctx, winner.ID, winner.Exp, winner.Level, winner.MaxHP, winner.HP, winner.EVs)
			continue
		}

		exp, level, oldMaxHP, hp := winner.Exp+gain, winner.Level, winner.MaxHP, winner.HP
		events = append(events, battle.Event{Kind: "exp", Side: "player", Text: fmt.Sprintf("¡%s ganó %d puntos de experiencia!", winner.EffectiveName(), gain)})

		leveled := false
		for level < levelCap && level < 100 {
			needed := battle.ExpForNextLevelCurve(s.Catalog, winner.Species.GrowthRate, level)
			if needed <= 0 || exp < needed {
				break
			}
			exp -= needed
			level++
			winner.Level = level
			winner.RecalculateStats(s.Catalog)
			if hpDelta := winner.MaxHP - oldMaxHP; hpDelta > 0 {
				hp += hpDelta
			}
			oldMaxHP = winner.MaxHP
			leveled = true
			events = s.offerLevelUpMoves(ctx, c, winner, level, events)
		}
		winner.Exp, winner.Level = exp, level
		winner.RecalculateStats(s.Catalog)
		if leveled {
			winner.HP = min(winner.MaxHP, max(1, hp))
			events = append(events, battle.Event{Kind: "level_up", Side: "player", Text: fmt.Sprintf("¡%s subió al nivel %d!", winner.EffectiveName(), level)})
		}
		_ = s.Service.SavePokemonExpLevelAndEVs(ctx, winner.ID, winner.Exp, winner.Level, winner.MaxHP, winner.HP, winner.EVs)

		events = s.checkPostExpEvolution(ctx, c, room, ch, b, winner, level, leveled, events)
	}
	return events
}

func (s *Server) checkPostExpEvolution(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, winner *battle.Combatant, level int, leveled bool, events []battle.Event) []battle.Event {
	knownMoveIDs := make([]string, 0, len(winner.Moves))
	for _, mv := range winner.Moves {
		knownMoveIDs = append(knownMoveIDs, mv.MoveID)
	}
	flagsMap, _ := s.Service.ListFlags(ctx, ch.ID)
	frKey := "friendship:" + winner.ID
	friendship := flagsMap[frKey]
	if friendship == 0 {
		friendship = 70
	}
	if leveled {
		friendship = min(255, friendship+15)
		_ = s.Service.SetFlag(ctx, ch.ID, frKey, friendship)
	}
	evolved := battle.CheckLevelEvolutionFull(s.Catalog, winner.Species, level, winner.Gender, winner.HeldItemID, knownMoveIDs, friendship, world.DayPhase(time.Now()))
	if evolved == nil {
		return events
	}
	oldSp := winner.Species
	oldName := winner.Nickname
	prevMaxHP := winner.MaxHP
	newAbility := battle.EvolvedAbility(oldSp, evolved, winner.AbilityID)
	winner.Species = evolved
	winner.AbilityID = newAbility
	if winner.Nickname == oldSp.Name {
		winner.Nickname = evolved.Name
	}
	winner.RecalculateStats(s.Catalog)
	winner.HP = min(winner.MaxHP, max(1, winner.HP+(winner.MaxHP-prevMaxHP)))
	_ = s.Service.EvolvePokemon(ctx, ch.ID, winner.ID, oldSp.Name, evolved.SpeciesID, evolved.Name, newAbility, winner.IsShiny, winner.MaxHP, winner.HP)
	events = append(events, battle.Event{Kind: "evolve", Side: "player", Text: fmt.Sprintf("¡%s evolucionó en %s!", oldName, evolved.Name)})
	s.broadcastFeed(ctx, room.ID, ch.ID, "evolve", fmt.Sprintf("¡El %s de %s evolucionó en %s!", oldName, c.Username, evolved.Name))
	events = s.offerLevelUpMoves(ctx, c, winner, level, events)

	if oldSp.SpeciesID == 290 && evolved.SpeciesID == 291 {
		if shedSp := s.Catalog.SpeciesByID[292]; shedSp != nil {
			curParty, _ := s.Service.ListParty(ctx, ch.ID)
			if len(curParty) < 6 {
				if okBall, _ := s.Service.ConsumeItem(ctx, ch.ID, "ITEM_POKE_BALL", 1); okBall {
					shedMon := &model.PokemonInstance{
						SpeciesID: 292, Nickname: shedSp.Name, Level: level, HP: 1, MaxHP: 1,
						IVHP: winner.IVs.HP, IVAtk: winner.IVs.Atk, IVDef: winner.IVs.Def,
						IVSpAtk: winner.IVs.SpAtk, IVSpDef: winner.IVs.SpDef, IVSpd: winner.IVs.Spd,
						AbilityID: battle.FirstAbility(shedSp.Abilities), Nature: winner.Nature,
						Gender: "genderless", IsShiny: winner.IsShiny, Status: "none",
					}
					for _, mv := range winner.Moves {
						shedMon.Moves = append(shedMon.Moves, model.PokemonMove{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
					}
					if err := s.Service.SaveCaughtPokemon(ctx, ch.ID, b.MapID, shedMon); err == nil {
						events = append(events, battle.Event{Kind: "evolve", Side: "player", Text: "¡Un Shedinja apareció en una Poké Ball vacía de tu equipo!"})
					}
				}
			}
		}
	}
	return events
}

func (s *Server) offerLevelUpMoves(ctx context.Context, c *realtime.Client, winner *battle.Combatant, level int, events []battle.Event) []battle.Event {
	for _, mvID := range battle.MovesLearnedAtLevel(s.Catalog, winner.Species, level) {
		mv := s.Catalog.Moves[mvID]
		alreadyKnows := false
		for _, cur := range winner.Moves {
			if cur.MoveID == mvID {
				alreadyKnows = true
				break
			}
		}
		if alreadyKnows {
			continue
		}
		if learned, _ := s.Service.LearnMove(ctx, winner.ID, mvID, mv.PP); learned {
			events = append(events, battle.Event{Kind: "learn_move", Side: "player", Text: fmt.Sprintf("¡%s aprendió %s!", winner.EffectiveName(), mv.Name)})
			winner.Moves = append(winner.Moves, battle.MoveSlot{Slot: len(winner.Moves), MoveID: mvID, PP: mv.PP, MaxPP: mv.PP})
		} else if len(winner.Moves) >= 4 {
			c.PendingMoves = append(c.PendingMoves, realtime.PendingMoveLearn{PokemonID: winner.ID, MoveID: mvID})
			curViews := make([]*pb.MoveView, 0, len(winner.Moves))
			for _, cm := range winner.Moves {
				def := s.Catalog.Moves[cm.MoveID]
				curViews = append(curViews, &pb.MoveView{
					Slot: int32(cm.Slot), MoveId: cm.MoveID, Name: def.Name,
					MoveType: s.Catalog.TypeName(def.Type), Category: def.Category,
					Power: int32(def.Power), Pp: int32(cm.PP), MaxPp: int32(cm.MaxPP),
				})
			}
			sendProto(c, &pb.ServerEnvelope{
				Payload: &pb.ServerEnvelope_MoveLearnPrompt{
					MoveLearnPrompt: &pb.MoveLearnPrompt{
						PokemonId: winner.ID, PokemonName: winner.EffectiveName(),
						MoveId: mvID, MoveName: mv.Name, MoveType: s.Catalog.TypeName(mv.Type),
						Power: int32(mv.Power), CurrentMoves: curViews,
					},
				},
			})
		}
	}
	return events
}

func (s *Server) pushBattleState(ctx context.Context, c *realtime.Client, ch *model.Character, b *realtime.ActiveBattle, outcome pb.BattleOutcome, events []battle.Event) {
	state := s.toBattleState(b, outcome, events)
	if outcome == pb.BattleOutcome_BATTLE_OUTCOME_ONGOING {
		liveParty := make([]*pb.PokemonView, 0, len(b.PlayerParty))
		for _, cm := range b.PlayerParty {
			if cm != nil {
				liveParty = append(liveParty, s.toCombatantView(cm))
			}
		}
		state.Party = liveParty
	} else {
		party, _ := s.Service.ListParty(ctx, ch.ID)
		syncClientLead(c, party)
		state.Party = s.toPartyViews(party)
	}
	items, _ := s.Service.ListItems(ctx, ch.ID)
	badges, _ := s.Service.ListBadges(ctx, ch.ID)
	state.Bag = s.toItemViews(items)
	state.BattleEnv = s.Catalog.BattleEnv(b.MapID)
	state.Money = int32(ch.Money)
	state.Badges = s.toBadgeViews(badges)
	if !b.IsTrainer && !b.IsPvP && b.WildMon != nil && b.WildMon.Species != nil {
		if ownedRoots, err := s.Service.ListOwnedFamilyRoots(ctx, ch.ID); err == nil {
			rootID := b.WildMon.Species.FamilyRootID
			if rootID <= 0 {
				rootID = b.WildMon.Species.SpeciesID
			}
			state.AlreadyCaught = ownedRoots[rootID]
		}
	}
	nowInBattle := outcome == pb.BattleOutcome_BATTLE_OUTCOME_ONGOING
	if c.InBattle != nowInBattle {
		c.InBattle = nowInBattle
		if bcast, err := proto.Marshal(&pb.ServerEnvelope{
			Payload: &pb.ServerEnvelope_PlayerMoved{PlayerMoved: &pb.PlayerMoved{Player: clientToCharacterView(c)}},
		}); err == nil {
			s.Hub.BroadcastMap(c.RoomID, c.MapID, bcast, c.UserID)
		}
	}
	sendProto(c, &pb.ServerEnvelope{Payload: &pb.ServerEnvelope_BattleState{BattleState: state}})
}
