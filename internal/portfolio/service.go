package portfolio

import (
	"context"
	"stockpulse/internal/db/pool"
)

type Position struct {
	Symbol   string  `json:"symbol"`
	Quantity int64   `json:"quantity"`
	AvgPrice float64 `json:"avg_price"`
}

type Service struct {
	pool *pool.Pool
	calc *Calculator
}

func NewService(p *pool.Pool) *Service {
	return &Service{
		pool: p,
		calc: NewCalculator(),
	}
}

func (s *Service) GetPositions(ctx context.Context, userID int64) ([]Position, error) {
	conn, err := s.pool.Get(ctx)
	if err != nil {
		return nil, err
	}
	defer s.pool.Put(conn)

	rows, err := conn.Query(ctx,
		"SELECT symbol, quantity, avg_price FROM portfolio WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var positions []Position
	for rows.Next() {
		var p Position
		if err := rows.Scan(&p.Symbol, &p.Quantity, &p.AvgPrice); err != nil {
			return nil, err
		}
		positions = append(positions, p)
	}
	return positions, nil
}

func (s *Service) CalculatePnL(ctx context.Context, userID int64) (map[string]float64, error) {
	positions, err := s.GetPositions(ctx, userID)
	if err != nil {
		return nil, err
	}

	pnl := make(map[string]float64)
	for _, p := range positions {
		pnl[p.Symbol] = s.calc.UnrealizedPnL(p.AvgPrice, p.AvgPrice*1.02, p.Quantity)
	}
	return pnl, nil
}
