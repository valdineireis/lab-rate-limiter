package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/valdineireis/lab-rate-limiter/internal/config"
	"github.com/valdineireis/lab-rate-limiter/internal/ratelimiter"
	"github.com/valdineireis/lab-rate-limiter/internal/storage"
)

func TestRateLimitMiddleware_IPLimiting(t *testing.T) {
	// Setup
	store := storage.NewMemoryStorage()
	defer store.Close()

	rateLimiter := ratelimiter.NewRateLimiter(store)
	
	cfg := &config.RateLimitConfig{
		IPRateLimit:        2, // 2 requests per second
		IPBlockDuration:    5 * time.Second,
		TokenRateLimit:     10,
		TokenBlockDuration: 5 * time.Second,
	}

	middleware := NewRateLimitMiddleware(rateLimiter, cfg)

	handler := middleware.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))

	// Test requests within limit
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Request %d: expected status %d, got %d", i+1, http.StatusOK, rr.Code)
		}
	}

	// Test request exceeding limit
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTooManyRequests {
		t.Errorf("Expected status %d, got %d", http.StatusTooManyRequests, rr.Code)
	}

	expectedMessage := "you have reached the maximum number of requests or actions allowed within a certain time frame"
	if !strings.Contains(rr.Body.String(), expectedMessage) {
		t.Errorf("Expected error message not found in response: %s", rr.Body.String())
	}
}

func TestRateLimitMiddleware_TokenLimiting(t *testing.T) {
	// Setup
	store := storage.NewMemoryStorage()
	defer store.Close()

	rateLimiter := ratelimiter.NewRateLimiter(store)
	
	cfg := &config.RateLimitConfig{
		IPRateLimit:        1, // Lower IP limit
		IPBlockDuration:    5 * time.Second,
		TokenRateLimit:     5, // Higher token limit
		TokenBlockDuration: 5 * time.Second,
	}

	middleware := NewRateLimitMiddleware(rateLimiter, cfg)

	handler := middleware.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))

	// Test token-based requests (should have higher limit)
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		req.Header.Set("API_KEY", "test-token")
		
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Token request %d: expected status %d, got %d", i+1, http.StatusOK, rr.Code)
		}
	}

	// Test same IP without token (should be limited by IP limit)
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	// No API_KEY header
	
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("IP request: expected status %d, got %d", http.StatusOK, rr.Code)
	}

	// Second IP request should be blocked (limit is 1)
	req = httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusTooManyRequests {
		t.Errorf("Second IP request: expected status %d, got %d", http.StatusTooManyRequests, rr.Code)
	}
}

func TestRateLimitMiddleware_DifferentIPs(t *testing.T) {
	// Setup
	store := storage.NewMemoryStorage()
	defer store.Close()

	rateLimiter := ratelimiter.NewRateLimiter(store)
	
	cfg := &config.RateLimitConfig{
		IPRateLimit:        1,
		IPBlockDuration:    5 * time.Second,
		TokenRateLimit:     10,
		TokenBlockDuration: 5 * time.Second,
	}

	middleware := NewRateLimitMiddleware(rateLimiter, cfg)

	handler := middleware.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	}))

	// First IP - use up its limit
	req1 := httptest.NewRequest("GET", "/", nil)
	req1.RemoteAddr = "192.168.1.1:12345"
	
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)

	if rr1.Code != http.StatusOK {
		t.Errorf("First IP request: expected status %d, got %d", http.StatusOK, rr1.Code)
	}

	// Second request from first IP should be blocked
	rr1 = httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)

	if rr1.Code != http.StatusTooManyRequests {
		t.Errorf("Second request from first IP: expected status %d, got %d", http.StatusTooManyRequests, rr1.Code)
	}

	// Different IP should still be allowed
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.RemoteAddr = "192.168.1.2:12345"
	
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusOK {
		t.Errorf("Different IP request: expected status %d, got %d", http.StatusOK, rr2.Code)
	}
}
