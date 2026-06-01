package models

import "time"

type OrderSide string
type OrderType string
type OrderStatus string

const (
	Buy  OrderSide = "buy"
	Sell OrderSide = "sell"

	Market OrderType = "market"
	Limit  OrderType = "limit"

	Pending   OrderStatus = "pending"
	Filled    OrderStatus = "filled"
	Cancelled OrderStatus = "cancelled"
	Rejected  OrderStatus = "rejected"
)

type Order struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	Symbol    string      `json:"symbol"`
	Side      OrderSide   `json:"side"`
	Type      OrderType   `json:"type"`
	Status    OrderStatus `json:"status"`
	Price     float64     `json:"price"`
	Quantity  int64       `json:"quantity"`
	FilledQty int64       `json:"filled_qty"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}
