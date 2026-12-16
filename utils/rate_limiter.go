package utils

import (
	"net/http"
	"os"
	"strconv"

	"golang.org/x/time/rate"
)

// NewRateLimiter собирает лимитер из окружения.
// RATE_LIMIT это запросов в секунду, RATE_BURST размер всплеска.
func NewRateLimiter() *rate.Limiter {
	limit := float64(envInt("RATE_LIMIT", 1000))
	burst := envInt("RATE_BURST", 100)

	return rate.NewLimiter(rate.Limit(limit), burst)
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

// RateLimitMiddleware возвращает 429, если лимит исчерпан.
func RateLimitMiddleware(l *rate.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !l.Allow() {
				http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
