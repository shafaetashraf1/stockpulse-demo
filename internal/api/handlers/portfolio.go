package handlers

import (
	"encoding/json"
	"net/http"

	"stockpulse/internal/portfolio"
)

type PortfolioHandler struct {
	service *portfolio.Service
}

func NewPortfolioHandler(svc *portfolio.Service) *PortfolioHandler {
	return &PortfolioHandler{service: svc}
}

func (h *PortfolioHandler) GetPortfolio(w http.ResponseWriter, r *http.Request) {
	positions, err := h.service.GetPositions(r.Context(), 1)
	if err != nil {
		http.Error(w, `{"error": "failed to fetch portfolio"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(positions)
}

func (h *PortfolioHandler) GetPnL(w http.ResponseWriter, r *http.Request) {
	pnl, err := h.service.CalculatePnL(r.Context(), 1)
	if err != nil {
		http.Error(w, `{"error": "failed to calculate P&L"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pnl)
}
