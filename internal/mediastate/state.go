package mediastate

import "errors"

var ErrStore = errors.New("stream store failed")

type ManifestStore struct {
	Saved       []string
	StateEvents []string
	Fail        bool
}

func (s *ManifestStore) Persist(value string) error {
	if s.Fail {
		// Storage failed: the manifest is not persisted, so do not record it.
		// Report the store failure rather than a rollback failure so the caller
		// (and any API receipt) surfaces the original storage error.
		return ErrStore
	}
	s.Saved = append(s.Saved, value)
	return nil
}
