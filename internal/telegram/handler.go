package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"todo-service/internal/auth"
	"todo-service/internal/platform/ctxerr"
	"todo-service/internal/platform/httpx"

	"github.com/google/uuid"
)

//go:generate go tool mockgen -source=handler.go -destination=mock_handler_test.go -package=telegram

type minter interface {
	Mint(ctx context.Context, userID uuid.UUID) (string, error)
}

type LinkHandler struct {
	tokens      minter
	botUsername string
}

func NewLinkHandler(tokens minter, botUsername string) *LinkHandler {
	return &LinkHandler{tokens: tokens, botUsername: botUsername}
}

// CreateLink mints a one-time deep link that binds the caller's account to
// whichever Telegram chat opens it.
func (h *LinkHandler) CreateLink(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	token, err := h.tokens.Mint(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"url": "https://t.me/" + h.botUsername + "?start=" + token,
	})
}

func (h *LinkHandler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")

	var he httpx.Error
	if !errors.As(err, &he) {
		he = httpx.Error{Status: http.StatusInternalServerError, Msg: "internal server error"}
	}

	w.WriteHeader(he.Status)
	json.NewEncoder(w).Encode(map[string]string{"error": he.Msg})

	ctxerr.SetErr(r.Context(), err)
}
