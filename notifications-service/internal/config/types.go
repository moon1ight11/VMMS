package config

// общая конфигурация сервиса
type Config struct {
	Environment string       `mapstructure:"environment"`
	ServiceName string       `mapstructure:"service_name"`
	NotificPath string       `mapstructure:"notific_path"`
	Server      ServerConfig `mapstructure:"server"`
	Logger      LoggerConfig `mapstructure:"logger"`
}

// конфигурация сервера
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

// когфигурация логгера
type LoggerConfig struct {
	Level    string `mapstructure:"level"`
	FilePath string `mapstructure:"filepath"`
	MaxSize  int    `mapstructure:"maxsize"`
}
