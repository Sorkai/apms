package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config 保存通过Viper加载的所有运行时配置值
type Config struct {
	ServerPort   string
	DatabaseURL  string
	JWTSecret    string
	TokenTTL     time.Duration
	MigrationDir string
}

// Load 从.env文件（如果存在）和环境变量中读取配置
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
			return nil, fmt.Errorf("配置: 读取配置失败: %w", err)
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
		return nil, fmt.Errorf("配置: 解析TOKEN_TTL失败: %w", err)
	}
	cfg.TokenTTL = ttl

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("配置: DATABASE_URL 是必需的")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("配置: JWT_SECRET 是必需的")
	}

	return cfg, nil
}
