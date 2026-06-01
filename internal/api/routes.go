package api

import (
	"encoding/json"
	"net/http"

	"stockpulse/internal/api/handlers"
)

func SetupRoutes(
	quoteHandler *handlers.QuoteHandler,
	orderHandler *handlers.OrderHandler,
	portfolioHandler *handlers.PortfolioHandler,
	streamHandler *handlers.StreamHandler,
) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	mux.HandleFunc("/api/v1/quotes", quoteHandler.ListQuotes)
	mux.HandleFunc("/api/v1/quotes/", quoteHandler.GetQuote)

	mux.HandleFunc("/api/v1/orders", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			orderHandler.ListOrders(w, r)
		case http.MethodPost:
			orderHandler.PlaceOrder(w, r)
		default:
			http.Error(w, `{"error": "method not allowed"}`, http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/api/v1/orders/", orderHandler.GetOrder)

	mux.HandleFunc("/api/v1/portfolio", portfolioHandler.GetPortfolio)
	mux.HandleFunc("/api/v1/portfolio/pnl", portfolioHandler.GetPnL)

	mux.HandleFunc("/api/v1/stream", streamHandler.HandleWebSocket)
	mux.HandleFunc("/api/v1/stream/status", streamHandler.GetStreamStatus)

	return mux
}
