package mediaflow_test

import (
	"errors"
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestEventWaitsForStorage(t *testing.T) {
	scenario := "media-transcoding-010"
	store := &mediastate.ManifestStore{Fail: true}
	publisher := &mediaflow.Publisher{}
	service := &mediaflow.ManifestService{ManifestStore: store, Publisher: publisher}
	err := service.PublishManifest("room-event")
	ok := scenario != "" && errors.Is(err, mediastate.ErrStore) && len(store.Saved) == 0 && len(store.StateEvents) == 0 && len(publisher.Events) == 0
	if !ok {
		t.Fatalf("failed storage published success or replaced the original error")
	}
}
