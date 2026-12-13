package infra

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestNewRedisCacheRejectsInvalidDatabase(t *testing.T) {
	if _, err := NewRedisCache(context.Background(), "localhost:6379", "", "-1"); err == nil {
		t.Fatal("expected invalid Redis database to return an error")
	}
}

func TestRedisCacheRoundTrip(t *testing.T) {
	addr := os.Getenv("REDIS_TEST_ADDR")
	if addr == "" {
		t.Skip("REDIS_TEST_ADDR is not set")
	}
	password := os.Getenv("REDIS_TEST_PASSWORD")
	db := os.Getenv("REDIS_TEST_DB")
	if db == "" {
		db = "0"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cache, err := NewRedisCache(ctx, addr, password, db)
	if err != nil {
		t.Fatal(err)
	}
	key := fmt.Sprintf("test:redis-cache:%d", time.Now().UnixNano())
	defer func() {
		_ = cache.Delete(ctx, key)
		_ = cache.Close()
	}()
	value := []byte(`{"ok":true}`)
	if err := cache.Set(ctx, key, value, time.Minute); err != nil {
		t.Fatal(err)
	}
	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, value) {
		t.Fatalf("cached value = %q, want %q", got, value)
	}
	if err := cache.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
}
