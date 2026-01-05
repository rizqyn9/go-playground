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
)

type UserUsecase interface {
	CreateUser(ctx context.Context, req request.CreateUserRequest) (*domain.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error)
	UpdateUser(ctx context.Context, id uuid.UUID, req request.UpdateUserRequest) (*domain.User, error)
	DeleteUser(ctx context.Context, id uuid.UUID) error
	ListUsers(ctx context.Context, req request.ListUsersRequest) ([]*domain.User, int64, error)
	ChangePassword(ctx context.Context, id uuid.UUID, req request.ChangePasswordRequest) error
}

type userUsecase struct {
	userRepo  domain.UserRepository
	userCache *redis.UserCache
	logger    *logger.Logger
}

func NewUserUsecase(repo domain.UserRepository, cache *redis.UserCache, log *logger.Logger) UserUsecase {
	return &userUsecase{
		userRepo:  repo,
		userCache: cache,
		logger:    log,
	}
}

func (u *userUsecase) CreateUser(ctx context.Context, req request.CreateUserRequest) (*domain.User, error) {
	exists, err := u.userRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrEmailAlreadyExists
	}

	exists, err = u.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrUsernameAlreadyExists
	}

	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		return nil, err
	}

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
		return nil, err
	}

	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		u.userCache.Set(cacheCtx, user)
	}()

	return user, nil
}

func (u *userUsecase) GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := u.userCache.GetByID(ctx, id)
	if err == nil {
		return user, nil
	}

	user, err = u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		u.userCache.Set(cacheCtx, user)
	}()

	return user, nil
}

func (u *userUsecase) UpdateUser(ctx context.Context, id uuid.UUID, req request.UpdateUserRequest) (*domain.User, error) {
	user, err := u.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	user.UpdatedAt = time.Now()

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		u.userCache.Delete(cacheCtx, user)
	}()

	return user, nil
}

func (u *userUsecase) DeleteUser(ctx context.Context, id uuid.UUID) error {
	user, err := u.GetUser(ctx, id)
	if err != nil {
		return err
	}

	if err := u.userRepo.Delete(ctx, id); err != nil {
		return err
	}

	go func() {
		cacheCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		u.userCache.Delete(cacheCtx, user)
	}()

	return nil
}

func (u *userUsecase) ListUsers(ctx context.Context, req request.ListUsersRequest) ([]*domain.User, int64, error) {
	filter := domain.UserFilter{
		Search:   req.Search,
		IsActive: req.IsActive,
		Page:     req.Page,
		PerPage:  req.PerPage,
		SortBy:   req.SortBy,
		SortDir:  req.SortDir,
	}
	return u.userRepo.List(ctx, filter)
}

func (u *userUsecase) ChangePassword(ctx context.Context, id uuid.UUID, req request.ChangePasswordRequest) error {
	user, err := u.GetUser(ctx, id)
	if err != nil {
		return err
	}

	if !password.Verify(req.OldPassword, user.Password) {
		return domain.ErrInvalidCredentials
	}

	hashedPassword, err := password.Hash(req.NewPassword)
	if err != nil {
		return err
	}

	user.Password = hashedPassword
	user.UpdatedAt = time.Now()

	return u.userRepo.Update(ctx, user)
}
