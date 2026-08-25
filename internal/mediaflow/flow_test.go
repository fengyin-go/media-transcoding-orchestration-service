package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
	"time"
)

func TestProfileCallbackCanReadCommittedValue(t *testing.T) {
	scenario := "media-transcoding-013"
	result := (&mediaflow.ProfileCoordinator{Catalog: mediastate.NewProfileCatalog()}).Apply("mobile", "ready")
	var value string
	select {
	case value = <-result:
	case <-time.After(150 * time.Millisecond):
	}
	if scenario == "" || value != "ready" {
		t.Fatalf("profile update callback deadlocked while reading the committed profile")
	}
}
