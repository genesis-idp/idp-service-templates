package main

import (
	"cmp"
	"context"
	"errors"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// setupTelemetry installs the global tracer and returns whether it exports
// spans, and a function that flushes them.
//
// The platform Helm chart sets OTEL_SERVICE_NAME, OTEL_RESOURCE_ATTRIBUTES
// (cost_center, owner_team, deployment.environment), and
// OTEL_EXPORTER_OTLP_ENDPOINT, so services never hard-code telemetry settings.
// Without an endpoint, for example on a laptop, nothing is exported, but spans
// still exist, so logs keep their trace IDs.
func setupTelemetry(ctx context.Context) (exporting bool, stop func(context.Context) error, err error) {
	res, err := resource.New(ctx,
		resource.WithTelemetrySDK(),
		resource.WithAttributes(attribute.String("service.name", serviceName)),
		resource.WithFromEnv(), // last, so OTEL_* wins over the default name
	)
	if errors.Is(err, resource.ErrPartialResource) {
		otel.Handle(err) // a malformed attribute must not stop the service
	} else if err != nil {
		return false, nil, err
	}
	opts := []sdktrace.TracerProviderOption{sdktrace.WithResource(res)}

	endpoint := cmp.Or(os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"), os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"))
	exporting = endpoint != "" && !strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true")
	if exporting {
		exporter, err := otlptracehttp.New(ctx) // reads the OTEL_EXPORTER_OTLP_* variables
		if err != nil {
			return false, nil, err
		}
		opts = append(opts, sdktrace.WithBatcher(exporter))
	}

	provider := sdktrace.NewTracerProvider(opts...)
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	return exporting, provider.Shutdown, nil
}
