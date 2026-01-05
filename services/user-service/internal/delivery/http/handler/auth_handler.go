package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/request"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/services/user-service/internal/usecase"
	"github.com/rizqyn9/go-playground/shared/libs/httputil"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

type AuthHandler struct {
	authUsecase usecase.AuthUsecase
	logger      *logger.Logger
}

func NewAuthHandler(uc usecase.AuthUsecase, log *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authUsecase: uc,
		logger:      log,
	}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req request.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}
	if err := req.Validate(); err != nil {
		return httputil.RespondBadRequest(c, err.Error())
	}

	result, err := h.authUsecase.Register(c.Context(), req)
	if err != nil {
		switch err {
		case domain.ErrEmailAlreadyExists:
			return httputil.RespondConflict(c, "Email already exists")
		case domain.ErrUsernameAlreadyExists:
			return httputil.RespondConflict(c, "Username already exists")
		default:
			return httputil.RespondInternalError(c, "Failed to register")
		}
	}

	return httputil.RespondCreated(c, result)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req request.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}
	if err := req.Validate(); err != nil {
		return httputil.RespondBadRequest(c, err.Error())
	}

	result, err := h.authUsecase.Login(c.Context(), req)
	if err != nil {
		if err == domain.ErrInvalidCredentials || err == domain.ErrUserNotFound {
			return httputil.RespondUnauthorized(c, "Invalid email or password")
		}
		if err == domain.ErrUserInactive {
			return httputil.RespondForbidden(c, "Account is inactive")
		}
		return httputil.RespondInternalError(c, "Login failed")
	}

	return httputil.RespondSuccess(c, result)
}

func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	var req request.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return httputil.RespondBadRequest(c, "Invalid request body")
	}

	result, err := h.authUsecase.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return httputil.RespondUnauthorized(c, "Invalid or expired refresh token")
	}

	return httputil.RespondSuccess(c, result)
}
