package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Tracing middleware for Fiber with OpenTelemetry
func Tracing(serviceName string, log *logger.Logger) fiber.Handler {
	tracer := otel.Tracer(serviceName)
	propagator := otel.GetTextMapPropagator()

	return func(c *fiber.Ctx) error {
		// Extract context from incoming request headers
		ctx := propagator.Extract(c.Context(), &FiberCarrier{ctx: c})

		// Start span
		spanName := c.Method() + " " + c.Path()
		ctx, span := tracer.Start(ctx, spanName,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("http.method", c.Method()),
				attribute.String("http.url", c.OriginalURL()),
				attribute.String("http.target", c.Path()),
				attribute.String("http.host", c.Hostname()),
				attribute.String("http.scheme", c.Protocol()),
				attribute.String("http.user_agent", c.Get("User-Agent")),
				attribute.String("net.peer.ip", c.IP()),
			),
		)
		defer span.End()

		// Set context for downstream handlers
		c.SetUserContext(ctx)

		// Store trace/span IDs in locals
		c.Locals("trace_id", span.SpanContext().TraceID().String())
		c.Locals("span_id", span.SpanContext().SpanID().String())

		// Execute handler
		err := c.Next()

		// Record response details
		statusCode := c.Response().StatusCode()
		span.SetAttributes(
			attribute.Int("http.status_code", statusCode),
			attribute.Int("http.response_size", len(c.Response().Body())),
		)

		// Set span status based on HTTP status code
		if statusCode >= 500 {
			span.SetStatus(codes.Error, "Internal Server Error")
		} else if statusCode >= 400 {
			span.SetStatus(codes.Error, "Client Error")
		} else {
			span.SetStatus(codes.Ok, "Success")
		}

		// Record error if present
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}

		return err
	}
}

// FiberCarrier adapts Fiber context to OpenTelemetry TextMapCarrier
type FiberCarrier struct {
	ctx *fiber.Ctx
}

func (f *FiberCarrier) Get(key string) string {
	return f.ctx.Get(key)
}

func (f *FiberCarrier) Set(key string, value string) {
	f.ctx.Set(key, value)
}

func (f *FiberCarrier) Keys() []string {
	keys := []string{}
	f.ctx.Request().Header.VisitAll(func(key, value []byte) {
		keys = append(keys, string(key))
	})
	return keys
}
