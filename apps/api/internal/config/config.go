/*
Package config loads and validates every environment variable the API depends on.

Values are read from the process environment (and an optional .env file in local
development), parsed into typed structs and validated before anything else starts.
A missing or malformed variable stops the process at boot with a clear message
instead of failing later at runtime.
*/
package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/apperror"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/validator"
)

type Config struct {
	App      App
	HTTP     HTTP
	Database Database
	Redis    Redis
	Modules  Modules
}

type App struct {
	Name      string `env:"APP_NAME" envDefault:"api" validate:"required"`
	Env       string `env:"APP_ENV" envDefault:"development" validate:"oneof=development staging production"`
	LogLevel  string `env:"LOG_LEVEL" envDefault:"info" validate:"oneof=debug info warn error"`
	LogFormat string `env:"LOG_FORMAT" envDefault:"text" validate:"oneof=text json"`
}

type HTTP struct {
	Host               string        `env:"HTTP_HOST" envDefault:"0.0.0.0" validate:"required"`
	Port               int           `env:"HTTP_PORT" envDefault:"8080" validate:"gte=1,lte=65535"`
	ReadTimeout        time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"15s" validate:"gt=0"`
	WriteTimeout       time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"30s" validate:"gt=0"`
	IdleTimeout        time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"120s" validate:"gt=0"`
	ShutdownTimeout    time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"20s" validate:"gt=0"`
	RequestTimeout     time.Duration `env:"HTTP_REQUEST_TIMEOUT" envDefault:"10s" validate:"gt=0"`
	CORSAllowedOrigins []string      `env:"CORS_ALLOWED_ORIGINS" envDefault:"http://localhost:3000" envSeparator:"," validate:"min=1,dive,required"`
	EnableReflection   bool          `env:"GRPC_REFLECTION" envDefault:"true"`
}

type Database struct {
	URL             string        `env:"DATABASE_URL,required" validate:"required,url"`
	MaxConns        int32         `env:"DATABASE_MAX_CONNS" envDefault:"25" validate:"gte=1"`
	MinConns        int32         `env:"DATABASE_MIN_CONNS" envDefault:"2" validate:"gte=0,ltefield=MaxConns"`
	MaxConnLifetime time.Duration `env:"DATABASE_MAX_CONN_LIFETIME" envDefault:"1h" validate:"gt=0"`
	MaxConnIdleTime time.Duration `env:"DATABASE_MAX_CONN_IDLE_TIME" envDefault:"30m" validate:"gt=0"`
	RunMigrations   bool          `env:"DATABASE_RUN_MIGRATIONS" envDefault:"true"`
	RunSeeders      bool          `env:"DATABASE_RUN_SEEDERS" envDefault:"true"`
}

type Redis struct {
	URL      string        `env:"REDIS_URL,required" validate:"required,url"`
	CacheTTL time.Duration `env:"CACHE_TTL" envDefault:"60s" validate:"gt=0"`
}

type Modules struct {
	Enabled []string `env:"ENABLED_MODULES" envDefault:"*" envSeparator:"," validate:"min=1,dive,required"`
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return nil, fmt.Errorf("parse environment: %w", err)
	}
	if err := validator.Struct(cfg); err != nil {
		return nil, describe(err)
	}
	return &cfg, nil
}

func (c *Config) Address() string {
	return fmt.Sprintf("%s:%d", c.HTTP.Host, c.HTTP.Port)
}

func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

func (m Modules) IsEnabled(name string) bool {
	for _, enabled := range m.Enabled {
		enabled = strings.TrimSpace(enabled)
		if enabled == "*" || strings.EqualFold(enabled, name) {
			return true
		}
	}
	return false
}

func describe(err error) error {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) || len(appErr.Fields) == 0 {
		return fmt.Errorf("invalid environment: %w", err)
	}
	lines := make([]string, 0, len(appErr.Fields))
	for _, field := range appErr.Fields {
		lines = append(lines, fmt.Sprintf("  - %s %s", field.Field, field.Message))
	}
	return fmt.Errorf("invalid environment:\n%s", strings.Join(lines, "\n"))
}
