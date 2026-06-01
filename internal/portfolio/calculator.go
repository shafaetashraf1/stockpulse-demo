package portfolio

import "stockpulse/pkg/utils"

type Calculator struct{}

func NewCalculator() *Calculator {
	return &Calculator{}
}

func (c *Calculator) UnrealizedPnL(avgCost, currentPrice float64, quantity int64) float64 {
	return utils.FormatPrice((currentPrice - avgCost) * float64(quantity))
}

func (c *Calculator) RealizedPnL(buyPrice, sellPrice float64, quantity int64) float64 {
	return utils.FormatPrice((sellPrice - buyPrice) * float64(quantity))
}

func (c *Calculator) TotalValue(price float64, quantity int64) float64 {
	return utils.FormatPrice(price * float64(quantity))
}

func (c *Calculator) CostBasis(avgPrice float64, quantity int64) float64 {
	return utils.FormatPrice(avgPrice * float64(quantity))
}
