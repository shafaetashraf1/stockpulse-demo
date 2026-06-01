package db

import "stockpulse/internal/db/pool"

type Repository struct {
	pool *pool.Pool
}

func NewRepository(p *pool.Pool) *Repository {
	return &Repository{pool: p}
}

func (r *Repository) Pool() *pool.Pool {
	return r.pool
}
