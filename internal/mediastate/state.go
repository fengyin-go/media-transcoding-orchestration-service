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
	defer c.mu.Unlock()
	c.profiles[id] = value
	if notify != nil {
		notify()
	}
}
