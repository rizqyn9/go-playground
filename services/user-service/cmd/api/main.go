package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/rizqyn9/go-playground/services/user-service/internal/config"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/handler"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/middleware"
	"github.com/rizqyn9/go-playground/services/user-service/internal/delivery/http/route"
	"github.com/rizqyn9/go-playground/services/user-service/internal/domain"
	"github.com/rizqyn9/go-playground/services/user-service/internal/pkg/jwt"
	"github.com/rizqyn9/go-playground/services/user-service/internal/repository/postgres"
	"github.com/rizqyn9/go-playground/services/user-service/internal/repository/redis"
	"github.com/rizqyn9/go-playground/services/user-service/internal/usecase"
	"github.com/rizqyn9/go-playground/shared/libs/cache"
	"github.com/rizqyn9/go-playground/shared/libs/database"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
	"github.com/rizqyn9/go-playground/shared/libs/tracing"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	// Initialize logger
	appLogger, err := logger.NewLogger(logger.Config{
		Level:       cfg.Log.Level,
		Environment: cfg.App.Environment,
		ServiceName: cfg.App.Name,
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to init logger: %v", err))
	}
	defer appLogger.Sync()

	appLogger.Info("Starting user service",
		logger.String("version", cfg.App.Version),
		logger.String("environment", cfg.App.Environment),
	)

	// Initialize tracing
	tracer, err := tracing.NewTracer(tracing.TracerConfig{
		ServiceName:    cfg.Tracing.ServiceName,
		ServiceVersion: cfg.Tracing.ServiceVersion,
		Environment:    cfg.App.Environment,
		JaegerEndpoint: cfg.Tracing.JaegerEndpoint,
		Enabled:        cfg.Tracing.Enabled,
	})
	if err != nil {
		appLogger.Fatal("Failed to init tracer", logger.Error(err))
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tracer.Shutdown(ctx); err != nil {
			appLogger.Error("Failed to shutdown tracer", logger.Error(err))
		}
	}()

	if cfg.Tracing.Enabled {
		appLogger.Info("Tracing enabled",
			logger.String("jaeger_endpoint", cfg.Tracing.JaegerEndpoint),
		)
	}

	// Database
	db, err := initDatabase(cfg)
	if err != nil {
		appLogger.Fatal("Failed to connect database", logger.Error(err))
	}
	appLogger.Info("Connected to PostgreSQL")

	// Auto migrate
	if cfg.App.Environment == "development" {
		if err := db.AutoMigrate(&domain.User{}); err != nil {
			appLogger.Fatal("Failed to migrate", logger.Error(err))
		}
		appLogger.Info("Database migrated")
	}

	// Redis
	redisClient, err := initRedis(cfg)
	if err != nil {
		appLogger.Fatal("Failed to connect Redis", logger.Error(err))
	}
	defer redisClient.Close()
	appLogger.Info("Connected to Redis")

	// Repositories
	userRepo := postgres.NewUserRepository(db)
	userCache := redis.NewUserCache(redisClient)

	// JWT
	jwtService := jwt.NewJWTService(cfg.JWT.Secret, cfg.JWT.ExpirationTime)

	// Usecases
	userUsecase := usecase.NewUserUsecase(userRepo, userCache, appLogger)
	authUsecase := usecase.NewAuthUsecase(userRepo, userCache, jwtService, appLogger)

	// Handlers
	userHandler := handler.NewUserHandler(userUsecase, appLogger)
	authHandler := handler.NewAuthHandler(authUsecase, appLogger)

	// Fiber app
	app := fiber.New(fiber.Config{
		AppName:      cfg.App.Name,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	})

	// Add tracing middleware FIRST
	app.Use(middleware.Tracing(cfg.App.Name, appLogger))

	// Routes
	route.Setup(app, userHandler, authHandler, jwtService, appLogger)

	// Start server
	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		appLogger.Infof("Server listening on %s", addr)
		appLogger.Infof("Jaeger UI: http://localhost:16686")
		if err := app.Listen(addr); err != nil {
			appLogger.Fatal("Failed to start server", logger.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		appLogger.Error("Shutdown error", logger.Error(err))
	}

	sqlDB, _ := db.DB()
	if sqlDB != nil {
		sqlDB.Close()
	}

	appLogger.Info("Server stopped")
}

func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	return database.NewPostgres(database.PostgresConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		DBName:          cfg.Database.Name,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    25,
		MaxIdleConns:    10,
		ConnMaxLifetime: 5 * time.Minute,
		LogLevel:        gormLogger.Info,
	})
}

func initRedis(cfg *config.Config) (*cache.RedisClient, error) {
	return cache.NewRedis(cache.RedisConfig{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
}
