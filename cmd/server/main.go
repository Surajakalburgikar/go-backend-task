package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-backend-task/config"
	"go-backend-task/internal/logger"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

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

	// Establish connection pool with a timeout context
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPool, err := pgxpool.New(ctx, dbURI)
	if err != nil {
		logger.Log.Fatal("Unable to create connection pool", zap.Error(err))
	}
	defer dbPool.Close()

	// Ping database to verify connection
	if err := dbPool.Ping(ctx); err != nil {
		logger.Log.Fatal("Database ping failed. Database is unavailable on startup.", zap.Error(err))
	}

	logger.Log.Info("Successfully connected to PostgreSQL")

	// Setup channel to listen for interrupt/termination signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Simple HTTP server placeholder to test graceful shutdown block
	serverAddr := ":" + cfg.AppPort
	srv := &http.Server{
		Addr: serverAddr,
	}

	go func() {
		logger.Log.Info("Starting server...", zap.String("port", cfg.AppPort))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("Server listen failed", zap.Error(err))
		}
	}()

	// Block until a signal is received
	sig := <-sigChan
	logger.Log.Info("Received shutdown signal", zap.String("signal", sig.String()))

	// Context for graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Log.Error("Server shutdown failed", zap.Error(err))
	} else {
		logger.Log.Info("Server stopped gracefully")
	}
}
