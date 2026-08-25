package mediastate

import "sync"

type ConfigLoader struct {
	mu    sync.Mutex
	value string
	err   error
	done  bool
}

func (l *ConfigLoader) Load(fetch func() (string, error)) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.done {
		return l.value, l.err
	}
	value, err := fetch()
	if err != nil {
		// Transient failure: do not cache it so a retry re-reads the
		// config source instead of returning the stale first error.
		return value, err
	}
	l.value, l.err, l.done = value, nil, true
	return value, nil
}
