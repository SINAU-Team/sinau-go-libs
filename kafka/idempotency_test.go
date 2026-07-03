package kafka

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func setupTestRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return mr, client
}

func TestRedisIdempotencyChecker_NotProcessed(t *testing.T) {
	mr, rdb := setupTestRedis(t)
	defer mr.Close()

	checker := NewRedisIdempotencyChecker(rdb)
	ctx := context.Background()

	processed, err := checker.IsProcessed(ctx, "event-abc-123")
	if err != nil {
		t.Fatalf("IsProcessed returned unexpected error: %v", err)
	}
	if processed {
		t.Error("expected event to NOT be processed yet, but IsProcessed returned true")
	}
}

func TestRedisIdempotencyChecker_MarkAndCheck(t *testing.T) {
	mr, rdb := setupTestRedis(t)
	defer mr.Close()

	checker := NewRedisIdempotencyChecker(rdb)
	ctx := context.Background()

	eventID := "event-xyz-999"

	// Mark as processed
	if err := checker.MarkProcessed(ctx, eventID, 5*time.Minute); err != nil {
		t.Fatalf("MarkProcessed returned unexpected error: %v", err)
	}

	// Should now report processed
	processed, err := checker.IsProcessed(ctx, eventID)
	if err != nil {
		t.Fatalf("IsProcessed returned unexpected error after mark: %v", err)
	}
	if !processed {
		t.Error("expected event to be processed after MarkProcessed, but IsProcessed returned false")
	}
}

func TestRedisIdempotencyChecker_TTLExpiry(t *testing.T) {
	mr, rdb := setupTestRedis(t)
	defer mr.Close()

	checker := NewRedisIdempotencyChecker(rdb)
	ctx := context.Background()

	eventID := "event-ttl-test"

	// Mark with very short TTL
	if err := checker.MarkProcessed(ctx, eventID, 1*time.Second); err != nil {
		t.Fatalf("MarkProcessed failed: %v", err)
	}

	// Fast-forward time in miniredis
	mr.FastForward(2 * time.Second)

	// Should no longer be processed (expired)
	processed, err := checker.IsProcessed(ctx, eventID)
	if err != nil {
		t.Fatalf("IsProcessed after TTL expiry: %v", err)
	}
	if processed {
		t.Error("expected event to be expired, but IsProcessed still returned true")
	}
}

func TestRedisIdempotencyChecker_DifferentEventsIndependent(t *testing.T) {
	mr, rdb := setupTestRedis(t)
	defer mr.Close()

	checker := NewRedisIdempotencyChecker(rdb)
	ctx := context.Background()

	_ = checker.MarkProcessed(ctx, "event-A", 5*time.Minute)

	processedA, _ := checker.IsProcessed(ctx, "event-A")
	processedB, _ := checker.IsProcessed(ctx, "event-B")

	if !processedA {
		t.Error("event-A should be processed")
	}
	if processedB {
		t.Error("event-B should NOT be processed (different event)")
	}
}
