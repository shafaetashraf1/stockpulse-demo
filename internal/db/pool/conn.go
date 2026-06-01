package pool

import (
	"context"
	"database/sql"
	"time"
)

type Conn struct {
	db        *sql.DB
	id        int
	createdAt time.Time
	lastUsed  time.Time
	inUse     bool
	pool      *Pool
}

func newConn(id int, dsn string, pool *Pool) (*Conn, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	return &Conn{
		db:        db,
		id:        id,
		createdAt: time.Now(),
		pool:      pool,
	}, nil
}

func (c *Conn) ID() int {
	return c.id
}

func (c *Conn) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	c.lastUsed = time.Now()
	return c.db.QueryContext(context.Background(), query, args...)
}

func (c *Conn) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	c.lastUsed = time.Now()
	return c.db.QueryRowContext(context.Background(), query, args...)
}

func (c *Conn) Exec(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	c.lastUsed = time.Now()
	return c.db.ExecContext(context.Background(), query, args...)
}

func (c *Conn) Close() error {
	return c.db.Close()
}

func (c *Conn) ping() error {
	return c.db.Ping()
}
