package otelx

import (
	"context"

	"github.com/nsxbet/otel-go/internal"
	runtimemetrics "go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func configureMetrics(ctx context.Context, conf *config) *sdkmetric.MeterProvider {
	opts := conf.metricOptions
	if res := conf.newResource(); res != nil {
		opts = append(opts, sdkmetric.WithResource(res))
	}

	// Create OTLP exporter if endpoint is configured
	if conf.endpoint != "" {
		exp, err := createMetricExporter(ctx, conf)
		if err != nil {
			internal.Logger.Printf("failed to create metric exporter: %v", err)
		} else {
			reader := sdkmetric.NewPeriodicReader(
				exp,
				sdkmetric.WithInterval(conf.metricReaderInterval),
			)
			opts = append(opts, sdkmetric.WithReader(reader))
		}
	}

	provider := sdkmetric.NewMeterProvider(opts...)
	otel.SetMeterProvider(provider)

	// Start runtime metrics collection
	if conf.runtimeMetrics {
		if err := runtimemetrics.Start(); err != nil {
			internal.Logger.Printf("failed to start runtime metrics: %v", err)
		}
	}

	return provider
}

// PreferDeltaTemporalitySelector returns delta temporality for counters and histograms,
// and cumulative temporality for other instruments. This is the recommended setting
// for most backends.
func PreferDeltaTemporalitySelector(kind sdkmetric.InstrumentKind) metricdata.Temporality {
	switch kind {
	case sdkmetric.InstrumentKindCounter,
		sdkmetric.InstrumentKindObservableCounter,
		sdkmetric.InstrumentKindHistogram:
		return metricdata.DeltaTemporality
	default:
		return metricdata.CumulativeTemporality
	}
}
