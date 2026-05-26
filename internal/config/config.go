// File: internal/config/config.go

package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// Config holds all configuration for the application.
type Config struct {
	App    AppConfig    `mapstructure:"app"`
	DB     DBConfig     `mapstructure:"database"`
	Redis  RedisConfig  `mapstructure:"redis"`
	Auth   AuthConfig   `mapstructure:"auth"`
	Rate   RateConfig   `mapstructure:"rate"`
	CORS   CORSConfig   `mapstructure:"cors"`
	OTEL   OTELConfig   `mapstructure:"otel"`
	Asynq  AsynqConfig  `mapstructure:"asynq"`
	Sec    SecurityConf `mapstructure:"security"`
}

// AppConfig holds application-level settings.
type AppConfig struct {
	Env     string `mapstructure:"APP_ENV" validate:"required,oneof=development staging production"`
	Name    string `mapstructure:"APP_NAME" validate:"required"`
	Port    int    `mapstructure:"APP_PORT" validate:"required,min=1,max=65535"`
	Version string `mapstructure:"APP_VERSION" validate:"required"`
	LogLvl  string `mapstructure:"LOG_LEVEL" validate:"required,oneof=debug info warn error fatal"`
}

// DBConfig holds database connection settings.
type DBConfig struct {
	URL             string        `mapstructure:"DATABASE_URL" validate:"required,url"`
	MaxConns        int           `mapstructure:"DATABASE_MAX_CONNS" validate:"required,min=1"`
	MinConns        int           `mapstructure:"DATABASE_MIN_CONNS" validate:"required,min=0"`
	MaxConnLifetime time.Duration `mapstructure:"DATABASE_MAX_CONN_LIFETIME" validate:"required"`
	MaxConnIdleTime time.Duration `mapstructure:"DATABASE_MAX_CONN_IDLE_TIME" validate:"required"`
	MigrateOnStart  bool          `mapstructure:"DATABASE_MIGRATE_ON_STARTUP"`
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	URL            string        `mapstructure:"REDIS_URL" validate:"required"`
	PoolSize       int           `mapstructure:"REDIS_POOL_SIZE" validate:"required,min=1"`
	MinIdleConns   int           `mapstructure:"REDIS_MIN_IDLE_CONNS" validate:"required,min=0"`
	MaxRetries     int           `mapstructure:"REDIS_MAX_RETRIES" validate:"required,min=0"`
	DialTimeout    time.Duration `mapstructure:"REDIS_DIAL_TIMEOUT" validate:"required"`
	ReadTimeout    time.Duration `mapstructure:"REDIS_READ_TIMEOUT" validate:"required"`
	WriteTimeout   time.Duration `mapstructure:"REDIS_WRITE_TIMEOUT" validate:"required"`
}

// AuthConfig holds authentication settings.
type AuthConfig struct {
	JWTSecret       string        `mapstructure:"JWT_SECRET" validate:"required,min=32"`
	AccessTokenTTL  time.Duration `mapstructure:"JWT_ACCESS_TOKEN_TTL" validate:"required"`
	RefreshTokenTTL time.Duration `mapstructure:"JWT_REFRESH_TOKEN_TTL" validate:"required"`
	Issuer          string        `mapstructure:"JWT_ISSUER" validate:"required"`
}

// RateConfig holds rate limiting configuration.
type RateConfig struct {
	AuthMax    int `mapstructure:"RATE_LIMIT_AUTH_MAX" validate:"required,min=1"`
	PublicMax  int `mapstructure:"RATE_LIMIT_PUBLIC_MAX" validate:"required,min=1"`
	AuthedMax  int `mapstructure:"RATE_LIMIT_AUTHED_MAX" validate:"required,min=1"`
	AdminMax   int `mapstructure:"RATE_LIMIT_ADMIN_MAX" validate:"required,min=1"`
}

// CORSConfig holds CORS settings.
type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"CORS_ALLOWED_ORIGINS" validate:"required,min=1"`
}

// OTELConfig holds OpenTelemetry settings.
type OTELConfig struct {
	Enabled       bool    `mapstructure:"OTEL_ENABLED"`
	OTLPEndpoint  string  `mapstructure:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	ServiceName   string  `mapstructure:"OTEL_SERVICE_NAME"`
	SampleRate    float64 `mapstructure:"OTEL_SAMPLE_RATE" validate:"min=0,max=1"`
}

// AsynqConfig holds background job settings.
type AsynqConfig struct {
	Concurrency int    `mapstructure:"ASYNQ_CONCURRENCY" validate:"required,min=1"`
	RedisURL    string `mapstructure:"ASYNQ_REDIS_URL" validate:"required"`
}

// SecurityConf holds security header settings.
type SecurityConf struct {
	CSPDirectives string `mapstructure:"CSP_DIRECTIVES"`
	HSTSMaxAge    int    `mapstructure:"HSTS_MAX_AGE" validate:"required,min=0"`
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	v := viper.New()

	v.SetEnvPrefix("")
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Application
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("APP_NAME", "go-prod-server")
	v.SetDefault("APP_PORT", 8080)
	v.SetDefault("APP_VERSION", "1.0.0")
	v.SetDefault("LOG_LEVEL", "debug")

	// Database
	v.SetDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/goprodserver?sslmode=disable")
	v.SetDefault("DATABASE_MAX_CONNS", 25)
	v.SetDefault("DATABASE_MIN_CONNS", 5)
	v.SetDefault("DATABASE_MAX_CONN_LIFETIME", "1h")
	v.SetDefault("DATABASE_MAX_CONN_IDLE_TIME", "30m")
	v.SetDefault("DATABASE_MIGRATE_ON_STARTUP", true)

	// Redis
	v.SetDefault("REDIS_URL", "redis://localhost:6379/0")
	v.SetDefault("REDIS_POOL_SIZE", 10)
	v.SetDefault("REDIS_MIN_IDLE_CONNS", 5)
	v.SetDefault("REDIS_MAX_RETRIES", 3)
	v.SetDefault("REDIS_DIAL_TIMEOUT", "5s")
	v.SetDefault("REDIS_READ_TIMEOUT", "3s")
	v.SetDefault("REDIS_WRITE_TIMEOUT", "3s")

	// Auth
	v.SetDefault("JWT_ACCESS_TOKEN_TTL", "15m")
	v.SetDefault("JWT_REFRESH_TOKEN_TTL", "168h")
	v.SetDefault("JWT_ISSUER", "go-prod-server")

	// Rate limiting
	v.SetDefault("RATE_LIMIT_AUTH_MAX", 5)
	v.SetDefault("RATE_LIMIT_PUBLIC_MAX", 100)
	v.SetDefault("RATE_LIMIT_AUTHED_MAX", 1000)
	v.SetDefault("RATE_LIMIT_ADMIN_MAX", 5000)

	// CORS
	v.SetDefault("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://localhost:5173"})

	// OTEL
	v.SetDefault("OTEL_ENABLED", false)
	v.SetDefault("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4318")
	v.SetDefault("OTEL_SERVICE_NAME", "go-prod-server")
	v.SetDefault("OTEL_SAMPLE_RATE", 0.1)

	// Asynq
	v.SetDefault("ASYNQ_CONCURRENCY", 10)
	v.SetDefault("ASYNQ_REDIS_URL", "redis://localhost:6379/1")

	// Security
	v.SetDefault("CSP_DIRECTIVES", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'")
	v.SetDefault("HSTS_MAX_AGE", 31536000)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Handle CORS origins as comma-separated string from env
	if origins := v.GetString("CORS_ALLOWED_ORIGINS"); origins != "" && !strings.HasPrefix(origins, "[") {
		cfg.CORS.AllowedOrigins = strings.Split(origins, ",")
	}

	validate := validator.New()
	if err := validate.Struct(&cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}
