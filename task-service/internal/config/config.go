package config

import (
	"github.com/Nurlan270/task-tracker-go/common/database/postgres"

	"github.com/Nurlan270/task-tracker-go/task-service/internal/grpc"
)

type Config struct {
	App      AppConfig       `yaml:"app"`
	Database postgres.Config `yaml:"database"`
	GRPC     grpc.Config     `yaml:"grpc"`
}

type AppConfig struct {
	Name string `env:"APP_NAME" env-default:"task-service" yaml:"name"`
	Env  string `env:"APP_ENV"  env-default:"dev"          yaml:"env"`
}

func (c Config) GetAppName() string {
	return c.App.Name
}

func (c Config) GetAppEnv() string {
	return c.App.Env
}
