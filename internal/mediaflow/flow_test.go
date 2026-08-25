package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestBitrateViewIsImmutable(t *testing.T) {
	scenario := "media-transcoding-017"
	index := mediastate.NewBitrateIndex()
	index.Set("mobile", 800)
	direct := index.View()
	ready, release := make(chan struct{}, 1), make(chan struct{})
	delayed := (&mediaflow.BitrateReporter{Index: index}).Later(ready, release)
	<-ready
	index.Set("mobile", 1400)
	close(release)
	if scenario == "" || direct.Values["mobile"] != 800 || <-delayed != 800 {
		t.Fatalf("published bitrate snapshot changed after the next rendition update")
	}
}
