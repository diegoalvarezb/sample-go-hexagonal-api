package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config stores all configuration of the application
type Config struct {
	Application Application
	Log         LogConfig
	Server      HTTPServerConfig
	Database    DatabaseConfig
	Redis       RedisConfig
	Queue       QueueConfig
}

// Application stores the configuration for the application
type Application struct {
	Environment string `mapstructure:"APP_ENV"`
}

// LogConfig stores the configuration for the log
type LogConfig struct {
	Level  string        `mapstructure:"LOG_LEVEL"`
	Path   string        `mapstructure:"LOG_PATH"`
	MaxAge time.Duration `mapstructure:"LOG_MAX_AGE"`
}

// ServerConfig stores the configuration for the HTTP server
type HTTPServerConfig struct {
	Port            string        `mapstructure:"SERVER_PORT"`
	ReadTimeout     time.Duration `mapstructure:"SERVER_READ_TIMEOUT"`
	WriteTimeout    time.Duration `mapstructure:"SERVER_WRITE_TIMEOUT"`
	ShutdownTimeout time.Duration `mapstructure:"SERVER_SHUTDOWN_TIMEOUT"`
}

// DatabaseConfig stores the configuration for the database
type DatabaseConfig struct {
	Driver   string `mapstructure:"DB_DRIVER"`
	Host     string `mapstructure:"DB_HOST"`
	Port     string `mapstructure:"DB_PORT"`
	User     string `mapstructure:"DB_USER"`
	Password string `mapstructure:"DB_PASSWORD"`
	Name     string `mapstructure:"DB_NAME"`
	SSLMode  string `mapstructure:"DB_SSL_MODE"`
}

// RedisConfig stores the configuration for Redis
type RedisConfig struct {
	Host     string `mapstructure:"REDIS_HOST"`
	Port     string `mapstructure:"REDIS_PORT"`
	Password string `mapstructure:"REDIS_PASSWORD"`
	DB       int    `mapstructure:"REDIS_DB"`
}

// QueueConfig stores the configuration for the async task queue
type QueueConfig struct {
	Concurrency int `mapstructure:"QUEUE_CONCURRENCY"`
}

// setDefaultValues establece los valores por defecto para la configuración
func setDefaultValues() {
	// Application defaults
	viper.SetDefault("ENVIRONMENT", "development")

	// Log defaults
	viper.SetDefault("LOG_LEVEL", "debug")
	viper.SetDefault("LOG_PATH", "logs")
	viper.SetDefault("LOG_MAX_AGE", 7*24*time.Hour)

	// Server defaults
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("SERVER_READ_TIMEOUT", 10*time.Second)
	viper.SetDefault("SERVER_WRITE_TIMEOUT", 10*time.Second)
	viper.SetDefault("SERVER_SHUTDOWN_TIMEOUT", 120*time.Second)

	// Database defaults
	viper.SetDefault("DB_DRIVER", "postgres")
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_SSL_MODE", "disable")

	// Redis defaults
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", "6379")

	// Queue defaults
	viper.SetDefault("QUEUE_CONCURRENCY", 10)
}

// LoadConfig reads configuration from file or environment variables
func LoadConfig(path string) (*Config, error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	setDefaultValues()

	viper.AutomaticEnv()

	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	config := &Config{
		Application: Application{
			Environment: viper.GetString("ENVIRONMENT"),
		},
		Log: LogConfig{
			Level:  viper.GetString("LOG_LEVEL"),
			Path:   viper.GetString("LOG_PATH"),
			MaxAge: viper.GetDuration("LOG_MAX_AGE"),
		},
		Server: HTTPServerConfig{
			Port:            viper.GetString("SERVER_PORT"),
			ReadTimeout:     viper.GetDuration("SERVER_READ_TIMEOUT"),
			WriteTimeout:    viper.GetDuration("SERVER_WRITE_TIMEOUT"),
			ShutdownTimeout: viper.GetDuration("SERVER_SHUTDOWN_TIMEOUT"),
		},
		Database: DatabaseConfig{
			Driver:   viper.GetString("DB_DRIVER"),
			Host:     viper.GetString("DB_HOST"),
			Port:     viper.GetString("DB_PORT"),
			User:     viper.GetString("DB_USER"),
			Password: viper.GetString("DB_PASSWORD"),
			Name:     viper.GetString("DB_NAME"),
			SSLMode:  viper.GetString("DB_SSL_MODE"),
		},
		Redis: RedisConfig{
			Host:     viper.GetString("REDIS_HOST"),
			Port:     viper.GetString("REDIS_PORT"),
			Password: viper.GetString("REDIS_PASSWORD"),
			DB:       viper.GetInt("REDIS_DB"),
		},
		Queue: QueueConfig{
			Concurrency: viper.GetInt("QUEUE_CONCURRENCY"),
		},
	}

	return config, nil
}
