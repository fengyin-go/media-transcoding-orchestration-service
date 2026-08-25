package mediaflow

import "media-transcoding/internal/mediastate"

type DecoderBatch struct{ Guard *mediastate.DecoderGuard }

func (b *DecoderBatch) RecoverThenContinue() <-chan struct{} {
	func() { defer func() { _ = recover() }(); b.Guard.Handle(func() { panic("bad media header") }) }()
	done := make(chan struct{})
	go func() { b.Guard.Handle(func() {}); close(done) }()
	return done
}
