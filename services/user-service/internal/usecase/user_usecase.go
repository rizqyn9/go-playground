package usecase

// import (
// 	"context"
// 	"go-playground/services/user-service/internal/delivery/http/request"
// 	"go-playground/services/user-service/internal/domain"
// 	"go-playground/services/user-service/internal/pkg/password"
// 	"go-playground/services/user-service/internal/repository/redis"
// 	"go-playground/shared/libs/cache"
// 	"go-playground/shared/libs/logger"
// 	"time"

// 	"github.com/google/uuid"
// )

// // UserUsecase defines user use case interface
// type UserUsecase interface {
// 	CreateUser(ctx context.Context, req request.CreateUserRequest) (*domain.User, error)
// 	GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error)
// 	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
// 	GetUserByUsername(ctx context.Context, username string) (*domain.User, error)
// 	UpdateUser(ctx context.Context, id uuid.UUID, req request.UpdateUserRequest) (*domain.User, error)
// 	DeleteUser(ctx context.Context, id uuid.UUID) error
// 	ListUsers(ctx context.Context, req request.ListUsersRequest) ([]*domain.User, int64, error)
// 	UpdateProfile(ctx context.Context, id uuid.UUID, req request.UpdateProfileRequest) (*domain.User, error)
// 	ChangePassword(ctx context.Context, id uuid.UUID, req request.ChangePasswordRequest) error
// 	ActivateUser(ctx context.Context, id uuid.UUID) error
// 	DeactivateUser(ctx context.Context, id uuid.UUID) error
// }

// type userUsecase struct {
// 	userRepo  domain.UserRepository
// 	userCache *redis.UserCache
// 	logger    *logger.Logger
// }

// // NewUserUsecase creates a new user usecase
// func NewUserUsecase(
// 	repo domain.UserRepository,
// 	cache *redis.UserCache,
// 	log *logger.Logger,
// ) UserUsecase {
// 	return &userUsecase{
// 		userRepo:  repo,
// 		userCache: cache,
// 		logger:    log,
// 	}
// }

// // CreateUser creates a new user
// func (u *userUsecase) CreateUser(ctx context.Context, req request.CreateUserRequest) (*domain.User, error) {
// 	u.logger.Info("Creating new user", logger.String("email", req.Email))

// 	// Check if email already exists
// 	exists, err := u.userRepo.ExistsByEmail(ctx, req.Email)
// 	if err != nil {
// 		u.logger.Error("Failed to check email existence", logger.Error(err))
// 		return nil, err
// 	}
// 	if exists {
// 		return nil, domain.ErrEmailAlreadyExists
// 	}

// 	// Check if username already exists
// 	exists, err = u.userRepo.ExistsByUsername(ctx, req.Username)
// 	if err != nil {
// 		u.logger.Error("Failed to check username existence", logger.Error(err))
// 		return nil, err
// 	}
// 	if exists {
// 		return nil, domain.ErrUsernameAlreadyExists
// 	}

// 	// Hash password
// 	hashedPassword, err := password.Hash(req.Password)
// 	if err != nil {
// 		u.logger.Error("Failed to hash password", logger.Error(err))
// 		return nil, err
// 	}

// 	// Create user entity
// 	user := &domain.User{
// 		ID:        uuid.New(),
// 		Email:     req.Email,
// 		Username:  req.Username,
// 		Password:  hashedPassword,
// 		FirstName: req.FirstName,
// 		LastName:  req.LastName,
// 		IsActive:  true,
// 		CreatedAt: time.Now(),
// 		UpdatedAt: time.Now(),
// 	}

// 	// Save to database
// 	if err := u.userRepo.Create(ctx, user); err != nil {
// 		u.logger.Error("Failed to create user in database", logger.Error(err))
// 		return nil, err
// 	}

// 	// Cache the user (async, don't fail if cache fails)
// 	go func() {
// 		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		if err := u.userCache.Set(cacheCtx, user); err != nil {
// 			u.logger.Warn("Failed to cache user", logger.Error(err))
// 		}
// 	}()

// 	u.logger.Info("User created successfully", logger.String("user_id", user.ID.String()))
// 	return user, nil
// }

// // GetUser retrieves user by ID (with cache)
// func (u *userUsecase) GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
// 	// Try cache first
// 	user, err := u.userCache.GetByID(ctx, id)
// 	if err == nil {
// 		u.logger.Debug("User found in cache", logger.String("user_id", id.String()))
// 		return user, nil
// 	}

// 	// Cache miss or error, fetch from database
// 	if err != cache.ErrCacheMiss {
// 		u.logger.Warn("Cache error", logger.Error(err))
// 	}

// 	user, err = u.userRepo.GetByID(ctx, id)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Update cache (async)
// 	go func() {
// 		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		if err := u.userCache.Set(cacheCtx, user); err != nil {
// 			u.logger.Warn("Failed to update cache", logger.Error(err))
// 		}
// 	}()

// 	return user, nil
// }

// // GetUserByEmail retrieves user by email (with cache)
// func (u *userUsecase) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
// 	// Try cache first
// 	user, err := u.userCache.GetByEmail(ctx, email)
// 	if err == nil {
// 		u.logger.Debug("User found in cache", logger.String("email", email))
// 		return user, nil
// 	}

// 	// Fetch from database
// 	user, err = u.userRepo.GetByEmail(ctx, email)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Update cache (async)
// 	go func() {
// 		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		if err := u.userCache.Set(cacheCtx, user); err != nil {
// 			u.logger.Warn("Failed to update cache", logger.Error(err))
// 		}
// 	}()

// 	return user, nil
// }

// // GetUserByUsername retrieves user by username (with cache)
// func (u *userUsecase) GetUserByUsername(ctx context.Context, username string) (*domain.User, error) {
// 	// Try cache first
// 	user, err := u.userCache.GetByUsername(ctx, username)
// 	if err == nil {
// 		u.logger.Debug("User found in cache", logger.String("username", username))
// 		return user, nil
// 	}

// 	// Fetch from database
// 	user, err = u.userRepo.GetByUsername(ctx, username)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Update cache (async)
// 	go func() {
// 		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		if err := u.userCache.Set(cacheCtx, user); err != nil {
// 			u.logger.Warn("Failed to update cache", logger.Error(err))
// 		}
// 	}()

// 	return user, nil
// }

// // UpdateUser updates user information
// func (u *userUsecase) UpdateUser(ctx context.Context, id uuid.UUID, req request.UpdateUserRequest) (*domain.User, error) {
// 	// Get existing user
// 	user, err := u.GetUser(ctx, id)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Update fields
// 	if req.FirstName != nil {
// 		user.FirstName = *req.FirstName
// 	}
// 	if req.LastName != nil {
// 		user.LastName = *req.LastName
// 	}
// 	if req.IsActive != nil {
// 		user.IsActive = *req.IsActive
// 	}

// 	user.UpdatedAt = time.Now()

// 	// Save to database
// 	if err := u.userRepo.Update(ctx, user); err != nil {
// 		u.logger.Error("Failed to update user", logger.Error(err))
// 		return nil, err
// 	}

// 	// Invalidate cache
// 	go func() {
// 		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		if err := u.userCache.Delete(cacheCtx, user); err != nil {
// 			u.logger.Warn("Failed to invalidate cache", logger.Error(err))
// 		}
// 	}()

// 	u.logger.Info("User updated successfully", logger.String("user_id", id.String()))
// 	return user, nil
// }

// // DeleteUser soft deletes a user
// func (u *userUsecase) DeleteUser(ctx context.Context, id uuid.UUID) error {
// 	// Check if user exists
// 	user, err := u.GetUser(ctx, id)
// 	if err != nil {
// 		return err
// 	}

// 	// Delete from database
// 	if err := u.userRepo.Delete(ctx, id); err != nil {
// 		u.logger.Error("Failed to delete user", logger.Error(err))
// 		return err
// 	}

// 	// Invalidate cache
// 	go func() {
// 		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		if err := u.userCache.Delete(cacheCtx, user); err != nil {
// 			u.logger.Warn("Failed to invalidate cache", logger.Error(err))
// 		}
// 	}()

// 	u.logger.Info("User deleted successfully", logger.String("user_id", id.String()))
// 	return nil
// }

// // ListUsers retrieves paginated list of users
// func (u *userUsecase) ListUsers(ctx context.Context, req request.ListUsersRequest) ([]*domain.User, int64, error) {
// 	filter := domain.UserFilter{
// 		Search:   req.Search,
// 		IsActive: req.IsActive,
// 		Page:     req.Page,
// 		PerPage:  req.PerPage,
// 		SortBy:   req.SortBy,
// 		SortDir:  req.SortDir,
// 	}

// 	users, total, err := u.userRepo.List(ctx, filter)
// 	if err != nil {
// 		u.logger.Error("Failed to list users", logger.Error(err))
// 		return nil, 0, err
// 	}

// 	return users, total, nil
// }

// // UpdateProfile updates user profile
// func (u *userUsecase) UpdateProfile(ctx context.Context, id uuid.UUID, req request.UpdateProfileRequest) (*domain.User, error) {
// 	updateReq := request.UpdateUserRequest{
// 		FirstName: req.FirstName,
// 		LastName:  req.LastName,
// 	}
// 	return u.UpdateUser(ctx, id, updateReq)
// }

// // ChangePassword changes user password
// func (u *userUsecase) ChangePassword(ctx context.Context, id uuid.UUID, req request.ChangePasswordRequest) error {
// 	// Get user
// 	user, err := u.GetUser(ctx, id)
// 	if err != nil {
// 		return err
// 	}

// 	// Verify old password
// 	if !password.Verify(req.OldPassword, user.Password) {
// 		return domain.ErrInvalidCredentials
// 	}

// 	// Hash new password
// 	hashedPassword, err := password.Hash(req.NewPassword)
// 	if err != nil {
// 		u.logger.Error("Failed to hash new password", logger.Error(err))
// 		return err
// 	}

// 	// Update password
// 	user.Password = hashedPassword
// 	user.UpdatedAt = time.Now()

// 	if err := u.userRepo.Update(ctx, user); err != nil {
// 		u.logger.Error("Failed to update password", logger.Error(err))
// 		return err
// 	}

// 	// Invalidate cache
// 	go func() {
// 		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
// 		defer cancel()
// 		if err := u.userCache.Delete(cacheCtx, user); err != nil {
// 			u.logger.Warn("Failed to invalidate cache", logger.Error(err))
// 		}
// 	}()

// 	u.logger.Info("Password changed successfully", logger.String("user_id", id.String()))
// 	return nil
// }

// // ActivateUser activates a user
// func (u *userUsecase) ActivateUser(ctx context.Context, id uuid.UUID) error {
// 	isActive := true
// 	_, err := u.UpdateUser(ctx, id, request.UpdateUserRequest{
// 		IsActive: &isActive,
// 	})
// 	return err
// }

// // DeactivateUser deactivates a user
// func (u *userUsecase) DeactivateUser(ctx context.Context, id uuid.UUID) error {
// 	isActive := false
// 	_, err := u.UpdateUser(ctx, id, request.UpdateUserRequest{
// 		IsActive: &isActive,
// 	})
// 	return err
// }
