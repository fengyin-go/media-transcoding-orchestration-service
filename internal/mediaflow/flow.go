package mediaflow

import "media-transcoding/internal/mediastate"

// RecoveryCoordinator drives a single media recovery round.
//
// A round spans the initial failure, any retries, and the eventual success.
// Within one round:
//   - Status advances monotonically (a stale callback from an earlier attempt
//     cannot regress "connected" back to "retrying").
//   - Exactly one notification is emitted, covering the whole round regardless
//     of how many attempts it took.
//
// Attempts are versioned within the round so the tracker can reject stale
// callbacks. The first attempt is version 1 (failure); a successful retry is
// version 2. A late callback still reporting version 1 is therefore lower
// than the highest version reached and is ignored.
const recoveryRound = 1

type RecoveryCoordinator struct {
	AttemptTracker *mediastate.AttemptTracker
}

// MarkInitialFailure records the first attempt's failure and emits the round's
// notification. Subsequent attempts in the same round will not emit again.
func (r *RecoveryCoordinator) MarkInitialFailure(operation string) {
	r.AttemptTracker.Notify(recoveryRound)
	r.AttemptTracker.Advance(1, "retrying")
}

// MarkRecovery records a successful retry. This advances to version 2, so any
// late callback from the version-1 attempt will be rejected by the tracker and
// cannot regress the now-"connected" state. No new notification is emitted: the
// round was already notified at the initial failure.
func (r *RecoveryCoordinator) MarkRecovery(operation string) {
	r.AttemptTracker.Advance(2, "connected")
}

// ApplyLateCallback is invoked when a stale callback from an earlier attempt
// arrives after a later attempt already succeeded. It must never regress the
// state, so it simply re-asserts the earlier version; the tracker's monotonic
// guard ignores it once version 2 has been reached.
func (r *RecoveryCoordinator) ApplyLateCallback() {
	r.AttemptTracker.Advance(1, "retrying")
}
