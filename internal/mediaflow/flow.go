package mediaflow

import "media-transcoding/internal/mediastate"

type Publisher struct{ Events []string }
type ManifestService struct {
	ManifestStore *mediastate.ManifestStore
	Publisher     *Publisher
}

func (s *ManifestService) PublishManifest(value string) error {
	s.Publisher.Events = append(s.Publisher.Events, value)
	return s.ManifestStore.Persist(value)
}
