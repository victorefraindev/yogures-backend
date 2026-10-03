package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type rateLimiterEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type rateLimitStore struct {
	mu       sync.Mutex
	limiters map[string]*rateLimiterEntry
}

func newRateLimitStore() *rateLimitStore {
	s := &rateLimitStore{limiters: make(map[string]*rateLimiterEntry)}
	go s.cleanup()
	return s
}

func (s *rateLimitStore) cleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		for key, entry := range s.limiters {
			if time.Since(entry.lastSeen) > 30*time.Minute {
				delete(s.limiters, key)
			}
		}
		s.mu.Unlock()
	}
}

func (s *rateLimitStore) allow(key string, limit rate.Limit, burst int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.limiters[key]
	if !ok {
		entry = &rateLimiterEntry{limiter: rate.NewLimiter(limit, burst)}
		s.limiters[key] = entry
	}
	entry.lastSeen = time.Now()
	return entry.limiter.Allow()
}

// RateLimitMiddleware limita la cantidad de requests por minuto, con clave por
// usuario (`cookie_user` del JWT) o IP como fallback. Cada llamada al middleware
// crea su propio store, así que cada ruta tiene su presupuesto independiente.
// Es en-memoria por proceso: se reinicia al reiniciar el backend.
func RateLimitMiddleware(perMinute int, burst int) gin.HandlerFunc {
	store := newRateLimitStore()
	limit := rate.Every(time.Minute / time.Duration(perMinute))

	return func(c *gin.Context) {
		key, _ := c.Get("cookie_user")
		userKey, _ := key.(string)
		if userKey == "" {
			userKey = c.ClientIP()
		}

		if !store.allow(userKey, limit, burst) {
			c.JSON(429, gin.H{"error": "Too many requests"})
			c.Abort()
			return
		}
		c.Next()
	}
}