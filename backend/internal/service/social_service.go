package service

import (
	"context"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/realtime"
	"github.com/F4nk1/pokemno/backend/internal/world"
)

// PokedexSummary aggregates a character's Pokédex rows and counts.
type PokedexSummary struct {
	Rows        []model.PokedexEntry
	TotalSeen   int
	TotalCaught int
	TotalShiny  int
}

// TrainerProfileSummary aggregates trainer card counters and badges.
type TrainerProfileSummary struct {
	Badges      []string
	SeenCount   int
	CaughtCount int
	ShinyCount  int
}

// PCStateSnapshot holds party, boxes, and graveyard lists.
type PCStateSnapshot struct {
	Party     []model.PokemonInstance
	Boxes     []model.PokemonInstance
	Graveyard []model.PokemonInstance
}

// SocialService encapsulates PC access/storage, Pokédex, Trainer Profile, chat, feed, starter choice, avatar updates, and overworld item/shop management.
type SocialService struct {
	repo Service
	cat  *gamedata.Catalog
	hub  *realtime.Hub
}

func NewSocialService(repo Service, cat *gamedata.Catalog, hub *realtime.Hub) *SocialService {
	return &SocialService{repo: repo, cat: cat, hub: hub}
}

func (s *SocialService) CanUsePC(ch *model.Character) bool {
	if s.hub.GetBattle(ch.ID) != nil || s.hub.GetPvpMatch(ch.ID) != nil {
		return false
	}
	return world.CanUsePCAt(s.cat, ch.MapID, ch.X, ch.Y)
}

func (s *SocialService) LoadPCState(ctx context.Context, characterID string) PCStateSnapshot {
	party, _ := s.repo.ListParty(ctx, characterID)
	boxes, _ := s.repo.ListPC(ctx, characterID)
	grave, _ := s.repo.ListGraveyard(ctx, characterID)
	return PCStateSnapshot{Party: party, Boxes: boxes, Graveyard: grave}
}

func (s *SocialService) DepositPokemon(ctx context.Context, ch *model.Character, pokemonID string) *ServiceError {
	if !s.CanUsePC(ch) {
		return &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes usar el PC aquí o durante un combate."}
	}
	if err := s.repo.DepositToPC(ctx, ch.ID, pokemonID); err != nil {
		return &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}
	}
	return nil
}

func (s *SocialService) WithdrawPokemon(ctx context.Context, ch *model.Character, pokemonID string) *ServiceError {
	if !s.CanUsePC(ch) {
		return &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes usar el PC aquí o durante un combate."}
	}
	if err := s.repo.WithdrawFromPC(ctx, ch.ID, pokemonID); err != nil {
		return &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}
	}
	return nil
}

func (s *SocialService) ReleasePokemon(ctx context.Context, ch *model.Character, pokemonID string) *ServiceError {
	if s.hub.GetBattle(ch.ID) != nil || s.hub.GetPvpMatch(ch.ID) != nil {
		return &ServiceError{Code: common.CONFLICT_ERROR, Message: "No puedes liberar Pokémon en combate."}
	}
	if err := s.repo.ReleasePokemon(ctx, ch.ID, pokemonID); err != nil {
		return &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}
	}
	return nil
}

func (s *SocialService) GetPokedexSummary(ctx context.Context, characterID string) PokedexSummary {
	rows, _ := s.repo.GetPokedex(ctx, characterID)
	out := PokedexSummary{Rows: rows}
	for _, r := range rows {
		if r.Seen {
			out.TotalSeen++
		}
		if r.Caught {
			out.TotalCaught++
		}
		if r.ShinyCaught {
			out.TotalShiny++
		}
	}
	return out
}

func (s *SocialService) GetTrainerProfile(ctx context.Context, ch *model.Character) TrainerProfileSummary {
	badges, _ := s.repo.ListBadges(ctx, ch.ID)
	dex := s.GetPokedexSummary(ctx, ch.ID)
	return TrainerProfileSummary{
		Badges:      badges,
		SeenCount:   dex.TotalSeen,
		CaughtCount: dex.TotalCaught,
		ShinyCount:  dex.TotalShiny,
	}
}

func (s *SocialService) SaveChat(ctx context.Context, roomID, characterID, mapID, raw string) (string, bool) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", false
	}
	if len([]rune(text)) > 200 {
		text = string([]rune(text)[:200])
	}
	_ = s.repo.SaveChatMessage(ctx, roomID, characterID, "global", mapID, text)
	return text, true
}

func (s *SocialService) ChooseStarter(ctx context.Context, room *model.Room, ch *model.Character, slot int) (*model.PokemonInstance, *ServiceError) {
	mon, err := s.repo.ChooseStarter(ctx, room, ch, slot)
	if err != nil {
		return nil, &ServiceError{Code: common.UNPROCESSABLE_ERROR, Message: err.Error()}
	}
	return mon, nil
}

func (s *SocialService) UpdateAvatar(ctx context.Context, ch *model.Character, style model.AvatarStyle) *ServiceError {
	if err := s.repo.UpdateAvatarStyle(ctx, ch, style); err != nil {
		return &ServiceError{Code: common.DATABASE_ERROR, Message: "No se pudo guardar el avatar"}
	}
	return nil
}
