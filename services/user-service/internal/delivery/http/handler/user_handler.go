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

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req request.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}
	if err := req.Validate(); err != nil {
		return httputil.RespondBadRequest(c, err.Error())
	}

	user, err := h.userUsecase.CreateUser(c.Context(), req)
	if err != nil {
		switch err {
		case domain.ErrEmailAlreadyExists:
			return httputil.RespondConflict(c, "Email already exists")
		case domain.ErrUsernameAlreadyExists:
			return httputil.RespondConflict(c, "Username already exists")
		default:
			return httputil.RespondInternalError(c, "Failed to create user")
		}
	}

	return httputil.RespondCreated(c, response.ToUserResponse(user))
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID")
	}

	user, err := h.userUsecase.GetUser(c.Context(), id)
	if err != nil {
		if err == domain.ErrUserNotFound {
			return httputil.RespondNotFound(c, "User not found")
		}
		return httputil.RespondInternalError(c, "Failed to get user")
	}

	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID")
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
		return httputil.RespondInternalError(c, "Failed to update user")
	}

	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return httputil.RespondBadRequest(c, "Invalid user ID")
	}

	if err := h.userUsecase.DeleteUser(c.Context(), id); err != nil {
		if err == domain.ErrUserNotFound {
			return httputil.RespondNotFound(c, "User not found")
		}
		return httputil.RespondInternalError(c, "Failed to delete user")
	}

	return httputil.RespondNoContent(c)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	var req request.ListUsersRequest
	if err := c.QueryParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid query parameters")
	}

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
		return httputil.RespondInternalError(c, "Failed to list users")
	}

	return httputil.RespondWithPagination(c, response.ToUserListResponse(users), req.Page, req.PerPage, int(total))
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	id, _ := uuid.Parse(userID)

	user, err := h.userUsecase.GetUser(c.Context(), id)
	if err != nil {
		return httputil.RespondInternalError(c, "Failed to get profile")
	}

	return httputil.RespondSuccess(c, response.ToUserResponse(user))
}

func (h *UserHandler) ChangePassword(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	id, _ := uuid.Parse(userID)

	var req request.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}
	if err := req.Validate(); err != nil {
		return httputil.RespondBadRequest(c, err.Error())
	}

	if err := h.userUsecase.ChangePassword(c.Context(), id, req); err != nil {
		if err == domain.ErrInvalidCredentials {
			return httputil.RespondBadRequest(c, "Invalid old password")
		}
		return httputil.RespondInternalError(c, "Failed to change password")
	}

	return httputil.RespondSuccessWithMessage(c, "Password changed successfully", nil)
}
