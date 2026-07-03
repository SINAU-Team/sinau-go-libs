package cache

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// Set key dengan TTL
func (c *Implement) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, value, ttl).Err()
}

// Get key
func (c *Implement) Get(ctx context.Context, key string) (string, error) {
	return c.rdb.Get(ctx, key).Result()
}

// Incr increments a key atomically
func (c *Implement) Incr(ctx context.Context, key string) (int64, error) {
	return c.rdb.Incr(ctx, key).Result()
}

// Expire sets TTL for a key
func (c *Implement) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return c.rdb.Expire(ctx, key, ttl).Err()
}

// IncrWithTTL increments and sets TTL if key is new
func (c *Implement) IncrWithTTL(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	n, err := c.rdb.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		_ = c.rdb.Expire(ctx, key, ttl).Err()
	}
	return n, nil
}

// Del deletes a key
func (c *Implement) Del(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

// SetJSON sets object as JSON
func (c *Implement) SetJSON(ctx context.Context, key string, data interface{}, ttl time.Duration) error {
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return c.Set(ctx, key, string(b), ttl)
}

// GetJSON gets key and unmarshal to struct
func (c *Implement) GetJSON(ctx context.Context, key string, out interface{}) error {
	val, err := c.Get(ctx, key)
	if err != nil {
		return err
	}
	if val == "" {
		return errors.New("no data found")
	}
	return json.Unmarshal([]byte(val), out)
}

// RemoveByKey removes a key
func (c *Implement) RemoveByKey(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}

// DeleteByPrefix deletes all keys with prefix
func (c *Implement) DeleteByPrefix(ctx context.Context, prefix string) error {
	var cursor uint64
	var err error
	var keys []string

	for {
		var scanned []string
		scanned, cursor, err = c.rdb.Scan(ctx, cursor, prefix+"*", 100).Result()
		if err != nil {
			return err
		}

		if len(scanned) > 0 {
			keys = append(keys, scanned...)
		}

		if cursor == 0 {
			break
		}
	}

	if len(keys) == 0 {
		return nil
	}

	return c.rdb.Del(ctx, keys...).Err()
}

func (c *Implement) TryLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return c.rdb.SetNX(ctx, key, "1", ttl).Result()
}

func (c *Implement) Unlock(ctx context.Context, key string) error {
	return c.rdb.Del(ctx, key).Err()
}
