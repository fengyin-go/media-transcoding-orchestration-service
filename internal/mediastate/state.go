package mediastate

import "sync"

type ConfigLoader struct {
	once  sync.Once
	value string
	err   error
}

func (l *ConfigLoader) Load(fetch func() (string, error)) (string, error) {
	l.once.Do(func() { l.value, l.err = fetch() })
	return l.value, l.err
}
