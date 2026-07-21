package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ZY0506/interview/internal/matcher"
	"github.com/ZY0506/interview/internal/model"
)

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	engine *matcher.Engine
}

// NewHandler creates a new Handler with the given engine.
func NewHandler(engine *matcher.Engine) *Handler {
	return &Handler{engine: engine}
}

// RegisterRoutes sets up all routes on the given mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /fingerprint", h.handleFingerprint)
	mux.HandleFunc("GET /health", h.handleHealth)
}

// handleFingerprint processes POST /fingerprint requests.
func (h *Handler) handleFingerprint(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var items []model.InputItem
	if err := json.NewDecoder(r.Body).Decode(&items); err != nil {
		log.Printf("Failed to decode request body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid JSON body"})
		return
	}

	if len(items) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "empty input array"})
		return
	}

	results := h.engine.MatchBatch(items)

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(results); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// handleHealth processes GET /health requests.
func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(model.HealthResponse{Status: "ok"})
}
