package app

import (
	"context"
	"time"

	"finapp/internal/ledger/domain"
)

type TransactionRepo interface {
	InsertWithBudget(ctx context.Context, tx domain.Transaction, budget *domain.Budget) (domain.Transaction, error)
	ListByPeriod(ctx context.Context, userID string, from, to time.Time) ([]domain.Transaction, error)
	SumByCategoryRange(ctx context.Context, userID string, from, to time.Time) (map[string]float64, error)
}

type TransactionService struct {
	txRepo     TransactionRepo
	budgetRepo BudgetRepo
}

func NewTransactionService(txr TransactionRepo, br BudgetRepo) *TransactionService {
	return &TransactionService{txRepo: txr, budgetRepo: br}
}

func (s *TransactionService) Create(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return domain.Transaction{}, err
	}
	b, err := s.budgetRepo.FindByCategoryPeriod(ctx, tx.UserID, tx.Category, tx.Date.Format("2006-01"))
	if err != nil {
		return domain.Transaction{}, err
	}
	return s.txRepo.InsertWithBudget(ctx, tx, b)
}

func (s *TransactionService) List(ctx context.Context, userID string, from, to time.Time) ([]domain.Transaction, error) {
	return s.txRepo.ListByPeriod(ctx, userID, from, to)
}
