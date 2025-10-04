package storage

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
)

// RedisStorage implements Storage interface using Redis
type RedisStorage struct {
	client *redis.Client
}

// NewRedisStorage creates a new Redis storage instance
func NewRedisStorage(addr, password string, db int) (*RedisStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisStorage{client: client}, nil
}

// Get returns the current count for the given key
func (r *RedisStorage) Get(ctx context.Context, key string) (int, error) {
	val, err := r.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}

	count, err := strconv.Atoi(val)
	if err != nil {
		return 0, err
	}

	return count, nil
}

// Increment increments the counter for the given key and returns the new value
func (r *RedisStorage) Increment(ctx context.Context, key string, expiration time.Duration) (int, error) {
	pipe := r.client.TxPipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, expiration)
	
	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return int(incr.Val()), nil
}

// Set sets the value for the given key with expiration
func (r *RedisStorage) Set(ctx context.Context, key string, value int, expiration time.Duration) error {
	return r.client.Set(ctx, key, value, expiration).Err()
}

// IsBlocked checks if a key is currently blocked
func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	blockedKey := "blocked:" + key
	exists, err := r.client.Exists(ctx, blockedKey).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// Block blocks a key for a specified duration
func (r *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	blockedKey := "blocked:" + key
	return r.client.Set(ctx, blockedKey, "1", duration).Err()
}

// Close closes the Redis connection
func (r *RedisStorage) Close() error {
	return r.client.Close()
}
