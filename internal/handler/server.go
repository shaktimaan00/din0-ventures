// Package handler provides HTTP handlers for the wallet service API.
package handler

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/dinoventures/wallet-service/internal/config"
	"github.com/dinoventures/wallet-service/internal/database"
	"github.com/dinoventures/wallet-service/internal/middleware"
	"github.com/dinoventures/wallet-service/internal/repository"
	"github.com/dinoventures/wallet-service/internal/service"
)

// Server represents the HTTP server with all dependencies.
type Server struct {
	cfg            *config.Config
	db             *database.DB
	router         *gin.Engine
	httpServer     *http.Server
	accountHandler *AccountHandler
	txHandler      *TransactionHandler
	rateLimiter    *middleware.RateLimiter
}

// NewServer creates a new HTTP server with all dependencies initialized.
func NewServer(cfg *config.Config, db *database.DB) *Server {
	// Initialize repositories
	accountRepo := repository.NewAccountRepository(db.DB)
	assetTypeRepo := repository.NewAssetTypeRepository(db.DB)
	balanceRepo := repository.NewBalanceRepository(db.DB)
	txRepo := repository.NewTransactionRepository(db.DB)
	ledgerRepo := repository.NewLedgerRepository(db.DB)

	// Initialize services
	accountService := service.NewAccountService(db, accountRepo, balanceRepo, assetTypeRepo)
	txService := service.NewTransactionService(db, accountRepo, balanceRepo, txRepo, ledgerRepo, assetTypeRepo)

	// Initialize handlers
	accountHandler := NewAccountHandler(accountService)
	txHandler := NewTransactionHandler(txService)

	// Initialize rate limiter if enabled
	var rateLimiter *middleware.RateLimiter
	if cfg.RateLimit.Enabled {
		rateLimiter = middleware.NewRateLimiter(middleware.RateLimitConfig{
			RequestsPerMinute: cfg.RateLimit.RequestsPerMinute,
			BurstSize:         cfg.RateLimit.BurstSize,
			CleanupInterval:   5 * time.Minute,
		})
	}

	// Create server instance
	s := &Server{
		cfg:            cfg,
		db:             db,
		accountHandler: accountHandler,
		txHandler:      txHandler,
		rateLimiter:    rateLimiter,
	}

	// Setup router
	s.setupRouter()

	return s
}

// setupRouter configures the Gin router with all routes and middleware.
func (s *Server) setupRouter() {
	// Set Gin mode
	if s.cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(middleware.Recovery())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.MetricsMiddleware())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.ErrorHandler())

	// Health check endpoints (no metrics to avoid noise)
	router.GET("/health", s.healthHandler)
	router.GET("/ready", s.readinessHandler)

	// Prometheus metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v1 routes
	v1 := router.Group("/api/v1")

	// Apply rate limiting to API routes if enabled
	if s.rateLimiter != nil {
		v1.Use(middleware.RateLimitMiddleware(s.rateLimiter))
	}

	{
		// Account routes
		accounts := v1.Group("/accounts")
		{
			accounts.POST("", s.accountHandler.Create)
			accounts.GET("/:id", s.accountHandler.GetByID)
			accounts.GET("/:id/balances", s.accountHandler.GetBalances)
			accounts.GET("/:id/balances/:asset", s.accountHandler.GetBalance)
			accounts.GET("/:id/transactions", s.txHandler.ListByAccount)
		}

		// Transaction routes (require idempotency key)
		transactions := v1.Group("/transactions")
		transactions.Use(middleware.RequireIdempotencyKey())
		{
			transactions.POST("/topup", s.txHandler.TopUp)
			transactions.POST("/bonus", s.txHandler.Bonus)
			transactions.POST("/spend", s.txHandler.Spend)
		}

		// Transaction lookup (no idempotency key required)
		v1.GET("/transactions/:id", s.txHandler.GetByID)

		// Asset types
		v1.GET("/asset-types", s.accountHandler.ListAssetTypes)
	}

	s.router = router
}

// healthHandler returns the health status of the service.
func (s *Server) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// readinessHandler checks if the service is ready to serve traffic.
func (s *Server) readinessHandler(c *gin.Context) {
	if err := s.db.Health(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"error":  err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	s.httpServer = &http.Server{
		Addr:         s.cfg.GetServerAddr(),
		Handler:      s.router,
		ReadTimeout:  s.cfg.Server.ReadTimeout,
		WriteTimeout: s.cfg.Server.WriteTimeout,
	}

	log.Printf("Server listening on %s", s.cfg.GetServerAddr())
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}
	return s.httpServer.Shutdown(ctx)
}

// Router returns the underlying Gin router (for testing).
func (s *Server) Router() *gin.Engine {
	return s.router
}
