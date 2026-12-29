package main

import (
	"time"

	"github.com/caarlos0/env/v11"
)

type config struct {
	DatabaseHost     string        `env:"DATABASE_HOST" envDefault:"localhost"`
	DatabasePort     string        `env:"DATABASE_PORT" envDefault:"5432"`
	DatabaseName     string        `env:"DATABASE_NAME" envDefault:"monitor"`
	DatabasePassword string        `env:"DATABASE_PASSWORD" envDefault:"password"`
	DatabaseUser     string        `env:"DATABASE_USER" envDefault:"monitor"`
	HTTPAddr         string        `env:"MONITOR" envDefault:":8080"`
	ShutdownTimeout  time.Duration `env:"MONITOR_SHUTDOWN_TIMEOUT" envDefault:"5s"`
}

func loadConfig() (config, error) {
	cfg, err := env.ParseAs[config]()

	if err != nil {
		return config{}, err
	}

	return cfg, nil
}
