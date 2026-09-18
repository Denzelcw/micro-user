package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	ServiceName string `env:"SERVICE_NAME" required:"true"`
	AppEnv      string `env:"APP_ENV" envDefault:"dev" required:"true"`
	Host        string `env:"HOST" envDefault:"localhost" required:"true"`
	Port        int    `env:"PORT" envDefault:"9000" required:"true"`
	LogLevel    string `env:"LOG_LEVEL" envDefault:"info" required:"true"`
	DBDsn       string `env:"DB_DSN" required:"true"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(".env", "../.env", "../../.env"); err != nil {
		log.Println("Warning: no .env file found, using default environment variables")
	}

	cfg := &Config{}
	err := env.Parse(cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}
