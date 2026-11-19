package config

import (
	"context"
	"fmt"
	"time"

	"github.com/heetch/confita"
	"github.com/heetch/confita/backend/env"
)

type Storage string

const (
	StoragePostgres Storage = "postgres"
	StorageMongoDB  Storage = "mongodb"
)

const (
	defaultHTTPAddr      = ":8080"
	defaultCacheTTL      = time.Minute
	defaultMongoDatabase = "market"
)

type Config struct {
	HTTPAddr      string        `config:"HTTP_ADDR"`
	DatabaseURL   string        `config:"DB_URL,required"`
	RedisURL      string        `config:"REDIS_URL,required"`
	CacheTTL      time.Duration `config:"CACHE_TTL"`
	ReviewStorage Storage       `config:"REVIEWS_STORAGE"`
	MongoURL      string        `config:"MONGO_URL"`
	MongoDatabase string        `config:"MONGO_DATABASE"`
}

func Load(ctx context.Context) (*Config, error) {
	cfg := Config{
		HTTPAddr:      defaultHTTPAddr,
		CacheTTL:      defaultCacheTTL,
		ReviewStorage: StoragePostgres,
		MongoDatabase: defaultMongoDatabase,
	}

	if err := confita.NewLoader(env.NewBackend()).Load(ctx, &cfg); err != nil {
		return nil, fmt.Errorf("load env: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if c.CacheTTL <= 0 {
		return fmt.Errorf("CACHE_TTL must be positive: %w", errInvalid)
	}

	switch c.ReviewStorage {
	case StoragePostgres:
		return nil
	case StorageMongoDB:
		if c.MongoURL == "" {
			return fmt.Errorf("MONGO_URL is required when REVIEWS_STORAGE=%s: %w", StorageMongoDB, errInvalid)
		}

		return nil
	default:
		return fmt.Errorf("REVIEWS_STORAGE must be %s or %s: %w", StoragePostgres, StorageMongoDB, errInvalid)
	}
}
