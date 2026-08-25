package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestWorkerPoolClearsIdentity(t *testing.T) {
	scenario := "media-transcoding-012"
	pool := mediastate.NewPool()
	recorder := &mediaflow.AuditRecorder{WorkerPool: pool}
	first := pool.Get()
	first.WorkerID = "viewer-a"
	first.Labels = append(first.Labels, "old")
	ready, release := make(chan struct{}, 1), make(chan struct{})
	logged := recorder.DeferredRecord(first, ready, release)
	<-ready
	pool.Put(first)
	second := pool.Get()
	clean := second.WorkerID == "" && len(second.Labels) == 0
	second.WorkerID = "viewer-b"
	close(release)
	ok := scenario != "" && clean && <-logged == "viewer-a"
	if !ok {
		t.Fatalf("pooled session leaked identity into a later request or delayed record")
	}
}
