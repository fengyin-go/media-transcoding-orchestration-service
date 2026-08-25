package mediastate

import (
	"sync"
	"time"
)

type DeadlineGate struct {
	mu     sync.Mutex
	timer  *time.Timer
	events chan int
}

func NewDeadlineGate() *DeadlineGate { return &DeadlineGate{events: make(chan int, 4)} }
func (g *DeadlineGate) Arm(generation int, delay time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.timer = time.AfterFunc(delay, func() { g.events <- generation })
}
func (g *DeadlineGate) Events() <-chan int { return g.events }
func (g *DeadlineGate) Stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.timer != nil {
		g.timer.Stop()
	}
}
