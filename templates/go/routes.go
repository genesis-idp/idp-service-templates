package main

import "net/http"

// routes registers your team's endpoints. Replace the example. Each pattern
// becomes the route label in metrics.
func (a *app) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		telemetry := "disabled"
		if a.exporting {
			telemetry = "otlp"
		}
		sendJSON(w, http.StatusOK, map[string]any{"service": serviceName, "telemetry": telemetry})
	})
}
