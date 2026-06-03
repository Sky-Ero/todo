package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"todo-service/internal/platform/httpx"
	"todo-service/internal/platform/logger"
)

type Handler struct {
	service *service
}

func NewHandler(service *service) *Handler {
	return &Handler{service: service}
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
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.service.RegisterUser(r.Context(), RegisterParams{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, ErrInvalidName) || errors.Is(err, ErrInvalidEmail) {
			http.Error(w, "validation error", http.StatusBadRequest)
			httpx.SetErr(r.Context(), err)
			return
		}
		if errors.Is(err, ErrEmailExists) {
			http.Error(w, "email already exists", http.StatusConflict)
			httpx.SetErr(r.Context(), err)
			return
		}
		http.Error(w, "registration failed", http.StatusInternalServerError)
		httpx.SetErr(r.Context(), err)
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
		http.Error(w, "invalid request body", http.StatusBadRequest)
		httpx.SetErr(r.Context(), err)
		return
	}

	tokenPair, err := h.service.AuthenticateUser(r.Context(), req.Email, req.Password)
	if err != nil {
		http.Error(w, "authentication failed", http.StatusUnauthorized)
		httpx.SetErr(r.Context(), err)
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
	log := logger.FromContext(r.Context())
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		httpx.SetErr(r.Context(), err)
		return
	}

	log.Info(fmt.Sprintf("refreshing token: %s", req.RefreshToken))
	tokenPair, err := h.service.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		http.Error(w, "token refresh failed", http.StatusUnauthorized)
		httpx.SetErr(r.Context(), err)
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
	// From access token, get user ID
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "user ID not found in context", http.StatusInternalServerError)
		return
	}

	err := h.service.Logout(r.Context(), userID)
	if err != nil {
		http.Error(w, "logout failed", http.StatusInternalServerError)
		httpx.SetErr(r.Context(), err)
		return
	}

	w.WriteHeader(http.StatusOK)
}
