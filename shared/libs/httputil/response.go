package httputil

import (
	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorData  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type ErrorData struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

type Meta struct {
	Page       int `json:"page,omitempty"`
	PerPage    int `json:"per_page,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
}

func RespondJSON(c *fiber.Ctx, statusCode int, data interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Success: statusCode >= 200 && statusCode < 300,
		Data:    data,
	})
}

func RespondSuccess(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(Response{
		Success: true,
		Data:    data,
	})
}

func RespondSuccessWithMessage(c *fiber.Ctx, message string, data interface{}) error {
	return c.Status(fiber.StatusOK).JSON(Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func RespondCreated(c *fiber.Ctx, data interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(Response{
		Success: true,
		Message: "Resource created successfully",
		Data:    data,
	})
}

func RespondNoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

func RespondError(c *fiber.Ctx, statusCode int, code, message string) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Error: &ErrorData{
			Code:    code,
			Message: message,
		},
	})
}

func RespondErrorWithDetails(c *fiber.Ctx, statusCode int, code, message string, details map[string]interface{}) error {
	return c.Status(statusCode).JSON(Response{
		Success: false,
		Error: &ErrorData{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func RespondBadRequest(c *fiber.Ctx, message string) error {
	return RespondError(c, fiber.StatusBadRequest, "BAD_REQUEST", message)
}

func RespondUnauthorized(c *fiber.Ctx, message string) error {
	return RespondError(c, fiber.StatusUnauthorized, "UNAUTHORIZED", message)
}

func RespondForbidden(c *fiber.Ctx, message string) error {
	return RespondError(c, fiber.StatusForbidden, "FORBIDDEN", message)
}

func RespondNotFound(c *fiber.Ctx, message string) error {
	return RespondError(c, fiber.StatusNotFound, "NOT_FOUND", message)
}

func RespondConflict(c *fiber.Ctx, message string) error {
	return RespondError(c, fiber.StatusConflict, "CONFLICT", message)
}

func RespondInternalError(c *fiber.Ctx, message string) error {
	return RespondError(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", message)
}

func RespondValidationError(c *fiber.Ctx, details map[string]interface{}) error {
	return RespondErrorWithDetails(
		c,
		fiber.StatusUnprocessableEntity,
		"VALIDATION_ERROR",
		"Validation failed",
		details,
	)
}

func RespondWithPagination(c *fiber.Ctx, data interface{}, page, perPage, total int) error {
	totalPages := (total + perPage - 1) / perPage
	return c.Status(fiber.StatusOK).JSON(Response{
		Success: true,
		Data:    data,
		Meta: &Meta{
			Page:       page,
			PerPage:    perPage,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}
