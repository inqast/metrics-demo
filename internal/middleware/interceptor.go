package middleware

import (
	"net/http"
	"time"
)

type (
	metrics interface {
		IncActiveConnections()
		DecActiveConnections()
		ObserveRequestDuration(method string, url string, duration time.Duration)
		IncRequestsTotal(method string, url string, statusCode int)
	}

	service struct {
		m metrics
	}
)

func New(m metrics) *service {
	return &service{
		m: m,
	}
}

func (s *service) Intercept(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		s.m.IncActiveConnections()
		defer s.m.DecActiveConnections()

		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duration := time.Since(start)
		s.m.ObserveRequestDuration(r.Method, r.URL.Path, duration)
		s.m.IncRequestsTotal(r.Method, r.URL.Path, wrapped.statusCode)
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
