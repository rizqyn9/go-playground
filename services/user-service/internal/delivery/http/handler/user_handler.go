package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/request"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/response"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/services/user-service/internal/usecase"
	"github.com/rizqyn9/go-playground/shared/libs/httputil"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type UserHandler struct {
	userUsecase *usecase.UserUsecase
	logger      *logger.Logger
	tracer      trace.Tracer
}

func NewUserHandler(uc *usecase.UserUsecase, log *logger.Logger) *UserHandler {
	return &UserHandler{
		userUsecase: uc,
		logger:      log,
		tracer:      otel.Tracer("user-handler"),
	}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	// Get context from Fiber (already contains trace from middleware)
	ctx := c.UserContext()

	// Start handler span
	ctx, span := h.tracer.Start(ctx, "CreateUser",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("handler", "CreateUser"),
		),
	)
	defer span.End()

	// Parse request with span event
	span.AddEvent("Parsing request body")
	var req request.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Invalid request body")
		h.logger.ErrorCtx(ctx, "Invalid request body", logger.Error(err))
		return httputil.RespondBadRequest(c, "Invalid request body")
	}

	// Add request attributes to span
	span.SetAttributes(
		attribute.String("user.email", req.Email),
		attribute.String("user.username", req.Username),
	)

	// Validate
	span.AddEvent("Validating request")
	if err := req.Validate(); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Validation failed")
		h.logger.WarnCtx(ctx, "Validation failed", logger.Error(err))
		return httputil.RespondBadRequest(c, err.Error())
	}

	// Call usecase (usecase will create its own child span)
	span.AddEvent("Calling usecase")
	user, err := h.userUsecase.CreateUser(ctx, req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		h.logger.ErrorCtx(ctx, "Failed to create user",
			logger.Error(err),
			logger.String("email", req.Email),
		)

		switch err {
		case domain.ErrEmailAlreadyExists:
			return httputil.RespondConflict(c, "Email already exists")
		case domain.ErrUsernameAlreadyExists:
			return httputil.RespondConflict(c, "Username already exists")
		default:
			return httputil.RespondInternalError(c, "Failed to create user")
		}
	}

	// Success
	span.SetAttributes(
		attribute.String("user.id", user.ID.String()),
		attribute.Bool("user.active", user.IsActive),
	)
	span.SetStatus(codes.Ok, "User created successfully")

	h.logger.InfoCtx(ctx, "User created successfully",
		logger.String("user_id", user.ID.String()),
		logger.String("email", user.Email),
	)

	return httputil.RespondCreated(c, response.ToUserResponse(user))
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	ctx := c.UserContext()
	ctx, span := h.tracer.Start(ctx, "GetUser")
	defer span.End()

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Invalid user ID")
		return httputil.RespondBadRequest(c, "Invalid user ID")
	}

	span.SetAttributes(attribute.String("user.id", id.String()))

	user, err := h.userUsecase.GetUser(ctx, id)
	if err != nil {
		span.RecordError(err)
		if err == domain.ErrUserNotFound {
			span.SetStatus(codes.Error, "User not found")
			return httputil.RespondNotFound(c, "User not found")
		}
		span.SetStatus(codes.Error, err.Error())
		return httputil.RespondInternalError(c, "Failed to get user")
	}

	span.SetStatus(codes.Ok, "User found")
	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}
