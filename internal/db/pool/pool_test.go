package pool

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func testPool(t *testing.T) *Pool {
	t.Helper()
	dsn := t.TempDir() + "/test.db"
	cfg := Config{
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 5 * time.Minute,
		DSN:             dsn,
	}
	p, err := New(cfg)
	if err != nil {
		t.Fatalf("failed to create pool: %v", err)
	}
	return p
}

func TestPoolRegression1(t *testing.T) {
	p := testPool(t)
	defer p.Close()

	conn, err := p.Get(context.Background())
	if err != nil {
		t.Fatalf("failed to get conn: %v", err)
	}
	defer p.Put(conn)

	_, err = conn.Exec(context.Background(), "CREATE TABLE IF NOT EXISTS reg1 (id INTEGER)")
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = conn.Exec(ctx, "INSERT INTO reg1 VALUES (1)")
	if err == nil {
		t.Error("expected error but got nil")
	}
}

func TestPoolRegression2(t *testing.T) {
	p := testPool(t)
	defer p.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	conn, err := p.Get(ctx)
	if err == nil {
		p.Put(conn)
		t.Error("expected error but got nil")
	}
}

func TestPoolStress(t *testing.T) {
	p := testPool(t)
	defer p.Close()

	var failures atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			conn, err := p.Get(context.Background())
			if err != nil {
				failures.Add(1)
				return
			}
			time.Sleep(time.Millisecond)
			p.Put(conn)
		}()
	}
	wg.Wait()

	if failures.Load() > 0 {
		t.Errorf("unexpected failures: %d", failures.Load())
	}
}
