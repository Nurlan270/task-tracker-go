package worker

import "time"

type Config struct {
	TokenCleaner TokenCleanerConfig `yaml:"token_cleaner"`
}

type TokenCleanerConfig struct {
	Interval time.Duration `env:"WORKER_TOKEN_CLEANER_INTERVAL" env-default:"1h" yaml:"interval"`
}
