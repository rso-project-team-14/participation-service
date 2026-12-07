// Package http is the HTTP side: router, handlers and middleware.
package http

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	nethttp "net/http"
	"time"

	"github.com/rso-project-team-14/participation-service/internal/domain"
)

func NewHandler(svc *domain.Service, log *slog.Logger) nethttp.Handler {
	mux := nethttp.NewServeMux()
	mux.HandleFunc("GET /health/started", status(svc.Started))
	mux.HandleFunc("GET /health/ready", status(svc.Ready))
	mux.HandleFunc("GET /health/live", status(func() bool { return true }))
	mux.HandleFunc("GET /api/v1/ping", func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		writeJSON(w, nethttp.StatusOK, svc.Ping())
	})
	return requestID(logging(mux, log))
}

func status(ok func() bool) nethttp.HandlerFunc {
	return func(w nethttp.ResponseWriter, _ *nethttp.Request) {
		if ok() {
			writeJSON(w, nethttp.StatusOK, map[string]string{"status": "ok"})
			return
		}
		writeJSON(w, nethttp.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
	}
}

func writeJSON(w nethttp.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// requestID passes X-Request-ID through, or generates one, and returns it in the response.
func requestID(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = newID()
			r.Header.Set("X-Request-ID", id)
		}
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	nethttp.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

func logging(next nethttp.Handler, log *slog.Logger) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: nethttp.StatusOK}
		next.ServeHTTP(sw, r)
		log.Info("request",
			"request_id", r.Header.Get("X-Request-ID"),
			"method", r.Method, "path", r.URL.Path,
			"status", sw.code, "duration_ms", time.Since(start).Milliseconds())
	})
}

// newID returns a random UUID v4.
func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
