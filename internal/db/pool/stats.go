package pool

import (
	"sync/atomic"
	"time"
)

type Stats struct {
	TotalConns   int64 `json:"total_conns"`
	IdleConns    int64 `json:"idle_conns"`
	InUseConns   int64 `json:"in_use_conns"`
	WaitCount    int64 `json:"wait_count"`
	WaitDuration int64 `json:"wait_duration_ns"`
}

type statsCollector struct {
	totalConns   atomic.Int64
	idleConns    atomic.Int64
	inUseConns   atomic.Int64
	waitCount    atomic.Int64
	waitDuration atomic.Int64
}

func (s *statsCollector) connAcquired() {
	s.inUseConns.Add(1)
	s.idleConns.Add(-1)
}

func (s *statsCollector) connReleased() {
	s.inUseConns.Add(-1)
	s.idleConns.Add(1)
}

func (s *statsCollector) connCreated() {
	s.totalConns.Add(1)
	s.idleConns.Add(1)
}

func (s *statsCollector) connClosed() {
	s.totalConns.Add(-1)
	s.idleConns.Add(-1)
}

func (s *statsCollector) waitStarted() time.Time {
	s.waitCount.Add(1)
	return time.Now()
}

func (s *statsCollector) waitEnded(start time.Time) {
	s.waitDuration.Add(int64(time.Since(start)))
}

func (s *statsCollector) snapshot() Stats {
	return Stats{
		TotalConns:   s.totalConns.Load(),
		IdleConns:    s.idleConns.Load(),
		InUseConns:   s.inUseConns.Load(),
		WaitCount:    s.waitCount.Load(),
		WaitDuration: s.waitDuration.Load(),
	}
}
