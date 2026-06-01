package order

import (
	"context"
	"fmt"
	"log"

	"stockpulse/internal/db"
	"stockpulse/internal/risk"
	"stockpulse/pkg/models"
)

type Manager struct {
	repo      *db.OrdersRepo
	validator *Validator
	riskEng   *risk.Engine
}

func NewManager(repo *db.OrdersRepo, riskEng *risk.Engine) *Manager {
	return &Manager{
		repo:      repo,
		validator: NewValidator(),
		riskEng:   riskEng,
	}
}

func (m *Manager) PlaceOrder(ctx context.Context, order *models.Order) (*FillResult, error) {
	result := m.validator.Validate(order)
	if !result.Valid {
		return nil, fmt.Errorf("validation failed: %s", result.Reason)
	}

	if !m.riskEng.CheckOrder(order) {
		return nil, fmt.Errorf("order rejected by risk engine")
	}

	if err := m.repo.CreateOrder(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	log.Printf("[orders] order placed: %s %s %d @ %.2f",
		order.Side, order.Symbol, order.Quantity, order.Price)

	return &FillResult{
		Order:     order,
		FilledQty: order.Quantity,
		AvgPrice:  order.Price,
	}, nil
}

func (m *Manager) CancelOrder(ctx context.Context, orderID int64) error {
	return m.repo.UpdateOrderStatus(ctx, orderID, models.Cancelled)
}
