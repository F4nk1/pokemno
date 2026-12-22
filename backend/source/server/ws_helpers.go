package server

import (
	"context"
	"fmt"
	"math/rand"

	"google.golang.org/protobuf/proto"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/common"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	pb "github.com/F4nk1/pokemno/backend/source/proto"
	"github.com/F4nk1/pokemno/backend/source/randomizer"
	"github.com/F4nk1/pokemno/backend/source/realtime"
)

func (s *Server) handleBattleAction(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, req *pb.BattleAction, rng *rand.Rand) {
	b := s.Hub.GetBattle(ch.ID)
	if b == nil || b.ID != req.BattleId {
		sendProto(c, protoError(common.NOT_FOUND_ERROR, "Combate no encontrado"))
		return
	}

	// If the player's active Pokémon fainted and another party member is alive, ONLY SwitchPokemon (or Run in wild) is allowed!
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

	switch act := req.Action.(type) {
	case *pb.BattleAction_Run:
		if b.IsTrainer && !b.IsPvP {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes huir de un combate contra un entrenador."))
			return
		}
		outcome = pb.BattleOutcome_BATTLE_OUTCOME_FLED
		events = append(events, battle.Event{Kind: "flee", Text: "¡Escapaste sin problemas!"})
		if !b.IsTrainer && room.Rules.FirstEncounterOnly && !b.RouteLocked && !b.ShinyClauseActive {
			_ = s.Service.LockRouteEncounter(ctx, ch.ID, b.MapID, b.WildMon.Species.SpeciesID, "fled")
		}

	case *pb.BattleAction_SwitchPokemon:
		nextIdx := -1
		for i, cm := range b.PlayerParty {
			if cm.ID == act.SwitchPokemon.PokemonId {
				nextIdx = i
				break
			}
		}
		if nextIdx < 0 || nextIdx == b.ActiveIdx {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes cambiar a ese Pokémon"))
			return
		}
		next := b.PlayerParty[nextIdx]
		if next.HP <= 0 {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, next.EffectiveName()+" no tiene PS para combatir"))
			return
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
		events = append(events, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + next.EffectiveName() + "!"})
		events = append(events, battle.ApplySwitchInHazardsAndAbilities(s.Catalog, b.Field, next, b.WildMon, "player", "opponent")...)
		if next.HP <= 0 {
			outcome, events = s.resolvePostTurnFaints(ctx, c, room, ch, b, events)
		} else if !wasForced {
			outcome, events = s.performOpponentTurn(ctx, c, room, ch, b, rng, events)
		}

	case *pb.BattleAction_UseItem:
		itemID := act.UseItem.ItemId
		it, exists := s.Catalog.Items[itemID]
		if !exists || !it.UsableInBattle || it.IsBall {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Objeto no válido en combate"))
			return
		}
		newHP, newStatus, msgVerb, canApply := battle.ApplyMedicineEffect(it, b.PlayerMon.HP, b.PlayerMon.MaxHP, b.PlayerMon.Status)
		if !canApply {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, msgVerb))
			return
		}
		ok, err := s.Service.ConsumeItem(ctx, ch.ID, itemID, 1)
		if err != nil || !ok {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No te quedan unidades de ese objeto"))
			return
		}
		b.PlayerMon.HP = newHP
		b.PlayerMon.Status = newStatus
		events = append(events, battle.Event{
			Kind: "heal", Side: "player", HPAfter: b.PlayerMon.HP,
			Text: fmt.Sprintf("¡Usaste %s! %s %s.", it.Name, b.PlayerMon.EffectiveName(), msgVerb),
		})
		outcome, events = s.performOpponentTurn(ctx, c, room, ch, b, rng, events)

	case *pb.BattleAction_ThrowBall:
		if b.IsTrainer {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "No puedes lanzar Poké Balls en un combate de entrenador."))
			return
		}
		itemID := act.ThrowBall.ItemId
		if itemID == "" {
			itemID = "ITEM_POKE_BALL"
		}
		it, exists := s.Catalog.Items[itemID]
		if !exists || !it.IsBall {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "Ese objeto no es una Poké Ball."))
			return
		}
		ok, err := s.Service.ConsumeItem(ctx, ch.ID, itemID, 1)
		if err != nil || !ok {
			sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "¡No te quedan "+it.Name+"!"))
			return
		}
		res := battle.ResolvePokeball(s.Catalog, b.WildMon, itemID, b.RouteLocked, b.ShinyClauseActive, b.Turn, rng)
		events = append(events, res.Event)
		if res.Caught {
			outcome = pb.BattleOutcome_BATTLE_OUTCOME_CAUGHT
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
		} else {
			outcome, events = s.performOpponentTurn(ctx, c, room, ch, b, rng, events)
		}

	case *pb.BattleAction_Move:
		// Authoritative 1 Mega Evolution per trainer per battle
		if act.Move.MegaEvolve && room.Rules.MegaEnabled && !b.PlayerMegaUsed {
			if mega := b.PlayerMon.CanMegaEvolve(); mega != nil {
				b.PlayerMon.ApplyMega(mega, s.Catalog)
				b.PlayerMegaUsed = true
				events = append(events, battle.Event{Kind: "mega_evolve", Side: "player", Text: fmt.Sprintf("¡%s ha megaevolucionado en %s!", b.PlayerMon.Nickname, b.PlayerMon.EffectiveName())})
			}
		}

		// Authoritative PP validation + Struggle fallback
		var pMv gamedata.Move
		if !b.PlayerMon.HasAnyPP() {
			pMv = battle.StruggleMove(s.Catalog)
		} else {
			mvSlot := int(act.Move.Slot)
			if mvSlot < 0 || mvSlot >= len(b.PlayerMon.Moves) {
				mvSlot = 0
			}
			if b.PlayerMon.Moves[mvSlot].PP <= 0 {
				sendProto(c, protoError(common.UNPROCESSABLE_ERROR, "¡No quedan PP para ese movimiento!"))
				return
			}
			b.PlayerMon.Moves[mvSlot].PP--
			pMv = s.Catalog.Moves[b.PlayerMon.Moves[mvSlot].MoveID]
		}

		// Opponent tactical AI: Trainer may heal with their vendor items when below 25% HP!
		trainerHealed := false
		if b.IsTrainer && b.TrainerItemsUsed < len(b.TrainerItems) && b.WildMon.HP > 0 && b.WildMon.HP*4 <= b.WildMon.MaxHP {
			itemID := b.TrainerItems[b.TrainerItemsUsed]
			if it, ok := s.Catalog.Items[itemID]; ok && it.UsableInBattle && !it.IsBall {
				newHP, newSt, verb, can := battle.ApplyMedicineEffect(it, b.WildMon.HP, b.WildMon.MaxHP, b.WildMon.Status)
				if can {
					b.WildMon.HP = newHP
					b.WildMon.Status = newSt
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

			playerFirst := battle.PlayerGoesFirstWithField(s.Catalog, b.Field, b.PlayerMon, b.WildMon, pMv, oMv, rng)
			if playerFirst {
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

		// End-of-turn effects + Field weather/terrain tick
		if b.PlayerMon.HP > 0 && b.WildMon.HP > 0 {
			events = append(events, battle.ApplyEndOfTurnEffects(s.Catalog, b.PlayerMon, b.WildMon, "player", "opponent")...)
		}
		if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
			events = append(events, battle.ApplyEndOfTurnEffects(s.Catalog, b.WildMon, b.PlayerMon, "opponent", "player")...)
		}
		events = append(events, battle.TickFieldEndOfTurn(b.Field, b.PlayerMon, b.WildMon)...)

		outcome, events = s.resolvePostTurnFaints(ctx, c, room, ch, b, events)
		b.Turn++
	}

	respawned := false
	oldMap := ch.MapID
	if outcome != pb.BattleOutcome_BATTLE_OUTCOME_ONGOING {
		if outcome == pb.BattleOutcome_BATTLE_OUTCOME_LOST && !b.IsPvP {
			if !room.Rules.Permadeath {
				_ = s.Service.HealParty(ctx, ch.ID)
			}
			ch.MapID = ch.RespawnMapID
			ch.X = ch.RespawnX
			ch.Y = ch.RespawnY
			ch.Facing = "down"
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

	// CRITICAL SYNC FIX: Immediately send MoveAck on wipeout respawn so client never stays desynced on the old map!
	if respawned {
		s.applyMapTransfer(ctx, c, room, ch, oldMap, true, 0)
	}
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

// resolvePostTurnFaints handles opponent KO, player KO, double KO, Permadeath, and forced switch cleanly!
func (s *Server) resolvePostTurnFaints(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, events []battle.Event) (pb.BattleOutcome, []battle.Event) {
	outcome := pb.BattleOutcome_BATTLE_OUTCOME_ONGOING

	// 1. Check player faint FIRST (handles permadeath & double-KO accurately!)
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

	// 2. Check opponent faint independently (supports double-KO via recoil/explosion/status!)
	oppFainted := b.WildMon.HP == 0
	if oppFainted {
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
						// Reward a Mega Stone matching any Mega-capable party Pokémon (or fallback from catalog)
						stoneID := s.pickMegaStoneReward(b.PlayerParty)
						if stoneID != "" {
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
		}
	}

	// 3. If battle is still ongoing and player's active Pokémon fainted, either force a switch or wipe out!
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

func (s *Server) pickMegaStoneReward(party []*battle.Combatant) string {
	for _, cm := range party {
		if cm != nil && cm.Species != nil && len(cm.Species.MegaEvolutions) > 0 {
			return cm.Species.MegaEvolutions[0].StoneItem
		}
	}
	// Fallback: any real Mega Stone from the catalog
	for iid, it := range s.Catalog.Items {
		if it.IsMegaStone {
			return iid
		}
	}
	return ""
}

func (s *Server) awardBattleExpAndEvolve(ctx context.Context, c *realtime.Client, room *model.Room, ch *model.Character, b *realtime.ActiveBattle, opp *battle.Combatant, events []battle.Event) []battle.Event {
	// Determine level cap if LevelCapByBadge is enabled
	levelCap := 100
	if room.Rules.LevelCapByBadge {
		badges, _ := s.Service.ListBadges(ctx, ch.ID)
		levelCap = s.Catalog.LevelCapForBadges(len(badges))
	}

	// Collect alive participants (fallback to active mon if alive)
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
		// Apply EVs from defeated opponent
		winner.EVs = battle.AddEVs(winner.EVs, opp.Species.EVYield)

		if winner.Level >= levelCap {
			events = append(events, battle.Event{Kind: "exp", Side: "player", Text: fmt.Sprintf("%s alcanzó el tope de nivel (%d) por medallas.", winner.EffectiveName(), levelCap)})
			winner.RecalculateStats(s.Catalog)
			_ = s.Service.SavePokemonExpLevelAndEVs(ctx, winner.ID, winner.Exp, winner.Level, winner.MaxHP, winner.HP, winner.EVs)
			continue
		}

		exp := winner.Exp + gain
		level := winner.Level
		oldMaxHP := winner.MaxHP
		hp := winner.HP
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
			hpDelta := winner.MaxHP - oldMaxHP
			if hpDelta > 0 {
				hp += hpDelta
			}
			oldMaxHP = winner.MaxHP
			leveled = true
			events = s.offerLevelUpMoves(ctx, c, winner, level, events)
		}
		winner.Exp = exp
		winner.Level = level
		winner.RecalculateStats(s.Catalog)
		if leveled {
			winner.HP = min(winner.MaxHP, max(1, hp))
			events = append(events, battle.Event{Kind: "level_up", Side: "player", Text: fmt.Sprintf("¡%s subió al nivel %d!", winner.EffectiveName(), level)})
		}
		_ = s.Service.SavePokemonExpLevelAndEVs(ctx, winner.ID, winner.Exp, winner.Level, winner.MaxHP, winner.HP, winner.EVs)

		// Increase friendship on level up & check all evolution methods (gender/friendship/move/day-night/Shedinja!)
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
		if evolved := battle.CheckLevelEvolutionFull(s.Catalog, winner.Species, level, winner.Gender, winner.HeldItemID, knownMoveIDs, friendship, currentDayPhase()); evolved != nil {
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

			// Authentic Nincada (#290) -> Ninjask (#291) + bonus Shedinja (#292) if party < 6 and player has a Poké Ball!
			if oldSp.SpeciesID == 290 && evolved.SpeciesID == 291 {
				if shedSp := s.Catalog.SpeciesByID[292]; shedSp != nil {
					curParty, _ := s.Service.ListParty(ctx, ch.ID)
					if len(curParty) < 6 {
						if okBall, _ := s.Service.ConsumeItem(ctx, ch.ID, "ITEM_POKE_BALL", 1); okBall {
							shedMon := &model.PokemonInstance{
								SpeciesID: 292, Nickname: shedSp.Name, Level: level, HP: 1, MaxHP: 1,
								IVHP: winner.IVs.HP, IVAtk: winner.IVs.Atk, IVDef: winner.IVs.Def,
								IVSpAtk: winner.IVs.SpAtk, IVSpDef: winner.IVs.SpDef, IVSpd: winner.IVs.Spd,
								AbilityID: firstAbility(shedSp.Abilities), Nature: winner.Nature,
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
			// Record authoritative pending prompt so LearnMoveChoice cannot be spoofed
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
		// Use live RAM PlayerParty so HP/status/Mega reflect in-battle values accurately!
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

func (s *Server) modelToCombatant(m *model.PokemonInstance) *battle.Combatant {
	sp := s.Catalog.SpeciesByID[m.SpeciesID]
	if sp == nil {
		return nil
	}
	ivs := gamedata.BaseStats{HP: m.IVHP, Atk: m.IVAtk, Def: m.IVDef, SpAtk: m.IVSpAtk, SpDef: m.IVSpDef, Spd: m.IVSpd}
	evs := gamedata.BaseStats{HP: m.EVHP, Atk: m.EVAtk, Def: m.EVDef, SpAtk: m.EVSpAtk, SpDef: m.EVSpDef, Spd: m.EVSpd}
	nat := s.Catalog.NatureByName[m.Nature]
	st := battle.ComputeStatsFull(sp.SpeciesID, sp.BaseStats, ivs, evs, nat, m.Level)
	mvs := make([]battle.MoveSlot, 0, len(m.Moves))
	for _, mv := range m.Moves {
		mvs = append(mvs, battle.MoveSlot{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
	}
	c := &battle.Combatant{
		ID: m.ID, Species: sp, Nickname: m.Nickname, Level: m.Level, Exp: m.Exp,
		HP: min(m.HP, st.MaxHP), MaxHP: st.MaxHP, Atk: st.Atk, Def: st.Def,
		SpAtk: st.SpAtk, SpDef: st.SpDef, Spd: st.Spd,
		IVs: ivs, EVs: evs, Nature: m.Nature, AbilityID: m.AbilityID, Gender: m.Gender,
		Status: m.Status, IsShiny: m.IsShiny, Moves: mvs,
	}
	if m.HeldItemID != nil {
		c.HeldItemID = *m.HeldItemID
	}
	return c
}

func (s *Server) persistCombatantState(ctx context.Context, c *battle.Combatant) {
	mvModels := make([]model.PokemonMove, 0, len(c.Moves))
	for _, mv := range c.Moves {
		mvModels = append(mvModels, model.PokemonMove{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
	}
	_ = s.Service.SavePokemonBattleState(ctx, c.ID, c.HP, c.Status, mvModels)
}

func (s *Server) pushInventoryUpdate(ctx context.Context, c *realtime.Client, ch *model.Character) {
	items, _ := s.Service.ListItems(ctx, ch.ID)
	party, _ := s.Service.ListParty(ctx, ch.ID)
	hiddenFlags := s.hiddenItemFlags(ctx, ch.ID)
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

func (s *Server) toItemViews(items []model.InventoryItem) []*pb.ItemView {
	out := make([]*pb.ItemView, 0, len(items))
	for _, it := range items {
		v := &pb.ItemView{
			ItemId:   it.ItemID,
			Name:     it.ItemID,
			Quantity: int32(it.Quantity),
			Pocket:   "POCKET_ITEMS",
			Category: "other",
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
	v := &pb.PokemonView{
		Id: m.ID, SpeciesId: int32(m.SpeciesID), Nickname: m.Nickname,
		Level: int32(m.Level), Hp: int32(m.HP), MaxHp: int32(m.MaxHP),
		Status: m.Status, IsShiny: m.IsShiny,
		Exp: int32(m.Exp), ExpToNext: int32(battle.ExpForNextLevelCurve(s.Catalog, growth, m.Level)),
		AbilityName: s.Catalog.AbilityName(m.AbilityID),
		AbilityDescription: abDesc,
		Nature:      m.Nature,
		Gender:      m.Gender,
		IvHp: int32(m.IVHP), IvAtk: int32(m.IVAtk), IvDef: int32(m.IVDef),
		IvSpAtk: int32(m.IVSpAtk), IvSpDef: int32(m.IVSpDef), IvSpd: int32(m.IVSpd),
		EvHp: int32(m.EVHP), EvAtk: int32(m.EVAtk), EvDef: int32(m.EVDef),
		EvSpAtk: int32(m.EVSpAtk), EvSpDef: int32(m.EVSpDef), EvSpd: int32(m.EVSpd),
		StatAtk: int32(st.Atk), StatDef: int32(st.Def), StatSpAtk: int32(st.SpAtk),
		StatSpDef: int32(st.SpDef), StatSpd: int32(st.Spd),
		Friendship: 70, CaughtMapName: caughtName,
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

func (s *Server) toBattleState(b *realtime.ActiveBattle, outcome pb.BattleOutcome, events []battle.Event) *pb.BattleState {
	evs := make([]*pb.BattleEvent, 0, len(events))
	for _, e := range events {
		evs = append(evs, &pb.BattleEvent{
			Kind: e.Kind, Text: e.Text, HpAfter: int32(e.HPAfter), Side: e.Side,
			Caught: e.Caught, Shakes: int32(e.Shakes),
			MoveType: e.MoveType, MoveCategory: e.MoveCategory,
			Effectiveness: int32(e.Effectiveness), MaxHp: int32(e.MaxHP),
		})
	}
	kind := pb.BattleKind_BATTLE_KIND_WILD
	musicID := "MUS_VS_WILD"
	if b.IsPvP {
		kind = pb.BattleKind_BATTLE_KIND_PVP
		musicID = "MUS_VS_TRAINER"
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
		Events: evs, TrainerName: b.TrainerName, OpponentRemaining: int32(remaining),
		NeedsSwitch: b.AwaitingForcedSwitch, MegaAlreadyUsed: b.PlayerMegaUsed, MusicId: musicID,
		IntroFx: b.IntroFX, IntroX: int32(b.IntroX), IntroY: int32(b.IntroY),
	}
	b.IntroFX = ""
	if b.Field != nil {
		st.Weather = b.Field.Weather
		st.Terrain = b.Field.Terrain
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
	v := &pb.PokemonView{
		Id: c.ID, SpeciesId: int32(c.Species.SpeciesID), FormId: formID,
		Name: c.EffectiveName(), Nickname: c.Nickname,
		Level: int32(c.Level), Hp: int32(c.HP), MaxHp: int32(c.MaxHP), Status: c.Status,
		IsShiny: c.IsShiny, Types: typesEs, HeldItemId: c.HeldItemID, HeldItemName: heldName,
		CanMegaEvolve: c.CanMegaEvolve() != nil, IsMega: c.ActiveMega != nil,
		Exp: int32(c.Exp), ExpToNext: int32(battle.ExpForNextLevelCurve(s.Catalog, growth, c.Level)),
		AbilityName: s.Catalog.AbilityName(c.EffectiveAbility()), Nature: c.Nature, Gender: c.Gender,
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
		Avatar:        toProtoAvatar(ch.AvatarStyle),
		LeadSpeciesId: int32(leadSpeciesID),
		LeadIsShiny:   leadIsShiny,
	}
}

func clientToCharacterView(c *realtime.Client) *pb.CharacterView {
	return &pb.CharacterView{
		Id: c.CharacterID, UserId: c.UserID, Username: c.Username, MapId: c.MapID,
		X: int32(c.X), Y: int32(c.Y), Facing: toProtoDir(c.Facing),
		HasStarter: c.HasStarter, Avatar: toProtoAvatar(c.Avatar),
		LeadSpeciesId: int32(c.LeadSpeciesID),
		LeadIsShiny:   c.LeadIsShiny,
		Surfing:       c.Surfing,
		Biking:        c.Biking,
		Running:       c.Running,
		InBattle:      c.InBattle,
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
	if len(list) > 0 {
		return list[0]
	}
	return "ABILITY_NONE"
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
