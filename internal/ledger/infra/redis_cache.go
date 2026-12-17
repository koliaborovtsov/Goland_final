package infra

import (
	"context"
	"fmt"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheMetricsSnapshot struct {
	ReadHits              uint64
	ReadMisses            uint64
	ReadErrors            uint64
	WriteErrors           uint64
	InvalidationErrors    uint64
	WriteSuccesses        uint64
	InvalidationSuccesses uint64
}

type RedisCache struct {
	c       *redis.Client
	metrics redisCacheMetrics
	timeout time.Duration
}

type redisCacheMetrics struct {
	readHits              atomic.Uint64
	readMisses            atomic.Uint64
	readErrors            atomic.Uint64
	writeErrors           atomic.Uint64
	invalidationErrors    atomic.Uint64
	writeSuccesses        atomic.Uint64
	invalidationSuccesses atomic.Uint64
}

func NewRedisCache(ctx context.Context, addr, password, dbValue string) (*RedisCache, error) {
	db, err := strconv.Atoi(dbValue)
	if err != nil || db < 0 {
		return nil, fmt.Errorf("REDIS_DB must be a non-negative integer")
	}
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  200 * time.Millisecond,
		ReadTimeout:  500 * time.Millisecond,
		WriteTimeout: 500 * time.Millisecond,
		PoolTimeout:  500 * time.Millisecond,
		MaxRetries:   0,
	})
	return &RedisCache{c: client, timeout: 500 * time.Millisecond}, nil
}

func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	v, err := r.c.Get(ctx, key).Bytes()
	if err == redis.Nil {
		r.metrics.readMisses.Add(1)
		return nil, nil
	}
	if err != nil {
		r.metrics.readErrors.Add(1)
		return nil, err
	}
	r.metrics.readHits.Add(1)
	return v, err
}

func (r *RedisCache) Set(ctx context.Context, key string, val []byte, ttl time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	err := r.c.Set(ctx, key, val, ttl).Err()
	if err != nil {
		r.metrics.writeErrors.Add(1)
		return err
	}
	r.metrics.writeSuccesses.Add(1)
	return nil
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	err := r.c.Del(ctx, key).Err()
	if err != nil {
		r.metrics.invalidationErrors.Add(1)
		return err
	}
	r.metrics.invalidationSuccesses.Add(1)
	return nil
}

func (r *RedisCache) Close() error {
	return r.c.Close()
}

func (r *RedisCache) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	return r.c.Ping(ctx).Err()
}

func (r *RedisCache) Stats() CacheMetricsSnapshot {
	return CacheMetricsSnapshot{
		ReadHits:              r.metrics.readHits.Load(),
		ReadMisses:            r.metrics.readMisses.Load(),
		ReadErrors:            r.metrics.readErrors.Load(),
		WriteErrors:           r.metrics.writeErrors.Load(),
		InvalidationErrors:    r.metrics.invalidationErrors.Load(),
		WriteSuccesses:        r.metrics.writeSuccesses.Load(),
		InvalidationSuccesses: r.metrics.invalidationSuccesses.Load(),
	}
}
