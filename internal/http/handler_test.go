package http

import (
	"encoding/json"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rso-project-team-14/participation-service/internal/domain"
)

func newServer(started bool) (*httptest.Server, *domain.Service) {
	svc := domain.NewService("participation", func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) })
	if started {
		svc.MarkStarted()
	}
	log := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return httptest.NewServer(NewHandler(svc, log)), svc
}

func get(t *testing.T, url string) *nethttp.Response {
	t.Helper()
	resp, err := nethttp.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestPing(t *testing.T) {
	srv, _ := newServer(true)
	defer srv.Close()

	resp := get(t, srv.URL+"/api/v1/ping")
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content type %q", ct)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"service": "participation", "version": "0.1.0", "time": "2026-01-02T03:04:05Z"}
	for k, v := range want {
		if body[k] != v {
			t.Errorf("%s = %q, want %q", k, body[k], v)
		}
	}
	if len(body) != len(want) {
		t.Errorf("unexpected fields: %v", body)
	}
}

func TestHealthStarted(t *testing.T) {
	srv, svc := newServer(false)
	defer srv.Close()

	for _, p := range []string{"/health/started", "/health/ready"} {
		if c := get(t, srv.URL+p).StatusCode; c != 503 {
			t.Errorf("%s before start: %d, want 503", p, c)
		}
	}
	if c := get(t, srv.URL+"/health/live").StatusCode; c != 200 {
		t.Errorf("live: %d, want 200", c)
	}

	svc.MarkStarted()
	for _, p := range []string{"/health/started", "/health/ready", "/health/live"} {
		resp := get(t, srv.URL+p)
		if resp.StatusCode != 200 {
			t.Errorf("%s after start: %d, want 200", p, resp.StatusCode)
		}
		var body map[string]string
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body["status"] != "ok" {
			t.Errorf("%s body %v err %v", p, body, err)
		}
	}
}

func TestRequestID(t *testing.T) {
	srv, _ := newServer(true)
	defer srv.Close()

	if id := get(t, srv.URL+"/health/live").Header.Get("X-Request-ID"); len(id) != 36 {
		t.Errorf("generated id %q", id)
	}
	req, _ := nethttp.NewRequest("GET", srv.URL+"/health/live", nil)
	req.Header.Set("X-Request-ID", "abc")
	resp, err := nethttp.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := resp.Header.Get("X-Request-ID"); got != "abc" {
		t.Errorf("echoed id %q", got)
	}
}
