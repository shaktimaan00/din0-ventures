// Package config provides configuration management for the wallet service.
// It supports loading configuration from environment variables and .env files.
package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration values for the application.
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	Log       LogConfig
	RateLimit RateLimitConfig
}

// RateLimitConfig holds rate limiting configuration.
type RateLimitConfig struct {
	RequestsPerMinute int  `mapstructure:"RATE_LIMIT_REQUESTS_PER_MINUTE"`
	BurstSize         int  `mapstructure:"RATE_LIMIT_BURST_SIZE"`
	Enabled           bool `mapstructure:"RATE_LIMIT_ENABLED"`
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Port            string        `mapstructure:"SERVER_PORT"`
	ReadTimeout     time.Duration `mapstructure:"SERVER_READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"SERVER_WRITE_TIMEOUT"`
	ShutdownTimeout time.Duration `mapstructure:"SERVER_SHUTDOWN_TIMEOUT"`
}

// DatabaseConfig holds database connection configuration.
type DatabaseConfig struct {
	URL             string        `mapstructure:"DATABASE_URL"`
	MaxOpenConns    int           `mapstructure:"DB_MAX_OPEN_CONNS"`
	MaxIdleConns    int           `mapstructure:"DB_MAX_IDLE_CONNS"`
	ConnMaxLifetime time.Duration `mapstructure:"DB_CONN_MAX_LIFETIME"`
	ConnMaxIdleTime time.Duration `mapstructure:"DB_CONN_MAX_IDLE_TIME"`
	LockTimeout     time.Duration `mapstructure:"DB_LOCK_TIMEOUT"`
}

// LogConfig holds logging configuration.
type LogConfig struct {
	Level  string `mapstructure:"LOG_LEVEL"`
	Format string `mapstructure:"LOG_FORMAT"`
}

// Load reads configuration from environment variables and .env file.
// Environment variables take precedence over .env file values.
func Load() (*Config, error) {
	v := viper.New()

	// Set default values
	setDefaults(v)

	// Read from .env file if present (optional)
	v.SetConfigName(".env")
	v.SetConfigType("env")
	v.AddConfigPath(".")
	v.AddConfigPath("./")

	// Ignore error if .env file doesn't exist
	_ = v.ReadInConfig()

	// Read from environment variables (takes precedence)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Build configuration struct
	cfg := &Config{}

	// Server config
	cfg.Server = ServerConfig{
		Port:            v.GetString("SERVER_PORT"),
		ReadTimeout:     v.GetDuration("SERVER_READ_TIMEOUT"),
		WriteTimeout:    v.GetDuration("SERVER_WRITE_TIMEOUT"),
		ShutdownTimeout: v.GetDuration("SERVER_SHUTDOWN_TIMEOUT"),
	}

	// Database config
	cfg.Database = DatabaseConfig{
		URL:             v.GetString("DATABASE_URL"),
		MaxOpenConns:    v.GetInt("DB_MAX_OPEN_CONNS"),
		MaxIdleConns:    v.GetInt("DB_MAX_IDLE_CONNS"),
		ConnMaxLifetime: v.GetDuration("DB_CONN_MAX_LIFETIME"),
		ConnMaxIdleTime: v.GetDuration("DB_CONN_MAX_IDLE_TIME"),
		LockTimeout:     v.GetDuration("DB_LOCK_TIMEOUT"),
	}

	// Log config
	cfg.Log = LogConfig{
		Level:  v.GetString("LOG_LEVEL"),
		Format: v.GetString("LOG_FORMAT"),
	}

	// Rate limit config
	cfg.RateLimit = RateLimitConfig{
		RequestsPerMinute: v.GetInt("RATE_LIMIT_REQUESTS_PER_MINUTE"),
		BurstSize:         v.GetInt("RATE_LIMIT_BURST_SIZE"),
		Enabled:           v.GetBool("RATE_LIMIT_ENABLED"),
	}

	// Validate required configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// setDefaults sets default values for all configuration options.
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("SERVER_PORT", "8080")
	v.SetDefault("SERVER_READ_TIMEOUT", "30s")
	v.SetDefault("SERVER_WRITE_TIMEOUT", "30s")
	v.SetDefault("SERVER_SHUTDOWN_TIMEOUT", "30s")

	// Database defaults
	v.SetDefault("DATABASE_URL", "postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable")
	v.SetDefault("DB_MAX_OPEN_CONNS", 25)
	v.SetDefault("DB_MAX_IDLE_CONNS", 5)
	v.SetDefault("DB_CONN_MAX_LIFETIME", "5m")
	v.SetDefault("DB_CONN_MAX_IDLE_TIME", "5m")
	v.SetDefault("DB_LOCK_TIMEOUT", "5s")

	// Log defaults
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_FORMAT", "json")

	// Rate limit defaults
	v.SetDefault("RATE_LIMIT_ENABLED", true)
	v.SetDefault("RATE_LIMIT_REQUESTS_PER_MINUTE", 100)
	v.SetDefault("RATE_LIMIT_BURST_SIZE", 20)
}

// Validate checks that all required configuration values are set and valid.
// It performs comprehensive validation and returns clear error messages.
func (c *Config) Validate() error {
	var errors []string

	// Validate server config
	if c.Server.Port == "" {
		errors = append(errors, "SERVER_PORT is required (e.g., '8080')")
	}
	if c.Server.ReadTimeout <= 0 {
		errors = append(errors, "SERVER_READ_TIMEOUT must be positive (e.g., '30s')")
	}
	if c.Server.WriteTimeout <= 0 {
		errors = append(errors, "SERVER_WRITE_TIMEOUT must be positive (e.g., '30s')")
	}
	if c.Server.ShutdownTimeout <= 0 {
		errors = append(errors, "SERVER_SHUTDOWN_TIMEOUT must be positive (e.g., '30s')")
	}

	// Validate database config
	if c.Database.URL == "" {
		errors = append(errors, "DATABASE_URL is required (e.g., 'postgres://user:pass@host:port/db?sslmode=disable')")
	} else {
		// Validate database URL format
		if err := validateDatabaseURL(c.Database.URL); err != nil {
			errors = append(errors, err.Error())
		}
	}
	if c.Database.MaxOpenConns <= 0 {
		errors = append(errors, "DB_MAX_OPEN_CONNS must be positive (e.g., 25)")
	}
	if c.Database.MaxIdleConns < 0 {
		errors = append(errors, "DB_MAX_IDLE_CONNS cannot be negative (e.g., 5)")
	}
	if c.Database.MaxIdleConns > c.Database.MaxOpenConns {
		errors = append(errors, "DB_MAX_IDLE_CONNS cannot exceed DB_MAX_OPEN_CONNS")
	}
	if c.Database.ConnMaxLifetime <= 0 {
		errors = append(errors, "DB_CONN_MAX_LIFETIME must be positive (e.g., '5m')")
	}
	if c.Database.LockTimeout <= 0 {
		errors = append(errors, "DB_LOCK_TIMEOUT must be positive (e.g., '5s')")
	}

	// Validate log config
	validLogLevels := map[string]bool{
		"debug": true, "info": true, "warn": true, "error": true,
	}
	if !validLogLevels[strings.ToLower(c.Log.Level)] {
		errors = append(errors, "LOG_LEVEL must be one of: debug, info, warn, error")
	}

	validLogFormats := map[string]bool{
		"json": true, "text": true,
	}
	if !validLogFormats[strings.ToLower(c.Log.Format)] {
		errors = append(errors, "LOG_FORMAT must be one of: json, text")
	}

	if len(errors) > 0 {
		return fmt.Errorf("configuration validation failed:\n  - %s", strings.Join(errors, "\n  - "))
	}

	return nil
}

// validateDatabaseURL validates the format of a PostgreSQL database URL.
func validateDatabaseURL(dbURL string) error {
	// Parse URL
	u, err := url.Parse(dbURL)
	if err != nil {
		return fmt.Errorf("DATABASE_URL is not a valid URL: %v", err)
	}

	// Check scheme
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("DATABASE_URL must use 'postgres://' or 'postgresql://' scheme, got '%s'", u.Scheme)
	}

	// Check host
	if u.Host == "" {
		return fmt.Errorf("DATABASE_URL must include a host (e.g., 'localhost:5432')")
	}

	// Check path (database name)
	if u.Path == "" || u.Path == "/" {
		return fmt.Errorf("DATABASE_URL must include a database name (e.g., 'postgres://user:pass@host:port/dbname')")
	}

	return nil
}

// GetServerAddr returns the full server address with port.
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf(":%s", c.Server.Port)
}
