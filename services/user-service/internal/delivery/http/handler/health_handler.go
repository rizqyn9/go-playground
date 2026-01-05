package handler

import "github.com/gofiber/fiber/v2"

func HealthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "healthy",
		"service": "user-service",
	})
}

func ReadinessCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ready"})
}

func LivenessCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "alive"})
}
