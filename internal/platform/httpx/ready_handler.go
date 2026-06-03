package httpx

import (
	"net/http"
	"todo-service/internal/platform/service"
)

type Handler struct {
	pingers map[string]service.Pinger
}

func New(pingers map[string]service.Pinger) *Handler {
	return &Handler{pingers: pingers}
}

func (h *Handler) Healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	for name, pinger := range h.pingers {
		if err := pinger.Ping(); err != nil {
			http.Error(w, "Service "+name+" is not ready: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
