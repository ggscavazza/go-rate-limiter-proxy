package limiter

import (
	"testing"
	"time"
)

func TestTokenBucketEnforcesBurstAndRefills(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	tb := NewTokenBucket(1, 2)
	tb.nowFn = func() time.Time { return now }

	if d := tb.Allow("client-a"); !d.Allowed || d.Remaining != 1 {
		t.Fatalf("expected allowed with 1 remaining, got %+v", d)
	}
	if d := tb.Allow("client-a"); !d.Allowed || d.Remaining != 0 {
		t.Fatalf("expected allowed with 0 remaining, got %+v", d)
	}
	if d := tb.Allow("client-a"); d.Allowed {
		t.Fatalf("expected rate-limited decision, got %+v", d)
	}
	if d := tb.Allow("client-b"); !d.Allowed {
		t.Fatalf("expected independent bucket for client-b")
	}

	now = now.Add(2 * time.Second)
	if d := tb.Allow("client-a"); !d.Allowed {
		t.Fatalf("expected client-a allowed after refill, got %+v", d)
	}
}

func BenchmarkTokenBucketAllow(b *testing.B) {
	tb := NewTokenBucket(1_000_000, 1_000_000)
	for i := 0; i < b.N; i++ {
		tb.Allow("bench-client")
	}
}
