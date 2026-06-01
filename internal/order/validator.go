package order

import "stockpulse/pkg/models"

type Validator struct {
	maxOrderSize  int64
	maxOrderValue float64
}

func NewValidator() *Validator {
	return &Validator{
		maxOrderSize:  100000,
		maxOrderValue: 10000000.0,
	}
}

func (v *Validator) Validate(order *models.Order) ValidationResult {
	if order.Symbol == "" {
		return ValidationResult{Valid: false, Reason: "symbol is required"}
	}

	if order.Quantity <= 0 {
		return ValidationResult{Valid: false, Reason: "quantity must be positive"}
	}

	if order.Quantity > v.maxOrderSize {
		return ValidationResult{Valid: false, Reason: "order size exceeds maximum"}
	}

	if order.Price <= 0 && order.Type == models.Limit {
		return ValidationResult{Valid: false, Reason: "limit orders require a price"}
	}

	orderValue := float64(order.Quantity) * order.Price
	if orderValue > v.maxOrderValue {
		return ValidationResult{Valid: false, Reason: "order value exceeds maximum"}
	}

	return ValidationResult{Valid: true}
}
