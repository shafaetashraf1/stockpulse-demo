package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"stockpulse/internal/websocket"
)

type StreamHandler struct {
	hub *websocket.Hub
}

func NewStreamHandler(hub *websocket.Hub) *StreamHandler {
	return &StreamHandler{hub: hub}
}

func (h *StreamHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	log.Printf("[stream] websocket connection requested from %s", r.RemoteAddr)
	http.Error(w, `{"error": "websocket upgrade required"}`, http.StatusUpgradeRequired)
}

func (h *StreamHandler) GetStreamStatus(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"connected_clients": h.hub.ClientCount(),
		"status":            "active",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}
