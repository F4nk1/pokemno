package server

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

func TestPokemonViewUsesPersistedFriendship(t *testing.T) {
	cat, err := gamedata.Load("../../data")
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	srv := &Server{Catalog: cat}

	// Non-default persisted friendship must be surfaced in PokemonView (not hardcoded 70).
	mon := &model.PokemonInstance{
		ID: "mon-1", SpeciesID: 133, Nickname: "Eevee",
		Level: 20, HP: 55, MaxHP: 55, Friendship: 220,
		AbilityID: "ABILITY_RUN_AWAY", Nature: "Seria", Gender: "male", Status: "none",
	}
	v := srv.toPokemonViewFromModel(mon)
	if v.Friendship != 220 {
		t.Fatalf("expected PokemonView.Friendship=220, got %d", v.Friendship)
	}

	// Combatant constructed from model must preserve friendship and expose it in toCombatantView.
	cm := battle.FromModel(cat, mon)
	if cm == nil || cm.Friendship != 220 {
		t.Fatalf("expected Combatant.Friendship=220, got %+v", cm)
	}
	cv := srv.toCombatantView(cm)
	if cv.Friendship != 220 {
		t.Fatalf("expected combatant PokemonView.Friendship=220, got %d", cv.Friendship)
	}

	// Fallback to 70 only when Friendship <= 0.
	zeroMon := &model.PokemonInstance{
		ID: "mon-2", SpeciesID: 133, Nickname: "Eevee",
		Level: 5, HP: 20, MaxHP: 20, Friendship: 0,
		AbilityID: "ABILITY_RUN_AWAY", Nature: "Seria", Gender: "male", Status: "none",
	}
	zv := srv.toPokemonViewFromModel(zeroMon)
	if zv.Friendship != 70 {
		t.Fatalf("expected fallback Friendship=70 when model Friendship<=0, got %d", zv.Friendship)
	}
}
