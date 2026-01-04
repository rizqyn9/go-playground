package redis

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/shared/libs/cache"
)

const (
	userCachePrefix    = "user:"
	userEmailPrefix    = "user:email:"
	userUsernamePrefix = "user:username:"
	userCacheTTL       = 15 * time.Minute
)

type UserCache struct {
	redis *cache.RedisClient
}

// NewUserCache creates a new user cache
func NewUserCache(redis *cache.RedisClient) *UserCache {
	return &UserCache{redis: redis}
}

// GetByID retrieves user from cache by ID
func (c *UserCache) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	key := c.userKey(id.String())
	var user domain.User
	if err := c.redis.GetJSON(ctx, key, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByEmail retrieves user from cache by email
func (c *UserCache) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	key := userEmailPrefix + email
	var user domain.User
	if err := c.redis.GetJSON(ctx, key, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByUsername retrieves user from cache by username
func (c *UserCache) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	key := userUsernamePrefix + username
	var user domain.User
	if err := c.redis.GetJSON(ctx, key, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// Set stores user in cache
func (c *UserCache) Set(ctx context.Context, user *domain.User) error {
	// Cache by ID
	if err := c.redis.SetJSON(ctx, c.userKey(user.ID.String()), user, userCacheTTL); err != nil {
		return err
	}

	// Cache by email
	if err := c.redis.SetJSON(ctx, userEmailPrefix+user.Email, user, userCacheTTL); err != nil {
		return err
	}

	// Cache by username
	if err := c.redis.SetJSON(ctx, userUsernamePrefix+user.Username, user, userCacheTTL); err != nil {
		return err
	}

	return nil
}

// Delete removes user from cache
func (c *UserCache) Delete(ctx context.Context, user *domain.User) error {
	keys := []string{
		c.userKey(user.ID.String()),
		userEmailPrefix + user.Email,
		userUsernamePrefix + user.Username,
	}
	return c.redis.Delete(ctx, keys...)
}

// DeleteByID removes user from cache by ID
func (c *UserCache) DeleteByID(ctx context.Context, id uuid.UUID) error {
	// We need to get user first to delete all related keys
	user, err := c.GetByID(ctx, id)
	if err != nil {
		// If not in cache, just delete by ID
		return c.redis.Delete(ctx, c.userKey(id.String()))
	}
	return c.Delete(ctx, user)
}

// userKey generates cache key for user by ID
func (c *UserCache) userKey(id string) string {
	return userCachePrefix + id
}

// Exists checks if user exists in cache
func (c *UserCache) Exists(ctx context.Context, id uuid.UUID) (bool, error) {
	return c.redis.Exists(ctx, c.userKey(id.String()))
}

// InvalidatePattern invalidates all user cache entries matching pattern
func (c *UserCache) InvalidatePattern(ctx context.Context, pattern string) error {
	return c.redis.DeletePattern(ctx, userCachePrefix+pattern)
}

// InvalidateAll invalidates all user cache
func (c *UserCache) InvalidateAll(ctx context.Context) error {
	return c.redis.DeletePattern(ctx, userCachePrefix+"*")
}
