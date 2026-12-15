package config

import (
	"github.com/Nurlan270/task-tracker-go/common/database/postgres"

	"github.com/Nurlan270/task-tracker-go/email-service/internal/grpc/taskservice"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/grpc/userservice"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/kafka"
	"github.com/Nurlan270/task-tracker-go/email-service/internal/mailjet"
)

type Config struct {
	App         AppConfig          `yaml:"app"`
	Kafka       kafka.Config       `yaml:"kafka"`
	Mailjet     mailjet.Config     `yaml:"mailjet"`
	Database    postgres.Config    `yaml:"database"`
	UserService userservice.Config `yaml:"user_service"`
	TaskService taskservice.Config `yaml:"task_service"`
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
