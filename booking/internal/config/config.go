// Package config provides the configuration management for the application.
// It loads environment variables from a .env file using the "github.com/joho/godotenv" package,
// and ensures the configuration is loaded only once using a singleton pattern.
package config

import (
	"log"
	"sync"
	"time"

	"github.com/caarlos0/env/v11"
)

var (
	once sync.Once
	cfg  Config
)

type (
	Config struct {
		GRPC          GRPC          `envPrefix:"GRPC_"`
		Log           Log           `envPrefix:"LOG_"`
		DB            DB            `envPrefix:"DB_"`
		Worker        Worker        `envPrefix:"WORKER_"`
		BookingExpiry time.Duration `env:"BOOKING_EXPIRY" envDefault:"10m"`
	}

	GRPC struct {
		Port string `env:"PORT" envDefault:":50051"`
	}

	Log struct {
		Level string `env:"LEVEL" envDefault:"info"` // Logging level (e.g., "info", "debug", "error")
	}

	DB struct {
		URL string `env:"URL,required"`
	}

	Worker struct {
		CleanupInterval time.Duration `env:"CLEANUP_INTERVAL" envDefault:"1m"`
	}
)

// Inst returns thse singleton instance of the Config object.
// It loads the configuration from environment variables, using a .env file if present.
func Inst() *Config {
	once.Do(func() {
		err := env.Parse(&cfg)
		if err != nil {
			log.Fatalf("Failed to parse environment variables: %v", err)
		}
	})
	return &cfg
}
