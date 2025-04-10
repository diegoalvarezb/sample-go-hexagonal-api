package cache

import (
	"fmt"

	"github.com/go-redis/redis/v8"
	"github.com/user/boilerplate-api-go/internal/core/infrastructure/config"
)

// NewRedisClient creates a new Redis client
func NewRedisClient(cfg *config.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	return client, nil
}
