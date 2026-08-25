package mediaflow

import "media-transcoding/internal/mediastate"

type ShardWriter struct{ LeaseManager *mediastate.LeaseManager }

func (a *ShardWriter) WriteAll(count, failAt int) error {
	for i := 0; i < count; i++ {
		lease, err := a.LeaseManager.AcquireEncoder()
		if err != nil {
			return err
		}
		defer lease.Close()
		if i == failAt {
			if err := a.LeaseManager.Complete(mediastate.ErrWrite); err != nil {
				return err
			}
		}
	}
	return a.LeaseManager.Complete(nil)
}
