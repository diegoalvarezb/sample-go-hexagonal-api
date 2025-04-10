package cache

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisTokenBlacklist implementa TokenBlacklist usando Redis
type RedisTokenBlacklist struct {
	client    *redis.Client
	keyPrefix string
}

// NewRedisTokenBlacklist crea una nueva blacklist de tokens basada en Redis
func NewRedisTokenBlacklist(client *redis.Client, keyPrefix string) *RedisTokenBlacklist {
	return &RedisTokenBlacklist{
		client:    client,
		keyPrefix: keyPrefix,
	}
}

// Add añade un token a la blacklist con el TTL dado
func (b *RedisTokenBlacklist) Add(ctx context.Context, token string, ttl time.Duration) error {
	key := b.keyPrefix + token
	return b.client.Set(ctx, key, true, ttl).Err()
}

// IsBlacklisted comprueba si un token está en la blacklist
func (b *RedisTokenBlacklist) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	key := b.keyPrefix + token
	exists, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}
