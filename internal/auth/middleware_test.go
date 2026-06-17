package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type fakeAdminChecker struct {
	profile Profile
	err     error
}

func (f fakeAdminChecker) Get(context.Context, uuid.UUID) (Profile, error) {
	return f.profile, f.err
}

func TestRequireAdmin(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	withUser := func(r *http.Request) *http.Request {
		return r.WithContext(context.WithValue(r.Context(), userIDKey, uuid.New()))
	}

	tests := []struct {
		name     string
		checker  fakeAdminChecker
		withUser bool
		want     int
	}{
		{"admin passes", fakeAdminChecker{profile: Profile{IsAdmin: true}}, true, http.StatusOK},
		{"non-admin forbidden", fakeAdminChecker{profile: Profile{IsAdmin: false}}, true, http.StatusForbidden},
		{"missing caller unauthorized", fakeAdminChecker{profile: Profile{IsAdmin: true}}, false, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/auth/users/x", nil)
			if tt.withUser {
				req = withUser(req)
			}
			rec := httptest.NewRecorder()

			RequireAdmin(tt.checker)(next).ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("want %d, got %d", tt.want, rec.Code)
			}
		})
	}
}
