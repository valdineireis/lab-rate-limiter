package ratelimiter

import (
	"context"
	"fmt"
	"time"

	"github.com/valdineireis/lab-rate-limiter/internal/storage"
)

// RateLimiter manages rate limiting logic
type RateLimiter struct {
	storage storage.Storage
}

// NewRateLimiter creates a new RateLimiter instance
func NewRateLimiter(storage storage.Storage) *RateLimiter {
	return &RateLimiter{
		storage: storage,
	}
}

// CheckLimit checks if the request should be allowed based on IP or token
func (rl *RateLimiter) CheckLimit(ctx context.Context, identifier string, limit int, window time.Duration, blockDuration time.Duration) (*LimitResult, error) {
	// First check if the identifier is blocked
	blocked, err := rl.storage.IsBlocked(ctx, identifier)
	if err != nil {
		return nil, fmt.Errorf("failed to check if blocked: %w", err)
	}

	if blocked {
		return &LimitResult{
			Allowed:   false,
			Remaining: 0,
		}, nil
	}

	// Increment counter and get current count
	current, err := rl.storage.Increment(ctx, identifier, window)
	if err != nil {
		return nil, fmt.Errorf("failed to increment counter: %w", err)
	}

	if current > limit {
		// Block the identifier and reset counter
		if err := rl.storage.Block(ctx, identifier, blockDuration); err != nil {
			return nil, fmt.Errorf("failed to block identifier: %w", err)
		}
		
		// Reset the counter when blocking
		if err := rl.storage.Set(ctx, identifier, 0, window); err != nil {
			return nil, fmt.Errorf("failed to reset counter: %w", err)
		}

		return &LimitResult{
			Allowed:   false,
			Remaining: 0,
		}, nil
	}

	remaining := limit - current
	if remaining < 0 {
		remaining = 0
	}

	return &LimitResult{
		Allowed:   true,
		Remaining: remaining,
	}, nil
}

// LimitResult represents the result of a rate limit check
type LimitResult struct {
	Allowed   bool
	Remaining int
}
