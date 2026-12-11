package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

//todo: fix method names and their descriptions, they don't reflect them

// MustLoad fills config with data from configuration file and .env file.
//
// It will panic if there's an error while loading the config.
func MustLoad[C any]() *C {
	cfg, err := Load[C]()
	if err != nil {
		panic(err)
	}

	return cfg
}

// Load fills config with data from configuration file and .env file.
func Load[C any]() (*C, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("failed to load env file: %w", err)
	}

	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		return nil, errors.New("CONFIG_PATH environment variable not set")
	}

	var cfg C

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return &cfg, nil
}

// MustLoadYML fills config with data from YAML configuration file.
//
// It will panic if there's an error while loading the config.
func MustLoadYML[C any](path string) *C {
	cfg, err := LoadYML[C](path)
	if err != nil {
		panic(err)
	}

	return cfg
}

// LoadYML fills config with data from YAML configuration file.
func LoadYML[C any](path string) (*C, error) {
	var cfg C

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return &cfg, nil
}
