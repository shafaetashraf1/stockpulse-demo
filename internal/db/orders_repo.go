package db

import (
	"context"
	"stockpulse/internal/db/pool"
	"stockpulse/pkg/models"
)

type OrdersRepo struct {
	pool *pool.Pool
}

func NewOrdersRepo(p *pool.Pool) *OrdersRepo {
	return &OrdersRepo{pool: p}
}

func (r *OrdersRepo) CreateOrder(ctx context.Context, order *models.Order) error {
	conn, err := r.pool.Get(ctx)
	if err != nil {
		return err
	}
	defer r.pool.Put(conn)

	_, err = conn.Exec(ctx,
		"INSERT INTO orders (user_id, symbol, side, type, status, price, quantity, filled_qty, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		order.UserID, order.Symbol, order.Side, order.Type, order.Status, order.Price, order.Quantity, order.FilledQty, order.CreatedAt, order.UpdatedAt)
	return err
}

func (r *OrdersRepo) GetOrder(ctx context.Context, id int64) (*models.Order, error) {
	conn, err := r.pool.Get(ctx)
	if err != nil {
		return nil, err
	}
	defer r.pool.Put(conn)

	order := &models.Order{}
	row := conn.QueryRow(ctx,
		"SELECT id, user_id, symbol, side, type, status, price, quantity, filled_qty, created_at, updated_at FROM orders WHERE id = ?",
		id)

	err = row.Scan(&order.ID, &order.UserID, &order.Symbol, &order.Side, &order.Type, &order.Status, &order.Price, &order.Quantity, &order.FilledQty, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *OrdersRepo) GetOrdersByUser(ctx context.Context, userID int64) ([]*models.Order, error) {
	conn, err := r.pool.Get(ctx)
	if err != nil {
		return nil, err
	}
	defer r.pool.Put(conn)

	rows, err := conn.Query(ctx,
		"SELECT id, user_id, symbol, side, type, status, price, quantity, filled_qty, created_at, updated_at FROM orders WHERE user_id = ? ORDER BY created_at DESC",
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		o := &models.Order{}
		if err := rows.Scan(&o.ID, &o.UserID, &o.Symbol, &o.Side, &o.Type, &o.Status, &o.Price, &o.Quantity, &o.FilledQty, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *OrdersRepo) UpdateOrderStatus(ctx context.Context, id int64, status models.OrderStatus) error {
	conn, err := r.pool.Get(ctx)
	if err != nil {
		return err
	}
	defer r.pool.Put(conn)

	_, err = conn.Exec(ctx, "UPDATE orders SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", status, id)
	return err
}
