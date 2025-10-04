package middleware

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/valdineireis/lab-rate-limiter/internal/config"
	"github.com/valdineireis/lab-rate-limiter/internal/ratelimiter"
)

// RateLimitMiddleware provides rate limiting middleware
type RateLimitMiddleware struct {
	rateLimiter *ratelimiter.RateLimiter
	config      *config.RateLimitConfig
}

// NewRateLimitMiddleware creates a new rate limit middleware
func NewRateLimitMiddleware(rateLimiter *ratelimiter.RateLimiter, config *config.RateLimitConfig) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		rateLimiter: rateLimiter,
		config:      config,
	}
}

// Handler returns the HTTP middleware handler
func (m *RateLimitMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.Background()
		
		// Extract API_KEY token from header
		token := r.Header.Get("API_KEY")
		
		var identifier string
		var limit int
		var blockDuration time.Duration
		window := time.Second // 1 second window for requests per second
		
		if token != "" {
			// Use token-based limiting (higher priority)
			identifier = "token:" + token
			limit = m.config.TokenRateLimit
			blockDuration = m.config.TokenBlockDuration
		} else {
			// Use IP-based limiting
			ip := getClientIP(r)
			identifier = "ip:" + ip
			limit = m.config.IPRateLimit
			blockDuration = m.config.IPBlockDuration
		}
		
		// Check rate limit
		result, err := m.rateLimiter.CheckLimit(ctx, identifier, limit, window, blockDuration)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		
		// Set rate limit headers
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", result.Remaining))
		
		if !result.Allowed {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error": "you have reached the maximum number of requests or actions allowed within a certain time frame"}`))
			return
		}
		
		// Continue to next handler
		next.ServeHTTP(w, r)
	})
}

// getClientIP extracts the client IP address from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first (proxy support)
	xForwardedFor := r.Header.Get("X-Forwarded-For")
	if xForwardedFor != "" {
		// Take the first IP in the comma-separated list
		ips := strings.Split(xForwardedFor, ",")
		return strings.TrimSpace(ips[0])
	}
	
	// Check X-Real-IP header
	xRealIP := r.Header.Get("X-Real-IP")
	if xRealIP != "" {
		return xRealIP
	}
	
	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	
	return ip
}
