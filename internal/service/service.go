package service

import (
	"errors"
	"strings"
	"time"

	"media-transcoding/internal/model"
	"media-transcoding/internal/store"
)

var ErrInvalidJob = errors.New("invalid transcoding job")

type Service struct{ Store *store.Memory }

func New(memory *store.Memory) *Service { return &Service{Store: memory} }

func (s *Service) Submit(id, source, profile string) (model.Job, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(source) == "" || strings.TrimSpace(profile) == "" {
		return model.Job{}, ErrInvalidJob
	}
	job := model.Job{ID: id, Source: source, Profile: profile, State: "queued", UpdatedAt: time.Now().UTC()}
	s.Store.Save(job)
	return job, nil
}

func (s *Service) Get(id string) (model.Job, error) { return s.Store.Get(id) }
