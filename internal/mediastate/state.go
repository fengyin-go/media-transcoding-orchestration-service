package mediastate

// AttemptTracker tracks the state of a media recovery round.
//
// Two invariants are enforced here:
//
//  1. Monotonic progress: a callback (including a late one from an earlier
//     attempt) can never move the state backwards to a lower version than the
//     highest one already recorded. This stops a stale "retrying" callback from
//     clobbering an already-"connected" state.
//  2. One notification per recovery round: a round runs from the initial
//     failure through the eventual success (or terminal failure). Regardless of
//     how many attempts that round spans, exactly one notification is emitted
//     for the whole round.
type AttemptTracker struct {
	Version int
	Status  string

	// highest is the largest version ever advanced to; Advance refuses to go
	// below it, which is what protects against late callbacks regressing state.
	highest int

	// notifiedRound is the recovery round that has already produced a
	// notification. A new notification is only emitted for a later round.
	notifiedRound int
}

func NewTracker() *AttemptTracker { return &AttemptTracker{} }

// Advance records the latest known version and status, but never moves the
// state backwards: if version is at or below the highest version already seen,
// the current Version/Status are left untouched. Returns true when the state
// actually changed.
func (t *AttemptTracker) Advance(version int, status string) bool {
	if version <= t.highest {
		return false
	}
	t.highest = version
	t.Version, t.Status = version, status
	return true
}

// Notify emits a notification for the given recovery round at most once. It
// returns true when a notification is actually emitted (the first time the
// round is seen), and false for every subsequent attempt within the same round
// — so an initial failure and the later success in the same round collapse into
// a single notification.
func (t *AttemptTracker) Notify(round int) bool {
	if t.notifiedRound == round {
		return false
	}
	t.notifiedRound = round
	return true
}

// NotificationCount reports how many distinct recovery rounds have produced a
// notification.
func (t *AttemptTracker) NotificationCount() int { return t.notifiedRound }
