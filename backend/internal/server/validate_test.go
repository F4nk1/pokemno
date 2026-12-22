package server

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/model"
)

func TestValidationHelpers(t *testing.T) {
	if code, _ := validateCredentials("ash", "secret123"); code != 0 {
		t.Fatalf("expected valid credentials, got code %d", code)
	}
	if code, _ := validateCredentials("ab", "secret123"); code == 0 {
		t.Fatal("expected short username to fail")
	}
	if code, _ := validateCreateRoom("Liga Amigos", "SEED-1", 10, model.DefaultRoomRules()); code != 0 {
		t.Fatalf("expected valid room, got code %d", code)
	}
	badRules := model.DefaultRoomRules()
	badRules.MaxGeneration = 10
	if code, _ := validateCreateRoom("Liga Amigos", "SEED-1", 10, badRules); code == 0 {
		t.Fatal("expected invalid maxGeneration to fail")
	}
}
