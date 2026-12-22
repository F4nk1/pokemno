package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/common"
)

type rateBucket struct {
	tokens     float64
	lastRefill time.Time
}

// RateLimitByIP applies a thread-safe per-IP token bucket to protect auth endpoints.
func RateLimitByIP(maxPerMinute int) func(http.Handler) http.Handler {
	if maxPerMinute <= 0 {
		maxPerMinute = 30
	}
	var mu sync.Mutex
	buckets := make(map[string]*rateBucket)
	capacity := float64(maxPerMinute)
	refillPerSec := capacity / 60.0

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			if host, _, err := net.SplitHostPort(ip); err == nil {
				ip = host
			}
			now := time.Now()
			mu.Lock()
			// Opportunistic cleanup to keep memory bounded
			if len(buckets) > 2048 {
				for k, b := range buckets {
					if now.Sub(b.lastRefill) > 10*time.Minute {
						delete(buckets, k)
					}
				}
			}
			b, ok := buckets[ip]
			if !ok {
				b = &rateBucket{tokens: capacity, lastRefill: now}
				buckets[ip] = b
			} else {
				elapsed := now.Sub(b.lastRefill).Seconds()
				b.tokens = min(capacity, b.tokens+elapsed*refillPerSec)
				b.lastRefill = now
			}
			if b.tokens < 1.0 {
				mu.Unlock()
				common.WriteErrorMessage(w, common.TOO_MANY_REQUESTS_ERROR, "Demasiadas solicitudes. Intenta de nuevo en unos segundos.")
				return
			}
			b.tokens -= 1.0
			mu.Unlock()
			next.ServeHTTP(w, r)
		})
	}
}
