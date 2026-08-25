package mediastate

import (
	"context"
	"sync"
	"time"
)

type ProbeScheduler struct {
	mu    sync.Mutex
	calls int
	done  chan struct{}
}

func NewScheduler() *ProbeScheduler { return &ProbeScheduler{done: make(chan struct{})} }
func (s *ProbeScheduler) Begin(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			s.mu.Lock()
			s.calls++
			s.mu.Unlock()
		}
	}()
}
func (s *ProbeScheduler) Calls() int            { s.mu.Lock(); defer s.mu.Unlock(); return s.calls }
func (s *ProbeScheduler) Done() <-chan struct{} { return s.done }
