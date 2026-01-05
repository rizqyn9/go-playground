package logger

import (
	"context"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// WithTraceContext adds trace and span IDs to logger
func (l *Logger) WithTraceContext(ctx context.Context) *Logger {
	span := trace.SpanFromContext(ctx)
	if !span.SpanContext().IsValid() {
		return l
	}

	return &Logger{
		Logger: l.Logger.With(
			zap.String("trace_id", span.SpanContext().TraceID().String()),
			zap.String("span_id", span.SpanContext().SpanID().String()),
		),
		sugar: l.sugar.With(
			zap.String("trace_id", span.SpanContext().TraceID().String()),
			zap.String("span_id", span.SpanContext().SpanID().String()),
		),
	}
}

// InfoCtx logs with trace context
func (l *Logger) InfoCtx(ctx context.Context, msg string, fields ...Field) {
	l.WithTraceContext(ctx).Info(msg, fields...)
}

// ErrorCtx logs with trace context
func (l *Logger) ErrorCtx(ctx context.Context, msg string, fields ...Field) {
	l.WithTraceContext(ctx).Error(msg, fields...)
}

// WarnCtx logs with trace context
func (l *Logger) WarnCtx(ctx context.Context, msg string, fields ...Field) {
	l.WithTraceContext(ctx).Warn(msg, fields...)
}

// DebugCtx logs with trace context
func (l *Logger) DebugCtx(ctx context.Context, msg string, fields ...Field) {
	l.WithTraceContext(ctx).Debug(msg, fields...)
}
