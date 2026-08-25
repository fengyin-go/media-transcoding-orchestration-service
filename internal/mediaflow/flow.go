package mediaflow

import "media-transcoding/internal/mediastate"

type AuditRecorder struct{ WorkerPool *mediastate.WorkerPool }

func (r *AuditRecorder) DeferredRecord(value *mediastate.WorkerSession, ready chan<- struct{}, release <-chan struct{}) <-chan string {
	out := make(chan string, 1)
	// The session may be returned to the pool and handed to a new task before
	// the deferred record fires, which would let a reused object bleed the new
	// worker's identity into this (old) record. Snapshot the identity up front,
	// before signaling readiness, so the deferred record reflects the task that
	// actually produced it regardless of later reuse.
	workerID := value.WorkerID
	go func() { ready <- struct{}{}; <-release; out <- workerID }()
	return out
}
