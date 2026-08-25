package mediaflow

import "media-transcoding/internal/mediastate"

type ManifestReader struct{ ManifestIndex *mediastate.ManifestIndex }

func (o *ManifestReader) DelayedView(key string, ready chan<- struct{}, release <-chan struct{}) <-chan mediastate.Rendition {
	out := make(chan mediastate.Rendition, 1)
	go func() { ready <- struct{}{}; <-release; out <- *o.ManifestIndex.View(key) }()
	return out
}
