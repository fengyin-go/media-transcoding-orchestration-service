package mediastate

import "sync/atomic"

type BitrateSnapshot struct{ Values map[string]int }
type BitrateIndex struct {
	current atomic.Pointer[BitrateSnapshot]
}

func NewBitrateIndex() *BitrateIndex {
	i := &BitrateIndex{}
	i.current.Store(&BitrateSnapshot{Values: map[string]int{}})
	return i
}

// Set publishes a new immutable snapshot. It copies the current values before
// applying the update so that any snapshot previously returned by View stays
// frozen at the data it was read with, even while an async reader still holds
// a pointer to it.
func (i *BitrateIndex) Set(key string, value int) {
	for {
		old := i.current.Load()
		updated := &BitrateSnapshot{Values: make(map[string]int, len(old.Values)+1)}
		for k, v := range old.Values {
			updated.Values[k] = v
		}
		updated.Values[key] = value
		// If the current snapshot is still the one we copied from, swap it in.
		// Otherwise retry from the latest snapshot to avoid losing concurrent updates.
		if i.current.CompareAndSwap(old, updated) {
			return
		}
	}
}

func (i *BitrateIndex) View() *BitrateSnapshot {
	return i.current.Load()
}
