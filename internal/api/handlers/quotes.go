package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"stockpulse/internal/marketdata"
)

type QuoteHandler struct {
	provider *marketdata.Provider
}

func NewQuoteHandler(provider *marketdata.Provider) *QuoteHandler {
	return &QuoteHandler{provider: provider}
}

func (h *QuoteHandler) GetQuote(w http.ResponseWriter, r *http.Request) {
	symbol := strings.TrimPrefix(r.URL.Path, "/api/v1/quotes/")
	if symbol == "" {
		http.Error(w, `{"error": "symbol required"}`, http.StatusBadRequest)
		return
	}

	quote, err := h.provider.GetQuote(r.Context(), symbol)
	if err != nil {
		log.Printf("[quotes] error fetching quote for %s: %v", symbol, err)
		http.Error(w, `{"error": "failed to fetch quote"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(quote)
}

func (h *QuoteHandler) ListQuotes(w http.ResponseWriter, r *http.Request) {
	quotes, err := h.provider.GetAllQuotes(r.Context())
	if err != nil {
		log.Printf("[quotes] error listing quotes: %v", err)
		http.Error(w, `{"error": "failed to list quotes"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(quotes)
}
