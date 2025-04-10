package middleware

import (
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"golang.org/x/time/rate"
)

// IPRateLimiter es un limitador de tasas por IP
type IPRateLimiter struct {
	ips    map[string]*rate.Limiter
	mu     *sync.RWMutex
	rate   rate.Limit
	burst  int
	logger *logrus.Logger
}

// NewIPRateLimiter crea un nuevo limitador de tasas por IP
func NewIPRateLimiter(r rate.Limit, burst int, logger *logrus.Logger) *IPRateLimiter {
	return &IPRateLimiter{
		ips:    make(map[string]*rate.Limiter),
		mu:     &sync.RWMutex{},
		rate:   r,
		burst:  burst,
		logger: logger,
	}
}

// GetLimiter obtiene un limitador para una dirección IP
func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.RLock()
	limiter, exists := i.ips[ip]
	i.mu.RUnlock()

	if !exists {
		i.mu.Lock()
		limiter = rate.NewLimiter(i.rate, i.burst)
		i.ips[ip] = limiter
		i.mu.Unlock()
	}

	return limiter
}

// RateLimiterMiddleware es un middleware para limitar tasas por IP
func RateLimiterMiddleware(limiter *IPRateLimiter) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ip := ctx.ClientIP()
		if limiter.GetLimiter(ip).Allow() == false {
			limiter.logger.WithFields(logrus.Fields{
				"ip": ip,
			}).Warn("Rate limit exceeded")

			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
			})
			return
		}
		ctx.Next()
	}
}

// TokenBucketRateLimiter es un middleware para limitación de tasas
// Crea un nuevo limitador de tasas para cada dirección IP
// con una tasa y ráfaga predefinidas
func TokenBucketRateLimiter(rps float64, burst int) gin.HandlerFunc {
	logger := logrus.New()
	limiter := NewIPRateLimiter(rate.Limit(rps), burst, logger)

	return RateLimiterMiddleware(limiter)
}
