package main

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	otelmetric "go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

var (
	apiCounter      otelmetric.Int64Counter
	eventQueueDepth otelmetric.Int64UpDownCounter
)

func setUpMetrics(ctx context.Context) *sdkmetric.MeterProvider {

	res, err := newResource()
	if err != nil {
		panic(err)
	}

	meterProvider, err := newMeterProvider(ctx, res)
	if err != nil {
		panic(err)
	}

	otel.SetMeterProvider(meterProvider)
	meter := otel.Meter("example.io/package/name")
	apiCounter, err = meter.Int64Counter("api.counter", otelmetric.WithDescription("Number of API calls."),
		otelmetric.WithUnit("{call}"),
	)
	if err != nil {
		panic(err)
	}
	// Up down counter for event queue
	eventQueueDepth, err = meter.Int64UpDownCounter(
		"items.counter",
		otelmetric.WithDescription("Number of events waiting in the queue."),
		otelmetric.WithUnit("{item}"),
	)
	if err != nil {
		panic(err)
	}
	return meterProvider
}

func newResource() (*resource.Resource, error) {
	return resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("my-service"),
			semconv.ServiceVersion("0.1.0"),
		),
	)
}

func newMeterProvider(ctx context.Context, res *resource.Resource) (*sdkmetric.MeterProvider, error) {
	metricExporter, err := otlpmetrichttp.New(ctx,
		otlpmetrichttp.WithEndpoint("localhost:9090"),
		otlpmetrichttp.WithInsecure(),
		otlpmetrichttp.WithURLPath("/api/v1/otlp/v1/metrics"),
	)
	if err != nil {
		return nil, err
	}

	meterProvider := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(res),
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter,
			// Default is 1m. Set to 3s for demonstrative purposes.
			sdkmetric.WithInterval(1*time.Second))),
	)
	return meterProvider, nil
}
