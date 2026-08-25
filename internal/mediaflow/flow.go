package mediaflow

import "media-transcoding/internal/mediastate"

type DecoderBootstrap struct{ Loader *mediastate.ConfigLoader }

func (b *DecoderBootstrap) Resolve(fetch func() (string, error)) (string, error) {
	value, err := b.Loader.Load(fetch)
	if err != nil {
		return b.Loader.Load(fetch)
	}
	return value, nil
}
