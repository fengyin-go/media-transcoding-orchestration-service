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
func (i *BitrateIndex) Set(key string, value int) {
	current := i.current.Load()
	current.Values[key] = value
}
func (i *BitrateIndex) View() *BitrateSnapshot {
	return i.current.Load()
}
