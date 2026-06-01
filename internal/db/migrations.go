package db

import (
	"context"
	"log"
	"stockpulse/internal/db/pool"
	"time"
)

func RunMigrations(p *pool.Pool) error {
	ctx := context.Background()
	conn, err := p.Get(ctx)
	if err != nil {
		return err
	}
	defer p.Put(conn)

	queries := []string{
		`CREATE TABLE IF NOT EXISTS quotes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			symbol TEXT NOT NULL,
			price REAL NOT NULL,
			volume INTEGER NOT NULL,
			bid REAL NOT NULL,
			ask REAL NOT NULL,
			timestamp DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS orders (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			symbol TEXT NOT NULL,
			side TEXT NOT NULL,
			type TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			price REAL NOT NULL,
			quantity INTEGER NOT NULL,
			filled_qty INTEGER NOT NULL DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			email TEXT NOT NULL UNIQUE,
			api_key TEXT NOT NULL UNIQUE,
			balance REAL NOT NULL DEFAULT 100000.0
		)`,
		`CREATE TABLE IF NOT EXISTS portfolio (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			symbol TEXT NOT NULL,
			quantity INTEGER NOT NULL DEFAULT 0,
			avg_price REAL NOT NULL DEFAULT 0,
			UNIQUE(user_id, symbol)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_quotes_symbol ON quotes(symbol, timestamp DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id, created_at DESC)`,
	}

	for _, q := range queries {
		if _, err := conn.Exec(ctx, q); err != nil {
			return err
		}
	}

	log.Println("[migrations] tables created successfully")
	return seedData(p)
}

func seedData(p *pool.Pool) error {
	ctx := context.Background()
	conn, err := p.Get(ctx)
	if err != nil {
		return err
	}
	defer p.Put(conn)

	var count int64
	row := conn.QueryRow(ctx, "SELECT COUNT(*) FROM quotes")
	if err := row.Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	symbols := []struct {
		symbol string
		price  float64
		volume int64
	}{
		{"AAPL", 178.50, 45000000},
		{"GOOGL", 141.25, 22000000},
		{"MSFT", 378.90, 28000000},
		{"AMZN", 178.15, 35000000},
		{"TSLA", 248.50, 55000000},
		{"META", 505.75, 18000000},
		{"NVDA", 875.30, 40000000},
		{"JPM", 195.20, 12000000},
		{"V", 280.45, 8000000},
		{"JNJ", 156.80, 6000000},
	}

	now := time.Now()
	for _, s := range symbols {
		bid := s.price - 0.05
		ask := s.price + 0.05
		_, err := conn.Exec(ctx,
			"INSERT INTO quotes (symbol, price, volume, bid, ask, timestamp) VALUES (?, ?, ?, ?, ?, ?)",
			s.symbol, s.price, s.volume, bid, ask, now)
		if err != nil {
			return err
		}
	}

	_, err = conn.Exec(ctx,
		"INSERT INTO users (username, email, api_key, balance) VALUES (?, ?, ?, ?)",
		"testuser", "test@stockpulse.com", "sp-api-key-001", 100000.0)
	if err != nil {
		return err
	}

	log.Println("[migrations] seed data inserted")
	return nil
}
