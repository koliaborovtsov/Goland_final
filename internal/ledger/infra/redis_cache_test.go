package infra

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"finapp/internal/ledger/app"
	"finapp/internal/ledger/domain"
)

type integrationTxRepo struct{}

func (*integrationTxRepo) InsertWithBudget(context.Context, domain.Transaction, *domain.Budget) (domain.Transaction, error) {
	return domain.Transaction{}, nil
}
func (*integrationTxRepo) ListByPeriod(context.Context, string, time.Time, time.Time) ([]domain.Transaction, error) {
	return nil, nil
}
func (*integrationTxRepo) SumByCategoryRange(context.Context, string, time.Time, time.Time) (map[string]float64, error) {
	return map[string]float64{"food": 125}, nil
}
func (*integrationTxRepo) CacheVersion(context.Context, string) (int64, error) {
	return 1, nil
}

type integrationBudgetRepo struct{}

func (*integrationBudgetRepo) Upsert(_ context.Context, b domain.Budget) (domain.Budget, error) {
	return b, nil
}
func (*integrationBudgetRepo) ListByUser(context.Context, string) ([]domain.Budget, error) {
	return []domain.Budget{{UserID: "user-1", Category: "food", Limit: 500, Period: "2026-12"}}, nil
}
func (*integrationBudgetRepo) FindByCategoryPeriod(context.Context, string, string, string) (*domain.Budget, error) {
	return nil, nil
}
func (*integrationBudgetRepo) SumLimitsInRange(context.Context, string, string, string) (map[string]float64, error) {
	return map[string]float64{"food": 500}, nil
}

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

func TestRedisCacheWithTestcontainers(t *testing.T) {
	testcontainers.SkipIfProviderIsNotHealthy(t)

	ctx := context.Background()
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "redis:7-alpine",
			ExposedPorts: []string{"6379/tcp"},
			WaitingFor:   wait.ForLog("Ready to accept connections").WithStartupTimeout(30 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	port, err := container.MappedPort(ctx, "6379/tcp")
	if err != nil {
		t.Fatal(err)
	}
	cache, err := NewRedisCache(ctx, host+":"+port.Port(), "", "0")
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	t.Run("hit miss ttl and user isolation", func(t *testing.T) {
		key1 := "test:user:user-1"
		key2 := "test:user:user-2"
		if got, err := cache.Get(ctx, key1); err != nil || got != nil {
			t.Fatalf("first Get = %q, %v; want miss", got, err)
		}
		if err := cache.Set(ctx, key1, []byte("one"), 100*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		if err := cache.Set(ctx, key2, []byte("two"), time.Second); err != nil {
			t.Fatal(err)
		}
		got, err := cache.Get(ctx, key1)
		if err != nil || !bytes.Equal(got, []byte("one")) {
			t.Fatalf("Get user-1 = %q, %v", got, err)
		}
		got, err = cache.Get(ctx, key2)
		if err != nil || !bytes.Equal(got, []byte("two")) {
			t.Fatalf("Get user-2 = %q, %v", got, err)
		}
		time.Sleep(150 * time.Millisecond)
		if got, err := cache.Get(ctx, key1); err != nil || got != nil {
			t.Fatalf("expired Get = %q, %v; want miss", got, err)
		}
		stats := cache.Stats()
		if stats.ReadHits == 0 || stats.ReadMisses == 0 {
			t.Fatalf("cache metrics = %+v", stats)
		}
	})

	t.Run("redis unavailable", func(t *testing.T) {
		down, err := NewRedisCache(ctx, "127.0.0.1:1", "", "0")
		if err != nil {
			t.Fatal(err)
		}
		defer down.Close()
		if _, err := down.Get(ctx, "key"); err == nil {
			t.Fatal("Get unexpectedly succeeded while Redis was unavailable")
		}
		if down.Stats().ReadErrors == 0 {
			t.Fatal("read error was not recorded")
		}

		txRepo := &integrationTxRepo{}
		budgetRepo := &integrationBudgetRepo{}
		report := app.NewReportService(txRepo, budgetRepo, down, time.Minute)
		gotReport, err := report.Summary(ctx, "user-1", "2026-12-01", "2026-12-31")
		if err != nil {
			t.Fatalf("report failed while Redis was unavailable: %v", err)
		}
		if gotReport.Total != 125 {
			t.Fatalf("report fallback total = %v, want 125", gotReport.Total)
		}

		budgets := app.NewBudgetService(budgetRepo, down)
		gotBudgets, err := budgets.List(ctx, "user-1")
		if err != nil {
			t.Fatalf("budget list failed while Redis was unavailable: %v", err)
		}
		if len(gotBudgets) != 1 {
			t.Fatalf("budget fallback returned %d entries", len(gotBudgets))
		}
		if _, err := budgets.Upsert(ctx, domain.Budget{
			UserID: "user-1", Category: "rent", Limit: 300, Period: "2026-12",
		}); err != nil {
			t.Fatalf("budget upsert failed while Redis was unavailable: %v", err)
		}
	})

	t.Run("redis paused", func(t *testing.T) {
		if _, err := cache.c.Do(ctx, "CLIENT", "PAUSE", "1200", "ALL").Result(); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		_, err := cache.Get(ctx, "paused-key")
		if err == nil {
			t.Fatal("Get unexpectedly succeeded while Redis was paused")
		}
		if time.Since(start) > time.Second {
			t.Fatalf("paused Redis Get took too long: %s", time.Since(start))
		}

		txRepo := &integrationTxRepo{}
		budgetRepo := &integrationBudgetRepo{}
		report := app.NewReportService(txRepo, budgetRepo, cache, time.Minute)
		gotReport, err := report.Summary(ctx, "user-1", "2026-12-01", "2026-12-31")
		if err != nil {
			t.Fatalf("report failed while Redis was paused: %v", err)
		}
		if gotReport.Total != 125 {
			t.Fatalf("paused Redis report total = %v, want 125", gotReport.Total)
		}

		budgets := app.NewBudgetService(budgetRepo, cache)
		gotBudgets, err := budgets.List(ctx, "user-1")
		if err != nil {
			t.Fatalf("budget list failed while Redis was paused: %v", err)
		}
		if len(gotBudgets) != 1 {
			t.Fatalf("paused Redis budget fallback returned %d entries", len(gotBudgets))
		}
		if _, err := budgets.Upsert(ctx, domain.Budget{
			UserID: "user-1", Category: "rent", Limit: 300, Period: "2026-12",
		}); err != nil {
			t.Fatalf("budget upsert failed while Redis was paused: %v", err)
		}
	})
}
