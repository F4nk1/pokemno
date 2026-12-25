package service

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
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
	// Active Repel suppresses land & surf wild encounters strictly below the party lead's level (Gen 3-8 rule).
	if ch.RepelSteps > 0 && (kind == "land" || kind == "water") && roll.Level < party[0].Level {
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
	isFish := kind == "fish" || strings.HasPrefix(kind, "fish_")
	if isFish {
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
	b.Field.PlayerParty = playerParty
	b.Field.OpponentParty = []*battle.Combatant{wildC}
	bs.battles.SetBattle(b)

	introMsg := "¡Un " + wildC.EffectiveName() + " salvaje apareció!"
	if isFish {
		introMsg = "¡Picó un " + wildC.EffectiveName() + " salvaje!"
	} else if kind == "rock_smash" {
		introMsg = "¡Un " + wildC.EffectiveName() + " salió de entre las rocas!"
	}
	introEvs := []battle.Event{{Kind: "intro", Text: introMsg}}
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, playerC, wildC, "player", "opponent")...)
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, wildC, playerC, "opponent", "player")...)
	return &BattleStartResult{Battle: b, Events: introEvs}
}

func (bs *BattleService) StartStaticBattle(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, npc *gamedata.MapNPC, rng *rand.Rand) *BattleStartResult {
	if npc == nil || npc.StaticEncounter == nil {
		return nil
	}
	spec := npc.StaticEncounter
	sp := bs.cat.SpeciesByID[spec.SpeciesID]
	if room.Rules.RandomizeWild && spec.AllowRandomize && len(bs.cat.SpeciesList) > 0 {
		detRng := randomizer.NewSeededRNG(room.Seed, "static_encounter", spec.DefeatedFlag)
		cands := make([]*gamedata.Species, 0, len(bs.cat.SpeciesList))
		for i := range bs.cat.SpeciesList {
			cand := &bs.cat.SpeciesList[i]
			if cand.Generation <= room.Rules.MaxGeneration {
				cands = append(cands, cand)
			}
		}
		if len(cands) > 0 {
			sp = cands[detRng.Intn(len(cands))]
		}
	}
	if sp == nil {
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
	isShiny := rng.Intn(4096) == 0
	wildC := battle.NewStaticCombatant(bs.cat, sp, spec.Level, isShiny, spec.GuaranteedIV31, rng)
	if err := bs.repo.MarkPokedexSeen(ctx, ch.ID, sp.SpeciesID); err != nil {
		tracer.Errorf(ctx, "MarkPokedexSeen(static) failed (char=%s species=%d): %v", ch.ID, sp.SpeciesID, err)
	}

	if dirty, _ := sess.PositionDirty(); dirty {
		if err := bs.repo.SaveCharacterPosition(ctx, ch); err != nil {
			tracer.Errorf(ctx, "SaveCharacterPosition(static_start) failed (char=%s): %v", ch.ID, err)
		} else {
			sess.MarkPositionSaved(time.Now())
		}
	}

	b := &battle.ActiveBattle{
		ID: uuid.NewString(), RoomID: room.ID, CharacterID: ch.ID, MapID: ch.MapID,
		EncounterKind:      "static",
		StaticDefeatedFlag: spec.DefeatedFlag,
		LastActivityAt:     time.Now(),
		RouteLocked:        false,
		ShinyClauseActive:  room.Rules.ShinyClause && isShiny,
		Turn:               1,
		Field:              battle.NewBattleField(),
		PlayerParty:        playerParty, ActiveIdx: leadIdx,
		Participants: map[string]bool{playerC.ID: true},
		PlayerMon:    playerC, WildMon: wildC,
		IntroFX: "wild", IntroX: npc.X, IntroY: npc.Y,
	}
	b.Field.PlayerParty = playerParty
	b.Field.OpponentParty = []*battle.Combatant{wildC}
	bs.battles.SetBattle(b)

	introMsg := spec.IntroDialog
	if introMsg == "" {
		introMsg = "¡Un " + wildC.EffectiveName() + " salvaje te desafía!"
	}
	introEvs := []battle.Event{{Kind: "intro", Text: introMsg}}
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, playerC, wildC, "player", "opponent")...)
	introEvs = append(introEvs, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, wildC, playerC, "opponent", "player")...)
	return &BattleStartResult{Battle: b, Events: introEvs}
}

func (bs *BattleService) StartStoryTrainerBattle(ctx context.Context, room *model.Room, ch *model.Character, ev *gamedata.StoryEventSpec, trainerX, trainerY int) *BattleStartResult {
	if ev == nil || ev.TrainerID == "" {
		return nil
	}
	starterSpeciesID := resolvePlayerStarterSpeciesID(ctx, bs.repo, ch.ID)
	resolvedID := ResolveStoryTrainerID(bs.cat, ev.TrainerID, ch, starterSpeciesID)
	started := bs.StartTrainerBattle(ctx, room, ch, resolvedID, trainerX, trainerY)
	if started == nil || started.Battle == nil {
		return nil
	}
	started.Battle.PendingStoryEventID = ev.EventID
	return started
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
		AITier: battle.ResolveTrainerAITier(&tr),
		Field:  battle.NewBattleField(), Turn: 1,
		PlayerParty: playerParty, ActiveIdx: leadIdx,
		Participants: map[string]bool{playerC.ID: true},
		PlayerMon:    playerC, WildMon: oppMons[0],
		IntroFX: "trainer", IntroX: trainerX, IntroY: trainerY,
	}
	b.Field.PlayerParty = playerParty
	b.Field.OpponentParty = oppMons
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
			msg := "Tu Pokémon se debilitó. Debes elegir un relevo de tu equipo."
			if b.PlayerMon != nil && b.PlayerMon.HP > 0 {
				msg = "Debes elegir un relevo de tu equipo."
			}
			return BattleTurnResult{Err: &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: msg}}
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
	if !b.IsTrainer && b.StaticDefeatedFlag == "" && room.Rules.FirstEncounterOnly && !b.RouteLocked && !b.ShinyClauseActive {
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

	pMv, errMsg := battle.ResolveTurnMove(bs.cat, b.PlayerMon, mvSlot)
	if errMsg != "" {
		res.Err = &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: errMsg}
		return
	}

	if b.IsTrainer {
		if healEv, healed := battle.TryTrainerHealItem(bs.cat, b.TrainerName, b.TrainerItems, b.TrainerItemsUsed, b.WildMon); healed {
			b.TrainerItemsUsed++
			b.AISwitchStreak = 0
			res.Events = append(res.Events, healEv)
			res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
			bs.finishBattleTurn(ctx, sess, room, ch, b, res)
			b.Turn++
			return
		}
		if swIdx := battle.ChooseAITacticalSwitch(bs.cat, b.Field, b.TrainerParty, b.TrainerIdx, b.PlayerMon, b.AITier, b.AISwitchStreak); swIdx >= 0 {
			bs.executeTrainerSwitch(ctx, ch, b, swIdx, res)
			b.AISwitchStreak++
			if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
				res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
			}
			bs.finishBattleTurn(ctx, sess, room, ch, b, res)
			b.Turn++
			return
		}
	}

	b.AISwitchStreak = 0
	benchAlive := bs.aliveTrainerBenchCount(b)
	var oMv gamedata.Move
	wSlot := battle.ChooseAIMoveWithContext(bs.cat, b.Field, b.WildMon, b.PlayerMon, b.AITier, benchAlive, rng)
	if wSlot < 0 && !b.WildMon.MustRecharge && b.WildMon.ChargingMoveID == "" {
		oMv = battle.StruggleMove(bs.cat)
	} else {
		oMv, _ = battle.ResolveTurnMove(bs.cat, b.WildMon, wSlot)
	}

	if battle.PlayerGoesFirstWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, pMv, oMv, rng) {
		res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
		if b.WildMon.HP > 0 && b.PlayerMon.HP > 0 {
			res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", oMv, rng)...)
			bs.tryTrainerPivot(ctx, ch, b, res)
		}
	} else {
		res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.WildMon, b.PlayerMon, "opponent", "player", oMv, rng)...)
		bs.tryTrainerPivot(ctx, ch, b, res)
		if b.PlayerMon.HP > 0 && b.WildMon.HP > 0 {
			res.Events = append(res.Events, battle.ExecuteMoveTurnWithField(bs.cat, b.Field, b.PlayerMon, b.WildMon, "player", "opponent", pMv, rng)...)
		}
	}
	bs.finishBattleTurn(ctx, sess, room, ch, b, res)
	b.Turn++
}

func (bs *BattleService) aliveTrainerBenchCount(b *battle.ActiveBattle) int {
	if !b.IsTrainer {
		return 0
	}
	cnt := 0
	for i, cm := range b.TrainerParty {
		if i != b.TrainerIdx && cm != nil && cm.HP > 0 {
			cnt++
		}
	}
	return cnt
}

func (bs *BattleService) executeTrainerSwitch(ctx context.Context, ch *model.Character, b *battle.ActiveBattle, nextIdx int, res *BattleTurnResult) {
	if nextIdx < 0 || nextIdx >= len(b.TrainerParty) || nextIdx == b.TrainerIdx || b.TrainerParty[nextIdx] == nil || b.TrainerParty[nextIdx].HP <= 0 {
		return
	}
	oldName := b.WildMon.EffectiveName()
	b.WildMon.ClearSwitchVolatiles()
	b.TrainerIdx = nextIdx
	b.WildMon = b.TrainerParty[nextIdx]
	if err := bs.repo.MarkPokedexSeen(ctx, ch.ID, b.WildMon.Species.SpeciesID); err != nil {
		tracer.Errorf(ctx, "MarkPokedexSeen(switch) failed (char=%s species=%d): %v", ch.ID, b.WildMon.Species.SpeciesID, err)
	}
	res.Events = append(res.Events, battle.Event{
		Kind: "send_out", Side: "opponent",
		Text: fmt.Sprintf("¡%s retiró a %s y sacó a %s!", b.TrainerName, oldName, b.WildMon.EffectiveName()),
	})
	if b.PlayerMon != nil && b.PlayerMon.HP > 0 {
		res.Events = append(res.Events, battle.ApplySwitchInHazardsAndAbilities(bs.cat, b.Field, b.WildMon, b.PlayerMon, "opponent", "player")...)
	}
}

func (bs *BattleService) tryTrainerPivot(ctx context.Context, ch *model.Character, b *battle.ActiveBattle, res *BattleTurnResult) {
	if !b.IsTrainer || b.WildMon == nil || !b.WildMon.PendingPivot || b.WildMon.HP <= 0 {
		return
	}
	b.WildMon.PendingPivot = false
	nextIdx := battle.ChooseBestTrainerSwitchAfterKO(bs.cat, b.Field, b.TrainerParty, b.TrainerIdx, b.PlayerMon, b.AITier)
	if nextIdx < 0 {
		return
	}
	bs.executeTrainerSwitch(ctx, ch, b, nextIdx, res)
}

func (bs *BattleService) performOpponentTurn(ctx context.Context, sess PlayerSession, room *model.Room, ch *model.Character, b *battle.ActiveBattle, rng *rand.Rand, res *BattleTurnResult) {
	b.AISwitchStreak = 0
	wSlot := battle.ChooseAIMoveWithContext(bs.cat, b.Field, b.WildMon, b.PlayerMon, b.AITier, bs.aliveTrainerBenchCount(b), rng)
	var wMv gamedata.Move
	if wSlot < 0 && !b.WildMon.MustRecharge && b.WildMon.ChargingMoveID == "" {
		wMv = battle.StruggleMove(bs.cat)
	} else {
		wMv, _ = battle.ResolveTurnMove(bs.cat, b.WildMon, wSlot)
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
