package handler

import (
	"github.com/gofiber/fiber/v2"
)

// HealthCheck returns service health status
func HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "healthy",
		"service": "user-service",
	})
}

// ReadinessCheck checks if service is ready to accept requests
func ReadinessCheck(c *fiber.Ctx) error {
	// TODO: Check database connection, redis, etc.
	return c.JSON(fiber.Map{
		"status": "ready",
	})
}

// LivenessCheck checks if service is alive
func LivenessCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "alive",
	})
}
