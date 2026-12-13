package app

import (
	"context"

	"finapp/internal/ledger/domain"
)

type BudgetRepo interface {
	Upsert(ctx context.Context, b domain.Budget) (domain.Budget, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Budget, error)
	FindByCategoryPeriod(ctx context.Context, userID, category, period string) (*domain.Budget, error)
	SumLimitsInRange(ctx context.Context, userID, fromPeriod, toPeriod string) (map[string]float64, error)
}

type BudgetService struct{ repo BudgetRepo }

func NewBudgetService(r BudgetRepo) *BudgetService { return &BudgetService{repo: r} }

func (s *BudgetService) Upsert(ctx context.Context, b domain.Budget) (domain.Budget, error) {
	if err := b.Validate(); err != nil {
		return domain.Budget{}, err
	}
	return s.repo.Upsert(ctx, b)
}

func (s *BudgetService) List(ctx context.Context, userID string) ([]domain.Budget, error) {
	return s.repo.ListByUser(ctx, userID)
}
