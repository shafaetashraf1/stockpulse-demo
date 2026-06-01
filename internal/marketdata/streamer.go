package marketdata

import (
	"log"
	"sync"

	"stockpulse/pkg/models"
)

type QuoteSubscriber func(quote *models.Quote)

type Streamer struct {
	mu          sync.RWMutex
	subscribers map[string][]QuoteSubscriber
}

func NewStreamer() *Streamer {
	return &Streamer{
		subscribers: make(map[string][]QuoteSubscriber),
	}
}

func (s *Streamer) Subscribe(symbol string, fn QuoteSubscriber) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscribers[symbol] = append(s.subscribers[symbol], fn)
}

func (s *Streamer) Publish(quote *models.Quote) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	subs, ok := s.subscribers[quote.Symbol]
	if !ok {
		return
	}

	for _, fn := range subs {
		go func(f QuoteSubscriber) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("[streamer] subscriber panic: %v", r)
				}
			}()
			f(quote)
		}(fn)
	}
}

func (s *Streamer) SubscriberCount(symbol string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.subscribers[symbol])
}
