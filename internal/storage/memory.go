package storage

import (
	"context"
	"sync"
	"time"
)

// MemoryStorage implements Storage interface using in-memory storage (for testing)
type MemoryStorage struct {
	mu       sync.RWMutex
	counters map[string]memoryEntry
	blocked  map[string]time.Time
}

type memoryEntry struct {
	value     int
	expiresAt time.Time
}

// NewMemoryStorage creates a new in-memory storage instance
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counters: make(map[string]memoryEntry),
		blocked:  make(map[string]time.Time),
	}
}

// Get returns the current count for the given key
func (m *MemoryStorage) Get(ctx context.Context, key string) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	entry, exists := m.counters[key]
	if !exists || time.Now().After(entry.expiresAt) {
		return 0, nil
	}

	return entry.value, nil
}

// Increment increments the counter for the given key and returns the new value
func (m *MemoryStorage) Increment(ctx context.Context, key string, expiration time.Duration) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	expiresAt := now.Add(expiration)

	entry, exists := m.counters[key]
	if !exists || now.After(entry.expiresAt) {
		entry = memoryEntry{value: 0, expiresAt: expiresAt}
	}

	entry.value++
	entry.expiresAt = expiresAt
	m.counters[key] = entry

	return entry.value, nil
}

// Set sets the value for the given key with expiration
func (m *MemoryStorage) Set(ctx context.Context, key string, value int, expiration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.counters[key] = memoryEntry{
		value:     value,
		expiresAt: time.Now().Add(expiration),
	}

	return nil
}

// IsBlocked checks if a key is currently blocked
func (m *MemoryStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	blockedUntil, exists := m.blocked[key]
	if !exists {
		return false, nil
	}

	if time.Now().After(blockedUntil) {
		// Clean up expired blocks
		delete(m.blocked, key)
		return false, nil
	}

	return true, nil
}

// Block blocks a key for a specified duration
func (m *MemoryStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.blocked[key] = time.Now().Add(duration)
	return nil
}

// Close closes the storage connection (no-op for memory storage)
func (m *MemoryStorage) Close() error {
	return nil
}
