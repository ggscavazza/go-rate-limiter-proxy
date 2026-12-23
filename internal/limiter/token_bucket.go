package limiter

import (
	"math"
	"sync"
	"time"
)

// Decision holds the outcome of checking a rate-limit quota.
type Decision struct {
	Allowed   bool
	Limit     int
	Remaining int
	ResetIn   time.Duration
}

type bucket struct {
	tokens     float64
	lastRefill time.Time
}

// TokenBucket is a thread-safe per-key Token Bucket rate limiter.
type TokenBucket struct {
	mu         sync.Mutex
	capacity   float64
	refillRate float64 // tokens per second
	buckets    map[string]*bucket
	nowFn      func() time.Time
}

// NewTokenBucket creates a limiter allowing `burst` tokens with `ratePerSec` refill.
func NewTokenBucket(ratePerSec float64, burst int) *TokenBucket {
	return &TokenBucket{
		capacity:   float64(burst),
		refillRate: ratePerSec,
		buckets:    make(map[string]*bucket),
		nowFn:      time.Now,
	}
}

// Allow checks and consumes 1 token for the given client key.
func (tb *TokenBucket) Allow(key string) Decision {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := tb.nowFn()
	b, ok := tb.buckets[key]
	if !ok {
		b = &bucket{tokens: tb.capacity, lastRefill: now}
		tb.buckets[key] = b
	}

	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed > 0 {
		b.tokens = math.Min(tb.capacity, b.tokens+elapsed*tb.refillRate)
		b.lastRefill = now
	}

	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return Decision{
			Allowed:   true,
			Limit:     int(tb.capacity),
			Remaining: int(math.Floor(b.tokens)),
			ResetIn:   time.Duration(((tb.capacity - b.tokens) / tb.refillRate) * float64(time.Second)),
		}
	}

	waitSecs := (1.0 - b.tokens) / tb.refillRate
	return Decision{
		Allowed:   false,
		Limit:     int(tb.capacity),
		Remaining: 0,
		ResetIn:   time.Duration(waitSecs * float64(time.Second)),
	}
}
