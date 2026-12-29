package billing

import (
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/lucaaramos/boilerplate/backend/internal/platform/response"
)

const maxWebhookBodyBytes = 1 << 20 // 1 MiB

// Handler translates HTTP webhook requests into billing Service calls.
type Handler struct {
	service *Service
	log     *slog.Logger
}

// NewHandler creates a new billing Handler.
func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{
		service: service,
		log:     log,
	}
}

func (h *Handler) HandleRevenueCatWebhook(w http.ResponseWriter, r *http.Request) {
	if !h.service.VerifyAuthorization(r.Header.Get("Authorization")) {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid webhook authorization")
		return
	}

	rawBody, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_BODY", "failed to read request body")
		return
	}

	if err := h.service.ProcessWebhook(r.Context(), rawBody); err != nil {
		if errors.Is(err, ErrInvalidWebhookPayload) {
			response.Error(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
			return
		}
		h.log.Error("failed to process revenuecat webhook", slog.Any("error", err))
		response.Error(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}
