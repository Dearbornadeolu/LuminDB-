package config

import (
	"log/slog"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	// Connection
	DatabaseURL string `env:"DATABASE_URL,required"`

	// Server
	Port    int  `env:"PORT"         envDefault:"8080"`
	DevMode bool `env:"DEV_MODE"     envDefault:"false"`

	// Security
	AppPassword string `env:"APP_PASSWORD" envDefault:""` // Empty = no auth
	ReadOnly    bool   `env:"READ_ONLY"    envDefault:"true"`

	// Session
	SessionSecret string `env:"SESSION_SECRET" envDefault:"dev-secret-placeholder"` // Should be properly generated in prod
	SessionMaxAge int    `env:"SESSION_MAX_AGE" envDefault:"86400"`                // 24h

	// Performance
	MaxPageSize  int `env:"MAX_PAGE_SIZE" envDefault:"100"`
	QueryTimeout int `env:"QUERY_TIMEOUT" envDefault:"30"` // seconds

	// Schema Cache
	SchemaCacheTTL int `env:"SCHEMA_CACHE_TTL" envDefault:"300"` // 5 min
}

func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	if cfg.DevMode {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Config loaded", "port", cfg.Port, "dev_mode", cfg.DevMode, "read_only", cfg.ReadOnly)
	}

	return cfg, nil
}
