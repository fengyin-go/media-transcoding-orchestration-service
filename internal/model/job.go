package model

import "time"

type Job struct {
	ID        string    `json:"id"`
	Source    string    `json:"source"`
	Profile   string    `json:"profile"`
	State     string    `json:"state"`
	UpdatedAt time.Time `json:"updated_at"`
}
