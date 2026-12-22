package server

import (
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

func validateCredentials(username, password string) (int, string) {
	u := strings.TrimSpace(username)
	if u == "" || password == "" {
		return common.MISSING_FIELDS_ERROR, "username and password are required"
	}
	if len(u) < 3 || len(u) > 24 {
		return common.INVALID_REQUEST_ERROR, "username must contain between 3 and 24 characters"
	}
	if len(password) < 6 || len(password) > 128 {
		return common.INVALID_REQUEST_ERROR, "password must contain between 6 and 128 characters"
	}
	return 0, ""
}

func validateCreateRoom(name, seed string, maxPlayers int, rules model.RoomRules) (int, string) {
	n := strings.TrimSpace(name)
	if n == "" {
		return common.MISSING_FIELDS_ERROR, "name is required"
	}
	if len(n) < 2 || len(n) > 48 {
		return common.INVALID_REQUEST_ERROR, "name must contain between 2 and 48 characters"
	}
	if len(strings.TrimSpace(seed)) > 64 {
		return common.INVALID_REQUEST_ERROR, "seed must be at most 64 characters"
	}
	if maxPlayers < 1 || maxPlayers > 50 {
		return common.INVALID_REQUEST_ERROR, "maxPlayers must be between 1 and 50"
	}
	if err := rules.Validate(); err != nil {
		return common.INVALID_REQUEST_ERROR, err.Error()
	}
	return 0, ""
}
