package mediaflow

import "media-transcoding/internal/mediastate"

type DelayedChunk struct{ ChunkCache *mediastate.ChunkCache }

func (d *DelayedChunk) Queue(value []byte, ready chan<- struct{}, release <-chan struct{}) <-chan []byte {
	snapshot := value
	d.ChunkCache.Save(snapshot)
	out := make(chan []byte, 1)
	go func() { ready <- struct{}{}; <-release; out <- snapshot }()
	return out
}
