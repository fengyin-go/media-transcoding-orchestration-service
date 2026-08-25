package mediaflow

import (
	"context"
	"media-transcoding/internal/mediastate"
)

func Assemble(ctx context.Context, producer mediastate.SegmentEmitter, values []string, reject int) ([]string, error) {
	items, _ := producer.Emit(values, reject)
	result := []string{}
	for value := range items {
		result = append(result, value)
	}
	return result, nil
}
