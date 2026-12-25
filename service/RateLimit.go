package service

import (
	"sync"
	"time"
)

// RateLimiter implements a simple per-key sliding-window rate limiter.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
	limit   int
	window  time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		buckets: make(map[string][]time.Time),
		limit:   limit,
		window:  window,
	}
	go rl.cleanupLoop()
	return rl
}

func (rl *RateLimiter) Allow(key string) bool {
	if key == "" {
		key = "unknown"
	}
	now := time.Now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	times := rl.buckets[key]
	valid := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	if len(valid) >= rl.limit {
		rl.buckets[key] = valid
		return false
	}
	rl.buckets[key] = append(valid, now)
	return true
}

func (rl *RateLimiter) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().Add(-rl.window)
		rl.mu.Lock()
		for k, times := range rl.buckets {
			valid := times[:0]
			for _, t := range times {
				if t.After(cutoff) {
					valid = append(valid, t)
				}
			}
			if len(valid) == 0 {
				delete(rl.buckets, k)
			} else {
				rl.buckets[k] = valid
			}
		}
		rl.mu.Unlock()
	}
}

var (
	CreateSpaceLimiter = NewRateLimiter(10, time.Minute)
	JoinSpaceLimiter   = NewRateLimiter(25, time.Minute)
	ChatLimiter        = NewRateLimiter(30, time.Minute)
	EmojiLimiter       = NewRateLimiter(60, time.Minute)
	UploadLimiter      = NewRateLimiter(15, time.Minute)
)
