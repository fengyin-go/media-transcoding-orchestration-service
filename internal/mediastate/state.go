package mediastate

import "sync"

type ChunkCache struct {
	mu    sync.RWMutex
	value []byte
}

func (c *ChunkCache) Save(value []byte) { c.mu.Lock(); defer c.mu.Unlock(); c.value = value }
func (c *ChunkCache) Load() []byte      { c.mu.RLock(); defer c.mu.RUnlock(); return c.value }
