package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"boilerplate-go-rest/facades"

	"github.com/redis/go-redis/v9"
)

// Cache provides a generic caching layer with Redis
type Cache struct {
	client *redis.Client
	prefix string
}

// New creates a new Cache instance
func New(prefix string) *Cache {
	return &Cache{
		client: facades.RedisClient,
		prefix: prefix,
	}
}

// Get retrieves a cached value and unmarshals it into dest
func (c *Cache) Get(ctx context.Context, key string, dest interface{}) error {
	if c.client == nil {
		return fmt.Errorf("redis client not available")
	}

	fullKey := c.buildKey(key)
	data, err := c.client.Get(ctx, fullKey).Bytes()
	if err != nil {
		if err == redis.Nil {
			return ErrCacheMiss
		}
		return fmt.Errorf("cache get failed: %w", err)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("cache unmarshal failed: %w", err)
	}

	return nil
}

// Set stores a value in cache with TTL
func (c *Cache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if c.client == nil {
		return nil // fail silently if Redis not available
	}

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache marshal failed: %w", err)
	}

	fullKey := c.buildKey(key)
	if err := c.client.Set(ctx, fullKey, data, ttl).Err(); err != nil {
		return fmt.Errorf("cache set failed: %w", err)
	}

	return nil
}

// Delete removes a key from cache
func (c *Cache) Delete(ctx context.Context, keys ...string) error {
	if c.client == nil {
		return nil
	}

	fullKeys := make([]string, len(keys))
	for i, k := range keys {
		fullKeys[i] = c.buildKey(k)
	}

	return c.client.Del(ctx, fullKeys...).Err()
}

// DeletePattern removes all keys matching a pattern
func (c *Cache) DeletePattern(ctx context.Context, pattern string) error {
	if c.client == nil {
		return nil
	}

	fullPattern := c.buildKey(pattern)
	iter := c.client.Scan(ctx, 0, fullPattern, 100).Iterator()

	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}

	if err := iter.Err(); err != nil {
		return fmt.Errorf("cache scan failed: %w", err)
	}

	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}

	return nil
}

// Exists checks if a key exists in cache
func (c *Cache) Exists(ctx context.Context, key string) bool {
	if c.client == nil {
		return false
	}

	fullKey := c.buildKey(key)
	result, err := c.client.Exists(ctx, fullKey).Result()
	if err != nil {
		return false
	}
	return result > 0
}

// GetOrSet implements cache-aside pattern:
// Returns cached value if exists, otherwise calls fn() and caches the result
func (c *Cache) GetOrSet(ctx context.Context, key string, dest interface{}, ttl time.Duration, fn func() (interface{}, error)) error {
	// Try cache first
	err := c.Get(ctx, key, dest)
	if err == nil {
		return nil // cache hit
	}

	if err != ErrCacheMiss {
		slog.Warn("Cache get error, falling through to source",
			slog.String("key", key),
			slog.String("error", err.Error()),
		)
	}

	// Cache miss - call the source function
	result, err := fn()
	if err != nil {
		return err
	}

	// Marshal result into dest
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return err
	}

	// Store in cache (async, don't block on cache write failure)
	go func() {
		if setErr := c.Set(context.Background(), key, result, ttl); setErr != nil {
			slog.Warn("Cache set failed",
				slog.String("key", key),
				slog.String("error", setErr.Error()),
			)
		}
	}()

	return nil
}

// TTL returns the remaining TTL for a key
func (c *Cache) TTL(ctx context.Context, key string) (time.Duration, error) {
	if c.client == nil {
		return 0, fmt.Errorf("redis client not available")
	}

	fullKey := c.buildKey(key)
	return c.client.TTL(ctx, fullKey).Result()
}

// Increment atomically increments a counter
func (c *Cache) Increment(ctx context.Context, key string) (int64, error) {
	if c.client == nil {
		return 0, fmt.Errorf("redis client not available")
	}
	return c.client.Incr(ctx, c.buildKey(key)).Result()
}

// IncrementWithExpiry increments and sets expiry if key is new
func (c *Cache) IncrementWithExpiry(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	if c.client == nil {
		return 0, fmt.Errorf("redis client not available")
	}

	fullKey := c.buildKey(key)
	pipe := c.client.Pipeline()
	incrCmd := pipe.Incr(ctx, fullKey)
	pipe.Expire(ctx, fullKey, ttl)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}
	return incrCmd.Val(), nil
}

func (c *Cache) buildKey(key string) string {
	if c.prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", c.prefix, key)
}

// ==============================
// Sentinel errors
// ==============================

// ErrCacheMiss indicates the key was not found in cache
var ErrCacheMiss = fmt.Errorf("cache: key not found")
