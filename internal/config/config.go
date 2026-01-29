package config

import (
	"fmt"
	"os"
	"time"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
	"github.com/labstack/gommon/log"
)

type Config struct {
	App *AppConfig
	DB  *DBConfig
}

type AppConfig struct {
	Port     string        `env:"APP_PORT" envDefault:"8080"`
	Timeout  time.Duration `env:"APP_TIMEOUT" envDefault:"5s"`
	BasePath string        `env:"APP_BASE_PATH" envDefault:"api/v1"`
}

type DBConfig struct {
	Host    string `env:"DB_HOST" envDefault:"localhost"`
	Port    string `env:"DB_PORT" envDefault:"5432"`
	User    string `env:"DB_USER" envDefault:"postgres"`
	Pass    string `env:"DB_PASS" envDefault:"postgres"`
	Name    string `env:"DB_NAME" envDefault:"postgres"`
	SSLMode string `env:"DB_SSL_MODE" envDefault:"disable"`
}

func (cfg *DBConfig) DSN() string {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.User,
		cfg.Pass,
		cfg.Host,
		cfg.Port,
		cfg.Name,
		cfg.SSLMode,
	)
	return dsn
}

func New(path string) (*Config, error) {
	if _, err := os.Stat(path); err == nil {
		if loadErr := godotenv.Overload(path); loadErr != nil {
			log.Errorf("could not load .env file: %v", loadErr)
		}
	} else {
		log.Infof(".env file not found, will try environment variables")
	}

	cfg := &Config{
		App: &AppConfig{},
		DB:  &DBConfig{},
	}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
