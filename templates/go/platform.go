package main

// The endpoints and request handling that the platform relies on: probes,
// metrics, traces, and request logs. Your endpoints go in routes.go.

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/felixge/httpsnoop"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const serviceName = "${{SERVICE_NAME}}"

type app struct {
	log       *slog.Logger
	exporting bool // spans go to an OTLP collector
	draining  atomic.Bool
	startedAt time.Time
	registry  *prometheus.Registry
	requests  *prometheus.CounterVec
	durations *prometheus.HistogramVec
}

func newApp(log *slog.Logger, exporting bool) *app {
	a := &app{
		log:       log,
		exporting: exporting,
		startedAt: time.Now(),
		registry:  prometheus.NewRegistry(),
		// The platform's canary analysis queries these two series, so every
		// starter uses the same names.
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "HTTP requests served, by route and status code.",
		}, []string{"method", "route", "code"}),
		durations: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency, by route.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		}, []string{"route"}),
	}
	a.registry.MustRegister(a.requests, a.durations, collectors.NewGoCollector())
	return a
}

func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.healthz)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.Handle("GET /metrics", promhttp.HandlerFor(a.registry, promhttp.HandlerOpts{}))
	a.routes(mux)
	// otelhttp continues the caller's trace, so observe logs inside its span.
	return otelhttp.NewHandler(a.observe(mux), "http.server")
}

// healthz is liveness: the process is up. It never checks dependencies, so an
// outage downstream doesn't cause a restart loop.
func (a *app) healthz(w http.ResponseWriter, _ *http.Request) {
	sendJSON(w, http.StatusOK, map[string]any{"status": "ok", "uptime_s": int(time.Since(a.startedAt).Seconds())})
}

// readyz is readiness: take traffic only when the configuration is valid and
// the instance isn't draining. Extend it with real connection checks.
func (a *app) readyz(w http.ResponseWriter, _ *http.Request) {
	deps := []dependency{checkDependency("postgres", "DATABASE_URL"), checkDependency("messaging", "MESSAGING_ENDPOINT")}
	ready := !a.draining.Load()
	for _, d := range deps {
		ready = ready && d.Status != "invalid_url"
	}
	code, status := http.StatusOK, "ready"
	if !ready {
		code, status = http.StatusServiceUnavailable, "not_ready"
	}
	sendJSON(w, code, map[string]any{"status": status, "dependencies": deps})
}

type dependency struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Host   string `json:"host,omitempty"` // never the full URL, which can hold credentials
}

func checkDependency(name, envVar string) dependency {
	value := os.Getenv(envVar)
	if value == "" {
		return dependency{Name: name, Status: "not_configured"}
	}
	u, err := url.Parse(value)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return dependency{Name: name, Status: "invalid_url"}
	}
	return dependency{Name: name, Status: "configured", Host: u.Host}
}

// observe records metrics and one log line for each request, and turns a panic
// into a 500, so a release that panics shows up in the canary's error rate.
func (a *app) observe(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panicked := false
		// httpsnoop keeps http.Flusher and http.Hijacker, so streaming and
		// WebSocket handlers still work.
		m := httpsnoop.CaptureMetricsFn(w, func(w http.ResponseWriter) {
			defer func() {
				if p := recover(); p != nil {
					panicked = true
					a.log.ErrorContext(r.Context(), "handler panicked", "panic", fmt.Sprint(p), "stack", string(debug.Stack()))
				}
			}()
			mux.ServeHTTP(w, r)
		})
		status := m.Code
		if panicked {
			status = http.StatusInternalServerError
			if m.Written == 0 {
				sendJSON(w, status, map[string]any{"error": "internal_error"})
			}
		}

		// Label with the pattern and known methods, never with the client's
		// input, so a scanner can't create a time series for each request.
		route := "other"
		if i := strings.Index(r.Pattern, "/"); i >= 0 {
			route = strings.TrimSuffix(r.Pattern[i:], "{$}")
		}
		a.requests.WithLabelValues(methodLabel(r.Method), route, strconv.Itoa(status)).Inc()
		a.durations.WithLabelValues(route).Observe(m.Duration.Seconds())
		a.log.InfoContext(r.Context(), "request", "method", r.Method, "path", r.URL.Path,
			"status", status, "duration_ms", float64(m.Duration.Microseconds())/1000)
		if panicked && m.Written > 0 {
			panic(http.ErrAbortHandler) // drop the connection, so a truncated body doesn't look complete
		}
	})
}

func methodLabel(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return method
	}
	return "other"
}

func sendJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body) // the client left; the request log has the status
}
