package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"todo-service/internal/platform/ctxerr"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/logger"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	service *service
	profile *ProfileService
}

func NewHandler(service *service, profile *ProfileService) *Handler {
	return &Handler{service: service, profile: profile}
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	profile, err := h.profile.Get(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid user id"})
		return
	}

	profile, err := h.profile.Get(r.Context(), id)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}

type registerRequest struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.writeError(w, r, httpx.Error{Status: http.StatusBadRequest, Msg: "invalid request body"})
		return
	}

	user, err := h.service.RegisterUser(r.Context(), RegisterParams{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		h.writeError(w, r, err)
		ctxerr.SetErr(r.Context(), err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	log := logger.FromContext(r.Context())
	log.Info(fmt.Sprintf("login attempt for email: %s", req.Email))
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	tokenPair, err := h.service.Authenticate(r.Context(), req.Email, req.Password)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	resp := loginResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type refreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	tokenPair, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	resp := refreshResponse{
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		h.writeError(w, r, httpx.Error{Status: http.StatusUnauthorized, Msg: "unauthorized"})
		return
	}

	err := h.service.Logout(r.Context(), userID)
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {

	w.Header().Set("Content-Type", "application/json")

	var he httpx.Error

	switch {
	case errors.As(err, &he):
	case errors.Is(err, ErrInvalidName), errors.Is(err, ErrInvalidEmail):
		he = httpx.Error{Status: http.StatusBadRequest, Msg: "validation error"}
	case errors.Is(err, ErrEmailExists):
		he = httpx.Error{Status: http.StatusConflict, Msg: "email already exists"}
	case errors.Is(err, ErrUserNotFound):
		he = httpx.Error{Status: http.StatusNotFound, Msg: "user not found"}
	case errors.Is(err, ErrInvalidCredentials):
		he = httpx.Error{Status: http.StatusUnauthorized, Msg: "invalid email or password"}
	case errors.Is(err, ErrSessionNotFound):
		he = httpx.Error{Status: http.StatusUnauthorized, Msg: "session not found"}
	case errors.Is(err, ErrSessionExpired):
		he = httpx.Error{Status: http.StatusUnauthorized, Msg: "session expired"}
	default:
		he = httpx.Error{Status: http.StatusInternalServerError, Msg: "internal server error"}
	}

	w.WriteHeader(he.Status)
	json.NewEncoder(w).Encode(map[string]string{"error": he.Msg})

	ctxerr.SetErr(r.Context(), err)
}
