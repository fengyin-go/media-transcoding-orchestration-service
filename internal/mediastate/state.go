package mediastate

import "sync"

type Rendition struct {
	Name   string
	Active bool
}
type ManifestIndex struct {
	mu      sync.RWMutex
	members map[string]*Rendition
}

func NewManifestIndex() *ManifestIndex { return &ManifestIndex{members: map[string]*Rendition{}} }
func (r *ManifestIndex) Publish(key string, value Rendition) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if current := r.members[key]; current != nil {
		*current = value
		return
	}
	copy := value
	r.members[key] = &copy
}
func (r *ManifestIndex) View(key string) *Rendition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	value := r.members[key]
	if value == nil {
		return nil
	}
	return value
}
