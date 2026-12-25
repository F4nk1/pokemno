package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/randomizer"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
)

const (
	OutcomeOngoing = "ongoing"
	OutcomeWon     = "won"
	OutcomeLost    = "lost"
	OutcomeFled    = "fled"
	OutcomeCaught  = "caught"
)

// BattleActionInput is the transport-agnostic battle command passed to BattleService.
type BattleActionInput struct {
	BattleID        string
	Kind            string // "run" | "switch" | "item" | "ball" | "move"
	SwitchPokemonID string
	ItemID          string
	TargetPokemonID string
	TargetMoveSlot  int
	MoveSlot        int
	MegaEvolve      bool
}

// BattleStartResult holds the initialized ActiveBattle and intro events.
type BattleStartResult struct {
	Battle *battle.ActiveBattle
	Events []battle.Event
}

// BattleTurnResult holds all side-effects and snapshots produced by one PvE battle action.
type BattleTurnResult struct {
	Battle      *battle.ActiveBattle
	Outcome     string
	Events      []battle.Event
	Respawned   bool
	OldMapID    string
	Feeds       []FeedNotice
	MovePrompts []MoveLearnOffer
	Err         *ServiceError
}

// BattleService orchestrates wild/trainer battle lifecycle, turns, capture, and post-turn progression.
type BattleService struct {
	repo    Service
	cat     *gamedata.Catalog
	battles BattleRegistry
}

func NewBattleService(repo Service, cat *gamedata.Catalog, battles BattleRegistry) *BattleService {
	return &BattleService{repo: repo, cat: cat, battles: battles}
}

func (bs *BattleService) StartWildBattle(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, kind string, rng *rand.Rand) *BattleStartResult {
	wm := bs.cat.World.Maps[ch.MapID]
	locked, _ := bs.repo.IsRouteLocked(ctx, ch.ID, ch.MapID)
	ownedRoots, _ := bs.repo.ListOwnedFamilyRoots(ctx, ch.ID)
	enforceDupes := room.Rules.DupesClause && !locked
	_, stepNonce := sess.StepTiming()

	var roll *randomizer.WildRoll
	if kind == "land" || kind == "" {
		kind = "land"
		roll = randomizer.RollWildEncounter(bs.cat, room.Seed, ch.ID, wm, stepNonce, ownedRoots, room.Rules, enforceDupes)
	} else {
		roll = randomizer.RollSpecialEncounter(bs.cat, room.Seed, ch.ID, wm, kind, stepNonce+uint64(rng.Intn(999)), ownedRoots, room.Rules, enforceDupes)
	}
	if roll == nil {
		return nil
	}

	party, err := bs.repo.ListParty(ctx, ch.ID)
	if err != nil || len(party) == 0 {
		return nil
	}
	playerParty, leadIdx := battle.BuildPlayerParty(bs.cat, party)
	if leadIdx < 0 {
		return nil
	}
	playerC := playerParty[leadIdx]
	wildC := battle.NewWildCombatant(bs.cat, roll.Species, roll.Level, roll.IsShiny, rng)
	if err := bs.repo.MarkPokedexSeen(ctx, ch.ID, roll.Species.SpeciesID); err != nil {
		tracer.Errorf(ctx, "MarkPokedexSeen failed (char=%s species=%d): %v", ch.ID, roll.Species.SpeciesID, err)
	}

	// Flush any pending in-memory character coordinates before locking into battle.
	if dirty, _ := sess.PositionDirty(); dirty {
		if err := bs.repo.SaveCharacterPosition(ctx, ch); err != nil {
			tracer.Errorf(ctx, "SaveCharacterPosition(wild_start) failed (char=%s): %v", ch.ID, err)
		} else {
			sess.MarkPositionSaved(time.Now())
		}
	}

	introFX := "wild"
	if kind == "fish" {
		introFX = "fishing"
	}
	b := &battle.ActiveBattle{
		ID: uuid.NewString(), RoomID: room.ID, CharacterID: ch.ID, MapID: ch.MapID,
		EncounterKind:  kind,
		LastActivityAt: time.Now(),
		RouteLocked:    locked, ShinyClauseActive: room.Rules.ShinyClause && roll.IsShiny, Turn: 1,
		Field: battle.NewBattleField(), PlayerParty: playerParty, ActiveIdx: leadIdx,
		Participants: map[string]bool{playerC.ID: true},
		PlayerMon:    playerC, WildMon: wildC,
		IntroFX: introFX, IntroX: ch.X, IntroY: ch.Y,
	}
	bs.battles.SetBattle(b)

	introMsg := "¡Un " + wildC.EffectiveName() + " salvaje apareció!"
	if kind == "fish" {
		introMsg = "¡Picó un " + wildC.EffectiveName() + " salvaje!"
	} else if kind == "rock_smash" {
		introMsg = "¡Un " + wildC.EffectiveName() + " salió de entre las rocas!"
	}
	introEvs := []battle.Event{{Kind: "intro", Text: introMsg}}
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, playerC, wildC, "player", "opponent")...)
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, wildC, playerC, "opponent", "player")...)
	return &BattleStartResult{Battle: b, Events: introEvs}
}

func (bs *BattleService) StartTrainerBattle(ctx context.Context, room *model.Room, ch *model.Character, trainerID string, trainerX, trainerY int) *BattleStartResult {
	tr, ok := bs.cat.Trainers[trainerID]
	if !ok || len(tr.Party) == 0 {
		return nil
	}
	party, err := bs.repo.ListParty(ctx, ch.ID)
	if err != nil || len(party) == 0 {
		return nil
	}
	playerParty, leadIdx := battle.BuildPlayerParty(bs.cat, party)
	if leadIdx < 0 {
		return nil
	}
	playerC := playerParty[leadIdx]

	wm := bs.cat.World.Maps[ch.MapID]
	rolledParty := randomizer.BuildTrainerParty(bs.cat, room.Seed, wm, tr, room.Rules)
	oppMons := make([]*battle.Combatant, 0, len(rolledParty))
	for _, mem := range rolledParty {
		cm := battle.NewTrainerCombatant(bs.cat, battle.TrainerMonSpec{
			Species: mem.Species, Level: mem.Level, IVs: mem.IVs, EVs: mem.EVs,
			Nature: mem.Nature, AbilityID: mem.AbilityID, HeldItemID: mem.HeldItemID,
			IsShiny: mem.IsShiny, Moves: mem.Moves,
		})
		if cm != nil {
			oppMons = append(oppMons, cm)
		}
	}
	if len(oppMons) == 0 {
		return nil
	}
	if err := bs.repo.MarkPokedexSeen(ctx, ch.ID, oppMons[0].Species.SpeciesID); err != nil {
		tracer.Errorf(ctx, "MarkPokedexSeen failed (char=%s species=%d): %v", ch.ID, oppMons[0].Species.SpeciesID, err)
	}

	b := &battle.ActiveBattle{
		ID: uuid.NewString(), RoomID: room.ID, CharacterID: ch.ID, MapID: ch.MapID,
		LastActivityAt: time.Now(),
		IsTrainer:      true, IsGymLeader: tr.IsGymLeader, TrainerID: trainerID,
		TrainerName: tr.ClassName + " " + tr.Name,
		RewardMoney: tr.RewardMoney, BadgeID: tr.BadgeID, BadgeName: tr.BadgeName,
		TrainerParty: oppMons, TrainerIdx: 0, TrainerItems: tr.Items,
		Field: battle.NewBattleField(), Turn: 1,
		PlayerParty: playerParty, ActiveIdx: leadIdx,
		Participants: map[string]bool{playerC.ID: true},
		PlayerMon:    playerC, WildMon: oppMons[0],
		IntroFX: "trainer", IntroX: trainerX, IntroY: trainerY,
	}
	bs.battles.SetBattle(b)

	introEvs := []battle.Event{{Kind: "intro", Text: "¡" + b.TrainerName + " te desafía! Sacó a " + oppMons[0].EffectiveName() + "."}}
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, playerC, oppMons[0], "player", "opponent")...)
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, oppMons[0], playerC, "opponent", "player")...)
	return &BattleStartResult{Battle: b, Events: introEvs}
}

func (bs *BattleService) ExecuteAction(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, in BattleActionInput, rng *rand.Rand) BattleTurnResult {
	b := bs.battles.GetBattle(ch.ID)
	if b == nil || b.ID != in.BattleID {
		return BattleTurnResult{Err: &ServiceError{Code: common.NOT_FOUND_ERROR, Message: "Combate no encontrado"}}
	}
	b.LastActivityAt = time.Now()

	if b.AwaitingForcedSwitch {
		if in.Kind == "run" && b.IsTrainer {
			return BattleTurnResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Elige otro Pokémon de tu equipo para continuar el combate."}}
		}
		if in.Kind != "switch" && in.Kind != "run" {
			return BattleTurnResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "Tu Pokémon se debilitó. Debes elegir un relevo de tu equipo."}}
		}
	}

	b.PlayerMon.ClearTurnVolatiles()
	b.WildMon.ClearTurnVolatiles()

	res := BattleTurnResult{Battle: b, Outcome: OutcomeOngoing}
	switch in.Kind {
	case "run":
		bs.actionRun(ctx, sess, room, ch, b, rng, &res)
	case "switch":
		bs.actionSwitch(ctx, sess, room, ch, b, in.SwitchPokemonID, rng, &res)
	case "item":
		bs.actionUseItem(ctx, sess, room, ch, b, in.ItemID, in.TargetPokemonID, in.TargetMoveSlot, rng, &res)
	case "ball":
		bs.actionThrowBall(ctx, sess, room, ch, b, in.ItemID, rng, &res)
	case "move":
		bs.actionMove(ctx, sess, room, ch, b, in.MoveSlot, in.MegaEvolve, rng, &res)
	default:
		res.Err = &ServiceError{Code: common.INVALID_REQUEST_ERROR, Message: "Acción de combate desconocida"}
	}
	if res.Err != nil {
		return res
	}

	if res.Outcome != OutcomeOngoing {
		res.OldMapID = ch.MapID
		if res.Outcome == OutcomeLost && !b.IsPvP {
			if !room.Rules.Permadeath {
				if err := bs.repo.HealParty(ctx, ch.ID); err != nil {
					tracer.Errorf(ctx, "HealParty after blackout failed (char=%s): %v", ch.ID, err)
				}
			}
			ch.MapID, ch.X, ch.Y, ch.Facing = ch.RespawnMapID, ch.RespawnX, ch.RespawnY, "down"
			ch.Surfing, ch.Biking = false, false
			sess.SetPosition(ch.MapID, ch.X, ch.Y, ch.Facing)
			sess.SetMovementFlags(false, false, false)
			if err := bs.repo.SaveCharacterPosition(ctx, ch); err != nil {
				tracer.Errorf(ctx, "SaveCharacterPosition after blackout failed (char=%s): %v", ch.ID, err)
			}
			res.Respawned = true
		} else if !b.IsPvP {
			for _, pm := range b.PlayerParty {
				if pm != nil {
					bs.persistCombatantState(ctx, pm)
				}
			}
		}
		bs.battles.ClearBattle(ch.ID)
	}
	return res
}

func (bs *BattleService) actionRun(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, rng *rand.Rand, res *BattleTurnResult) {
	if b.IsTrainer && !b.IsPvP {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes huir de un combate contra un entrenador."}
		return
	}
	b.EscapeAttempts++
	escaped, trapMsg := battle.TryEscapeWild(bs.cat, b.PlayerMon, b.WildMon, b.EscapeAttempts, rng)
	if trapMsg != "" {
		b.EscapeAttempts--
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: trapMsg}
		return
	}
	if !escaped {
		res.Events = append(res.Events, battle.Event{Kind: "flee_fail", Side: "player", Text: "¡No conseguiste escapar!"})
		if !b.AwaitingForcedSwitch {
			bs.performOpponentTurn(ctx, sess, room, ch, b, rng, res)
		}
		return
	}
	if !b.IsTrainer && room.Rules.FirstEncounterOnly && !b.RouteLocked && !b.ShinyClauseActive {
		if err := bs.repo.LockRouteEncounter(ctx, ch.ID, b.MapID, b.WildMon.Species.SpeciesID, "fled"); err != nil {
			tracer.Errorf(ctx, "LockRouteEncounter(fled) failed (char=%s map=%s): %v", ch.ID, b.MapID, err)
		} else {
			sess.InvalidateRouteLockCache()
		}
	}
	res.Outcome = OutcomeFled
	res.Events = []battle.Event{{Kind: "flee", Text: "¡Escapaste sin problemas!"}}
}

func (bs *BattleService) actionSwitch(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, pokemonID string, rng *rand.Rand, res *BattleTurnResult) {
	nextIdx := -1
	for i, cm := range b.PlayerParty {
		if cm.ID == pokemonID {
			nextIdx = i
			break
		}
	}
	if nextIdx < 0 || nextIdx == b.ActiveIdx {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "No puedes cambiar a ese Pokémon"}
		return
	}
	next := b.PlayerParty[nextIdx]
	if next.HP <= 0 {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: next.EffectiveName() + " no tiene PS para combatir"}
		return
	}
	wasForced := b.AwaitingForcedSwitch
	b.PlayerMon.ClearSwitchVolatiles()
	bs.persistCombatantState(ctx, b.PlayerMon)
	b.ActiveIdx = nextIdx
	b.PlayerMon = next
	b.AwaitingForcedSwitch = false
	if b.Participants == nil {
		b.Participants = make(map[string]bool)
	}
	b.Participants[next.ID] = true
	res.Events = append(res.Events, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + next.EffectiveName() + "!"})
	res.Events = append(res.Events, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, next, b.WildMon, "player", "opponent")...)
	if next.HP <= 0 {
		bs.resolvePostTurnFaints(ctx, sess, room, ch, b, res)
		return
	}
	if !wasForced {
		bs.performOpponentTurn(ctx, sess, room, ch, b, rng, res)
	}
}

func (bs *BattleService) actionMove(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, mvSlot int, megaEvolve bool, rng *rand.Rand, res *BattleTurnResult) {
	if megaEvolve && room.Rules.MegaEnabled && !b.PlayerMegaUsed {
		if mega := b.PlayerMon.CanMegaEvolve(); mega != nil {
			b.PlayerMon.ApplyMega(mega, bs.cat)
			b.PlayerMegaUsed = true
			res.Events = append(res.Events, battle.Event{Kind: "mega_evolve", Side: "player", Text: fmt.Sprintf("¡%s ha megaevolucionado en %s!", b.PlayerMon.Nickname, b.PlayerMon.EffectiveName())})
		}
	}

	var pMv gamedata.Move
	if !b.PlayerMon.HasUsablePP(bs.cat) {
		pMv = battle.StruggleMove(bs.cat)
	} else {
		if mvSlot < 0 || mvSlot >= len(b.PlayerMon.Moves) {
			mvSlot = 0
		}
		chosen := &b.PlayerMon.Moves[mvSlot]
		if b.PlayerMon.HasChoiceItem(bs.cat) && b.PlayerMon.LockedMoveID != "" && chosen.MoveID != b.PlayerMon.LockedMoveID {
			lockedName := bs.cat.Moves[b.PlayerMon.LockedMoveID].Name
			if lockedName == "" {
				lockedName = b.PlayerMon.LockedMoveID
			}
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: fmt.Sprintf("Tu objeto Elección solo te permite usar %s hasta cambiar de Pokémon.", lockedName)}
			return
		}
		if chosen.PP <= 0 {
			res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: "¡No quedan PP para ese movimiento!"}
			return
		}
		chosen.PP--
		pMv = bs.cat.Moves[chosen.MoveID]
		if b.PlayerMon.HasChoiceItem(bs.cat) {
			b.PlayerMon.LockedMoveID = chosen.MoveID
		}
	}

	if b.IsTrainer {
		if healEv, healed := battle.TryTrainerHealItem(bs.cat, b.TrainerName, b.TrainerItems, b.TrainerItemsUsed, b.WildMon); healed {
			b.TrainerItemsUsed++
			res.Events = append(res.Events, healEv)
			res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
			bs.finishBattleTurn(ctx, sess, room, ch, b, res)
			b.Turn++
			return
		}
	}

	var oMv gamedata.Move
	wSlot := battle.ChooseAIMove(bs.cat, b.WildMon, b.PlayerMon, b.IsTrainer, rng)
	if wSlot < 0 {
		oMv = battle.StruggleMove(bs.cat)
	} else {
		if b.WildMon.Moves[wSlot].PP > 0 {
			b.WildMon.Moves[wSlot].PP--
		}
		oMv = bs.cat.Moves[b.WildMon.Moves[wSlot].MoveID]
		if b.WildMon.HasChoiceItem(bs.cat) {
			b.WildMon.LockedMoveID = b.WildMon.Moves[wSlot].MoveID
		}
	}

	if battle.PlayerGoesFirstWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, pMv, oMv, rng) {
		res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
		if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
			res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", oMv, rng)...)
		}
	} else {
		res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", oMv, rng)...)
		if b.PlayerMon.HP > 0 && b.WildMon.HP > 0 {
			res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
		}
	}
	bs.finishBattleTurn(ctx, sess, room, ch, b, res)
	b.Turn++
}

func (bs *BattleService) performOpponentTurn(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, rng *rand.Rand, res *BattleTurnResult) {
	wSlot := battle.ChooseAIMove(bs.cat, b.WildMon, b.PlayerMon, b.IsTrainer, rng)
	var wMv gamedata.Move
	if wSlot < 0 {
		wMv = battle.StruggleMove(bs.cat)
	} else {
		if b.WildMon.Moves[wSlot].PP > 0 {
			b.WildMon.Moves[wSlot].PP--
		}
		wMv = bs.cat.Moves[b.WildMon.Moves[wSlot].MoveID]
		if b.WildMon.HasChoiceItem(bs.cat) {
			b.WildMon.LockedMoveID = b.WildMon.Moves[wSlot].MoveID
		}
	}
	res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", wMv, rng)...)
	bs.finishBattleTurn(ctx, sess, room, ch, b, res)
	b.Turn++
}

func (bs *BattleService) finishBattleTurn(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, res *BattleTurnResult) {
	if b.PlayerMon.HP > 0 && b.WildMon.HP > 0 {
		res.Events = append(res.Events, battle.ApplyEndOfTurnEffects(bs.cat, b.PlayerMon, b.WildMon, "player", "opponent")...)
	}
	if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
		res.Events = append(res.Events, battle.ApplyEndOfTurnEffects(bs.cat, b.WildMon, b.PlayerMon, "opponent", "player")...)
	}
	res.Events = append(res.Events, battle.TickFieldEndOfTurn(b.Field, b.PlayerMon, b.WildMon)...)
	bs.resolvePostTurnFaints(ctx, sess, room, ch, b, res)
}
