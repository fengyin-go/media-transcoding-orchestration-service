package mediaflow

import "media-transcoding/internal/mediastate"

type AuditRecorder struct{ WorkerPool *mediastate.WorkerPool }

func (r *AuditRecorder) DeferredRecord(value *mediastate.WorkerSession, ready chan<- struct{}, release <-chan struct{}) <-chan string {
	out := make(chan string, 1)
	go func() { ready <- struct{}{}; <-release; out <- value.WorkerID }()
	return out
}
