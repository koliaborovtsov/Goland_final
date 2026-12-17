package app

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"finapp/internal/ledger/domain"
)

type reportTxRepoStub struct {
	totals  map[string]float64
	version int64
}

func (r *reportTxRepoStub) InsertWithBudget(context.Context, domain.Transaction, *domain.Budget) (domain.Transaction, error) {
	return domain.Transaction{}, nil
}

func (r *reportTxRepoStub) ListByPeriod(context.Context, string, time.Time, time.Time) ([]domain.Transaction, error) {
	return nil, nil
}

func (r *reportTxRepoStub) SumByCategoryRange(context.Context, string, time.Time, time.Time) (map[string]float64, error) {
	return r.totals, nil
}

func (r *reportTxRepoStub) CacheVersion(context.Context, string) (int64, error) {
	return r.version, nil
}

type reportBudgetRepoStub struct{}

func (*reportBudgetRepoStub) Upsert(context.Context, domain.Budget) (domain.Budget, error) {
	return domain.Budget{}, nil
}

func (*reportBudgetRepoStub) ListByUser(context.Context, string) ([]domain.Budget, error) {
	return nil, nil
}

func (*reportBudgetRepoStub) FindByCategoryPeriod(context.Context, string, string, string) (*domain.Budget, error) {
	return nil, nil
}

func (*reportBudgetRepoStub) SumLimitsInRange(context.Context, string, string, string) (map[string]float64, error) {
	return map[string]float64{"food": 500}, nil
}

type reportCacheStub struct {
	getErr error
	setErr error
	values map[string][]byte
}

func (c *reportCacheStub) Get(_ context.Context, key string) ([]byte, error) {
	if c.getErr == nil && c.values != nil {
		return c.values[key], nil
	}
	return nil, c.getErr
}

func (c *reportCacheStub) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	if c.setErr == nil && c.values != nil {
		c.values[key] = append([]byte(nil), value...)
	}
	return c.setErr
}

func (c *reportCacheStub) Delete(context.Context, string) error {
	return nil
}

func TestReportServiceFallsBackToDatabaseWhenCacheUnavailable(t *testing.T) {
	txRepo := &reportTxRepoStub{totals: map[string]float64{"food": 125}, version: 3}
	cache := &reportCacheStub{
		getErr: context.DeadlineExceeded,
		setErr: context.DeadlineExceeded,
		values: make(map[string][]byte),
	}
	service := NewReportService(txRepo, &reportBudgetRepoStub{}, cache, time.Minute)

	got, err := service.Summary(context.Background(), "user-1", "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 125 || got.CacheHit {
		t.Fatalf("fallback report = %+v", got)
	}
}

func TestReportCacheKeyChangesWithUserVersion(t *testing.T) {
	txRepo := &reportTxRepoStub{totals: map[string]float64{"food": 100}, version: 1}
	cache := &reportCacheStub{values: make(map[string][]byte)}
	service := NewReportService(txRepo, &reportBudgetRepoStub{}, cache, time.Minute)

	_, err := service.Summary(context.Background(), "user-1", "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	txRepo.version = 2
	txRepo.totals["food"] = 200

	raw, _ := json.Marshal(domain.ReportSummary{Total: 100, CacheHit: false})
	cache.values["report:v2:1:user-1:2026-12-01:2026-12-31"] = raw
	got, err := service.Summary(context.Background(), "user-1", "2026-12-01", "2026-12-31")
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 200 {
		t.Fatalf("report used stale versioned entry: %+v", got)
	}
}
