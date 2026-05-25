package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// загрузка конфига
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	setDefaults()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("Error in LoadConfig: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("Error in LoadConfig: %w", err)
	}

	return &cfg, nil
}

// установка дефолтных значений
func setDefaults() {
	viper.SetDefault("environment", "development")
	viper.SetDefault("service_name", "notifications-service")
	viper.SetDefault("notific_path", "./notifications/")
}
