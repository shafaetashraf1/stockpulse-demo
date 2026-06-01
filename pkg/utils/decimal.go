package utils

import "math"

func RoundToDecimal(value float64, places int) float64 {
	shift := math.Pow(10, float64(places))
	return math.Round(value*shift) / shift
}

func FormatPrice(price float64) float64 {
	return RoundToDecimal(price, 2)
}

func FormatQuantity(qty float64) float64 {
	return RoundToDecimal(qty, 4)
}
