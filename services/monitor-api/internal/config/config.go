package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DatabaseHost     string `yaml:"database_host"`
	DatabasePort     string `yaml:"database_port"`
	DatabaseName     string `yaml:"database_name"`
	DatabasePassword string `yaml:"database_password"`
	DatabaseUser     string `yaml:"database_user"`
}

func Load() (*Config, error) {
	var missing []string

	required := func(key string) string {
		value := os.Getenv(key)
		if value == "" {
			missing = append(missing, key)
		}
		return value
	}

	cfg := &Config{
		DatabaseHost:     required("DATABASE_HOST"),
		DatabasePort:     required("DATABASE_PORT"),
		DatabaseName:     required("DATABASE_NAME"),
		DatabasePassword: required("DATABASE_PASSWORD"),
		DatabaseUser:     required("DATABASE_USER"),
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required environment variables: %s", strings.Join(missing, ","))
	}
	return cfg, nil
}
