package db

import (
	"context"
	"stockpulse/internal/db/pool"
	"stockpulse/pkg/models"
)

type QuotesRepo struct {
	pool *pool.Pool
}

func NewQuotesRepo(p *pool.Pool) *QuotesRepo {
	return &QuotesRepo{pool: p}
}

func (r *QuotesRepo) GetLatestQuote(ctx context.Context, symbol string) (*models.Quote, error) {
	conn, err := r.pool.Get(ctx)
	if err != nil {
		return nil, err
	}
	defer r.pool.Put(conn)

	quote := &models.Quote{}
	row := conn.QueryRow(ctx,
		"SELECT id, symbol, price, volume, bid, ask, timestamp FROM quotes WHERE symbol = ? ORDER BY timestamp DESC LIMIT 1",
		symbol)

	err = row.Scan(&quote.ID, &quote.Symbol, &quote.Price, &quote.Volume, &quote.Bid, &quote.Ask, &quote.Timestamp)
	if err != nil {
		return nil, err
	}
	return quote, nil
}

func (r *QuotesRepo) GetAllQuotes(ctx context.Context) ([]*models.Quote, error) {
	conn, err := r.pool.Get(ctx)
	if err != nil {
		return nil, err
	}
	defer r.pool.Put(conn)

	rows, err := conn.Query(ctx,
		"SELECT id, symbol, price, volume, bid, ask, timestamp FROM quotes GROUP BY symbol ORDER BY timestamp DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var quotes []*models.Quote
	for rows.Next() {
		q := &models.Quote{}
		if err := rows.Scan(&q.ID, &q.Symbol, &q.Price, &q.Volume, &q.Bid, &q.Ask, &q.Timestamp); err != nil {
			return nil, err
		}
		quotes = append(quotes, q)
	}
	return quotes, nil
}
