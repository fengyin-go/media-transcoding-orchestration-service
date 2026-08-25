package mediaflow

import "media-transcoding/internal/mediastate"

type PreviewSession struct{ Hub *mediastate.PreviewHub }

func (s *PreviewSession) Restart(key string) (string, error) {
	_ = s.Hub.Subscribe(key)
	s.Hub.Close(key)
	next := s.Hub.Subscribe(key)
	if err := s.Hub.Publish(key, "first-frame"); err != nil {
		return "", err
	}
	return <-next, nil
}
