package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testTraceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	testParent  = "00-" + testTraceID + "-00f067aa0ba902b7-01"
)

// testApp returns the service's full handler, and the buffer its logs go to.
func testApp(t *testing.T) (http.Handler, *app, *bytes.Buffer) {
	t.Helper()
	_, stop, err := setupTelemetry(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stop(context.Background()) })
	logs := &bytes.Buffer{}
	a := newApp(newLogger(logs), false)
	return a.handler(), a, logs
}

func get(t *testing.T, h http.Handler, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("traceparent", testParent)
	h.ServeHTTP(rec, req)
	body := map[string]any{}
	if strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
	}
	return rec, body
}

func TestReadiness(t *testing.T) {
	const secret = "s3cret"
	tests := []struct {
		name, databaseURL string
		draining          bool
		code              int
		status            string
	}{
		{"no dependencies configured", "", false, 200, "not_configured"},
		{"valid URL", "postgres://app:" + secret + "@db.example.com:5432/app", false, 200, "configured"},
		{"URL without a host", "not-a-url", false, 503, "invalid_url"},
		{"draining", "", true, 503, "not_configured"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", tt.databaseURL)
			t.Setenv("MESSAGING_ENDPOINT", "")
			h, a, _ := testApp(t)
			a.draining.Store(tt.draining)

			rec, body := get(t, h, "/readyz")
			if rec.Code != tt.code {
				t.Errorf("readyz = %d, want %d", rec.Code, tt.code)
			}
			if got := body["dependencies"].([]any)[0].(map[string]any)["status"]; got != tt.status {
				t.Errorf("postgres status = %v, want %s", got, tt.status)
			}
			if strings.Contains(rec.Body.String(), secret) {
				t.Error("readyz leaks the database password")
			}
			// Liveness never depends on configuration or draining, or a bad
			// setting would cause a restart loop.
			if rec, _ := get(t, h, "/healthz"); rec.Code != 200 {
				t.Errorf("healthz = %d, want 200", rec.Code)
			}
		})
	}
}

func TestRequestLogCarriesTheCallersTrace(t *testing.T) {
	h, _, logs := testApp(t)
	get(t, h, "/")
	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatalf("log line isn't one JSON object: %q", logs)
	}
	if entry["trace_id"] != testTraceID {
		t.Errorf("trace_id = %v, want %s", entry["trace_id"], testTraceID)
	}
	if id, _ := entry["span_id"].(string); len(id) != 16 {
		t.Errorf("span_id = %q, want 16 hex digits", id)
	}
	if entry["level"] != "info" || entry["msg"] != "request" || entry["ts"] == nil {
		t.Errorf("unexpected log fields: %v", entry)
	}
}

func TestMetricsUseRoutePatternsAsLabels(t *testing.T) {
	h, _, _ := testApp(t)
	get(t, h, "/healthz")
	get(t, h, "/wp-admin/1")
	get(t, h, "/wp-admin/2")
	rec, _ := get(t, h, "/metrics")
	// The canary analysis queries these series, so the names are a contract.
	for _, want := range []string{
		`http_requests_total{code="200",method="GET",route="/healthz"} 1`,
		`http_requests_total{code="404",method="GET",route="other"} 2`,
		`http_request_duration_seconds_count{route="/healthz"} 1`,
	} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("metrics lack %s", want)
		}
	}
}

func TestPanicIsRecordedAsAServerError(t *testing.T) {
	_, a, logs := testApp(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /boom", func(http.ResponseWriter, *http.Request) { panic("nil map") })
	h := a.observe(mux)
	if rec, _ := get(t, h, "/boom"); rec.Code != 500 {
		t.Errorf("GET /boom = %d, want 500", rec.Code)
	}
	// Without this series, a canary that panics would look healthy.
	rec, _ := get(t, a.handler(), "/metrics")
	if want := `http_requests_total{code="500",method="GET",route="/boom"} 1`; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("metrics lack %s", want)
	}
	if !strings.Contains(logs.String(), `"panic":"nil map"`) || !strings.Contains(logs.String(), `"status":500`) {
		t.Errorf("logs lack the panic or its request: %s", logs)
	}
}

func TestArbitraryMethodsShareOneLabel(t *testing.T) {
	_, a, _ := testApp(t)
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook", func(http.ResponseWriter, *http.Request) {})
	a.observe(mux).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("ZZZQ", "/webhook", nil))
	rec, _ := get(t, a.handler(), "/metrics")
	if want := `http_requests_total{code="200",method="other",route="/webhook"} 1`; !strings.Contains(rec.Body.String(), want) {
		t.Errorf("metrics lack %s", want)
	}
}

func TestHandlersCanStream(t *testing.T) {
	_, a, _ := testApp(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, _ *http.Request) {
		if _, ok := w.(http.Flusher); !ok {
			t.Error("the request wrapper hides http.Flusher")
		}
	})
	get(t, a.observe(mux), "/events")
}

func TestMalformedTelemetryAttributesDontStopTheService(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "cost_center=CC-4092-PRO,broken")
	_, stop, err := setupTelemetry(context.Background())
	if err != nil {
		t.Fatalf("setupTelemetry = %v, want nil", err)
	}
	_ = stop(context.Background())
}

func TestShutdownFinishesRequestsInFlight(t *testing.T) {
	_, a, _ := testApp(t)
	started, release := make(chan struct{}), make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusNoContent)
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	served := make(chan error, 1)
	go func() { served <- a.serve(ctx, ln, slow) }()

	code := make(chan int, 1)
	go func() {
		res, err := http.Get("http://" + ln.Addr().String())
		if err != nil {
			code <- 0
			return
		}
		defer res.Body.Close()
		code <- res.StatusCode
	}()
	<-started
	stop() // what SIGTERM does
	for deadline := time.Now().Add(5 * time.Second); !a.draining.Load(); time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the service didn't start draining")
		}
	}
	select {
	case err := <-served:
		t.Fatalf("serve returned with a request in flight: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	close(release)
	if got := <-code; got != http.StatusNoContent {
		t.Errorf("request in flight got %d, want 204", got)
	}
	if err := <-served; err != nil {
		t.Errorf("serve = %v, want nil", err)
	}
}
