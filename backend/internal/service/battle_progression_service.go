package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

func (bs *BattleService) resolvePostTurnFaints(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, res *BattleTurnResult) {
	playerFainted := b.PlayerMon.HP == 0
	if playerFainted {
		bs.persistCombatantState(ctx, b.PlayerMon)
		if room.Rules.Permadeath && !b.IsPvP {
			if err := bs.repo.SendToGraveyard(ctx, ch.ID, b.PlayerMon.ID); err != nil {
				tracer.Errorf(ctx, "SendToGraveyard failed (char=%s pokemon=%s): %v", ch.ID, b.PlayerMon.ID, err)
			}
			res.Events = append(res.Events, battle.Event{Kind: "faint", Side: "player", Text: fmt.Sprintf("¡%s ha caído para siempre (Permadeath)!", b.PlayerMon.EffectiveName())})
			res.Feeds = append(res.Feeds, FeedNotice{RoomID: room.ID, CharacterID: ch.ID, Kind: "death", Message: fmt.Sprintf("El %s de %s cayó en combate (Permadeath).", b.PlayerMon.EffectiveName(), sess.SessionUsername())})
		} else {
			res.Events = append(res.Events, battle.Event{Kind: "faint", Side: "player", Text: fmt.Sprintf("¡%s se debilitó!", b.PlayerMon.EffectiveName())})
		}
	}

	if b.WildMon.HP == 0 {
		res.Events = append(res.Events, battle.Event{Kind: "faint", Side: "opponent", Text: fmt.Sprintf("¡%s se debilitó!", b.WildMon.EffectiveName())})
		if !b.IsPvP {
			bs.awardBattleExpAndEvolve(ctx, sess, room, ch, b, b.WildMon, res)
		}
		nextIdx := -1
		if b.IsTrainer {
			nextIdx = battle.ChooseBestTrainerSwitchAfterKO(bs.cat, b.Field, b.TrainerParty, b.TrainerIdx, b.PlayerMon, b.AITier)
		}
		if b.IsTrainer && nextIdx >= 0 {
			b.TrainerIdx = nextIdx
			b.WildMon = b.TrainerParty[nextIdx]
			b.AISwitchStreak = 0
			b.Participants = map[string]bool{}
			if b.PlayerMon.HP > 0 {
				b.Participants[b.PlayerMon.ID] = true
			}
			if err := bs.repo.MarkPokedexSeen(ctx, ch.ID, b.WildMon.Species.SpeciesID); err != nil {
				tracer.Errorf(ctx, "MarkPokedexSeen failed (char=%s species=%d): %v", ch.ID, b.WildMon.Species.SpeciesID, err)
			}
			res.Events = append(res.Events, battle.Event{Kind: "send_out", Side: "opponent", Text: fmt.Sprintf("¡%s sacó a %s!", b.TrainerName, b.WildMon.EffectiveName())})
			if b.PlayerMon.HP > 0 {
				res.Events = append(res.Events, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, b.WildMon, b.PlayerMon, "opponent", "player")...)
			}
		} else {
			res.Outcome = OutcomeWon
			bs.grantBattleVictoryRewards(ctx, sess, room, ch, b, res)
		}
	}

	if res.Outcome == OutcomeOngoing && playerFainted {
		if b.NextAlivePlayerIndex(b.ActiveIdx) >= 0 {
			b.AwaitingForcedSwitch = true
			res.Events = append(res.Events, battle.Event{Kind: "switch_prompt", Side: "player", Text: "Elige el siguiente Pokémon de tu equipo."})
		} else {
			res.Outcome = OutcomeLost
			res.Events = append(res.Events, battle.Event{Kind: "faint", Side: "player", Text: "¡No te quedan Pokémon para combatir! Regresando al Centro Pokémon..."})
		}
	} else if res.Outcome == OutcomeOngoing && b.PlayerMon != nil && b.PlayerMon.PendingPivot && b.PlayerMon.HP > 0 {
		b.PlayerMon.PendingPivot = false
		if b.NextAlivePlayerIndex(b.ActiveIdx) >= 0 {
			b.AwaitingForcedSwitch = true
			res.Events = append(res.Events, battle.Event{Kind: "switch_prompt", Side: "player", Text: fmt.Sprintf("¡%s regresó con su entrenador! Elige tu relevo.", b.PlayerMon.EffectiveName())})
		}
	}
}

func (bs *BattleService) grantBattleVictoryRewards(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, res *BattleTurnResult) {
	if b.IsTrainer && !b.IsPvP {
		if err := bs.repo.SetFlag(ctx, ch.ID, "trainer:"+b.TrainerID, 1); err != nil {
			tracer.Errorf(ctx, "SetFlag(trainer:%s) failed (char=%s): %v", b.TrainerID, ch.ID, err)
		} else {
			sess.InvalidateFlagsCache()
		}
		if b.RewardMoney > 0 {
			if err := bs.repo.AddMoney(ctx, ch, b.RewardMoney); err != nil {
				tracer.Errorf(ctx, "AddMoney failed (char=%s delta=%d): %v", ch.ID, b.RewardMoney, err)
			} else {
				res.Events = append(res.Events, battle.Event{Kind: "reward", Text: fmt.Sprintf("¡Ganaste $%d por vencer a %s!", b.RewardMoney, b.TrainerName)})
			}
		}
		if b.BadgeID != "" {
			newly, err := bs.repo.AwardBadge(ctx, ch.ID, b.BadgeID)
			if err != nil {
				tracer.Errorf(ctx, "AwardBadge(%s) failed (char=%s): %v", b.BadgeID, ch.ID, err)
			} else if newly {
				res.Events = append(res.Events, battle.Event{Kind: "badge", Text: fmt.Sprintf("¡Obtuviste la %s!", b.BadgeName)})
				res.Feeds = append(res.Feeds, FeedNotice{RoomID: room.ID, CharacterID: ch.ID, Kind: "badge", Message: fmt.Sprintf("¡%s obtuvo la %s!", sess.SessionUsername(), b.BadgeName)})
				if stoneID := battle.PickMegaStoneReward(bs.cat, b.PlayerParty); stoneID != "" {
					if err := bs.repo.GrantItem(ctx, ch.ID, stoneID, 1); err != nil {
						tracer.Errorf(ctx, "GrantItem(%s) failed (char=%s): %v", stoneID, ch.ID, err)
					} else {
						stoneName := stoneID
						if def, ok := bs.cat.Items[stoneID]; ok && def.Name != "" {
							stoneName = def.Name
						}
						res.Events = append(res.Events, battle.Event{Kind: "reward", Text: fmt.Sprintf("¡%s te entregó una %s!", b.TrainerName, stoneName)})
					}
				}
			}
		}
		if b.TrainerID == "TRAINER_WALLACE" {
			type hofPartyMember struct {
				PokemonID string `json:"pokemonId"`
				SpeciesID int    `json:"speciesId"`
				Species   string `json:"species"`
				Nickname  string `json:"nickname"`
				Level     int    `json:"level"`
				IsShiny   bool   `json:"isShiny"`
			}
			snapshot := make([]hofPartyMember, 0, len(b.PlayerParty))
			for _, cm := range b.PlayerParty {
				if cm == nil {
					continue
				}
				entry := hofPartyMember{
					PokemonID: cm.ID,
					Nickname:  cm.Nickname,
					Level:     cm.Level,
					IsShiny:   cm.IsShiny,
				}
				if cm.Species != nil {
					entry.SpeciesID = cm.Species.SpeciesID
					entry.Species = cm.Species.Name
				}
				snapshot = append(snapshot, entry)
			}
			rawSnap, err := json.Marshal(snapshot)
			if err != nil {
				rawSnap = []byte("[]")
			}
			if _, err := bs.repo.RecordHallOfFame(ctx, room.ID, ch.ID, string(rawSnap)); err != nil {
				tracer.Errorf(ctx, "RecordHallOfFame failed (room=%s char=%s): %v", room.ID, ch.ID, err)
			} else {
				res.Events = append(res.Events, battle.Event{
					Kind: "reward",
					Text: "¡Felicidades! ¡Has vencido al Campeón Plubio y tu equipo ha sido inscrito en el Hall de la Fama de Hoenn!",
				})
				res.Feeds = append(res.Feeds, FeedNotice{
					RoomID:      room.ID,
					CharacterID: ch.ID,
					Kind:        "champion",
					Message:     fmt.Sprintf("¡%s venció al Campeón Plubio y se proclamó nuevo Campeón de Hoenn!", sess.SessionUsername()),
				})
			}
		}
		if b.PendingStoryEventID != "" {
			if ev, ok := bs.cat.StoryEvents[b.PendingStoryEventID]; ok {
				dialogAfter, granted := CompleteStoryEvent(ctx, bs.repo, bs.cat, sess, ch, &ev, rand.New(rand.NewSource(time.Now().UnixNano())))
				if granted {
					if dialogAfter != "" {
						res.Events = append(res.Events, battle.Event{Kind: "reward", Text: dialogAfter})
					} else if ev.RewardSpecies > 0 {
						if sp := bs.cat.SpeciesByID[ev.RewardSpecies]; sp != nil {
							res.Events = append(res.Events, battle.Event{Kind: "reward", Text: fmt.Sprintf("¡Recibiste a %s (Nv. %d)!", sp.Name, max(1, ev.RewardLevel))})
						}
					}
				}
			}
		}
	} else if !b.IsTrainer && b.StaticDefeatedFlag != "" {
		if err := bs.repo.SetFlag(ctx, ch.ID, b.StaticDefeatedFlag, 1); err != nil {
			tracer.Errorf(ctx, "SetFlag(static:%s) failed (char=%s): %v", b.StaticDefeatedFlag, ch.ID, err)
		} else {
			sess.InvalidateFlagsCache()
		}
	} else if !b.IsTrainer && room.Rules.FirstEncounterOnly && !b.RouteLocked && !b.ShinyClauseActive {
		if err := bs.repo.LockRouteEncounter(ctx, ch.ID, b.MapID, b.WildMon.Species.SpeciesID, "defeated"); err != nil {
			tracer.Errorf(ctx, "LockRouteEncounter(defeated) failed (char=%s map=%s): %v", ch.ID, b.MapID, err)
		} else {
			sess.InvalidateRouteLockCache()
		}
	}
}

func (bs *BattleService) awardBattleExpAndEvolve(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, opp *battle.Combatant, res *BattleTurnResult) {
	levelCap := 100
	if room.Rules.LevelCapByBadge {
		badges, _ := bs.repo.ListBadges(ctx, ch.ID)
		levelCap = bs.cat.LevelCapForBadges(len(badges))
	}

	recipients := make([]*battle.Combatant, 0, len(b.PlayerParty))
	for _, cm := range b.PlayerParty {
		if cm != nil && cm.HP > 0 && b.Participants[cm.ID] {
			recipients = append(recipients, cm)
		}
	}
	if len(recipients) == 0 {
		return
	}

	gain := battle.ComputeExpGainFull(opp.Species.ExpYield, opp.Level, b.IsTrainer, len(recipients))
	for _, winner := range recipients {
		winner.EVs = battle.AddEVs(winner.EVs, opp.Species.EVYield)
		if winner.Level >= levelCap {
			res.Events = append(res.Events, battle.Event{Kind: "exp", Side: "player", Text: fmt.Sprintf("%s alcanzó el tope de nivel (%d) por medallas.", winner.EffectiveName(), levelCap)})
			winner.RecalculateStats(bs.cat)
			if err := bs.repo.SavePokemonExpLevelAndEVs(ctx, winner.ID, winner.Exp, winner.Level, winner.MaxHP, winner.HP, winner.EVs); err != nil {
				tracer.Errorf(ctx, "SavePokemonExpLevelAndEVs failed (pokemon=%s): %v", winner.ID, err)
			}
			continue
		}

		exp, level, oldMaxHP, hp := winner.Exp+gain, winner.Level, winner.MaxHP, winner.HP
		res.Events = append(res.Events, battle.Event{Kind: "exp", Side: "player", Text: fmt.Sprintf("¡%s ganó %d puntos de experiencia!", winner.EffectiveName(), gain)})

		leveled := false
		for level < levelCap && level < 100 {
			needed := battle.ExpForNextLevelCurve(bs.cat, winner.Species.GrowthRate, level)
			if needed <= 0 || exp < needed {
				break
			}
			exp -= needed
			level++
			winner.Level = level
			winner.RecalculateStats(bs.cat)
			if hpDelta := winner.MaxHP - oldMaxHP; hpDelta > 0 {
				hp += hpDelta
			}
			oldMaxHP = winner.MaxHP
			leveled = true
			bs.offerLevelUpMoves(ctx, sess, winner, level, res)
		}
		winner.Exp, winner.Level = exp, level
		winner.RecalculateStats(bs.cat)
		if leveled {
			winner.HP = min(winner.MaxHP, max(1, hp))
			res.Events = append(res.Events, battle.Event{Kind: "level_up", Side: "player", Text: fmt.Sprintf("¡%s subió al nivel %d!", winner.EffectiveName(), level)})
		}
		if err := bs.repo.SavePokemonExpLevelAndEVs(ctx, winner.ID, winner.Exp, winner.Level, winner.MaxHP, winner.HP, winner.EVs); err != nil {
			tracer.Errorf(ctx, "SavePokemonExpLevelAndEVs failed (pokemon=%s): %v", winner.ID, err)
		}
		bs.checkPostExpEvolution(ctx, sess, room, ch, b, winner, level, leveled, res)
	}
}

func (bs *BattleService) checkPostExpEvolution(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, winner *battle.Combatant, level int, leveled bool, res *BattleTurnResult) {
	knownMoveIDs := make([]string, 0, len(winner.Moves))
	for _, mv := range winner.Moves {
		knownMoveIDs = append(knownMoveIDs, mv.MoveID)
	}
	if winner.Friendship <= 0 {
		winner.Friendship = 70
	}
	if leveled {
		winner.Friendship = min(255, winner.Friendship+15)
		if err := bs.repo.UpdatePokemonFriendship(ctx, winner.ID, winner.Friendship); err != nil {
			tracer.Errorf(ctx, "UpdatePokemonFriendship failed (pokemon=%s): %v", winner.ID, err)
		}
	}
	evolved := battle.CheckLevelEvolutionFull(bs.cat, winner.Species, level, winner.Gender, winner.HeldItemID, knownMoveIDs, winner.Friendship, world.DayPhase(time.Now()))
	if evolved == nil {
		return
	}
	oldSp := winner.Species
	oldName := winner.Nickname
	prevMaxHP := winner.MaxHP
	newAbility := battle.EvolvedAbilityWithSlot(oldSp, evolved, winner.AbilityID, winner.AbilitySlot)
	winner.Species = evolved
	winner.AbilityID = newAbility
	if winner.Nickname == oldSp.Name {
		winner.Nickname = evolved.Name
	}
	winner.RecalculateStats(bs.cat)
	winner.HP = min(winner.MaxHP, max(1, winner.HP+(winner.MaxHP-prevMaxHP)))
	if err := bs.repo.EvolvePokemon(ctx, ch.ID, winner.ID, oldSp.Name, evolved.SpeciesID, evolved.Name, newAbility, winner.IsShiny, winner.MaxHP, winner.HP); err != nil {
		tracer.Errorf(ctx, "EvolvePokemon failed (char=%s pokemon=%s): %v", ch.ID, winner.ID, err)
	}
	res.Events = append(res.Events, battle.Event{Kind: "evolve", Side: "player", Text: fmt.Sprintf("¡%s evolucionó en %s!", oldName, evolved.Name)})
	res.Feeds = append(res.Feeds, FeedNotice{RoomID: room.ID, CharacterID: ch.ID, Kind: "evolve", Message: fmt.Sprintf("¡El %s de %s evolucionó en %s!", oldName, sess.SessionUsername(), evolved.Name)})
	bs.offerLevelUpMoves(ctx, sess, winner, level, res)

	if oldSp.SpeciesID == 290 && evolved.SpeciesID == 291 {
		if shedSp := bs.cat.SpeciesByID[292]; shedSp != nil {
			curParty, _ := bs.repo.ListParty(ctx, ch.ID)
			if len(curParty) < 6 {
				if okBall, _ := bs.repo.ConsumeItem(ctx, ch.ID, "ITEM_POKE_BALL", 1); okBall {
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
					if err := bs.repo.SaveCaughtPokemon(ctx, ch.ID, b.MapID, shedMon); err != nil {
						tracer.Errorf(ctx, "SaveCaughtPokemon(Shedinja) failed (char=%s): %v", ch.ID, err)
					} else {
						res.Events = append(res.Events, battle.Event{Kind: "evolve", Side: "player", Text: "¡Un Shedinja apareció en una Poké Ball vacía de tu equipo!"})
					}
				}
			}
		}
	}
}

func (bs *BattleService) offerLevelUpMoves(ctx context.Context, sess PlayerSession, winner *battle.Combatant, level int, res *BattleTurnResult) {
	for _, mvID := range battle.MovesLearnedAtLevel(bs.cat, winner.Species, level) {
		mv := bs.cat.Moves[mvID]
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
		if learned, _ := bs.repo.LearnMove(ctx, winner.ID, mvID, mv.PP); learned {
			res.Events = append(res.Events, battle.Event{Kind: "learn_move", Side: "player", Text: fmt.Sprintf("¡%s aprendió %s!", winner.EffectiveName(), mv.Name)})
			winner.Moves = append(winner.Moves, battle.MoveSlot{Slot: len(winner.Moves), MoveID: mvID, PP: mv.PP, MaxPP: mv.PP})
		} else if len(winner.Moves) >= 4 {
			sess.AppendPendingMove(winner.ID, mvID)
			curMoves := make([]model.PokemonMove, 0, len(winner.Moves))
			for _, cm := range winner.Moves {
				curMoves = append(curMoves, model.PokemonMove{Slot: cm.Slot, MoveID: cm.MoveID, PP: cm.PP, MaxPP: cm.MaxPP})
			}
			res.MovePrompts = append(res.MovePrompts, MoveLearnOffer{
				PokemonID: winner.ID, PokemonName: winner.EffectiveName(), MoveID: mvID, CurrentMoves: curMoves,
			})
		}
	}
}

// PersistActiveBattleOnDisconnect saves HP/status/PP for all party members in an active PvE battle
// so disconnecting mid-battle cannot be exploited to reset damage or PP.
func (bs *BattleService) PersistActiveBattleOnDisconnect(ctx context.Context, characterID string) {
	b := bs.battles.GetBattle(characterID)
	if b == nil || b.IsPvP {
		return
	}
	for _, pm := range b.PlayerParty {
		if pm != nil {
			bs.persistCombatantState(ctx, pm)
		}
	}
}

func (bs *BattleService) persistCombatantState(ctx context.Context, c *battle.Combatant) {
	mvModels := make([]model.PokemonMove, 0, len(c.Moves))
	for _, mv := range c.Moves {
		mvModels = append(mvModels, model.PokemonMove{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
	}
	if err := bs.repo.SavePokemonBattleState(ctx, c.ID, c.HP, c.Status, mvModels); err != nil {
		tracer.Errorf(ctx, "SavePokemonBattleState failed (pokemon=%s): %v", c.ID, err)
	}
}

func (bs *BattleService) actionUseItem(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, itemID, targetPokemonID string, moveSlot int, rng *rand.Rand, res *BattleTurnResult) {
	it, exists := bs.cat.Items[itemID]
	if !exists || !it.UsableInBattle || it.IsBall {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Objeto no válido en combate"}
		return
	}
	if room.Rules.Permadeath && it.Revive {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes revivir Pokémon con Permadeath activo."}
		return
	}

	target := b.PlayerMon
	if targetPokemonID != "" {
		target = nil
		for _, pm := range b.PlayerParty {
			if pm != nil && pm.ID == targetPokemonID {
				target = pm
				break
			}
		}
		if target == nil {
			res.Err = &ServiceError{Code: common.NOT_FOUND_ERROR, Message: "Pokémon objetivo no encontrado."}
			return
		}
	}

	switch {
	case it.BattleStatBoost != "":
		var sideCond *battle.SideConditions
		if b.Field != nil {
			sideCond = &b.Field.PlayerSide
		}
		if errMsg, canApply := battle.CanApplyBattleStatItem(it, b.PlayerMon, sideCond); !canApply {
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: errMsg}
			return
		}
		ok, err := bs.repo.ConsumeItem(ctx, ch.ID, itemID, 1)
		if err != nil || !ok {
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No te quedan unidades de ese objeto"}
			return
		}
		ev, _ := battle.ApplyBattleStatItem(it, b.PlayerMon, sideCond)
		res.Events = append(res.Events, ev)
	case it.PPRestore > 0:
		if errMsg, canApply := battle.CanApplyPPRestoreItem(it, target, moveSlot); !canApply {
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: errMsg}
			return
		}
		ok, err := bs.repo.ConsumeItem(ctx, ch.ID, itemID, 1)
		if err != nil || !ok {
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No te quedan unidades de ese objeto"}
			return
		}
		msgVerb, _ := battle.ApplyPPRestoreItem(it, target, moveSlot)
		bs.persistCombatantState(ctx, target)
		res.Events = append(res.Events, battle.Event{
			Kind: "heal", Side: "player", HPAfter: -1,
			Text: fmt.Sprintf("¡Usaste %s! %s %s.", it.Name, target.EffectiveName(), msgVerb),
		})
	default:
		newHP, newStatus, msgVerb, canApply := battle.ApplyMedicineEffect(it, target.HP, target.MaxHP, target.Status)
		if !canApply {
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: msgVerb}
			return
		}
		ok, err := bs.repo.ConsumeItem(ctx, ch.ID, itemID, 1)
		if err != nil || !ok {
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No te quedan unidades de ese objeto"}
			return
		}
		target.HP, target.Status = newHP, newStatus
		bs.persistCombatantState(ctx, target)
		hpAfter := -1
		maxHP := 0
		if target.ID == b.PlayerMon.ID {
			hpAfter = target.HP
			maxHP = target.MaxHP
		}
		res.Events = append(res.Events, battle.Event{
			Kind: "heal", Side: "player", HPAfter: hpAfter, MaxHP: maxHP,
			Text: fmt.Sprintf("¡Usaste %s! %s %s.", it.Name, target.EffectiveName(), msgVerb),
		})
	}
	bs.performOpponentTurn(ctx, sess, room, ch, b, rng, res)
}

func (bs *BattleService) actionThrowBall(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, itemID string, rng *rand.Rand, res *BattleTurnResult) {
	if b.IsTrainer {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes lanzar Poké Balls en un combate de entrenador."}
		return
	}
	if itemID == "" {
		itemID = "ITEM_POKE_BALL"
	}
	it, exists := bs.cat.Items[itemID]
	if !exists || !it.IsBall {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Ese objeto no es una Poké Ball."}
		return
	}
	ok, err := bs.repo.ConsumeItem(ctx, ch.ID, itemID, 1)
	if err != nil || !ok {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "¡No te quedan " + it.Name + "!"}
		return
	}
	mapType := ""
	if md, ok := bs.cat.Maps[b.MapID]; ok {
		mapType = md.MapType
	}

	alreadyCaught := false
	if it.BallID == "BALL_REPEAT" && b.WildMon != nil && b.WildMon.Species != nil {
		if ownedRoots, err := bs.repo.ListOwnedFamilyRoots(ctx, ch.ID); err == nil {
			rootID := b.WildMon.Species.FamilyRootID
			if rootID <= 0 {
				rootID = b.WildMon.Species.SpeciesID
			}
			alreadyCaught = ownedRoots[rootID]
		}
	}

	catchCtx := battle.CatchContext{
		Player:            b.PlayerMon,
		RouteLocked:       b.RouteLocked,
		ShinyClauseActive: b.ShinyClauseActive,
		Turn:              b.Turn,
		BattleEnv:         bs.cat.BattleEnv(b.MapID),
		MapType:           mapType,
		EncounterKind:     b.EncounterKind,
		DayPhase:          world.DayPhase(time.Now()),
		AlreadyCaught:     alreadyCaught,
	}

	catchRes := battle.ResolvePokeballWithContext(bs.cat, b.WildMon, itemID, catchCtx, rng)
	res.Events = append(res.Events, catchRes.Event)
	if catchRes.Caught {
		caughtHP := b.WildMon.HP
		caughtStatus := b.WildMon.Status
		if it.BallID == "BALL_HEAL" {
			caughtHP = b.WildMon.MaxHP
			caughtStatus = "none"
		}
		caught := &model.PokemonInstance{
			SpeciesID: b.WildMon.Species.SpeciesID, Nickname: b.WildMon.Nickname,
			Level: b.WildMon.Level, HP: caughtHP, MaxHP: b.WildMon.MaxHP,
			IVHP: b.WildMon.IVs.HP, IVAtk: b.WildMon.IVs.Atk, IVDef: b.WildMon.IVs.Def,
			IVSpAtk: b.WildMon.IVs.SpAtk, IVSpDef: b.WildMon.IVs.SpDef, IVSpd: b.WildMon.IVs.Spd,
			AbilityID: b.WildMon.AbilityID, AbilitySlot: b.WildMon.AbilitySlot, Nature: b.WildMon.Nature, Gender: b.WildMon.Gender,
			IsShiny: b.WildMon.IsShiny, Status: caughtStatus, BallItemID: itemID,
		}
		for _, mv := range b.WildMon.Moves {
			caught.Moves = append(caught.Moves, model.PokemonMove{Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP})
		}
		if err := bs.repo.SaveCaughtPokemon(ctx, ch.ID, b.MapID, caught); err != nil {
			tracer.Errorf(ctx, "SaveCaughtPokemon failed (char=%s map=%s species=%d): %v", ch.ID, b.MapID, caught.SpeciesID, err)
			res.Err = &ServiceError{Code: common.DATABASE_ERROR, Message: "No se pudo guardar el Pokémon capturado."}
			return
		}
		if b.StaticDefeatedFlag != "" {
			if err := bs.repo.SetFlag(ctx, ch.ID, b.StaticDefeatedFlag, 1); err != nil {
				tracer.Errorf(ctx, "SetFlag(static:%s) failed (char=%s): %v", b.StaticDefeatedFlag, ch.ID, err)
			} else {
				sess.InvalidateFlagsCache()
			}
		} else if room.Rules.FirstEncounterOnly && !b.RouteLocked && !b.ShinyClauseActive {
			if err := bs.repo.LockRouteEncounter(ctx, ch.ID, b.MapID, b.WildMon.Species.SpeciesID, "caught"); err != nil {
				tracer.Errorf(ctx, "LockRouteEncounter(caught) failed (char=%s map=%s): %v", ch.ID, b.MapID, err)
			} else {
				sess.InvalidateRouteLockCache()
			}
		}
		wm := bs.cat.World.Maps[b.MapID]
		if b.WildMon.IsShiny {
			res.Feeds = append(res.Feeds, FeedNotice{RoomID: room.ID, CharacterID: ch.ID, Kind: "shiny", Message: fmt.Sprintf("¡%s capturó un %s variocolor en %s!", sess.SessionUsername(), b.WildMon.EffectiveName(), wm.Name)})
		} else {
			res.Feeds = append(res.Feeds, FeedNotice{RoomID: room.ID, CharacterID: ch.ID, Kind: "catch", Message: fmt.Sprintf("%s capturó a %s en %s.", sess.SessionUsername(), b.WildMon.EffectiveName(), wm.Name)})
		}
		res.Outcome = OutcomeCaught
		return
	}
	bs.performOpponentTurn(ctx, sess, room, ch, b, rng, res)
}
