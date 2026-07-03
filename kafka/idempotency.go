package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// IdempotencyChecker mengecek apakah sebuah event dengan eventID tertentu sudah pernah diproses.
type IdempotencyChecker interface {
	IsProcessed(ctx context.Context, eventID string) (bool, error)
	MarkProcessed(ctx context.Context, eventID string, ttl time.Duration) error
}

// RedisIdempotencyChecker mengimplementasikan IdempotencyChecker menggunakan Redis.
type RedisIdempotencyChecker struct {
	client redis.Cmdable
}

// NewRedisIdempotencyChecker membuat instance baru RedisIdempotencyChecker.
func NewRedisIdempotencyChecker(client redis.Cmdable) *RedisIdempotencyChecker {
	return &RedisIdempotencyChecker{
		client: client,
	}
}

// IsProcessed mengembalikan true jika event sudah ada di Redis.
func (r *RedisIdempotencyChecker) IsProcessed(ctx context.Context, eventID string) (bool, error) {
	key := fmt.Sprintf("processed_event:%s", eventID)
	exists, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// MarkProcessed menyimpan status event di Redis dengan TTL tertentu.
func (r *RedisIdempotencyChecker) MarkProcessed(ctx context.Context, eventID string, ttl time.Duration) error {
	key := fmt.Sprintf("processed_event:%s", eventID)
	return r.client.Set(ctx, key, "1", ttl).Err()
}
