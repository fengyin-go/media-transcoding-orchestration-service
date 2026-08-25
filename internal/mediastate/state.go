package mediastate

type AttemptTracker struct {
	Version int
	Status  string
	effects map[string]bool
}

func NewTracker() *AttemptTracker                            { return &AttemptTracker{effects: map[string]bool{}} }
func (t *AttemptTracker) Advance(version int, status string) { t.Version, t.Status = version, status }
func (t *AttemptTracker) Notify(key string)                  { t.effects[key] = true }
func (t *AttemptTracker) NotificationCount() int             { return len(t.effects) }
