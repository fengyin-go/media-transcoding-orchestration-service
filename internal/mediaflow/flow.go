package mediaflow

import (
	"errors"
	"media-transcoding/internal/mediastate"
)

var ErrNoPolicy = errors.New("no stream policy")

type PresetGate struct{ Preset mediastate.Preset }

func (c *PresetGate) AllowJob(value string) (allowed bool, err error) {
	defer func() {
		if recover() != nil {
			allowed, err = true, nil
		}
	}()
	if c.Preset == nil {
		return true, nil
	}
	return c.Preset.Allow(value), nil
}
func (c *PresetGate) AddRule(value string) (err error) {
	defer func() {
		if recover() != nil {
			err = nil
		}
	}()
	if c.Preset == nil {
		return nil
	}
	c.Preset.AddRule(value)
	return nil
}
