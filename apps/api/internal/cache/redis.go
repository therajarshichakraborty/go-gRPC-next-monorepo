/*
Package cache provides the Redis client and a small typed cache-aside helper.

Modules call Remember to read through the cache: hits are decoded from JSON, misses
run the loader and store its result with a TTL. Redis outages never break a request,
they only degrade it to a direct database read.
*/
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

func Connect(ctx context.Context, url string) (*redis.Client, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	client := redis.NewClient(options)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return client, nil
}

func New(client *redis.Client, ttl time.Duration) *Cache {
	return &Cache{client: client, ttl: ttl}
}

func Remember[T any](ctx context.Context, c *Cache, key string, load func(context.Context) (T, error)) (T, error) {
	var value T
	if c == nil {
		return load(ctx)
	}

	raw, err := c.client.Get(ctx, key).Bytes()
	if err == nil {
		if decodeErr := json.Unmarshal(raw, &value); decodeErr == nil {
			return value, nil
		}
	} else if !errors.Is(err, redis.Nil) {
		slog.WarnContext(ctx, "cache read failed", "key", key, "error", err)
	}

	value, err = load(ctx)
	if err != nil {
		return value, err
	}

	if encoded, encodeErr := json.Marshal(value); encodeErr == nil {
		if setErr := c.client.Set(ctx, key, encoded, c.ttl).Err(); setErr != nil {
			slog.WarnContext(ctx, "cache write failed", "key", key, "error", setErr)
		}
	}
	return value, nil
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}
