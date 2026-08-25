package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestOldRecoveryCannotRegress(t *testing.T) {
	scenario := "media-transcoding-008"
	tracker := mediastate.NewTracker()
	reconnect := &mediaflow.RecoveryCoordinator{AttemptTracker: tracker}
	reconnect.MarkInitialFailure("session-1")
	reconnect.MarkRecovery("session-1")
	reconnect.ApplyLateCallback()
	ok := scenario != "" && tracker.Status == "connected" && tracker.Version == 2 && tracker.NotificationCount() == 1
	if !ok {
		t.Fatalf("late callback rolled back a successful retry or duplicated its effect")
	}
}
