package mediaflow

import "media-transcoding/internal/mediastate"

type Publisher struct{ Events []string }
type ManifestService struct {
	ManifestStore *mediastate.ManifestStore
	Publisher     *Publisher
}

func (s *ManifestService) PublishManifest(value string) error {
	// Persist before publishing: a store failure must not surface as a
	// success event to subscribers, so only emit once the manifest is saved.
	if err := s.ManifestStore.Persist(value); err != nil {
		return err
	}
	s.Publisher.Events = append(s.Publisher.Events, value)
	return nil
}
