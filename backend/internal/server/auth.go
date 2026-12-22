package server

import (
	"net/http"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/auth"
	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

type credentialsRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) issueSessionTokens(w http.ResponseWriter, r *http.Request, status int, user *model.User) {
	tokens, refreshExpiry, err := s.Auth.GenerateAuthToken(user.ID, user.Username, user.Role)
	if err != nil {
		common.WriteErrorResponse(w, common.INTERNAL_ERROR)
		return
	}
	if err := s.Service.CreateSession(r.Context(), user.ID, auth.HashToken(tokens.RefreshToken), refreshExpiry.Unix()); err != nil {
		writeServiceError(w, r, err, "User not found")
		return
	}
	common.WriteObjectResponse(w, status, map[string]any{
		"user":  user,
		"token": tokens,
	})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if code, msg := validateCredentials(req.Username, req.Password); code != 0 {
		common.WriteErrorMessage(w, code, msg)
		return
	}
	user, err := s.Service.Register(r.Context(), strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		writeServiceError(w, r, err, "User not found")
		return
	}
	s.issueSessionTokens(w, r, http.StatusCreated, user)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if code, msg := validateCredentials(req.Username, req.Password); code != 0 {
		common.WriteErrorMessage(w, code, msg)
		return
	}
	user, err := s.Service.Login(r.Context(), strings.TrimSpace(req.Username), req.Password)
	if err != nil {
		writeServiceError(w, r, err, "User not found")
		return
	}
	s.issueSessionTokens(w, r, http.StatusOK, user)
}

func (s *Server) refreshToken(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	raw := strings.TrimSpace(req.RefreshToken)
	if raw == "" {
		common.WriteErrorResponse(w, common.MISSING_FIELDS_ERROR)
		return
	}
	if _, err := s.Auth.ValidateRefreshToken(raw); err != nil {
		common.WriteErrorResponse(w, common.INVALID_CREDENTIALS_ERROR)
		return
	}
	hash := auth.HashToken(raw)
	user, err := s.Service.ValidateSession(r.Context(), hash)
	if err != nil {
		writeServiceError(w, r, err, "User not found")
		return
	}
	if err := s.Service.RevokeSession(r.Context(), hash); err != nil {
		writeServiceError(w, r, err, "User not found")
		return
	}
	s.issueSessionTokens(w, r, http.StatusOK, user)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if raw := strings.TrimSpace(req.RefreshToken); raw != "" {
		if err := s.Service.RevokeSession(r.Context(), auth.HashToken(raw)); err != nil {
			writeServiceError(w, r, err, "Session not found")
			return
		}
	}
	common.WriteSuccessResponse(w, http.StatusOK, "Logged out")
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	claims, ok := claimsFromRequest(r)
	if !ok {
		common.WriteErrorResponse(w, common.ACCESS_DENIED_ERROR)
		return
	}
	user, err := s.Service.GetUser(r.Context(), claims.UserId)
	if err != nil {
		writeServiceError(w, r, err, "User not found")
		return
	}
	common.WriteObjectResponse(w, http.StatusOK, user)
}
