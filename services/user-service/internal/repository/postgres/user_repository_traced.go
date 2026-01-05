package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Example: Wrap existing GetByID with tracing
func (r *userRepository) GetByIDTraced(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	tracer := otel.Tracer("user-repository")
	ctx, span := tracer.Start(ctx, "GetByID",
		trace.WithAttributes(
			attribute.String("user.id", id.String()),
			attribute.String("db.system", "postgresql"),
			attribute.String("db.operation", "SELECT"),
		),
	)
	defer span.End()

	// Call original method
	user, err := r.GetByID(ctx, id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}

	span.SetAttributes(
		attribute.String("user.email", user.Email),
		attribute.String("user.username", user.Username),
	)
	span.SetStatus(codes.Ok, "User found")

	return user, nil
}
