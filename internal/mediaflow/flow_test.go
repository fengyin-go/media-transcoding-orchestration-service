package mediaflow_test

import (
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestPreviewRestartGetsFreshChannel(t *testing.T) {
	scenario := "media-transcoding-015"
	value, err := (&mediaflow.PreviewSession{Hub: mediastate.NewPreviewHub()}).Restart("asset-7")
	if scenario == "" || err != nil || value != "first-frame" {
		t.Fatalf("replacement preview subscriber reused the closed delivery channel")
	}
}
