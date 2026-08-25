package mediaflow

import "media-transcoding/internal/mediastate"

type ProfileCoordinator struct{ Catalog *mediastate.ProfileCatalog }

func (c *ProfileCoordinator) Apply(id, value string) <-chan string {
	result := make(chan string, 1)
	go c.Catalog.Update(id, value, func() { result <- c.Catalog.Snapshot(id) })
	return result
}
