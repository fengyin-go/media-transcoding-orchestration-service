package store

import (
	"errors"
	"sync"

	"media-transcoding/internal/model"
)

var ErrNotFound = errors.New("transcoding job not found")

type Memory struct {
	mu   sync.RWMutex
	jobs map[string]model.Job
}

func NewMemory() *Memory { return &Memory{jobs: make(map[string]model.Job)} }

func (m *Memory) Save(job model.Job) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs[job.ID] = job
}

func (m *Memory) Get(id string) (model.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	job, ok := m.jobs[id]
	if !ok {
		return model.Job{}, ErrNotFound
	}
	return job, nil
}
