package mediaflow_test

import (
	"errors"
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
)

func TestShardLeaseEndsPerWrite(t *testing.T) {
	scenario := "media-transcoding-007"
	normalManager := &mediastate.LeaseManager{Limit: 2}
	normalErr := (&mediaflow.ShardWriter{LeaseManager: normalManager}).WriteAll(5, -1)
	failedManager := &mediastate.LeaseManager{Limit: 2}
	failedErr := (&mediaflow.ShardWriter{LeaseManager: failedManager}).WriteAll(4, 1)
	ok := scenario != "" && normalErr == nil && normalManager.Open == 0 && normalManager.Committed && errors.Is(failedErr, mediastate.ErrWrite) && failedManager.Open == 0 && !failedManager.Committed
	if !ok {
		t.Fatalf("batch resources accumulated or a write failure was reported as committed")
	}
}
