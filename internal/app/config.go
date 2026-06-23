package app

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
	"tr-api/internal/external/mattermost"
	"tr-api/internal/external/postgres"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

type Config struct {
	Postgres     postgres.PostgresConfig
	HTTP         HttpServerConfig
	Logger       LoggerConfig
	Mattermost   mattermost.MattermostConfig
	Env          string `env:"ENV" env-default:"prod"`
	ApiSubmitUrl string `env:"API_SUBMIT_URL" env-default:"https://example.com/api/mm/dialog/submit"`
}

func GetProjectRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)

		if parent == dir {
			break
		}
		dir = parent
	}

	return dir
}

func GetConfig() (Config, error) {
	var cfg Config

	root := GetProjectRoot()
	dotEnvErr := cleanenv.ReadConfig(root+"/.env", &cfg)
	if dotEnvErr == nil {
		return cfg, nil
	}

	envErr := cleanenv.ReadEnv(&cfg)
	if envErr != nil {
		return Config{}, fmt.Errorf("failed to read config from env variables: %w and from .env file: %w", envErr, dotEnvErr)
	}

	return cfg, nil
}

type HttpServerConfig struct {
	Host         string        `env:"HTTP_HOST" env-default:"0.0.0.0"`
	Port         string        `env:"HTTP_PORT" env-default:"8090"`
	ReadTimeout  time.Duration `env:"HTTP_READ_TIMEOUT" env-default:"30s"`
	WriteTimeout time.Duration `env:"HTTP_WRITE_TIMEOUT" env-default:"30s"`
	IdleTimeout  time.Duration `env:"HTTP_IDLE_TIMEOUT" env-default:"30s"`
}

type LoggerConfig struct {
	Level   string `env:"LOG_LEVEL" env-default:"debug"`
	Handler string `env:"LOG_HANDLER" env-default:"text"`
}
