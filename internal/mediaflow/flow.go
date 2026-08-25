package mediaflow

import "media-transcoding/internal/mediastate"

type BitrateReporter struct{ Index *mediastate.BitrateIndex }

func (r *BitrateReporter) Later(ready chan<- struct{}, release <-chan struct{}) <-chan int {
	snapshot := r.Index.View()
	out := make(chan int, 1)
	go func() { ready <- struct{}{}; <-release; out <- snapshot.Values["mobile"] }()
	return out
}
