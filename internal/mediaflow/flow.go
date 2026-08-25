package mediaflow

import "media-transcoding/internal/mediastate"

type ProfileCreator struct{ ProfileBuilder *mediastate.ProfileBuilder }

func (c *ProfileCreator) CreateProfile(id string, fail bool) (value *mediastate.EncodingProfile, err error) {
	defer func() {
		if r := recover(); r != nil {
			value = nil
			err = mediastate.ErrBuild
		}
	}()
	return c.ProfileBuilder.Assemble(id, fail), nil
}
