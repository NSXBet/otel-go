package otelx

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/binary"
	"math/rand"
	"runtime"
	"sync"
	"time"

	"github.com/nsxbet/otel-go/internal"
	"go.opentelemetry.io/contrib/propagators/b3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func configureTracing(ctx context.Context, conf *config) *sdktrace.TracerProvider {
	provider := conf.tracerProvider
	if provider == nil {
		var opts []sdktrace.TracerProviderOption

		opts = append(opts, sdktrace.WithIDGenerator(newIDGenerator()))
		if res := conf.newResource(); res != nil {
			opts = append(opts, sdktrace.WithResource(res))
		}

		// Configure sampler
		if conf.traceSampler != nil {
			// User provided custom sampler takes precedence
			opts = append(opts, sdktrace.WithSampler(conf.traceSampler))
		} else {
			// Default: ParentBased with TraceIDRatioBased
			ratio := 1.0 // default 100% sampling
			if conf.sampleRatio != nil {
				ratio = *conf.sampleRatio
			}
			sampler := sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))
			opts = append(opts, sdktrace.WithSampler(sampler))
		}

		provider = sdktrace.NewTracerProvider(opts...)
		otel.SetTracerProvider(provider)
	}

	// Create OTLP exporter if endpoint is configured
	if conf.endpoint != "" {
		exp, err := createTraceExporter(ctx, conf)
		if err != nil {
			internal.Logger.Printf("failed to create trace exporter: %v", err)
		} else {
			queueSize := queueSize()
			bspOptions := []sdktrace.BatchSpanProcessorOption{
				sdktrace.WithMaxQueueSize(queueSize),
				sdktrace.WithMaxExportBatchSize(queueSize),
				sdktrace.WithBatchTimeout(5 * time.Second),
				sdktrace.WithExportTimeout(10 * time.Second),
			}
			bspOptions = append(bspOptions, conf.bspOptions...)

			bsp := sdktrace.NewBatchSpanProcessor(exp, bspOptions...)
			provider.RegisterSpanProcessor(bsp)
		}
	}

	// Register additional span processors
	for _, sp := range conf.spanProcessors {
		provider.RegisterSpanProcessor(sp)
	}

	// Pretty print exporter for debugging
	if conf.prettyPrint {
		exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
		if err != nil {
			internal.Logger.Printf("failed to create stdout trace exporter: %v", err)
		} else {
			provider.RegisterSpanProcessor(sdktrace.NewSimpleSpanProcessor(exporter))
		}
	}

	return provider
}

func configurePropagator(conf *config) {
	propagator := conf.textMapPropagator
	if propagator == nil {
		if conf.istioPropagation {
			// Include B3 multi-header and x-request-id for Istio compatibility
			propagator = propagation.NewCompositeTextMapPropagator(
				propagation.TraceContext{},
				propagation.Baggage{},
				b3.New(b3.WithInjectEncoding(b3.B3MultipleHeader)),
				NewIstioPropagator(),
			)
		} else {
			propagator = propagation.NewCompositeTextMapPropagator(
				propagation.TraceContext{},
				propagation.Baggage{},
			)
		}
	}
	otel.SetTextMapPropagator(propagator)
}

// queueSize returns an intelligent queue size based on GOMAXPROCS.
func queueSize() int {
	const min = 1000
	const max = 16000

	n := (runtime.GOMAXPROCS(0) / 2) * 1000
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

// idGenerator generates trace and span IDs with embedded timestamps.
type idGenerator struct {
	sync.Mutex
	randSource *rand.Rand
}

const spanIDPrec = int64(time.Millisecond)

func newIDGenerator() *idGenerator {
	gen := &idGenerator{}
	var rngSeed int64
	_ = binary.Read(cryptorand.Reader, binary.LittleEndian, &rngSeed)
	gen.randSource = rand.New(rand.NewSource(rngSeed))
	return gen
}

var _ sdktrace.IDGenerator = (*idGenerator)(nil)

// NewIDs returns a new trace and span ID.
// The trace ID embeds the Unix nanosecond timestamp in the first 8 bytes.
// The span ID embeds the Unix millisecond timestamp in the first 4 bytes.
func (gen *idGenerator) NewIDs(ctx context.Context) (trace.TraceID, trace.SpanID) {
	unixNano := time.Now().UnixNano()

	gen.Lock()
	defer gen.Unlock()

	tid := trace.TraceID{}
	binary.BigEndian.PutUint64(tid[:8], uint64(unixNano))
	_, _ = gen.randSource.Read(tid[8:])

	sid := trace.SpanID{}
	binary.BigEndian.PutUint32(sid[:4], uint32(unixNano/spanIDPrec))
	_, _ = gen.randSource.Read(sid[4:])

	return tid, sid
}

// NewSpanID returns a new span ID for an existing trace.
func (gen *idGenerator) NewSpanID(ctx context.Context, traceID trace.TraceID) trace.SpanID {
	unixNano := time.Now().UnixNano()

	gen.Lock()
	defer gen.Unlock()

	sid := trace.SpanID{}
	binary.BigEndian.PutUint32(sid[:4], uint32(unixNano/spanIDPrec))
	_, _ = gen.randSource.Read(sid[4:])

	return sid
}
