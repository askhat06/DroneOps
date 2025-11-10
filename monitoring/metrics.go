package monitoring

import (
	"expvar"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

type metricKey struct {
	Method string
	Route  string
	Status string
}

type routeKey struct {
	Method string
	Route  string
}

type recorder struct {
	mu        sync.Mutex
	requests  map[metricKey]int64
	durations map[routeKey]durationStat
}

type durationStat struct {
	Count int64
	Sum   float64
}

var (
	requestCountVar    = expvar.NewInt("http_requests_total")
	errorCountVar      = expvar.NewInt("http_errors_total")
	requestDurationVar = expvar.NewFloat("http_request_duration_seconds_sum")

	metrics = &recorder{
		requests:  make(map[metricKey]int64),
		durations: make(map[routeKey]durationStat),
	}
)

// ObserveRequest records metrics for an HTTP request/response cycle.
func ObserveRequest(r *http.Request, status int, duration time.Duration) {
	route := RouteName(r)
	method := r.Method
	statusLabel := http.StatusText(status)

	requestCountVar.Add(1)
	requestDurationVar.Add(duration.Seconds())

	metrics.mu.Lock()
	defer metrics.mu.Unlock()

	key := metricKey{Method: method, Route: route, Status: statusLabel}
	metrics.requests[key]++

	rKey := routeKey{Method: method, Route: route}
	stat := metrics.durations[rKey]
	stat.Count++
	stat.Sum += duration.Seconds()
	metrics.durations[rKey] = stat

	if status >= http.StatusBadRequest {
		errorCountVar.Add(1)
	}
}

// Handler exposes the metrics in Prometheus text format.
func Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		metrics.mu.Lock()
		defer metrics.mu.Unlock()

		keys := make([]metricKey, 0, len(metrics.requests))
		for k := range metrics.requests {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool {
			if keys[i].Route == keys[j].Route {
				if keys[i].Method == keys[j].Method {
					return keys[i].Status < keys[j].Status
				}
				return keys[i].Method < keys[j].Method
			}
			return keys[i].Route < keys[j].Route
		})

		for _, k := range keys {
			fmt.Fprintf(w, "http_requests_total{method=\"%s\",route=\"%s\",status=\"%s\"} %d\n", k.Method, k.Route, k.Status, metrics.requests[k])
		}

		dKeys := make([]routeKey, 0, len(metrics.durations))
		for k := range metrics.durations {
			dKeys = append(dKeys, k)
		}
		sort.Slice(dKeys, func(i, j int) bool {
			if dKeys[i].Route == dKeys[j].Route {
				return dKeys[i].Method < dKeys[j].Method
			}
			return dKeys[i].Route < dKeys[j].Route
		})

		for _, k := range dKeys {
			stat := metrics.durations[k]
			fmt.Fprintf(w, "http_request_duration_seconds_sum{method=\"%s\",route=\"%s\"} %f\n", k.Method, k.Route, stat.Sum)
			fmt.Fprintf(w, "http_request_duration_seconds_count{method=\"%s\",route=\"%s\"} %d\n", k.Method, k.Route, stat.Count)
		}
	})
}

// RouteName resolves the registered name for the route handling the request.
func RouteName(r *http.Request) string {
	if route := mux.CurrentRoute(r); route != nil {
		if name := route.GetName(); name != "" {
			return name
		}
		if tmpl, err := route.GetPathTemplate(); err == nil {
			return tmpl
		}
	}
	return r.URL.Path
}
