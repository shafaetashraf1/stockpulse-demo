package main

import (
	"context"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "modernc.org/sqlite"

	"stockpulse/internal/db"
	"stockpulse/internal/db/pool"
)

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.Println("[ingester] starting market data ingester")

	dsn := "/app/data/stockpulse.db"
	if envDSN := os.Getenv("DB_DSN"); envDSN != "" {
		dsn = envDSN
	}

	poolCfg := pool.Config{
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 5 * time.Minute,
		DSN:             dsn,
	}

	p, err := pool.New(poolCfg)
	if err != nil {
		log.Fatalf("[ingester] failed to create pool: %v", err)
	}
	defer p.Close()

	quotesRepo := db.NewQuotesRepo(p)
	_ = quotesRepo

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	symbols := []string{"AAPL", "GOOGL", "MSFT", "AMZN", "TSLA", "META", "NVDA", "JPM", "V", "JNJ"}
	basePrices := map[string]float64{
		"AAPL": 178.50, "GOOGL": 141.25, "MSFT": 378.90, "AMZN": 178.15,
		"TSLA": 248.50, "META": 505.75, "NVDA": 875.30, "JPM": 195.20,
		"V": 280.45, "JNJ": 156.80,
	}

	log.Println("[ingester] generating market data")
	for {
		select {
		case <-ticker.C:
			for _, sym := range symbols {
				base := basePrices[sym]
				change := (rand.Float64() - 0.5) * base * 0.02
				price := base + change

				conn, err := p.Get(context.Background())
				if err != nil {
					log.Printf("[ingester] pool error: %v", err)
					continue
				}

				_, err = conn.Exec(context.Background(),
					"INSERT INTO quotes (symbol, price, volume, bid, ask, timestamp) VALUES (?, ?, ?, ?, ?, ?)",
					sym, price, rand.Int63n(1000000)+100000, price-0.05, price+0.05, time.Now())
				p.Put(conn)

				if err != nil {
					log.Printf("[ingester] insert error for %s: %v", sym, err)
				}
			}
		case <-sigCh:
			log.Println("[ingester] shutting down")
			return
		}
	}
}
