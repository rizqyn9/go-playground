package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/services/user-service/internal/usecase"
	"github.com/rizqyn9/go-playground/shared/libs/httputil"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

type UserHandler struct {
	userUsecase usecase.UserUsecase
	logger      *logger.Logger
}

func NewUserHandler(uc usecase.UserUsecase, log *logger.Logger) *UserHandler {
	return &UserHandler{
		userUsecase: uc,
		logger:      log,
	}
}

// CreateUser creates a new user
// @Summary Create new user
// @Tags users
// @Accept json
// @Produce json
// @Param request body request.CreateUserRequest true "User data"
// @Success 201 {object} response.UserResponse
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req request.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		h.logger.Warn("Invalid request body", logger.Error(err))
		return httputil.RespondBadRequest(c, "Invalid request body")
	}

	// Validate request
	if err := req.Validate(); err != nil {
		return httputil.RespondBadRequest(c, err.Error())
	}

	user, err := h.userUsecase.CreateUser(c.Context(), req)
	if err != nil {
		h.logger.Error("Failed to create user", logger.Error(err))

		switch err {
		case domain.ErrEmailAlreadyExists:
			return httputil.RespondConflict(c, "Email already exists")
		case domain.ErrUsernameAlreadyExists:
			return httputil.RespondConflict(c, "Username already exists")
		default:
			return httputil.RespondInternalError(c, "Failed to create user")
		}
	}

	h.logger.Info("User created successfully", logger.String("user_id", user.ID.String()))
	return httputil.RespondCreated(c, response.ToUserResponse(user))
}

// GetUser gets user by ID
// @Summary Get user by ID
// @Tags users
// @Param id path string true "User ID"
// @Success 200 {object} response.UserResponse
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID format")
	}

	user, err := h.userUsecase.GetUser(c.Context(), id)
	if err != nil {
		if err == domain.ErrUserNotFound {
			return httputil.RespondNotFound(c, "User not found")
		}
		h.logger.Error("Failed to get user", logger.Error(err))
		return httputil.RespondInternalError(c, "Failed to get user")
	}

	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}

// UpdateUser updates user information
// @Summary Update user
// @Tags users
// @Param id path string true "User ID"
// @Param request body request.UpdateUserRequest true "Update data"
// @Success 200 {object} response.UserResponse
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID format")
	}

	var req request.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}

	user, err := h.userUsecase.UpdateUser(c.Context(), id, req)
	if err != nil {
		if err == domain.ErrUserNotFound {
			return httputil.RespondNotFound(c, "User not found")
		}
		h.logger.Error("Failed to update user", logger.Error(err))
		return httputil.RespondInternalError(c, "Failed to update user")
	}

	h.logger.Info("User updated successfully", logger.String("user_id", idStr))
	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}

// DeleteUser deletes a user
// @Summary Delete user
// @Tags users
// @Param id path string true "User ID"
// @Success 204
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID format")
	}

	err = h.userUsecase.DeleteUser(c.Context(), id)
	if err != nil {
		if err == domain.ErrUserNotFound {
			return httputil.RespondNotFound(c, "User not found")
		}
		h.logger.Error("Failed to delete user", logger.Error(err))
		return httputil.RespondInternalError(c, "Failed to delete user")
	}

	h.logger.Info("User deleted successfully", logger.String("user_id", idStr))
	return httputil.RespondNoContent(c)
}

// ListUsers lists users with pagination
// @Summary List users
// @Tags users
// @Param page query int false "Page number"
// @Param per_page query int false "Items per page"
// @Success 200 {object} response.UserListResponse
// @Router /api/v1/users [get]
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	var req request.ListUsersRequest
	if err := c.QueryParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid query parameters")
	}

	// Set defaults
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PerPage < 1 {
		req.PerPage = 10
	}
	if req.PerPage > 100 {
		req.PerPage = 100
	}

	users, total, err := h.userUsecase.ListUsers(c.Context(), req)
	if err != nil {
		h.logger.Error("Failed to list users", logger.Error(err))
		return httputil.RespondInternalError(c, "Failed to list users")
	}

	return httputil.RespondWithPagination(
		c,
		response.ToUserListResponse(users),
		req.Page,
		req.PerPage,
		int(total),
	)
}

// GetProfile gets current user profile
// @Summary Get profile
// @Tags profile
// @Success 200 {object} response.UserResponse
// @Router /api/v1/profile [get]
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	id, err := uuid.Parse(userID)
	if err != nil {
		return httputil.RespondUnauthorized(c, "Invalid user ID")
	}

	user, err := h.userUsecase.GetUser(c.Context(), id)
	if err != nil {
		h.logger.Error("Failed to get profile", logger.Error(err))
		return httputil.RespondInternalError(c, "Failed to get profile")
	}

	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}

// UpdateProfile updates current user profile
// @Summary Update profile
// @Tags profile
// @Param request body request.UpdateProfileRequest true "Profile data"
// @Success 200 {object} response.UserResponse
// @Router /api/v1/profile [put]
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	id, err := uuid.Parse(userID)
	if err != nil {
		return httputil.RespondUnauthorized(c, "Invalid user ID")
	}

	var req request.UpdateProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}

	user, err := h.userUsecase.UpdateProfile(c.Context(), id, req)
	if err != nil {
		h.logger.Error("Failed to update profile", logger.Error(err))
		return httputil.RespondInternalError(c, "Failed to update profile")
	}

	h.logger.Info("Profile updated successfully", logger.String("user_id", userID))
	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}

// ChangePassword changes user password
// @Summary Change password
// @Tags profile
// @Param request body request.ChangePasswordRequest true "Password data"
// @Success 200
// @Router /api/v1/profile/change-password [post]
func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	id, err := uuid.Parse(userID)
	if err != nil {
		return httputil.RespondUnauthorized(c, "Invalid user ID")
	}

	var req request.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}

	if err := h.userUsecase.ChangePassword(c.Context(), id, req); err != nil {
		if err == domain.ErrInvalidCredentials {
			return httputil.RespondBadRequest(c, "Invalid old password")
		}
		h.logger.Error("Failed to change password", logger.Error(err))
		return httputil.RespondInternalError(c, "Failed to change password")
	}

	return httputil.RespondSuccessWithMessage(c, "Password changed successfully", nil)
}

// ActivateUser activates a user
func (h *UserHandler) ActivateUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID format")
	}

	if err := h.userUsecase.ActivateUser(c.Context(), id); err != nil {
		if err == domain.ErrUserNotFound {
			return httputil.RespondNotFound(c, "User not found")
		}
		return httputil.RespondInternalError(c, "Failed to activate user")
	}

	return httputil.RespondSuccessWithMessage(c, "User activated successfully", nil)
}

// DeactivateUser deactivates a user
func (h *UserHandler) DeactivateUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID format")
	}

	if err := h.userUsecase.DeactivateUser(c.Context(), id); err != nil {
		if err == domain.ErrUserNotFound {
			return httputil.RespondNotFound(c, "User not found")
		}
		return httputil.RespondInternalError(c, "Failed to deactivate user")
	}

	return httputil.RespondSuccessWithMessage(c, "User deactivated successfully", nil)
}
