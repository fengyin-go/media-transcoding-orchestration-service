package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestFailedProfileLeavesNoCache(t *testing.T) {
	scenario := "media-transcoding-011"
	builder := mediastate.NewBuilder()
	creator := &mediaflow.ProfileCreator{ProfileBuilder: builder}
	value, err := creator.CreateProfile("room-broken", true)
	cached, exists := builder.Lookup("room-broken")
	other, otherErr := creator.CreateProfile("room-good", false)
	ok := scenario != "" && value == nil && err != nil && !exists && cached == nil && builder.CachedCount() == 1 && otherErr == nil && other != nil && other.Ready
	if !ok {
		t.Fatalf("recovered build exposed a partial object or polluted the descriptor index")
	}
}
