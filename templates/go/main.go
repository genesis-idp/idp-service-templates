// ${{SERVICE_NAME}}: generated from the go golden path template.
//
// Configuration comes only from environment variables that the platform sets:
//
//	DATABASE_URL, MESSAGING_ENDPOINT   from Azure Key Vault or Terraform
//	APP_ENV, APP_VERSION, COST_CENTER  from the blueprint
//	OTEL_*                             from the platform Helm chart
//
// The service runs locally with no cloud resources: missing settings report
// "not_configured" instead of crashing.
package main

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
)

const (
	// Kubernetes sends SIGKILL 30 seconds after SIGTERM. Requests get 10 of
	// those seconds to finish, and the last spans get 5 to export.
	drainTimeout = 10 * time.Second
	flushTimeout = 5 * time.Second
)

func main() {
	log := newLogger(os.Stdout)
	run := runServer
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		run = migrate
	}
	if err := run(log); err != nil {
		log.Error("exiting", "error", err.Error())
		os.Exit(1)
	}
}

func runServer(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) { log.Warn("telemetry", "error", err.Error()) }))
	exporting, stopTelemetry, err := setupTelemetry(ctx)
	if err != nil {
		return err
	}
	ln, err := net.Listen("tcp", ":"+cmp.Or(os.Getenv("PORT"), "8080"))
	if err != nil {
		return err
	}
	log.Info("listening", "addr", ln.Addr().String(), "telemetry", exporting)

	a := newApp(log, exporting)
	serveErr := a.serve(ctx, ln, a.handler())

	flushCtx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	defer cancel()
	if err := stopTelemetry(flushCtx); err != nil {
		// Lost spans aren't a failed shutdown.
		log.Warn("telemetry flush failed", "error", err.Error())
	}
	return serveErr
}

// serve handles requests until ctx ends, then drains: readiness fails, the
// listener closes, and requests in flight finish.
func (a *app) serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	a.draining.Store(true)
	a.log.Info("shutting_down")
	drainCtx, cancel := context.WithTimeout(context.Background(), drainTimeout)
	defer cancel()
	if err := srv.Shutdown(drainCtx); err != nil {
		return errors.Join(errors.New("requests were still in flight at the drain deadline"), err)
	}
	return nil
}
