package mediastate

import (
	"sync"
	"time"
)

// DeadlineGate arms a single live deadline at a time. Each Arm advances the
// generation: the previous timer is stopped and its callback is rendered
// stale, so only the most recently armed generation can ever emit an event.
type DeadlineGate struct {
	mu         sync.Mutex
	timer      *time.Timer
	generation int
	events     chan int
}

func NewDeadlineGate() *DeadlineGate { return &DeadlineGate{events: make(chan int, 4)} }

// Arm sets a fresh deadline. The generation counter is bumped before the timer
// is created, so any callback from a previously armed timer observes a stale
// generation and is dropped instead of being pushed onto events.
func (g *DeadlineGate) Arm(generation int, delay time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Invalidate any outstanding callback first. The old timer's callback
	// captured the previous generation; once we bump g.generation that
	// callback can no longer match when it eventually fires.
	g.generation = generation

	if g.timer != nil {
		g.timer.Stop()
	}
	g.timer = time.AfterFunc(delay, func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		// Only the latest armed generation is live. A callback whose
		// generation no longer matches was superseded by a later Arm (e.g.
		// a short deadline that got reset to a longer one) and must not
		// fire.
		if g.generation != generation {
			return
		}
		select {
		case g.events <- generation:
		default:
		}
	})
}

func (g *DeadlineGate) Events() <-chan int { return g.events }

func (g *DeadlineGate) Stop() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.generation = -1
	if g.timer != nil {
		g.timer.Stop()
	}
}
