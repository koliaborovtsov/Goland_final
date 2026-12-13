package infra

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct{ c *redis.Client }

func NewRedisCache(addr string) *RedisCache {
	return &RedisCache{c: redis.NewClient(&redis.Options{Addr: addr})}
}

func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	v, err := r.c.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	return v, err
}

func (r *RedisCache) Set(ctx context.Context, key string, val []byte, ttl time.Duration) error {
	return r.c.Set(ctx, key, val, ttl).Err()
}
