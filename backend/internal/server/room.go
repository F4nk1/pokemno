package server

import (
	"net/http"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

type createRoomRequest struct {
	Name       string           `json:"name"`
	Seed       string           `json:"seed"`
	MaxPlayers int              `json:"maxPlayers"`
	Rules      *model.RoomRules `json:"rules,omitempty"`
}

func (s *Server) listRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := s.Service.ListOpenRooms(r.Context())
	if err != nil {
		writeServiceError(w, r, err, "Room not found")
		return
	}
	common.WriteObjectResponse(w, http.StatusOK, map[string]any{"rooms": rooms})
}

func (s *Server) createRoom(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromRequest(r)
	if !ok {
		common.WriteErrorResponse(w, common.ACCESS_DENIED_ERROR)
		return
	}
	var req createRoomRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	maxPlayers := req.MaxPlayers
	if maxPlayers == 0 {
		maxPlayers = 10
	}
	rules := model.DefaultRoomRules()
	if req.Rules != nil {
		rules = *req.Rules
	}
	if code, msg := validateCreateRoom(req.Name, req.Seed, maxPlayers, rules); code != 0 {
		common.WriteErrorMessage(w, code, msg)
		return
	}

	roomInput := &model.Room{
		Name:       strings.TrimSpace(req.Name),
		Seed:       strings.TrimSpace(req.Seed),
		Rules:      rules,
		MaxPlayers: maxPlayers,
		CreatedBy:  &claims.UserId,
	}
	created, err := s.Service.CreateRoom(r.Context(), roomInput)
	if err != nil {
		writeServiceError(w, r, err, "Room not found")
		return
	}
	common.WriteObjectResponse(w, http.StatusCreated, created)
}

func (s *Server) joinRoom(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromRequest(r)
	if !ok {
		common.WriteErrorResponse(w, common.ACCESS_DENIED_ERROR)
		return
	}
	roomId, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	room, ch, err := s.Service.JoinRoom(r.Context(), claims.UserId, roomId)
	if err != nil {
		writeServiceError(w, r, err, "Room not found")
		return
	}
	common.WriteObjectResponse(w, http.StatusOK, map[string]any{
		"room":      room,
		"character": ch,
	})
}

func (s *Server) joinRoomByCode(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromRequest(r)
	if !ok {
		common.WriteErrorResponse(w, common.ACCESS_DENIED_ERROR)
		return
	}
	code := strings.TrimSpace(muxVars(r, "code"))
	if len(code) < 4 || len(code) > 16 {
		common.WriteErrorMessage(w, common.INVALID_REQUEST_ERROR, "Código de sala inválido")
		return
	}
	room, ch, err := s.Service.JoinRoomByCode(r.Context(), claims.UserId, code)
	if err != nil {
		writeServiceError(w, r, err, "Sala no encontrada")
		return
	}
	common.WriteObjectResponse(w, http.StatusOK, map[string]any{
		"room":      room,
		"character": ch,
	})
}
