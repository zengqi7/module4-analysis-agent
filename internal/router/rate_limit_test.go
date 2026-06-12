package router

import (
	"testing"
	"time"
)

func TestPruneRateLimitEntriesRemovesExpiredKeys(t *testing.T) {
	rateLimitMu.Lock()
	rateLimitDB = map[string]*windowCounter{
		"expired": {windowStart: time.Now().Add(-3 * time.Minute), count: 1},
		"active":  {windowStart: time.Now().Add(-30 * time.Second), count: 1},
	}
	lastPruneAt = time.Time{}
	rateLimitMu.Unlock()

	rateLimitMu.Lock()
	pruneRateLimitEntries(time.Now())
	_, expiredExists := rateLimitDB["expired"]
	_, activeExists := rateLimitDB["active"]
	rateLimitMu.Unlock()

	if expiredExists {
		t.Fatalf("expected expired rate limit entry to be pruned")
	}
	if !activeExists {
		t.Fatalf("expected active rate limit entry to remain")
	}
}
