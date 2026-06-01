package api

import (
	"net/http"
	"time"

	"stockpulse/internal/api/handlers"
	"stockpulse/internal/api/middleware"
	"stockpulse/internal/db"
	"stockpulse/internal/db/pool"
	"stockpulse/internal/marketdata"
	"stockpulse/internal/portfolio"
	"stockpulse/internal/websocket"
)

type Server struct {
	httpServer *http.Server
	pool       *pool.Pool
}

type ServerConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func NewServer(cfg ServerConfig, p *pool.Pool, provider *marketdata.Provider) *Server {
	ordersRepo := db.NewOrdersRepo(p)
	portfolioSvc := portfolio.NewService(p)
	hub := websocket.NewHub()

	quoteHandler := handlers.NewQuoteHandler(provider)
	orderHandler := handlers.NewOrderHandler(ordersRepo)
	portfolioHandler := handlers.NewPortfolioHandler(portfolioSvc)
	streamHandler := handlers.NewStreamHandler(hub)

	mux := SetupRoutes(quoteHandler, orderHandler, portfolioHandler, streamHandler)

	var handler http.Handler = mux
	handler = middleware.TimeoutMiddleware(cfg.ReadTimeout)(handler)
	handler = middleware.RateLimitMiddleware(100)(handler)
	handler = middleware.AuthMiddleware(handler)
	handler = middleware.LoggingMiddleware(handler)
	handler = middleware.RecoveryMiddleware(handler)

	return &Server{
		httpServer: &http.Server{
			Addr:         cfg.Host + ":" + cfg.Port,
			Handler:      handler,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
		},
		pool: p,
	}
}

func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

func (s *Server) Close() error {
	s.pool.Close()
	return s.httpServer.Close()
}
