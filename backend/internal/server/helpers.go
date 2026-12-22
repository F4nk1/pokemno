package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/F4nk1/pokemno/backend/internal/common"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/service"
	"github.com/F4nk1/pokemno/backend/internal/tracer"
)

const maxJSONBodyBytes = 1 << 20 // 1 MB

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		tracer.Warnf(r.Context(), "Invalid JSON payload: %s", err)
		common.WriteErrorResponse(w, common.INVALID_REQUEST_ERROR)
		return false
	}
	return true
}

func parseUUIDParam(w http.ResponseWriter, r *http.Request, param string) (string, bool) {
	raw := mux.Vars(r)[param]
	if _, err := uuid.Parse(raw); err != nil {
		tracer.Warnf(r.Context(), "Invalid UUID path parameter '%s': %s", param, raw)
		common.WriteErrorMessage(w, common.INVALID_REQUEST_ERROR, "Invalid identifier")
		return "", false
	}
	return raw, true
}

func muxVars(r *http.Request, key string) string {
	return mux.Vars(r)[key]
}

func claimsFromRequest(r *http.Request) (*model.Claims, bool) {
	c, ok := r.Context().Value(common.UserContextKey).(*model.Claims)
	return c, ok && c != nil
}

func writeServiceError(w http.ResponseWriter, r *http.Request, err error, notFoundMsg string) {
	ctx := r.Context()
	switch {
	case errors.Is(err, service.ErrNotFound):
		common.WriteErrorMessage(w, common.NOT_FOUND_ERROR, notFoundMsg)
	case errors.Is(err, service.ErrAlreadyExists):
		common.WriteErrorResponse(w, common.ALREADY_EXISTS_ERROR)
	case errors.Is(err, service.ErrConflict):
		common.WriteErrorMessage(w, common.CONFLICT_ERROR, err.Error())
	case errors.Is(err, service.ErrUnprocessable):
		common.WriteErrorMessage(w, common.UNPROCESSABLE_ERROR, err.Error())
	case errors.Is(err, service.ErrInvalidInput):
		common.WriteErrorResponse(w, common.INVALID_REQUEST_ERROR)
	case errors.Is(err, service.ErrInvalidCredentials):
		common.WriteErrorResponse(w, common.INVALID_CREDENTIALS_ERROR)
	case errors.Is(err, service.ErrInactiveUser):
		common.WriteErrorResponse(w, common.ACCOUNT_INACTIVE_ERROR)
	default:
		tracer.Errorf(ctx, "Database/service error: %s", err)
		common.WriteErrorResponse(w, common.DATABASE_ERROR)
	}
}
