package mediaflow

import (
	"context"
	"media-transcoding/internal/mediastate"
)

type ProbeManager struct{ ProbeScheduler *mediastate.ProbeScheduler }

func (m *ProbeManager) Serve(ctx context.Context) { m.ProbeScheduler.Begin(context.Background()) }
func (m *ProbeManager) Stop(ctx context.Context) error {
	select {
	case <-m.ProbeScheduler.Done():
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
