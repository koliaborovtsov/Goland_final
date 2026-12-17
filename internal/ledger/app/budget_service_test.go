package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"finapp/internal/ledger/domain"
)

type budgetRepoStub struct {
	budgets  map[string][]domain.Budget
	listCall int
}

func (r *budgetRepoStub) Upsert(_ context.Context, b domain.Budget) (domain.Budget, error) {
	r.budgets[b.UserID] = []domain.Budget{b}
	return b, nil
}

func (r *budgetRepoStub) ListByUser(_ context.Context, userID string) ([]domain.Budget, error) {
	r.listCall++
	return r.budgets[userID], nil
}

func (r *budgetRepoStub) FindByCategoryPeriod(context.Context, string, string, string) (*domain.Budget, error) {
	return nil, nil
}

func (r *budgetRepoStub) SumLimitsInRange(context.Context, string, string, string) (map[string]float64, error) {
	return nil, nil
}

type cacheStub struct {
	values    map[string][]byte
	ttls      map[string]time.Duration
	deleteErr error
	getErr    error
	setErr    error
}

func newCacheStub() *cacheStub {
	return &cacheStub{
		values: make(map[string][]byte),
		ttls:   make(map[string]time.Duration),
	}
}

func (c *cacheStub) Get(_ context.Context, key string) ([]byte, error) {
	if c.getErr != nil {
		return nil, c.getErr
	}
	return c.values[key], nil
}

func (c *cacheStub) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	if c.setErr != nil {
		return c.setErr
	}
	c.values[key] = append([]byte(nil), value...)
	c.ttls[key] = ttl
	return nil
}

func (c *cacheStub) Delete(_ context.Context, key string) error {
	if c.deleteErr != nil {
		return c.deleteErr
	}
	delete(c.values, key)
	return nil
}

func TestBudgetServiceListCachesPerUser(t *testing.T) {
	ctx := context.Background()
	repo := &budgetRepoStub{budgets: map[string][]domain.Budget{
		"user-1": {{UserID: "user-1", Category: "food", Limit: 100, Period: "2026-12"}},
		"user-2": {{UserID: "user-2", Category: "rent", Limit: 500, Period: "2026-12"}},
	}}
	cache := newCacheStub()
	service := NewBudgetService(repo, cache)

	first, err := service.List(ctx, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.List(ctx, "user-1")
	if err != nil {
		t.Fatal(err)
	}
	otherUser, err := service.List(ctx, "user-2")
	if err != nil {
		t.Fatal(err)
	}

	if repo.listCall != 2 {
		t.Fatalf("repository calls = %d, want 2 (one miss per user)", repo.listCall)
	}
	if len(first) != 1 || len(second) != 1 || second[0].Category != "food" {
		t.Fatalf("unexpected cached budget list: first=%+v second=%+v", first, second)
	}
	if len(otherUser) != 1 || otherUser[0].Category != "rent" {
		t.Fatalf("cache leaked another user's budgets: %+v", otherUser)
	}
	if got := cache.ttls[budgetListCacheKey("user-1")]; got != 20*time.Second {
		t.Fatalf("budget cache TTL = %s, want 20s", got)
	}
}

func TestBudgetServiceUpsertInvalidatesList(t *testing.T) {
	ctx := context.Background()
	repo := &budgetRepoStub{budgets: map[string][]domain.Budget{
		"user-1": {{UserID: "user-1", Category: "food", Limit: 100, Period: "2026-12"}},
	}}
	cache := newCacheStub()
	service := NewBudgetService(repo, cache)
	key := budgetListCacheKey("user-1")
	cached, _ := json.Marshal(repo.budgets["user-1"])
	cache.values[key] = cached

	_, err := service.Upsert(ctx, domain.Budget{
		UserID: "user-1", Category: "food", Limit: 200, Period: "2026-12",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := cache.values[key]; ok {
		t.Fatal("budget list cache was not invalidated")
	}
}

func TestBudgetServiceWorksWhenCacheUnavailable(t *testing.T) {
	repo := &budgetRepoStub{budgets: map[string][]domain.Budget{
		"user-1": {{UserID: "user-1", Category: "food", Limit: 100, Period: "2026-12"}},
	}}
	cache := newCacheStub()
	cache.getErr = context.DeadlineExceeded
	cache.setErr = context.DeadlineExceeded
	cache.deleteErr = context.DeadlineExceeded
	service := NewBudgetService(repo, cache)

	got, err := service.List(context.Background(), "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Category != "food" {
		t.Fatalf("budget list fallback = %+v", got)
	}
	if _, err := service.Upsert(context.Background(), domain.Budget{
		UserID: "user-1", Category: "rent", Limit: 500, Period: "2026-12",
	}); err != nil {
		t.Fatalf("upsert should succeed without Redis: %v", err)
	}
}
