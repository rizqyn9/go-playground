package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

func Logging(log *logger.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		fields := []logger.Field{
			logger.String("method", c.Method()),
			logger.String("path", c.Path()),
			logger.Int("status", c.Response().StatusCode()),
			logger.Duration("duration", duration),
			logger.String("ip", c.IP()),
		}

		if err != nil {
			fields = append(fields, logger.String("error", err.Error()))
			log.Error("Request failed", fields...)
		} else {
			log.Info("Request completed", fields...)
		}

		return err
	}
}
