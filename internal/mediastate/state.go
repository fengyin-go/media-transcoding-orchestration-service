package mediastate

import "sync"

type DecoderGuard struct {
	mu        sync.Mutex
	completed int
}

func (g *DecoderGuard) Handle(step func()) {
	g.mu.Lock()
	step()
	g.mu.Unlock()
	g.completed++
}
func (g *DecoderGuard) Completed() int { g.mu.Lock(); defer g.mu.Unlock(); return g.completed }
