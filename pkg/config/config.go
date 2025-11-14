package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config holds all runtime configuration values loaded via Viper.
type Config struct {
	ServerPort   string
	DatabaseURL  string
	JWTSecret    string
	TokenTTL     time.Duration
	MigrationDir string
}

// Load reads configuration from .env (if present) and environment variables.
func Load(configFile string) (*Config, error) {
	v := viper.New()
	v.SetConfigType("env")
	v.SetDefault("SERVER_PORT", "8080")
	v.SetDefault("TOKEN_TTL", "1h")
	v.SetDefault("MIGRATION_DIR", "db/migrations")

	if configFile != "" {
		v.SetConfigFile(configFile)
	} else {
		v.SetConfigName(".env")
		v.AddConfigPath(".")
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("config: read config: %w", err)
		}
	}

	v.AutomaticEnv()

	cfg := &Config{
		ServerPort:   v.GetString("SERVER_PORT"),
		DatabaseURL:  v.GetString("DATABASE_URL"),
		JWTSecret:    v.GetString("JWT_SECRET"),
		MigrationDir: v.GetString("MIGRATION_DIR"),
	}

	ttlStr := v.GetString("TOKEN_TTL")
	ttl, err := time.ParseDuration(ttlStr)
	if err != nil {
		return nil, fmt.Errorf("config: parse TOKEN_TTL: %w", err)
	}
	cfg.TokenTTL = ttl

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("config: JWT_SECRET is required")
	}

	return cfg, nil
}
