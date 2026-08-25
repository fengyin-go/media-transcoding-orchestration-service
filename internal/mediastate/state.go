package mediastate

import (
	"errors"
	"sync"
)

var ErrClosedPreview = errors.New("preview subscriber is closed")

type PreviewHub struct {
	mu          sync.Mutex
	subscribers map[string]chan string
}

func NewPreviewHub() *PreviewHub { return &PreviewHub{subscribers: map[string]chan string{}} }
func (h *PreviewHub) Subscribe(key string) <-chan string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subscribers[key] == nil {
		h.subscribers[key] = make(chan string, 1)
	}
	return h.subscribers[key]
}
// Close tears down the subscription for key. The closed channel is removed
// from the hub so that a subsequent Subscribe does not reuse it: a reconnect
// must get its own fresh, independent channel rather than the one we just
// closed (which would make Publish panic and report "already closed").
func (h *PreviewHub) Close(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch, ok := h.subscribers[key]; ok {
		close(ch)
		delete(h.subscribers, key)
	}
}
func (h *PreviewHub) Publish(key, value string) (err error) {
	h.mu.Lock()
	ch, ok := h.subscribers[key]
	h.mu.Unlock()
	if !ok {
		// No active subscriber for key — either never created or already
		// torn down by Close, which removed it so a reconnect gets a fresh
		// channel. There is nothing to publish to.
		return ErrClosedPreview
	}
	defer func() {
		if recover() != nil {
			err = ErrClosedPreview
		}
	}()
	ch <- value
	return nil
}
