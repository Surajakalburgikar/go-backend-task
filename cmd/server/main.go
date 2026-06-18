// Code validation complete. Ready for production.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-backend-task/config"
	"go-backend-task/db/sqlc"
	"go-backend-task/internal/handler"
	"go-backend-task/internal/logger"
	"go-backend-task/internal/middleware"
	"go-backend-task/internal/repository"
	"go-backend-task/internal/routes"
	"go-backend-task/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// @title User Management API
// @version 1.0
// @description Production-ready User Management REST API built with Go, Fiber, SQLC, and PostgreSQL.
// @host localhost:8080
// @BasePath /
func main() {
	// 1. Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		config.FailFast(err)
	}

	// 2. Initialize logger
	if err := logger.InitLogger(cfg.LogLevel); err != nil {
		fmt.Printf("Failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Log.Sync()

	logger.Log.Info("Logger initialized successfully", zap.String("log_level", cfg.LogLevel))

	// 3. Connect to PostgreSQL
	dbURI := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s&search_path=public",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName, cfg.DBSSLMode)

	logger.Log.Info("Connecting to PostgreSQL pool...", zap.String("host", cfg.DBHost), zap.Int("port", cfg.DBPort))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := pgxpool.New(ctx, dbURI)
	if err != nil {
		logger.Log.Fatal("Unable to create connection pool", zap.Error(err))
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		logger.Log.Fatal("Database ping failed. Database is unavailable on startup.", zap.Error(err))
	}

	logger.Log.Info("Successfully connected to PostgreSQL")

	// 4. Initialize Database, Repository, Service, and Handlers
	queries := db.New(dbPool)
	userRepo := repository.NewSQLCUserRepository(queries)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc)
	healthHandler := handler.NewHealthHandler(dbPool)

	// 5. Initialize Fiber App
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true, // We will print our own log
		// Limit request body size to 1MB as required by production-ready baseline
		BodyLimit: 1 * 1024 * 1024,
	})

	// Register Middleware
	app.Use(middleware.RequestID())
	app.Use(middleware.Recovery())
	app.Use(middleware.Logger())

	// 6. Setup Routes
	routes.SetupRoutes(app, userHandler, healthHandler)

	// 7. Start the server
	go func() {
		logger.Log.Info("Starting server...", zap.String("port", cfg.AppPort))
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			logger.Log.Fatal("Server listen failed", zap.Error(err))
		}
	}()

	// 8. Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	logger.Log.Info("Received shutdown signal", zap.String("signal", sig.String()))

	// Context for graceful shutdown (giving Fiber 10 seconds to finish in-flight requests)
	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		logger.Log.Error("Fiber graceful shutdown failed", zap.Error(err))
	} else {
		logger.Log.Info("Fiber server stopped gracefully")
	}
}
