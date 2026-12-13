package app

import (
	"context"
	"testing"
	"time"

	"finapp/internal/ledger/domain"
)

type fakeTxRepo struct {
	txs    []domain.Transaction
	budget *domain.Budget
}

func (f *fakeTxRepo) InsertWithBudget(_ context.Context, t domain.Transaction, b *domain.Budget) (domain.Transaction, error) {
	f.budget = b
	f.txs = append(f.txs, t)
	t.ID = "1"
	return t, nil
}
func (f *fakeTxRepo) ListByPeriod(context.Context, string, time.Time, time.Time) ([]domain.Transaction, error) {
	return nil, nil
}
func (f *fakeTxRepo) SumByCategoryRange(context.Context, string, time.Time, time.Time) (map[string]float64, error) {
	return nil, nil
}

type fakeBudgetRepo struct{ budget *domain.Budget }

func (f *fakeBudgetRepo) Upsert(_ context.Context, b domain.Budget) (domain.Budget, error) {
	return b, nil
}
func (f *fakeBudgetRepo) ListByUser(context.Context, string) ([]domain.Budget, error) {
	return nil, nil
}
func (f *fakeBudgetRepo) FindByCategoryPeriod(context.Context, string, string, string) (*domain.Budget, error) {
	return f.budget, nil
}
func (f *fakeBudgetRepo) SumLimitsInRange(context.Context, string, string, string) (map[string]float64, error) {
	return nil, nil
}

func TestTransactionService_Create_BudgetRule(t *testing.T) {
	cases := []struct {
		name       string
		amount     float64
		wantBudget bool
	}{
		{"no budget", 100, false},
		{"with budget", 100, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var b *domain.Budget
			if c.wantBudget {
				b = &domain.Budget{Limit: 500, Category: "food", Period: "2024-06"}
			}
			repo := &fakeTxRepo{}
			svc := NewTransactionService(
				repo,
				&fakeBudgetRepo{budget: b},
			)
			_, err := svc.Create(context.Background(), domain.Transaction{
				UserID: "u", Amount: c.amount, Category: "food", Date: time.Date(2024, 6, 1, 0, 0, 0, 0, time.UTC),
			})
			if err != nil {
				t.Fatal(err)
			}
			if (repo.budget != nil) != c.wantBudget {
				t.Fatalf("budget passed=%v, want %v", repo.budget != nil, c.wantBudget)
			}
		})
	}
}
