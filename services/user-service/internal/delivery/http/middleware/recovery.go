package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/rizqyn9/go-playground/shared/libs/httputil"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

func Recovery(log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("Panic recovered", logger.String("error", fmt.Sprintf("%v", r)))
				err = httputil.RespondInternalError(c, "An unexpected error occurred")
			}
		}()
		return c.Next()
	}
}
