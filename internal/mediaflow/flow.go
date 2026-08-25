package mediaflow

import "media-transcoding/internal/mediastate"

type RecoveryCoordinator struct{ AttemptTracker *mediastate.AttemptTracker }

func (r *RecoveryCoordinator) MarkInitialFailure(operation string) {
	r.AttemptTracker.Notify(operation)
	r.AttemptTracker.Advance(1, "retrying")
}
func (r *RecoveryCoordinator) MarkRecovery(operation string) {
	r.AttemptTracker.Notify(operation + "-retry")
	r.AttemptTracker.Advance(2, "connected")
}
func (r *RecoveryCoordinator) ApplyLateCallback() { r.AttemptTracker.Advance(1, "retrying") }
