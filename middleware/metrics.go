package middleware

import (
	"net/http"
	"time"

	"drone-ops/monitoring"
)

// Metrics records Prometheus and expvar metrics for each HTTP request.
func Metrics() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			recorder := newResponseRecorder(w)
			start := time.Now()

			next.ServeHTTP(recorder, r)

			duration := time.Since(start)
			monitoring.ObserveRequest(r, recorder.Status(), duration)
		})
	}
}
