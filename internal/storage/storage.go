package storage

import (
	"context"
	"time"
)

// Storage defines the interface for rate limiter storage
type Storage interface {
	// Get returns the current count for the given key
	Get(ctx context.Context, key string) (int, error)
	
	// Increment increments the counter for the given key and returns the new value
	Increment(ctx context.Context, key string, expiration time.Duration) (int, error)
	
	// Set sets the value for the given key with expiration
	Set(ctx context.Context, key string, value int, expiration time.Duration) error
	
	// IsBlocked checks if a key is currently blocked
	IsBlocked(ctx context.Context, key string) (bool, error)
	
	// Block blocks a key for a specified duration
	Block(ctx context.Context, key string, duration time.Duration) error
	
	// Close closes the storage connection
	Close() error
}
