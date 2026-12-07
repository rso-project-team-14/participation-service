// Package domain holds the logic of the service. It knows nothing about HTTP.
package domain

import (
	"sync/atomic"
	"time"
)

const Version = "0.1.0"

type PingResult struct {
	Service string `json:"service"`
	Version string `json:"version"`
	Time    string `json:"time"`
}

type Service struct {
	name    string
	now     func() time.Time
	started atomic.Bool
}

func NewService(name string, now func() time.Time) *Service {
	return &Service{name: name, now: now}
}

// Ping builds the static ping answer. Time is UTC, ISO 8601 with Z.
func (s *Service) Ping() PingResult {
	return PingResult{
		Service: s.name,
		Version: Version,
		Time:    s.now().UTC().Format(time.RFC3339),
	}
}

// MarkStarted records that the service finished starting.
func (s *Service) MarkStarted() { s.started.Store(true) }

// Started reports whether the service finished starting.
func (s *Service) Started() bool { return s.started.Load() }

// Ready reports whether the service can handle requests. With no database
// or outgoing calls yet, it is true once the service has started.
func (s *Service) Ready() bool { return s.Started() }
