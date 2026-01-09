package middleware

import (
	"net/http"
	"sync"

	"starter-kit-restapi-gonethttp-sqlc/pkg/response"

	"golang.org/x/time/rate"
)

// IPRateLimiter holds rate limiters for each visitor
type IPRateLimiter struct {
	ips map[string]*rate.Limiter
	mu  *sync.RWMutex
	r   rate.Limit
	b   int
}

func NewIPRateLimiter(r rate.Limit, b int) *IPRateLimiter {
	return &IPRateLimiter{
		ips: make(map[string]*rate.Limiter),
		mu:  &sync.RWMutex{},
		r:   r,
		b:   b,
	}
}

// GetLimiter returns the rate limiter for the provided IP address
func (i *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	i.mu.Lock()
	defer i.mu.Unlock()

	limiter, exists := i.ips[ip]
	if !exists {
		limiter = rate.NewLimiter(i.r, i.b)
		i.ips[ip] = limiter
	}

	return limiter
}

// CleanOldLimiters removes old entries to prevent memory leaks (Basic implementation)
func (i *IPRateLimiter) CleanOldLimiters() {
	// In a real production app, use Redis. 
	// This is a placeholder for a background cleanup goroutine.
}

func RateLimit(next http.Handler) http.Handler {
	// Allow 5 requests per second, with a burst of 10
	limiter := NewIPRateLimiter(5, 10)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr // Note: In prod, check X-Forwarded-For if behind proxy
		if !limiter.GetLimiter(ip).Allow() {
			response.Error(w, http.StatusTooManyRequests, "Too many requests")
			return
		}

		next.ServeHTTP(w, r)
	})
}