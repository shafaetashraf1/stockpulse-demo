package pool

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

type Pool struct {
	cfg    Config
	idle   chan *Conn
	mu     sync.Mutex
	conns  []*Conn
	closed bool
	stats  statsCollector
	connID int
}

func New(cfg Config) (*Pool, error) {
	p := &Pool{
		cfg:  cfg,
		idle: make(chan *Conn, cfg.MaxOpenConns),
	}

	for i := 0; i < cfg.MaxIdleConns; i++ {
		conn, err := p.createConn()
		if err != nil {
			p.Close()
			return nil, fmt.Errorf("failed to create initial connection: %w", err)
		}
		p.idle <- conn
	}

	go p.reaper()
	return p, nil
}

func (p *Pool) createConn() (*Conn, error) {
	p.mu.Lock()
	p.connID++
	id := p.connID
	p.mu.Unlock()

	conn, err := newConn(id, p.cfg.DSN, p)
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	p.conns = append(p.conns, conn)
	p.mu.Unlock()

	p.stats.connCreated()
	log.Printf("[pool] connection created: conn_id=%d", id)
	return conn, nil
}

func (p *Pool) Get(ctx context.Context) (*Conn, error) {
	if p.closed {
		return nil, fmt.Errorf("pool is closed")
	}

	select {
	case conn := <-p.idle:
		if !p.isHealthy(conn) {
			p.closeConn(conn)
			return p.Get(ctx)
		}
		conn.inUse = true
		p.stats.connAcquired()
		log.Printf("[pool] connection acquired: conn_id=%d", conn.id)
		return conn, nil
	default:
	}

	p.mu.Lock()
	if len(p.conns) < p.cfg.MaxOpenConns {
		p.mu.Unlock()
		conn, err := p.createConn()
		if err != nil {
			return nil, err
		}
		conn.inUse = true
		p.stats.connAcquired()
		return conn, nil
	}
	p.mu.Unlock()

	waitStart := p.stats.waitStarted()
	select {
	case conn := <-p.idle:
		p.stats.waitEnded(waitStart)
		if !p.isHealthy(conn) {
			p.closeConn(conn)
			return p.Get(ctx)
		}
		conn.inUse = true
		p.stats.connAcquired()
		log.Printf("[pool] connection acquired after wait: conn_id=%d", conn.id)
		return conn, nil
	case <-ctx.Done():
		p.stats.waitEnded(waitStart)
		return nil, ctx.Err()
	}
}

func (p *Pool) Put(conn *Conn) {
	if conn == nil {
		return
	}

	conn.inUse = false
	p.stats.connReleased()

	if !p.isHealthy(conn) {
		p.closeConn(conn)
		return
	}

	conn.lastUsed = time.Now()

	select {
	case p.idle <- conn:
		log.Printf("[pool] connection returned: conn_id=%d", conn.id)
	default:
		p.closeConn(conn)
	}
}

func (p *Pool) isHealthy(conn *Conn) bool {
	if time.Since(conn.createdAt) > p.cfg.ConnMaxLifetime {
		return false
	}
	if err := conn.ping(); err != nil {
		return false
	}
	return true
}

func (p *Pool) closeConn(conn *Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i, c := range p.conns {
		if c.id == conn.id {
			p.conns = append(p.conns[:i], p.conns[i+1:]...)
			break
		}
	}

	conn.Close()
	p.stats.connClosed()
	log.Printf("[pool] connection closed: conn_id=%d", conn.id)
}

func (p *Pool) Stats() Stats {
	return p.stats.snapshot()
}

func (p *Pool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.closed = true
	for _, conn := range p.conns {
		conn.Close()
	}
	p.conns = nil
	return nil
}

func (p *Pool) reaper() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if p.closed {
			return
		}
		p.mu.Lock()
		for _, conn := range p.conns {
			if !conn.inUse && time.Since(conn.lastUsed) > p.cfg.ConnMaxLifetime {
				log.Printf("[pool] reaper: connection %d expired", conn.id)
			}
		}
		p.mu.Unlock()
	}
}
