package config

import (
	"fmt"
	"github.com/spf13/viper"
)

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()

	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("config.Load: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("config.Load: %w", err)
	}

	if cfg.NotificPath == "" {
		cfg.NotificPath = "./notifications/"
	}
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8085"
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("environment", "development")
	viper.SetDefault("service_name", "notifications-service")
	viper.SetDefault("notific_path", "./notifications/")
	viper.SetDefault("tracing.host", "localhost")
	viper.SetDefault("tracing.port", "4317")
	viper.SetDefault("tracing.sample_rate", 0.1)
}
