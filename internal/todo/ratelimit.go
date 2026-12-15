package todo

import (
	"sync"
	"time"
)

// userRateLimiter is a token bucket per user identifier.
type userRateLimiter struct {
	mu      sync.Mutex
	qps     float64
	burst   float64
	buckets map[string]*tokenBucket
}

type tokenBucket struct {
	tokens float64
	last   time.Time
}

func newUserRateLimiter(qps, burst float64) *userRateLimiter {
	return &userRateLimiter{qps: qps, burst: burst, buckets: make(map[string]*tokenBucket)}
}

func (l *userRateLimiter) allow(userID string) bool {
	if l == nil || l.qps <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	bucket, ok := l.buckets[userID]
	if !ok {
		bucket = &tokenBucket{tokens: l.burst, last: now}
		l.buckets[userID] = bucket
	}
	elapsed := now.Sub(bucket.last).Seconds()
	if elapsed > 0 {
		bucket.tokens += elapsed * l.qps
		if bucket.tokens > l.burst {
			bucket.tokens = l.burst
		}
		bucket.last = now
	}
	if bucket.tokens < 1 {
		return false
	}
	bucket.tokens--
	return true
}
