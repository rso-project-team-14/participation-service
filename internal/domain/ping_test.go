package domain

import (
	"testing"
	"time"
)

func TestPing(t *testing.T) {
	fixed := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	s := NewService("participation", func() time.Time { return fixed })

	got := s.Ping()
	want := PingResult{Service: "participation", Version: Version, Time: "2026-01-02T02:04:05Z"}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestStartedAndReady(t *testing.T) {
	s := NewService("participation", time.Now)
	if s.Started() || s.Ready() {
		t.Fatal("must not be started or ready before MarkStarted")
	}
	s.MarkStarted()
	if !s.Started() || !s.Ready() {
		t.Fatal("must be started and ready after MarkStarted")
	}
}
