package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"finapp/internal/ledger/domain"
)

type BudgetRepo interface {
	Upsert(ctx context.Context, b domain.Budget) (domain.Budget, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Budget, error)
	FindByCategoryPeriod(ctx context.Context, userID, category, period string) (*domain.Budget, error)
	SumLimitsInRange(ctx context.Context, userID, fromPeriod, toPeriod string) (map[string]float64, error)
}

const budgetListCacheTTL = 20 * time.Second

type BudgetService struct {
	repo  BudgetRepo
	cache Cache
}

func NewBudgetService(r BudgetRepo, c Cache) *BudgetService {
	return &BudgetService{repo: r, cache: c}
}

func (s *BudgetService) Upsert(ctx context.Context, b domain.Budget) (domain.Budget, error) {
	if err := b.Validate(); err != nil {
		return domain.Budget{}, err
	}
	budget, err := s.repo.Upsert(ctx, b)
	if err != nil {
		return domain.Budget{}, err
	}
	if s.cache != nil {
		if err := s.cache.Delete(ctx, budgetListCacheKey(b.UserID)); err != nil {
			log.Printf("invalidate budget list cache: %v", err)
		}
	}
	return budget, nil
}

func (s *BudgetService) List(ctx context.Context, userID string) ([]domain.Budget, error) {
	key := budgetListCacheKey(userID)
	if s.cache != nil {
		if raw, err := s.cache.Get(ctx, key); err != nil {
			log.Printf("read budget list cache: %v", err)
		} else if raw != nil {
			var budgets []domain.Budget
			if err := json.Unmarshal(raw, &budgets); err == nil {
				return budgets, nil
			}
		}
	}

	budgets, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(budgets)
	if err != nil {
		return nil, fmt.Errorf("marshal budget list for cache: %w", err)
	}
	if s.cache != nil {
		if err := s.cache.Set(ctx, key, raw, budgetListCacheTTL); err != nil {
			log.Printf("cache budget list: %v", err)
		}
	}
	return budgets, nil
}

func budgetListCacheKey(userID string) string {
	return "budgets:all:" + userID
}
