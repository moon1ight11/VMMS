package config

// общая конфигурация сервиса
type Config struct {
	Environment   string         `mapstructure:"environment"`
	ServiceName   string         `mapstructure:"service_name"`
	GRPC          GRPCConfig     `mapstructure:"grpc"`
	Database      DatabaseConfig `mapstructure:"database"`
	Notifications NotificConfig  `mapstructure:"notifications"`
	Logger        LoggerConfig   `mapstructure:"logger"`
	Tracing       TracingConfig  `mapstructure:"tracing"`
}

// конфигурация грпс
type GRPCConfig struct {
	ListenerPort string `mapstructure:"listener_port"`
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

// конфигурация связи с НС
type NotificConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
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
