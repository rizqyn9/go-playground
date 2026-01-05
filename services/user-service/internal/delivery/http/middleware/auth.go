package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/rizqyn9/go-playground/services/user-service/internal/pkg/jwt"
	"github.com/rizqyn9/go-playground/shared/libs/httputil"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

func Auth(jwtService *jwt.JWTService, log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return httputil.RespondUnauthorized(c, "Missing authorization token")
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			return httputil.RespondUnauthorized(c, "Invalid authorization format")
		}

		claims, err := jwtService.ValidateToken(parts[1])
		if err != nil {
			return httputil.RespondUnauthorized(c, "Invalid or expired token")
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("username", claims.Username)
		c.Locals("email", claims.Email)

		return c.Next()
	}
}
