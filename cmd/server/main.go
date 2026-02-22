// Package main is the entry point for the wallet service.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dinoventures/wallet-service/internal/config"
	"github.com/dinoventures/wallet-service/internal/database"
	"github.com/dinoventures/wallet-service/internal/handler"
	"github.com/dinoventures/wallet-service/internal/middleware"
)

// version is set during build time
var version = "dev"

func main() {
	logger := middleware.GetLogger()

	// Print startup banner
	logger.Info("", "Starting Dino Ventures Wallet Service "+version)

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("", "Failed to load configuration", err.Error())
		os.Exit(1)
	}

	// Initialize database connection
	db, err := database.New(&cfg.Database)
	if err != nil {
		logger.Error("", "Failed to connect to database", err.Error())
		os.Exit(1)
	}
	defer func() {
		logger.Info("", "Closing database connections...")
		if err := db.Close(); err != nil {
			logger.Error("", "Error closing database connection", err.Error())
		}
		logger.Info("", "Database connections closed")
	}()

	logger.Info("", "Connected to database successfully")

	// Create and start server with dependency injection
	server := handler.NewServer(cfg, db)

	// Start server in goroutine
	go func() {
		logger.Info("", "HTTP server starting on "+cfg.GetServerAddr())
		if err := server.Start(); err != nil {
			logger.Error("", "Server error", err.Error())
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit

	logger.Info("", "Received shutdown signal: "+sig.String())
	logger.Info("", "Initiating graceful shutdown (timeout: "+cfg.Server.ShutdownTimeout.String()+")")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	// Stop accepting new connections and wait for in-flight requests
	logger.Info("", "Stopping HTTP server...")
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("", "Server forced to shutdown", err.Error())
	}

	logger.Info("", "Server exited gracefully")
}
