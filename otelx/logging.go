package otelx

import (
	"context"
	"time"

	"github.com/nsxbet/otel-go/internal"
	"go.opentelemetry.io/otel/log/global"
	sdklog "go.opentelemetry.io/otel/sdk/log"
)

func configureLogging(ctx context.Context, conf *config) *sdklog.LoggerProvider {
	var opts []sdklog.LoggerProviderOption
	if res := conf.newResource(); res != nil {
		opts = append(opts, sdklog.WithResource(res))
	}

	// Create OTLP exporter if endpoint is configured
	if conf.endpoint != "" {
		exp, err := createLogExporter(ctx, conf)
		if err != nil {
			internal.Logger.Printf("failed to create log exporter: %v", err)
		} else {
			queueSize := queueSize()
			bspOptions := []sdklog.BatchProcessorOption{
				sdklog.WithMaxQueueSize(queueSize),
				sdklog.WithExportMaxBatchSize(queueSize),
				sdklog.WithExportInterval(10 * time.Second),
				sdklog.WithExportTimeout(10 * time.Second),
			}
			bsp := sdklog.NewBatchProcessor(exp, bspOptions...)
			opts = append(opts, sdklog.WithProcessor(bsp))
		}
	}

	provider := sdklog.NewLoggerProvider(opts...)
	global.SetLoggerProvider(provider)

	return provider
}
