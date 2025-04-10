package outbound

import (
	"context"
	"time"
)

// TokenBlacklist define la interfaz para gestionar tokens en lista negra
type TokenBlacklist interface {
	// Add añade un token a la lista negra con el TTL especificado
	Add(ctx context.Context, token string, ttl time.Duration) error

	// IsBlacklisted comprueba si un token está en la lista negra
	IsBlacklisted(ctx context.Context, token string) (bool, error)
}
