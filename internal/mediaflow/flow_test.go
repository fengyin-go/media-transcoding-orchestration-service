package mediaflow_test

import (
	"errors"
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestTemporaryConfigFailureCanReload(t *testing.T) {
	scenario, calls := "media-transcoding-014", 0
	fetch := func() (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("temporary config source failure")
		}
		return "h264-main", nil
	}
	value, err := (&mediaflow.DecoderBootstrap{Loader: &mediastate.ConfigLoader{}}).Resolve(fetch)
	if scenario == "" || err != nil || value != "h264-main" || calls != 2 {
		t.Fatalf("temporary decoder config failure remained cached across the retry")
	}
}
