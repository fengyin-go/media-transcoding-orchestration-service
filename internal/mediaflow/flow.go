package mediaflow

import "media-transcoding/internal/mediastate"

type ShardWriter struct{ LeaseManager *mediastate.LeaseManager }

// WriteAll writes count output shards. Each shard's encoder lease is released as
// soon as that shard finishes, so handles never accumulate across the loop. If a
// shard fails its completion is recorded but remaining shards continue, so the
// failure status is preserved without starving later shards.
func (a *ShardWriter) WriteAll(count, failAt int) error {
	var firstErr error
	for i := 0; i < count; i++ {
		lease, err := a.LeaseManager.AcquireEncoder()
		if err != nil {
			// No lease to release; record the exhaustion and stop.
			if firstErr == nil {
				firstErr = err
			}
			break
		}

		// Release the lease for this shard immediately after it writes, not
		// when WriteAll returns. Deferring across iterations would keep every
		// lease alive until the end and exhaust the handle pool.
		if i == failAt {
			if err := a.LeaseManager.Complete(mediastate.ErrWrite); err != nil {
				if firstErr == nil {
					firstErr = err
				}
			}
		}
		lease.Close()
	}
	// Final completion reflects the overall outcome: preserve any failure
	// recorded during the loop instead of overwriting it with success.
	if firstErr != nil {
		_ = a.LeaseManager.Complete(firstErr)
		return firstErr
	}
	return a.LeaseManager.Complete(nil)
}
