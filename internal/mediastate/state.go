package mediastate

import (
	"context"
	"sync"
)

type CompletionWaiter struct {
	mu    sync.Mutex
	first context.Context
}

func NewCompletionWaiter() *CompletionWaiter { return &CompletionWaiter{} }
func (w *CompletionWaiter) Attach(key string, ctx context.Context) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.first == nil {
		w.first = ctx
	}
}
func (w *CompletionWaiter) AwaitSignal(key string, started chan<- struct{}) error {
	w.mu.Lock()
	ctx := w.first
	w.mu.Unlock()
	started <- struct{}{}
	<-ctx.Done()
	return ctx.Err()
}
