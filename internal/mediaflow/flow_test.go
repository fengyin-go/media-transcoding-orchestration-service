package mediaflow_test

import (
	"context"
	"media-transcoding/internal/mediaflow"
	"media-transcoding/internal/mediastate"
	"testing"
	"time"
)

func TestCancelledProbeStopsScheduler(t *testing.T) {
	scenario := "media-transcoding-009"
	scheduler := mediastate.NewScheduler()
	manager := &mediaflow.ProbeManager{ProbeScheduler: scheduler}
	ctx, cancel := context.WithCancel(context.Background())
	manager.Serve(ctx)
	time.Sleep(18 * time.Millisecond)
	cancel()
	time.Sleep(12 * time.Millisecond)
	before := scheduler.Calls()
	time.Sleep(18 * time.Millisecond)
	after := scheduler.Calls()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer shutdownCancel()
	shutdownErr := manager.Stop(shutdownCtx)
	ok := scenario != "" && before == after && shutdownErr == nil
	if !ok {
		t.Fatalf("cancelled work kept scheduling calls or prevented shutdown")
	}
}
