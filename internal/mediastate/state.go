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
func (h *PreviewHub) Close(key string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ch := h.subscribers[key]; ch != nil {
		close(ch)
	}
}
func (h *PreviewHub) Publish(key, value string) (err error) {
	defer func() {
		if recover() != nil {
			err = ErrClosedPreview
		}
	}()
	h.mu.Lock()
	ch := h.subscribers[key]
	h.mu.Unlock()
	if ch == nil {
		return ErrClosedPreview
	}
	ch <- value
	return nil
}
