package risk

import "stockpulse/pkg/models"

type Engine struct {
	maxPositionSize int64
	maxDailyVolume  int64
	maxOrderValue   float64
}

func NewEngine() *Engine {
	return &Engine{
		maxPositionSize: 50000,
		maxDailyVolume:  1000000,
		maxOrderValue:   5000000.0,
	}
}

func (e *Engine) CheckOrder(order *models.Order) bool {
	if order.Quantity > e.maxPositionSize {
		return false
	}

	orderValue := float64(order.Quantity) * order.Price
	if orderValue > e.maxOrderValue {
		return false
	}

	return true
}

func (e *Engine) CheckExposure(totalExposure float64) bool {
	return totalExposure < e.maxOrderValue*10
}
