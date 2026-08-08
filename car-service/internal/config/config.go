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

	if cfg.GRPC.ListenerPort == "" {
		cfg.GRPC.ListenerPort = ":50053"
	}
	if cfg.Database.Host == "" {
		cfg.Database.Host = "127.0.0.1"
	}
	if cfg.Database.Port == "" {
		cfg.Database.Port = "3307"
	}
	if cfg.Notifications.Host == "" {
		cfg.Notifications.Host = "localhost"
	}
	if cfg.Notifications.Port == "" {
		cfg.Notifications.Port = "8085"
	}

	return &cfg, nil
}

func setDefaults() {
	viper.SetDefault("environment", "development")
	viper.SetDefault("service_name", "car-service")
	viper.SetDefault("grpc.listener_port", ":50053")
	viper.SetDefault("tracing.sample_rate", 0.1)
}
