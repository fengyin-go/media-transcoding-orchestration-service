package mediastate

import "sync"

type ProfileCatalog struct {
	mu       sync.Mutex
	profiles map[string]string
}

func NewProfileCatalog() *ProfileCatalog { return &ProfileCatalog{profiles: map[string]string{}} }
func (c *ProfileCatalog) Snapshot(id string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.profiles[id]
}
func (c *ProfileCatalog) Update(id, value string, notify func()) {
	c.mu.Lock()
	c.profiles[id] = value
	c.mu.Unlock()
	// Invoke the callback only after the write is committed and the lock is
	// released, so a notify that reads back via Snapshot does not block on the
	// lock this Update still holds.
	if notify != nil {
		notify()
	}
}
