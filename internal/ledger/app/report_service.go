package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"
	"time"

	"finapp/internal/ledger/domain"
)

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, val []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

type ReportService struct {
	txRepo     TransactionRepo
	budgetRepo BudgetRepo
	cache      Cache
	cacheTTL   time.Duration
}

type cacheVersionReader interface {
	CacheVersion(ctx context.Context, userID string) (int64, error)
}

func NewReportService(tr TransactionRepo, br BudgetRepo, c Cache, ttl time.Duration) *ReportService {
	return &ReportService{txRepo: tr, budgetRepo: br, cache: c, cacheTTL: ttl}
}

func (s *ReportService) Summary(ctx context.Context, userID, fromS, toS string) (*domain.ReportSummary, error) {
	from, err := time.Parse("2006-01-02", fromS)
	if err != nil {
		return nil, fmt.Errorf("%w: bad from", domain.ErrValidation)
	}
	to, err := time.Parse("2006-01-02", toS)
	if err != nil {
		return nil, fmt.Errorf("%w: bad to", domain.ErrValidation)
	}
	if to.Before(from) {
		return nil, fmt.Errorf("%w: to<from", domain.ErrValidation)
	}

	version := int64(0)
	cacheEnabled := s.cache != nil
	if reader, ok := s.txRepo.(cacheVersionReader); ok {
		v, err := reader.CacheVersion(ctx, userID)
		if err != nil {
			log.Printf("read cache version for user %s: %v", userID, err)
			cacheEnabled = false
		} else {
			version = v
		}
	}
	key := fmt.Sprintf("report:v2:%d:%s:%s:%s", version, userID, fromS, toS)
	if cacheEnabled {
		raw, err := s.cache.Get(ctx, key)
		if err != nil {
			log.Printf("read report cache: %v", err)
		} else if raw != nil {
			var rs domain.ReportSummary
			if json.Unmarshal(raw, &rs) == nil {
				rs.CacheHit = true
				return &rs, nil
			}
		}
	}

	totals, err := s.txRepo.SumByCategoryRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	limits, err := s.budgetRepo.SumLimitsInRange(ctx, userID, from.Format("2006-01"), to.Format("2006-01"))
	if err != nil {
		return nil, err
	}

	categorySet := make(map[string]struct{}, len(totals)+len(limits))
	for category := range totals {
		categorySet[category] = struct{}{}
	}
	for category := range limits {
		categorySet[category] = struct{}{}
	}
	categories := make([]string, 0, len(categorySet))
	for category := range categorySet {
		categories = append(categories, category)
	}
	sort.Strings(categories)

	cats := make([]domain.CategoryTotal, 0, len(categories))
	var grand float64
	for _, cat := range categories {
		sum := totals[cat]
		ct := domain.CategoryTotal{Category: cat, Total: sum, BudgetLimit: limits[cat]}
		if ct.BudgetLimit > 0 {
			ct.BudgetPercent = math.Round(sum/ct.BudgetLimit*10000) / 100
		}
		cats = append(cats, ct)
		grand += sum
	}
	rs := domain.ReportSummary{Categories: cats, Total: grand, From: fromS, To: toS, CacheHit: false}
	raw, err := json.Marshal(rs)
	if err != nil {
		return nil, fmt.Errorf("marshal report summary for cache: %w", err)
	}
	if cacheEnabled {
		if err := s.cache.Set(ctx, key, raw, s.cacheTTL); err != nil {
			log.Printf("cache report summary: %v", err)
		}
	}
	return &rs, nil
}
