package service

import (
	"context"
	"math/rand"
	"sort"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
)

// ResolveStoryTrainerID resolves either a literal TRAINER_* ID or a RIVAL_<LOC> template
// (e.g. RIVAL_ROUTE_103 -> TRAINER_MAY_ROUTE_103_TREECKO / TRAINER_BRENDAN_ROUTE_103_MUDKIP)
// based on character avatar base and starter species (with deterministic Randomlocke fallback).
func ResolveStoryTrainerID(cat *gamedata.Catalog, rawID string, ch *model.Character, starterSpeciesID int) string {
	if cat == nil || rawID == "" {
		return rawID
	}
	if _, ok := cat.Trainers[rawID]; ok {
		return rawID
	}
	if !strings.HasPrefix(rawID, "RIVAL_") {
		return rawID
	}

	loc := strings.TrimPrefix(rawID, "RIVAL_")
	rivalName := "MAY"
	if ch != nil && strings.EqualFold(ch.AvatarStyle.Base, "may") {
		rivalName = "BRENDAN"
	}

	suffix := ""
	switch starterSpeciesID {
	case 252, 253, 254:
		suffix = "TREECKO"
	case 255, 256, 257:
		suffix = "TORCHIC"
	case 258, 259, 260:
		suffix = "MUDKIP"
	default:
		fallbacks := []string{"TREECKO", "TORCHIC", "MUDKIP"}
		idx := starterSpeciesID
		if idx < 0 {
			idx = -idx
		}
		suffix = fallbacks[idx%3]
	}

	candidates := []string{
		"TRAINER_" + rivalName + "_" + loc + "_" + suffix,
		"TRAINER_MAY_" + loc + "_" + suffix,
		"TRAINER_BRENDAN_" + loc + "_" + suffix,
		"TRAINER_MAY_" + loc + "_TREECKO",
	}
	for _, cand := range candidates {
		if _, ok := cat.Trainers[cand]; ok {
			return cand
		}
	}
	return rawID
}

// CompleteStoryEvent idempotently grants items/Pokémon and sets character_flags for a StoryEventSpec.
// Returns (dialogAfter, granted). If all SetFlags are already > 0, no rewards are duplicated and granted=false.
func CompleteStoryEvent(
	ctx context.Context,
	repo Service,
	cat *gamedata.Catalog,
	sess PlayerSession,
	ch *model.Character,
	ev *gamedata.StoryEventSpec,
	rng *rand.Rand,
) (string, bool) {
	if ev == nil || ch == nil || repo == nil {
		return "", false
	}

	if len(ev.SetFlags) > 0 {
		flags, err := repo.ListFlags(ctx, ch.ID)
		if err == nil {
			allSet := true
			for _, f := range ev.SetFlags {
				if flags[f] <= 0 {
					allSet = false
					break
				}
			}
			if allSet {
				return "", false
			}
		}
	}

	if len(ev.RewardItems) > 0 {
		keys := make([]string, 0, len(ev.RewardItems))
		for k := range ev.RewardItems {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, itemID := range keys {
			qty := ev.RewardItems[itemID]
			if qty <= 0 {
				continue
			}
			if err := repo.GrantItem(ctx, ch.ID, itemID, qty); err != nil {
				tracer.Errorf(ctx, "CompleteStoryEvent GrantItem(%s x%d) failed (char=%s event=%s): %v", itemID, qty, ch.ID, ev.EventID, err)
			}
		}
	}

	if ev.RewardSpecies > 0 && cat != nil {
		if sp := cat.SpeciesByID[ev.RewardSpecies]; sp != nil {
			lvl := ev.RewardLevel
			if lvl < 1 {
				lvl = 5
			}
			isShiny := rng != nil && rng.Intn(4096) == 0
			cm := battle.NewStaticCombatant(cat, sp, lvl, isShiny, 0, rng)
			gift := &model.PokemonInstance{
				SpeciesID:   cm.Species.SpeciesID,
				Nickname:    cm.Nickname,
				Level:       cm.Level,
				HP:          cm.HP,
				MaxHP:       cm.MaxHP,
				Friendship:  70,
				IVHP:        cm.IVs.HP,
				IVAtk:       cm.IVs.Atk,
				IVDef:       cm.IVs.Def,
				IVSpAtk:     cm.IVs.SpAtk,
				IVSpDef:     cm.IVs.SpDef,
				IVSpd:       cm.IVs.Spd,
				AbilityID:   cm.AbilityID,
				AbilitySlot: cm.AbilitySlot,
				Nature:      cm.Nature,
				Gender:      cm.Gender,
				IsShiny:     cm.IsShiny,
				Status:      "none",
				BallItemID:  "ITEM_POKE_BALL",
			}
			for _, mv := range cm.Moves {
				gift.Moves = append(gift.Moves, model.PokemonMove{
					Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP,
				})
			}
			if err := repo.SaveCaughtPokemon(ctx, ch.ID, ch.MapID, gift); err != nil {
				tracer.Errorf(ctx, "CompleteStoryEvent SaveCaughtPokemon(%d) failed (char=%s event=%s): %v", sp.SpeciesID, ch.ID, ev.EventID, err)
			}
		}
	}

	for _, fk := range ev.SetFlags {
		if fk == "" {
			continue
		}
		if err := repo.SetFlag(ctx, ch.ID, fk, 1); err != nil {
			tracer.Errorf(ctx, "CompleteStoryEvent SetFlag(%s) failed (char=%s event=%s): %v", fk, ch.ID, ev.EventID, err)
		}
	}
	if sess != nil {
		sess.InvalidateFlagsCache()
	}

	return ev.DialogAfter, true
}

func resolvePlayerStarterSpeciesID(ctx context.Context, repo Service, charID string) int {
	party, err := repo.ListParty(ctx, charID)
	if err != nil || len(party) == 0 {
		return 0
	}
	return party[0].SpeciesID
}
