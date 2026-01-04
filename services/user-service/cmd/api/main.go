package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/services/user-service/internal/repository/postgres"
	"github.com/rizqyn9/go-playground/services/user-service/internal/repository/redis"
	"github.com/rizqyn9/go-playground/shared/libs/cache"
	"github.com/rizqyn9/go-playground/shared/libs/database"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
	"honnef.co/go/tools/config"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load configuration: %v", err))
	}

	// Initialize logger
	appLogger, err := logger.NewLogger(logger.Config{
		Level:       cfg.Log.Level,
		Environment: cfg.App.Environment,
		ServiceName: cfg.App.Name,
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to initialize logger: %v", err))
	}
	defer appLogger.Sync()

	appLogger.Info("Starting user service",
		logger.String("version", cfg.App.Version),
		logger.String("environment", cfg.App.Environment),
	)

	// Initialize database
	db, err := initDatabase(cfg, appLogger)
	if err != nil {
		appLogger.Fatal("Failed to initialize database", logger.Error(err))
	}
	appLogger.Info("Connected to PostgreSQL successfully")

	// Auto migrate (for development)
	if cfg.App.Environment == "development" {
		if err := autoMigrate(db); err != nil {
			appLogger.Fatal("Failed to auto migrate", logger.Error(err))
		}
		appLogger.Info("Database auto migration completed")
	}

	// Initialize Redis
	redisClient, err := initRedis(cfg, appLogger)
	if err != nil {
		appLogger.Fatal("Failed to initialize Redis", logger.Error(err))
	}
	defer redisClient.Close()
	appLogger.Info("Connected to Redis successfully")

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	userCache := redis.NewUserCache(redisClient)

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.ExpirationTime)

	// Initialize use cases
	userUsecase := usecase.NewUserUsecase(userRepo, userCache, appLogger)
	authUsecase := usecase.NewAuthUsecase(userRepo, userCache, jwtService, appLogger)

	// Initialize handlers
	userHandler := handler.NewUserHandler(userUsecase, appLogger)
	authHandler := handler.NewAuthHandler(authUsecase, appLogger)

	// Setup Fiber app
	app := setupFiberApp(cfg)

	// Setup routes
	route.Setup(app, userHandler, authHandler, jwtService, appLogger)

	// Start server
	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		appLogger.Infof("HTTP server listening on port %d", cfg.Server.Port)
		if err := app.Listen(addr); err != nil {
			appLogger.Fatal("Failed to start HTTP server", logger.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		appLogger.Error("Server forced to shutdown", logger.Error(err))
	}

	// Close database connection
	sqlDB, _ := db.DB()
	if sqlDB != nil {
		sqlDB.Close()
	}

	appLogger.Info("Server exited successfully")
}

// initDatabase initializes database connection
func initDatabase(cfg *config.Config, log *logger.Logger) (*gorm.DB, error) {
	var logLevel gormLogger.LogLevel
	switch cfg.Log.Level {
	case "debug":
		logLevel = gormLogger.Info
	case "info":
		logLevel = gormLogger.Warn
	default:
		logLevel = gormLogger.Error
	}

	db, err := database.NewPostgres(database.PostgresConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		DBName:          cfg.Database.Name,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
		ConnMaxIdleTime: 10 * time.Minute,
		LogLevel:        logLevel,
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}

// autoMigrate runs auto migration
func autoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.User{},
	)
}

// initRedis initializes Redis connection
func initRedis(cfg *config.Config, log *logger.Logger) (*cache.RedisClient, error) {
	redisClient, err := cache.NewRedis(cache.RedisConfig{
		Host:         cfg.Redis.Host,
		Port:         cfg.Redis.Port,
		Password:     cfg.Redis.Password,
		DB:           cfg.Redis.DB,
		PoolSize:     10,
		MinIdleConns: 5,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
	if err != nil {
		return nil, err
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := redisClient.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping redis: %w", err)
	}

	return redisClient, nil
}

// setupFiberApp configures Fiber application
func setupFiberApp(cfg *config.Config) *fiber.App {
	// Fiber config
	fiberConfig := fiber.Config{
		AppName:               cfg.App.Name,
		ServerHeader:          cfg.App.Name,
		DisableStartupMessage: false,

		// Performance settings
		Prefork:       false, // Set true for production multi-core
		CaseSensitive: true,
		StrictRouting: false,

		// Limits
		BodyLimit:       4 * 1024 * 1024, // 4MB
		ReadTimeout:     cfg.Server.ReadTimeout,
		WriteTimeout:    cfg.Server.WriteTimeout,
		IdleTimeout:     cfg.Server.IdleTimeout,
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,

		// Error handling
		ErrorHandler: customErrorHandler,

		// JSON
		JSONEncoder: json.Marshal,
		JSONDecoder: json.Unmarshal,
	}

	return fiber.New(fiberConfig)
}

// customErrorHandler handles Fiber errors
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "Internal Server Error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    fmt.Sprintf("ERROR_%d", code),
			"message": message,
		},
	})
}
