package config

// общая конфигурация сервиса
type Config struct {
	Environment string        `mapstructure:"environment"`
	ServiceName string        `mapstructure:"service_name"`
	NotificPath string        `mapstructure:"notific_path"`
	Server      ServerConfig  `mapstructure:"server"`
	Tracing     TracingConfig `mapstructure:"tracing"`
	Logger      LoggerConfig  `mapstructure:"logger"`
}

// конфигурация сервера
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

// конфигурация трейсера
type TracingConfig struct {
	Host       string  `mapstructure:"host"`
	Port       string  `mapstructure:"port"`
	SampleRate float64 `mapstructure:"sample_rate"`
}

// когфигурация логгера
type LoggerConfig struct {
	Level    string `mapstructure:"level"`
	FilePath string `mapstructure:"filepath"`
	MaxSize  int    `mapstructure:"maxsize"`
}
