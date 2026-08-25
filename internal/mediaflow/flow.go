package mediaflow

import (
	"fmt"
	"media-transcoding/internal/mediastate"
)

type CallbackSender struct{ CallbackStore *mediastate.CallbackStore }

func (s *CallbackSender) DeliverCallback(operation, mode string) error {
	err := s.CallbackStore.Record(operation+"-first", mode)
	if err != nil {
		return s.CallbackStore.Record(fmt.Sprintf("%s-retry", operation), mode)
	}
	return nil
}
