package mediaflow

import (
	"context"
	"media-transcoding/internal/mediastate"
)

type JobAwaiter struct{ CompletionWaiter *mediastate.CompletionWaiter }

func (a *JobAwaiter) WaitForCompletion(ctx context.Context, key string, started chan<- struct{}) error {
	a.CompletionWaiter.Attach(key, context.Background())
	return a.CompletionWaiter.AwaitSignal(key, started)
}
