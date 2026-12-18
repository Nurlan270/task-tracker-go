package config

import (
	"github.com/Nurlan270/task-tracker-go/common/database/postgres"

	"github.com/Nurlan270/task-tracker-go/user-service/internal/grpc"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/jwt"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/kafka"
	"github.com/Nurlan270/task-tracker-go/user-service/internal/worker"
)

type Config struct {
	App      AppConfig       `yaml:"app"`
	Database postgres.Config `yaml:"database"`
	GRPC     grpc.Config     `yaml:"grpc"`
	Kafka    kafka.Config    `yaml:"kafka"`
	Worker   worker.Config   `yaml:"worker"`
	JWT      jwt.Config      `yaml:"jwt"`
}

type AppConfig struct {
	Name string `env:"APP_NAME" env-default:"user-service" yaml:"name"`
	Env  string `env:"APP_ENV"  env-default:"dev"          yaml:"env"`
}

func (c Config) GetAppName() string {
	return c.App.Name
}

func (c Config) GetAppEnv() string {
	return c.App.Env
}
