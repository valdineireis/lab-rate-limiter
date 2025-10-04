package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"
	"time"
)

const (
	baseURL = "http://localhost:8080"
	testToken = "test-token-123"
)

func TestRateLimiter_Integration(t *testing.T) {
	t.Skip("Integration test - requires server to be running")
	
	// Test IP-based rate limiting
	t.Run("IP Rate Limiting", func(t *testing.T) {
		testIPRateLimiting(t)
	})
	
	// Test token-based rate limiting
	t.Run("Token Rate Limiting", func(t *testing.T) {
		testTokenRateLimiting(t)
	})
	
	// Test concurrent requests
	t.Run("Concurrent Requests", func(t *testing.T) {
		testConcurrentRequests(t)
	})
}

func testIPRateLimiting(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}
	
	// Make requests without token (IP-based limiting)
	successCount := 0
	blockedCount := 0
	
	for i := 0; i < 15; i++ {
		resp, err := client.Get(baseURL)
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		
		if resp.StatusCode == http.StatusOK {
			successCount++
		} else if resp.StatusCode == http.StatusTooManyRequests {
			blockedCount++
			
			// Verify error message
			body, _ := io.ReadAll(resp.Body)
			var errorResp map[string]string
			json.Unmarshal(body, &errorResp)
			
			expectedMsg := "you have reached the maximum number of requests or actions allowed within a certain time frame"
			if errorResp["error"] != expectedMsg {
				t.Errorf("Expected error message '%s', got '%s'", expectedMsg, errorResp["error"])
			}
		}
		
		resp.Body.Close()
		time.Sleep(100 * time.Millisecond) // Small delay between requests
	}
	
	fmt.Printf("IP Rate Limiting - Success: %d, Blocked: %d\n", successCount, blockedCount)
	
	if blockedCount == 0 {
		t.Error("Expected some requests to be blocked due to IP rate limiting")
	}
}

func testTokenRateLimiting(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}
	
	// Make requests with token (token-based limiting)
	successCount := 0
	blockedCount := 0
	
	for i := 0; i < 150; i++ {
		req, _ := http.NewRequest("GET", baseURL, nil)
		req.Header.Set("API_KEY", testToken)
		
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("Request failed: %v", err)
		}
		
		if resp.StatusCode == http.StatusOK {
			successCount++
		} else if resp.StatusCode == http.StatusTooManyRequests {
			blockedCount++
		}
		
		resp.Body.Close()
		time.Sleep(10 * time.Millisecond) // Small delay between requests
	}
	
	fmt.Printf("Token Rate Limiting - Success: %d, Blocked: %d\n", successCount, blockedCount)
	
	if blockedCount == 0 {
		t.Error("Expected some requests to be blocked due to token rate limiting")
	}
	
	// Token should allow more requests than IP-based limiting
	if successCount < 50 {
		t.Error("Token-based limiting should allow more requests than IP-based limiting")
	}
}

func testConcurrentRequests(t *testing.T) {
	client := &http.Client{Timeout: 5 * time.Second}
	
	var wg sync.WaitGroup
	var mu sync.Mutex
	successCount := 0
	blockedCount := 0
	
	// Launch 20 concurrent goroutines making requests
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			
			for j := 0; j < 5; j++ {
				resp, err := client.Get(baseURL)
				if err != nil {
					continue
				}
				
				mu.Lock()
				if resp.StatusCode == http.StatusOK {
					successCount++
				} else if resp.StatusCode == http.StatusTooManyRequests {
					blockedCount++
				}
				mu.Unlock()
				
				resp.Body.Close()
				time.Sleep(50 * time.Millisecond)
			}
		}(i)
	}
	
	wg.Wait()
	
	fmt.Printf("Concurrent Requests - Success: %d, Blocked: %d\n", successCount, blockedCount)
	
	if successCount+blockedCount != 100 {
		t.Errorf("Expected 100 total requests, got %d", successCount+blockedCount)
	}
}

// Benchmark test for rate limiter performance
func BenchmarkRateLimiter(b *testing.B) {
	b.Skip("Benchmark test - requires server to be running")
	
	client := &http.Client{Timeout: 1 * time.Second}
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			resp, err := client.Get(baseURL)
			if err != nil {
				b.Errorf("Request failed: %v", err)
				continue
			}
			resp.Body.Close()
		}
	})
}
