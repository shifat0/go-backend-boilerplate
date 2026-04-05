package cmd

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shifat0/pharmacy-management/internal/config"
	"github.com/shifat0/pharmacy-management/internal/infra"
	"github.com/shifat0/pharmacy-management/internal/middlewares"
)

func Server() {
	// Setup slog logger (JSON handler for structured logs)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// Loading config
	cfg := config.LoadConfig()
	logger.Info("Config initialized successfully")

	// Initialize Database
	db, err := infra.InitDB(logger)
	if err != nil {
		logger.Error("Database connection failed", "error", err)
		os.Exit(1)
	}

	// Run Migrations
	if err := infra.RunMigrations(db, "./migrations", logger); err != nil {
		logger.Error("Migration failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Setup Router
	router := setupRoutes(db, logger)

	// Create HTTP server
	handler := middlewares.Chain(
		router,
		middlewares.CorsMiddleware,
		middlewares.LogRequestsMiddleware(logger),
	)

	server := &http.Server{
		Addr:    ":" + cfg.PORT,
		Handler: handler,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server is running", "port", cfg.PORT)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start server", "port", cfg.PORT, "error", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Server is shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	logger.Info("Server exited cleanly")
}
