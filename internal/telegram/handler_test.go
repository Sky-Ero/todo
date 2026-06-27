package telegram

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todo-service/internal/auth"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
)

// stubVerifier lets us drive the real auth.Verify middleware without a live auth
// service, so the handler sees a userID in context exactly as it would in prod.
type stubVerifier struct {
	id uuid.UUID
}

func (s stubVerifier) VerifyToken(_ context.Context, _ string) (uuid.UUID, error) {
	return s.id, nil
}

func routerFor(h *LinkHandler, user uuid.UUID) *chi.Mux {
	r := chi.NewRouter()
	r.Use(auth.Verify(stubVerifier{id: user}))
	r.Post("/telegram/link", h.CreateLink)
	return r
}

func authedRequest() *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/telegram/link", nil)
	req.Header.Set("Authorization", "Bearer whatever")
	return req
}

func TestCreateLink_returnsDeepLink(t *testing.T) {
	ctrl := gomock.NewController(t)
	user := uuid.New()
	tokens := NewMockminter(ctrl)
	tokens.EXPECT().Mint(gomock.Any(), user).Return("TOK", nil)

	rec := httptest.NewRecorder()
	routerFor(NewLinkHandler(tokens, "todobot"), user).ServeHTTP(rec, authedRequest())

	if rec.Code != http.StatusOK {
		t.Fatalf("status: want 200, got %d", rec.Code)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["url"] != "https://t.me/todobot?start=TOK" {
		t.Fatalf("unexpected url: %q", body["url"])
	}
}

func TestCreateLink_unauthorized(t *testing.T) {
	ctrl := gomock.NewController(t)
	// no auth middleware → no userID in context → 401, Mint never called
	h := NewLinkHandler(NewMockminter(ctrl), "todobot")

	rec := httptest.NewRecorder()
	h.CreateLink(rec, httptest.NewRequest(http.MethodPost, "/telegram/link", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status: want 401, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatalf("want json error body, got %q", rec.Body.String())
	}
}

func TestCreateLink_mintError(t *testing.T) {
	ctrl := gomock.NewController(t)
	user := uuid.New()
	tokens := NewMockminter(ctrl)
	tokens.EXPECT().Mint(gomock.Any(), user).Return("", errors.New("redis down"))

	rec := httptest.NewRecorder()
	routerFor(NewLinkHandler(tokens, "todobot"), user).ServeHTTP(rec, authedRequest())

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status: want 500, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "internal server error") {
		t.Fatalf("want generic error body, got %q", rec.Body.String())
	}
}
