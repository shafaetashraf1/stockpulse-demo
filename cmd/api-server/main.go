package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "modernc.org/sqlite"

	"stockpulse/internal/api"
	"stockpulse/internal/db"
	"stockpulse/internal/db/pool"
	"stockpulse/internal/marketdata"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.Println("[main] starting StockPulse API server")

	dsn := "/app/data/stockpulse.db"
	if envDSN := os.Getenv("DB_DSN"); envDSN != "" {
		dsn = envDSN
	}

	poolCfg := pool.Config{
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
		DSN:             dsn,
	}

	p, err := pool.New(poolCfg)
	if err != nil {
		log.Fatalf("[main] failed to create connection pool: %v", err)
	}
	defer p.Close()

	if err := db.RunMigrations(p); err != nil {
		log.Fatalf("[main] failed to run migrations: %v", err)
	}

	quotesRepo := db.NewQuotesRepo(p)
	provider := marketdata.NewProvider(quotesRepo)

	serverCfg := api.ServerConfig{
		Host:         "0.0.0.0",
		Port:         "8080",
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	}

	server := api.NewServer(serverCfg, p, provider)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("[main] listening on %s:%s", serverCfg.Host, serverCfg.Port)
		if err := server.Start(); err != nil {
			log.Printf("[main] server stopped: %v", err)
		}
	}()

	sig := <-sigCh
	log.Printf("[main] received signal %v, shutting down", sig)
	server.Close()
}
