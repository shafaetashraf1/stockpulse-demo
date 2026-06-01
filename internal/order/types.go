package order

import "stockpulse/pkg/models"

type ValidationResult struct {
	Valid   bool   `json:"valid"`
	Reason string `json:"reason,omitempty"`
}

type FillResult struct {
	Order     *models.Order `json:"order"`
	FilledQty int64         `json:"filled_qty"`
	AvgPrice  float64       `json:"avg_price"`
}
