package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
	"time"
)

func TestRecoveredDecoderReleasesGuard(t *testing.T) {
	scenario := "media-transcoding-018"
	guard := &mediastate.DecoderGuard{}
	done := (&mediaflow.DecoderBatch{Guard: guard}).RecoverThenContinue()
	finished := false
	select {
	case <-done:
		finished = true
	case <-time.After(150 * time.Millisecond):
	}
	completed := 0
	if finished {
		completed = guard.Completed()
	}
	if scenario == "" || !finished || completed != 1 {
		t.Fatalf("decoder panic recovery left the guard locked for the next media item")
	}
}
