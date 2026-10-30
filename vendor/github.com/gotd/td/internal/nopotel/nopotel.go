// Package nopotel provides the minimal tracer API surface that gotd's telegram
// and mtproto packages use, implemented as no-ops. It replaces
// go.opentelemetry.io/otel in this vendored copy so the release binary does not
// link the otel API (Ceraa wires no tracing SDK, so otel was inert anyway).
package nopotel

import "context"

// SpanKind marks the role of a span.
type SpanKind int

// SpanKindClient matches otel's client span kind.
const SpanKindClient SpanKind = 2

// Span is the minimal span surface used by the vendored code.
type Span interface {
	End(...SpanEndOption)
}

// SpanEndOption is accepted for API compatibility and ignored.
type SpanEndOption struct{}

// SpanStartOption carries span start options.
type SpanStartOption struct {
	attrs []KeyValue
	kind  SpanKind
}

// WithAttributes records attributes on the start option.
func WithAttributes(attrs ...KeyValue) SpanStartOption { return SpanStartOption{attrs: attrs} }

// WithSpanKind records the span kind on the start option.
func WithSpanKind(k SpanKind) SpanStartOption { return SpanStartOption{kind: k} }

// KeyValue is an attribute key/value pair.
type KeyValue struct {
	Key   string
	Value interface{}
}

// String builds a string attribute.
func String(k, v string) KeyValue { return KeyValue{Key: k, Value: v} }

// Int64 builds an integer attribute.
func Int64(k string, v int64) KeyValue { return KeyValue{Key: k, Value: v} }

// Tracer starts spans.
type Tracer interface {
	Start(ctx context.Context, name string, opts ...SpanStartOption) (context.Context, Span)
}

// TracerProvider hands out named tracers.
type TracerProvider interface {
	Tracer(name string) Tracer
}

// Name mirrors oteltg.Name for compatibility.
const Name = "github.com/gotd/td/oteltg"

type noopTracer struct{}
type noopSpan struct{}

func (noopSpan) End(...SpanEndOption) {}

func (noopTracer) Start(ctx context.Context, _ string, _ ...SpanStartOption) (context.Context, Span) {
	return ctx, noopSpan{}
}

// NewTracer returns a no-op tracer; the name is kept for API compatibility.
func NewTracer(string) Tracer { return noopTracer{} }

type noopTracerProvider struct{}

func (noopTracerProvider) Tracer(string) Tracer { return noopTracer{} }
