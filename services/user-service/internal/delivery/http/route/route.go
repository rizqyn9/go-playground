package route

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/handler"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/middleware"
	"github.com/rizqyn9/go-playground/services/user-service/internal/pkg/jwt"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

func Setup(app *fiber.App, userHandler *handler.UserHandler, authHandler *handler.AuthHandler, jwtService *jwt.JWTService, log *logger.Logger) {
	// Global middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.Recovery(log))
	app.Use(middleware.Logging(log))
	app.Use(middleware.CORS())
	app.Use(compress.New(compress.Config{Level: compress.LevelBestSpeed}))

	// Health checks
	app.Get("/health", handler.HealthCheck)
	app.Get("/ready", handler.ReadinessCheck)
	app.Get("/live", handler.LivenessCheck)

	// API v1
	v1 := app.Group("/api/v1")

	// Auth routes (public)
	auth := v1.Group("/auth")
	authLimiter := limiter.New(limiter.Config{
		Max:        5,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	})
	auth.Post("/register", authLimiter, authHandler.Register)
	auth.Post("/login", authLimiter, authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)

	// Protected routes
	// authMiddleware := middleware.Auth(jwtService, log)

	// users := v1.Group("/users", authMiddleware)

	users := v1.Group("/users")

	// users.Get("/", userHandler.ListUsers)
	users.Post("/", userHandler.CreateUser)
	users.Get("/:id", userHandler.GetUser)
	// users.Put("/:id", userHandler.UpdateUser)
	// users.Delete("/:id", userHandler.DeleteUser)

	// profile := v1.Group("/profile", authMiddleware)
	// profile.Get("/", userHandler.GetProfile)
	// profile.Post("/change-password", userHandler.ChangePassword)
}
