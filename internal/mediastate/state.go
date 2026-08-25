package mediastate

import "errors"

var ErrLimit = errors.New("stream resource limit")
var ErrWrite = errors.New("stream write failed")

type LeaseManager struct {
	Open      int
	Limit     int
	Committed bool
}
type EncoderLease struct {
	manager *LeaseManager
	closed  bool
}

func (m *LeaseManager) AcquireEncoder() (*EncoderLease, error) {
	if m.Open >= m.Limit {
		return nil, ErrLimit
	}
	m.Open++
	return &EncoderLease{manager: m}, nil
}
func (l *EncoderLease) Close() {
	if !l.closed {
		l.closed = true
		l.manager.Open--
	}
}
func (m *LeaseManager) Complete(err error) error {
	if err != nil {
		// A failed write must not be reported as committed: leave Committed
		// false and surface the error so callers can preserve the failure.
		return err
	}
	m.Committed = true
	return nil
}
