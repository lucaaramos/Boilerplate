package users

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/lucaaramos/boilerplate/backend/internal/platform/middleware"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/response"
)

// Handler translates HTTP requests into users Service calls and formats responses.
// It contains zero business logic.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new users Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{
		service: service,
		log:     log,
	}
}

func (h *Handler) RegisterDeviceToken(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user")
		return
	}

	var req RegisterDeviceTokenRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "invalid request payload")
		return
	}

	res, err := h.service.RegisterDeviceToken(r.Context(), userID, req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *Handler) DeleteDeviceToken(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user")
		return
	}

	var req DeleteDeviceTokenRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "invalid request payload")
		return
	}

	if err := h.service.DeleteDeviceToken(r.Context(), userID, req); err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"status": "deleted",
	})
}

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidPushToken):
		response.Error(w, http.StatusBadRequest, "INVALID_PUSH_TOKEN", err.Error())
	case errors.Is(err, ErrInvalidPlatform):
		response.Error(w, http.StatusBadRequest, "INVALID_PLATFORM", err.Error())
	default:
		h.log.Error("unhandled users error", slog.Any("error", err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
