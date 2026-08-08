package config

import "time"

// общая конфигурация сервиса
type Config struct {
	Environment string         `mapstructure:"environment"`
	ServiceName string         `mapstructure:"service_name"`
	Server      ServerConfig   `mapstructure:"server"`
	Database    DatabaseConfig `mapstructure:"database"`
	JWT         JWTConfig      `mapstructure:"jwt"`
	GRPC        GRPCConfig     `mapstructure:"grpc"`
	Logger      LoggerConfig   `mapstructure:"logger"`
	Tracing     TracingConfig  `mapstructure:"tracing"`
}

// конфигурация сервера
type ServerConfig struct {
	Host         string        `mapstructure:"host"`
	Port         string        `mapstructure:"port"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`
	IdleTimeout  time.Duration `mapstructure:"idle_timeout"`
}

// конфигурация БД
type DatabaseConfig struct {
	Host          string `mapstructure:"host"`
	Port          string `mapstructure:"port"`
	User          string `mapstructure:"user"`
	Password      string `mapstructure:"password"`
	DBName        string `mapstructure:"dbname"`
	MigrationsDir string `mapstructure:"migrations_dir"`
}

// конфигурация jwt
type JWTConfig struct {
	SecretKey    string `mapstructure:"secret_key"`
	ExpiresHours int    `mapstructure:"expires_hours"`
	TokenName    string `mapstructure:"token_name"`
	TokenMaxAge  int    `mapstructure:"token_max_age"`
	SecureCookie bool   `mapstructure:"secure_cookie"`
}

// конфигурация grpc
type GRPCConfig struct {
	Host       string        `mapstructure:"host"`
	Port       string        `mapstructure:"port"`
	Timeout    time.Duration `mapstructure:"timeout"`
	MaxRetries int           `mapstructure:"max_retries"`
}

// когфигурация логгера
type LoggerConfig struct {
	Level    string `mapstructure:"level"`
	FilePath string `mapstructure:"filepath"`
	MaxSize  int    `mapstructure:"maxsize"`
}

// конфигурация трейсера
type TracingConfig struct {
	Host       string  `mapstructure:"host"`
	Port       string  `mapstructure:"port"`
	SampleRate float64 `mapstructure:"sample_rate"`
}
