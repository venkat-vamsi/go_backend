package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/yourusername/go-user-api/config"
	"github.com/yourusername/go-user-api/internal/handler"
	"github.com/yourusername/go-user-api/internal/logger"
	"github.com/yourusername/go-user-api/internal/middleware"
	"github.com/yourusername/go-user-api/internal/repository"
	"github.com/yourusername/go-user-api/internal/routes"
	"github.com/yourusername/go-user-api/internal/service"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	err := logger.Initialize(cfg.Env)
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer logger.GetLogger().Sync()

	logger.Info("starting application", zap.String("env", cfg.Env))

	// Initialize database
	db, err := repository.InitDB(cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to initialize database", zap.Error(err))
		os.Exit(1)
	}
	defer repository.CloseDB(db)

	// Run migrations
	ctx := context.Background()
	if err := repository.MigrateUp(ctx, db); err != nil {
		logger.Error("failed to run migrations", zap.Error(err))
		os.Exit(1)
	}

	// Initialize dependencies
	repo := repository.NewRepository(db)
	userService := service.NewUserService(repo)
	userHandler := handler.NewUserHandler(userService)

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName: "User API",
		ErrorHandler: middleware.ErrorHandler,
	})

	// Register global middleware
	app.Use(middleware.RequestID)
	app.Use(middleware.RequestLogger)

	// Setup routes
	routes.SetupRoutes(app, userHandler)

	// Start server
	logger.Info("starting server", zap.String("port", cfg.Port))

	go func() {
		if err := app.Listen(cfg.Port); err != nil && err != fiber.ErrListenerClosed {
			logger.Error("server error", zap.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	if err := app.Shutdown(); err != nil {
		logger.Error("shutdown error", zap.Error(err))
	}

	logger.Info("server stopped")
}
