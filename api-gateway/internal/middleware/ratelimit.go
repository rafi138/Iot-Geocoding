package middleware

import (
	"net/http"
	"sync"
	"time"

	"geocoding-api/internal/models"
)

type RateLimiter struct {
	buckets map[string]*bucket
	mu      sync.RWMutex
	rate    int
	window  time.Duration
}

type bucket struct {
	tokens    int
	lastCheck time.Time
}

func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*bucket),
		rate:    requestsPerMinute,
		window:  time.Minute,
	}
}

func (rl *RateLimiter) Middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.URL.Query().Get("key")
		if apiKey == "" {
			apiKey = r.Header.Get("X-API-Key")
		}

		if !rl.Allow(apiKey) {
			respondJSON(w, http.StatusTooManyRequests, models.ErrorResponse{
				Error: "Rate limit exceeded",
			})
			return
		}

		next(w, r)
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, exists := rl.buckets[key]

	if !exists {
		rl.buckets[key] = &bucket{tokens: rl.rate - 1, lastCheck: now}
		return true
	}

	elapsed := now.Sub(b.lastCheck)
	refill := int(elapsed.Seconds() * float64(rl.rate) / rl.window.Seconds())

	if refill > 0 {
		b.tokens = min(b.tokens+refill, rl.rate)
		b.lastCheck = now
	}

	if b.tokens <= 0 {
		return false
	}

	b.tokens--
	return true
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
