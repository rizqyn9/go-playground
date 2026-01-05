package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/request"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/response"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/services/user-service/internal/pkg/jwt"
	"github.com/rizqyn9/go-playground/services/user-service/internal/pkg/password"
	"github.com/rizqyn9/go-playground/services/user-service/internal/repository/redis"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

// AuthUsecase defines authentication use case interface
type AuthUsecase interface {
	Register(ctx context.Context, req request.CreateUserRequest) (*response.LoginResponse, error)
	Login(ctx context.Context, req request.LoginRequest) (*response.LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*response.RefreshTokenResponse, error)
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	VerifyEmail(ctx context.Context, token string) error
}

type authUsecase struct {
	userRepo   domain.UserRepository
	userCache  *redis.UserCache
	jwtService *jwt.JWTService
	logger     *logger.Logger
}

// NewAuthUsecase creates a new auth usecase
func NewAuthUsecase(
	repo domain.UserRepository,
	cache *redis.UserCache,
	jwt *jwt.JWTService,
	log *logger.Logger,
) AuthUsecase {
	return &authUsecase{
		userRepo:   repo,
		userCache:  cache,
		jwtService: jwt,
		logger:     log,
	}
}

// Register registers a new user
func (u *authUsecase) Register(ctx context.Context, req request.CreateUserRequest) (*response.LoginResponse, error) {
	u.logger.Info("Registering new user", logger.String("email", req.Email))

	// Check if email exists
	exists, err := u.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		u.logger.Error("Failed to check email", logger.Error(err))
		return nil, err
	}
	if exists {
		return nil, domain.ErrEmailAlreadyExists
	}

	// Check if username exists
	exists, err = u.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		u.logger.Error("Failed to check username", logger.Error(err))
		return nil, err
	}
	if exists {
		return nil, domain.ErrUsernameAlreadyExists
	}

	// Hash password
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		u.logger.Error("Failed to hash password", logger.Error(err))
		return nil, err
	}

	// Create user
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

	if err := u.userRepo.Create(ctx, user); err != nil {
		u.logger.Error("Failed to create user", logger.Error(err))
		return nil, err
	}

	// Generate tokens
	accessToken, err := u.jwtService.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		u.logger.Error("Failed to generate access token", logger.Error(err))
		return nil, err
	}

	refreshToken, err := u.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		u.logger.Error("Failed to generate refresh token", logger.Error(err))
		return nil, err
	}

	// Cache user (async)
	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := u.userCache.Set(cacheCtx, user); err != nil {
			u.logger.Warn("Failed to cache user", logger.Error(err))
		}
	}()

	u.logger.Info("User registered successfully", logger.String("user_id", user.ID.String()))

	return &response.LoginResponse{
		User:         response.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    86400, // 24 hours in seconds
	}, nil
}

// Login authenticates a user
func (u *authUsecase) Login(ctx context.Context, req request.LoginRequest) (*response.LoginResponse, error) {
	u.logger.Info("User login attempt", logger.String("email", req.Email))

	// Get user by email
	user, err := u.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		if err == domain.ErrUserNotFound {
			u.logger.Warn("Login failed - user not found", logger.String("email", req.Email))
			return nil, domain.ErrInvalidCredentials
		}
		u.logger.Error("Failed to get user", logger.Error(err))
		return nil, err
	}

	// Check if user is active
	if !user.IsActive {
		u.logger.Warn("Login failed - user inactive", logger.String("user_id", user.ID.String()))
		return nil, domain.ErrUserInactive
	}

	// Verify password
	if !password.Verify(req.Password, user.Password) {
		u.logger.Warn("Login failed - invalid password", logger.String("email", req.Email))
		return nil, domain.ErrInvalidCredentials
	}

	// Generate tokens
	accessToken, err := u.jwtService.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		u.logger.Error("Failed to generate access token", logger.Error(err))
		return nil, err
	}

	refreshToken, err := u.jwtService.GenerateRefreshToken(user.ID)
	if err != nil {
		u.logger.Error("Failed to generate refresh token", logger.Error(err))
		return nil, err
	}

	// Update last login (async)
	go func() {
		updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		user.LastLoginAt = time.Now()
		if err := u.userRepo.Update(updateCtx, user); err != nil {
			u.logger.Warn("Failed to update last login", logger.Error(err))
		}
	}()

	// Cache user (async)
	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := u.userCache.Set(cacheCtx, user); err != nil {
			u.logger.Warn("Failed to cache user", logger.Error(err))
		}
	}()

	u.logger.Info("User logged in successfully", logger.String("user_id", user.ID.String()))

	return &response.LoginResponse{
		User:         response.ToUserResponse(user),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    86400,
	}, nil
}

// RefreshToken refreshes access token using refresh token
func (u *authUsecase) RefreshToken(ctx context.Context, refreshToken string) (*response.RefreshTokenResponse, error) {
	u.logger.Info("Refreshing access token")

	// Validate refresh token
	userID, err := u.jwtService.ValidateRefreshToken(refreshToken)
	if err != nil {
		u.logger.Warn("Invalid refresh token", logger.Error(err))
		return nil, domain.ErrInvalidToken
	}

	// Get user
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		u.logger.Error("Failed to get user", logger.Error(err))
		return nil, err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, domain.ErrUserInactive
	}

	// Generate new access token
	accessToken, err := u.jwtService.GenerateToken(user.ID, user.Email, user.Username)
	if err != nil {
		u.logger.Error("Failed to generate access token", logger.Error(err))
		return nil, err
	}

	u.logger.Info("Access token refreshed", logger.String("user_id", userID.String()))

	return &response.RefreshTokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   86400,
	}, nil
}

// ForgotPassword initiates password reset
func (u *authUsecase) ForgotPassword(ctx context.Context, email string) error {
	u.logger.Info("Forgot password request", logger.String("email", email))

	// Get user
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if err == domain.ErrUserNotFound {
			// Don't reveal if email exists
			u.logger.Info("Forgot password - email not found", logger.String("email", email))
			return nil
		}
		return err
	}

	// TODO: Generate reset token and send email
	// For now, just log
	u.logger.Info("Password reset requested", logger.String("user_id", user.ID.String()))

	return nil
}

// ResetPassword resets user password
func (u *authUsecase) ResetPassword(ctx context.Context, token, newPassword string) error {
	u.logger.Info("Reset password attempt")

	// TODO: Validate reset token and get user ID
	// For now, return not implemented
	return domain.ErrInvalidToken
}

// VerifyEmail verifies user email
func (u *authUsecase) VerifyEmail(ctx context.Context, token string) error {
	u.logger.Info("Email verification attempt")

	// TODO: Validate verification token and update user
	// For now, return not implemented
	return domain.ErrInvalidToken
}
