package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/valdineireis/lab-rate-limiter/internal/config"
	"github.com/valdineireis/lab-rate-limiter/internal/middleware"
	"github.com/valdineireis/lab-rate-limiter/internal/ratelimiter"
	"github.com/valdineireis/lab-rate-limiter/internal/storage"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize storage
	var store storage.Storage
	if cfg.Redis.Addr != "" {
		redisStorage, err := storage.NewRedisStorage(cfg.Redis.Addr, cfg.Redis.Password, cfg.Redis.DB)
		if err != nil {
			log.Printf("Failed to connect to Redis, falling back to memory storage: %v", err)
			store = storage.NewMemoryStorage()
		} else {
			store = redisStorage
			log.Println("Connected to Redis storage")
		}
	} else {
		store = storage.NewMemoryStorage()
		log.Println("Using in-memory storage")
	}

	defer store.Close()

	// Initialize rate limiter
	rateLimiter := ratelimiter.NewRateLimiter(store)

	// Initialize middleware
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(rateLimiter, &cfg.RateLimit)

	// Setup routes
	mux := http.NewServeMux()
	
	// Test endpoint
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Request successful", "timestamp": "` + 
			fmt.Sprintf("%d", time.Now().Unix()) + `"}`))
	})

	// Health check endpoint (without rate limiting)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "healthy"}`))
	})

	// Apply rate limiting middleware to main routes
	var handler http.Handler = mux
	handler = rateLimitMiddleware.Handler(handler)

	// Start server
	addr := ":" + cfg.Server.Port
	log.Printf("Server starting on port %s", cfg.Server.Port)
	log.Printf("Rate limits - IP: %d req/s, Token: %d req/s", 
		cfg.RateLimit.IPRateLimit, cfg.RateLimit.TokenRateLimit)
	
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
