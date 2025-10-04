package ratelimiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/valdineireis/lab-rate-limiter/internal/storage"
)

func TestRateLimiter_CheckLimit(t *testing.T) {
	tests := []struct {
		name          string
		identifier    string
		limit         int
		window        time.Duration
		blockDuration time.Duration
		requests      int
		expectBlocked bool
	}{
		{
			name:          "Should allow requests within limit",
			identifier:    "test_ip_1",
			limit:         5,
			window:        time.Second,
			blockDuration: 5 * time.Second,
			requests:      3,
			expectBlocked: false,
		},
		{
			name:          "Should block requests exceeding limit",
			identifier:    "test_ip_2",
			limit:         3,
			window:        time.Second,
			blockDuration: 5 * time.Second,
			requests:      5,
			expectBlocked: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use memory storage for testing
			store := storage.NewMemoryStorage()
			defer store.Close()

			rateLimiter := NewRateLimiter(store)
			ctx := context.Background()

			var lastResult *LimitResult
			var err error

			// Make requests
			for i := 0; i < tt.requests; i++ {
				lastResult, err = rateLimiter.CheckLimit(ctx, tt.identifier, tt.limit, tt.window, tt.blockDuration)
				require.NoError(t, err)
			}

			if tt.expectBlocked {
				assert.False(t, lastResult.Allowed, "Expected request to be blocked")
				assert.Equal(t, 0, lastResult.Remaining, "Expected remaining to be 0")
			} else {
				assert.True(t, lastResult.Allowed, "Expected request to be allowed")
				assert.GreaterOrEqual(t, lastResult.Remaining, 0, "Expected remaining to be non-negative")
			}
		})
	}
}

func TestRateLimiter_BlockedIdentifier(t *testing.T) {
	store := storage.NewMemoryStorage()
	defer store.Close()

	rateLimiter := NewRateLimiter(store)
	ctx := context.Background()

	identifier := "blocked_test"
	limit := 2
	window := time.Second
	blockDuration := 100 * time.Millisecond

	// Exceed the limit to trigger blocking
	for i := 0; i < limit+2; i++ {
		rateLimiter.CheckLimit(ctx, identifier, limit, window, blockDuration)
	}

	// Should be blocked now
	result, err := rateLimiter.CheckLimit(ctx, identifier, limit, window, blockDuration)
	require.NoError(t, err)
	assert.False(t, result.Allowed, "Expected request to be blocked")

	// Wait for block to expire
	time.Sleep(150 * time.Millisecond)

	// Should be allowed again
	result, err = rateLimiter.CheckLimit(ctx, identifier, limit, window, blockDuration)
	require.NoError(t, err)
	assert.True(t, result.Allowed, "Expected request to be allowed after block expiry")
}

func TestRateLimiter_DifferentIdentifiers(t *testing.T) {
	store := storage.NewMemoryStorage()
	defer store.Close()

	rateLimiter := NewRateLimiter(store)
	ctx := context.Background()

	limit := 2
	window := time.Second
	blockDuration := 5 * time.Second

	// Exceed limit for first identifier
	for i := 0; i < limit+1; i++ {
		rateLimiter.CheckLimit(ctx, "ip:192.168.1.1", limit, window, blockDuration)
	}

	// First identifier should be blocked
	result1, err := rateLimiter.CheckLimit(ctx, "ip:192.168.1.1", limit, window, blockDuration)
	require.NoError(t, err)
	assert.False(t, result1.Allowed, "Expected first identifier to be blocked")

	// Second identifier should still be allowed
	result2, err := rateLimiter.CheckLimit(ctx, "ip:192.168.1.2", limit, window, blockDuration)
	require.NoError(t, err)
	assert.True(t, result2.Allowed, "Expected second identifier to be allowed")
}
