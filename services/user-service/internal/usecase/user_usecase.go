package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/request"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/services/user-service/internal/pkg/password"
	"github.com/rizqyn9/go-playground/services/user-service/internal/repository/redis"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type UserUsecase struct {
	userRepo  domain.UserRepository
	userCache *redis.UserCache
	logger    *logger.Logger
	tracer    trace.Tracer
}

func NewUserUsecase(repo domain.UserRepository, cache *redis.UserCache, log *logger.Logger) *UserUsecase {
	return &UserUsecase{
		userRepo:  repo,
		userCache: cache,
		logger:    log,
		tracer:    otel.Tracer("user-usecase"),
	}
}

func (u *UserUsecase) CreateUser(ctx context.Context, req request.CreateUserRequest) (*domain.User, error) {
	ctx, span := u.tracer.Start(ctx, "CreateUser",
		trace.WithAttributes(
			attribute.String("usecase", "CreateUser"),
			attribute.String("user.email", req.Email),
			attribute.String("user.username", req.Username),
		),
	)
	defer span.End()

	// Check email exists
	span.AddEvent("Checking email existence")
	exists, err := u.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to check email")
		u.logger.ErrorCtx(ctx, "Failed to check email", logger.Error(err))
		return nil, err
	}
	if exists {
		span.SetAttributes(attribute.Bool("email.exists", true))
		span.SetStatus(codes.Error, "Email already exists")
		return nil, domain.ErrEmailAlreadyExists
	}

	// Check username exists
	span.AddEvent("Checking username existence")
	exists, err = u.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to check username")
		return nil, err
	}
	if exists {
		span.SetAttributes(attribute.Bool("username.exists", true))
		span.SetStatus(codes.Error, "Username already exists")
		return nil, domain.ErrUsernameAlreadyExists
	}

	// Hash password
	span.AddEvent("Hashing password")
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to hash password")
		return nil, err
	}

	// Create user entity
	user := &domain.User{
		ID:        uuid.New(),
		Email:     req.Email,
		Username:  req.Username,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	span.SetAttributes(attribute.String("user.id", user.ID.String()))

	// Save to database
	span.AddEvent("Saving to database")
	if err := u.userRepo.Create(ctx, user); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "Failed to save user")
		u.logger.ErrorCtx(ctx, "Failed to create user in database", logger.Error(err))
		return nil, err
	}

	// Cache user (async with separate span)
	go func() {
		cacheCtx, cacheSpan := u.tracer.Start(context.Background(), "CacheUser",
			trace.WithAttributes(
				attribute.String("user.id", user.ID.String()),
			),
		)
		defer cacheSpan.End()

		cacheCtx, cancel := context.WithTimeout(cacheCtx, 5*time.Second)
		defer cancel()

		if err := u.userCache.Set(cacheCtx, user); err != nil {
			cacheSpan.RecordError(err)
			cacheSpan.SetStatus(codes.Error, "Failed to cache user")
			u.logger.WarnCtx(cacheCtx, "Failed to cache user", logger.Error(err))
		} else {
			cacheSpan.SetStatus(codes.Ok, "User cached")
		}
	}()

	span.SetStatus(codes.Ok, "User created successfully")
	u.logger.InfoCtx(ctx, "User created successfully",
		logger.String("user_id", user.ID.String()),
	)

	return user, nil
}

func (u *UserUsecase) GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	ctx, span := u.tracer.Start(ctx, "GetUser",
		trace.WithAttributes(
			attribute.String("user.id", id.String()),
		),
	)
	defer span.End()

	// Try cache first
	span.AddEvent("Checking cache")
	user, err := u.userCache.GetByID(ctx, id)
	if err == nil {
		span.SetAttributes(
			attribute.Bool("cache.hit", true),
			attribute.String("user.email", user.Email),
		)
		span.SetStatus(codes.Ok, "User found in cache")
		u.logger.DebugCtx(ctx, "User found in cache", logger.String("user_id", id.String()))
		return user, nil
	}

	span.SetAttributes(attribute.Bool("cache.hit", false))
	span.AddEvent("Cache miss, querying database")

	// Fetch from database
	user, err = u.userRepo.GetByID(ctx, id)
	if err != nil {
		span.RecordError(err)
		if err == domain.ErrUserNotFound {
			span.SetStatus(codes.Error, "User not found")
		} else {
			span.SetStatus(codes.Error, err.Error())
		}
		return nil, err
	}

	// Update cache (async)
	go func() {
		cacheCtx, cacheSpan := u.tracer.Start(context.Background(), "UpdateCache")
		defer cacheSpan.End()

		cacheCtx, cancel := context.WithTimeout(cacheCtx, 5*time.Second)
		defer cancel()

		if err := u.userCache.Set(cacheCtx, user); err != nil {
			cacheSpan.RecordError(err)
			u.logger.WarnCtx(cacheCtx, "Failed to update cache", logger.Error(err))
		}
	}()

	span.SetStatus(codes.Ok, "User found in database")
	return user, nil
}
