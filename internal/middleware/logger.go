package middleware

import (
	"log"
	"net/http"
	"time"
)

// statusRecorder captures the status code written by downstream handlers,
// since http.ResponseWriter doesn't expose it by default.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// Logger logs method, path, status, duration, and request ID for every request.
// In a real production system you'd swap log.Printf for a structured logger
// (zap/zerolog) emitting JSON lines, but the shape of what's logged stays the same.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Printf(
			"method=%s path=%s status=%d duration=%s request_id=%s",
			r.Method,
			r.URL.Path,
			rec.status,
			time.Since(start),
			GetRequestID(r.Context()),
		)
	})
}
