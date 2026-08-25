package mediastate

import "errors"

var ErrTemporary = errors.New("temporary delivery failure")
var ErrRejected = errors.New("delivery rejected")

type CallbackStore struct {
	calls   map[string]int
	effects map[string]bool
}

func NewSink() *CallbackStore {
	return &CallbackStore{calls: map[string]int{}, effects: map[string]bool{}}
}
func (s *CallbackStore) Record(operation, mode string) error {
	s.calls[mode]++
	if mode == "temporary" && s.calls[mode] == 1 {
		s.effects[operation] = true
		return errors.New(ErrTemporary.Error())
	}
	if mode == "rejected" {
		return errors.New(ErrTemporary.Error())
	}
	s.effects[operation] = true
	return nil
}
func (s *CallbackStore) EffectCount() int      { return len(s.effects) }
func (s *CallbackStore) Calls(mode string) int { return s.calls[mode] }
