package tracing

import (
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.30.0"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

type Option func(p *otelPlugin)

// WithTracerProvider configures a tracer provider that is used to create a tracer.
func WithTracerProvider(provider trace.TracerProvider) Option {
	return func(p *otelPlugin) {
		p.provider = provider
	}
}

// WithAttributes configures attributes that are used to create a span.
func WithAttributes(attrs ...attribute.KeyValue) Option {
	return func(p *otelPlugin) {
		p.attrs = append(p.attrs, attrs...)
	}
}

// WithDBName configures a db.name attribute.
func WithDBSystem(name string) Option {
	return func(p *otelPlugin) {
		p.attrs = append(p.attrs, semconv.DBSystemNameKey.String(name))
	}
}

// WithoutQueryVariables configures the db.statement attribute to exclude query variables
func WithoutQueryVariables() Option {
	return func(p *otelPlugin) {
		p.excludeQueryVars = true
	}
}

// WithQueryFormatter configures a query formatter
func WithQueryFormatter(queryFormatter func(query string) string) Option {
	return func(p *otelPlugin) {
		p.queryFormatter = queryFormatter
	}
}

// WithoutMetrics prevents DBStats metrics from being reported.
func WithoutMetrics() Option {
	return func(p *otelPlugin) {
		p.excludeMetrics = true
	}
}

// WithRecordStackTrace includes a stack trace inside exception events
func WithRecordStackTrace() Option {
	return func(p *otelPlugin) {
		p.recordStackTraceInSpan = true
	}
}

// WithServerAddressProvider sets up a factory function that returns a server address given a Dialector
func WithServerAddressProvider(serverAddressProvider func(dialector gorm.Dialector) string) Option {
	return func(p *otelPlugin) {
		p.serverAddressProvider = serverAddressProvider
	}
}

// WithSpanModifier configures a function that is called right before the span ends,
// so it can override the span name and attributes set by the plugin.
func WithSpanModifier(spanModifier func(tx *gorm.DB, span trace.Span)) Option {
	return func(p *otelPlugin) {
		p.spanModifier = spanModifier
	}
}
