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

// WithQueryVariables configures the db.query.text attribute to include query variables.
// They are excluded by default because they may contain sensitive data.
func WithQueryVariables() Option {
	return func(p *otelPlugin) {
		p.includeQueryVars = true
	}
}

// WithoutQueryVariables configures the db.query.text attribute to exclude query variables.
//
// Deprecated: query variables are excluded by default, this option can be removed.
func WithoutQueryVariables() Option {
	return func(p *otelPlugin) {
		p.includeQueryVars = false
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
