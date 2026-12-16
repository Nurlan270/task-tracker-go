package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

// MustLoad fills config with data from configuration file and .env file.
//
//	It uses `CONFIG_PATH` environment variable to determine where the configuration file is located
//	It will panic if `CONFIG_PATH` is not set or empty
//
// It will panic if there's an error while loading the config.
func MustLoad[C any]() *C {
	cfg, err := Load[C]()
	if err != nil {
		panic(err)
	}

	return cfg
}

// Load fills config with data from configuration file and .env file automatically.
//
//	It uses `CONFIG_PATH` environment variable to determine where the configuration file is located
//	It will return an error if `CONFIG_PATH` is not set or empty
func Load[C any]() (*C, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("failed to load env file: %w", err)
	}

	path := os.Getenv("CONFIG_PATH")
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("CONFIG_PATH environment variable is not set or empty")
	}

	var cfg C

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return &cfg, nil
}

// MustLoadFromPath fills config with data from the configuration file located in path.
// It will also fill config with data from .env file if env struct tags provided on passed struct
//
// It will panic if there's an error while loading the config.
func MustLoadFromPath[C any](path string) *C {
	cfg, err := LoadFromPath[C](path)
	if err != nil {
		panic(err)
	}

	return cfg
}

// LoadFromPath fills config with data from the configuration file located in path.
// It will also fill config with data from .env file if env struct tags provided on passed struct.
func LoadFromPath[C any](path string) (*C, error) {
	var cfg C

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	return &cfg, nil
}
