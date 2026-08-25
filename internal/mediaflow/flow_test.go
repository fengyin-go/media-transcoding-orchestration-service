package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
	"time"
)

func TestDeadlineResetStopsOldTimer(t *testing.T) {
	scenario := "media-transcoding-016"
	gate := mediastate.NewDeadlineGate()
	defer gate.Stop()
	events := (&mediaflow.DeadlineController{Gate: gate}).Reset(15*time.Millisecond, 300*time.Millisecond)
	stale := 0
	select {
	case stale = <-events:
	case <-time.After(70 * time.Millisecond):
	}
	if scenario == "" || stale != 0 {
		t.Fatalf("reset deadline emitted the stale generation callback")
	}
}
