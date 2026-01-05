package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-pg/migrations/v8"
	"github.com/rizqyn9/go-playground/services/user-service/internal/config"
	"github.com/rizqyn9/go-playground/services/user-service/internal/repository/postgres"
	"github.com/rizqyn9/go-playground/shared/libs/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("Failed to load config: %v", err))
	}

	appLogger, err := logger.NewLogger(logger.Config{
		Level:       cfg.Log.Level,
		Environment: cfg.App.Environment,
		ServiceName: cfg.App.Name,
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to init logger: %v", err))
	}
	defer appLogger.Sync()

	db, err := postgres.NewPostgres(postgres.PostgresConfig{
		Host:     cfg.Database.Host,
		Port:     cfg.Database.Port,
		User:     cfg.Database.User,
		Password: cfg.Database.Password,
		DBName:   cfg.Database.Name,
		SSLMode:  cfg.Database.SSLMode,
	})
	if err != nil {
		panic(fmt.Sprintf("Failed to connect database: %v", err))
	}

	// Migrate
	m, err := migrations.NewMigrations(db)
	if err != nil {
		panic(fmt.Sprintf("Failed to create migrations: %v", err))
	}

	if err := m.Up(); err != nil {
		panic(fmt.Sprintf("Failed to migrate: %v", err))
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down...")

	sqlDB, _ := db.DB()
	if sqlDB != nil {
		sqlDB.Close()
	}

	appLogger.Info("Database closed")
}
