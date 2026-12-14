package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	Port        string
	DatabaseURL string
}

func Load() (Config, error) {
	config := Config{
		Port:        os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	config.SetDefaults()

	if config.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL não foi encontrada")
	}

	return config, nil
}

func (c *Config) SetDefaults() {
	if strings.TrimSpace(c.Port) == "" {
		c.Port = "8080"
	}
}
