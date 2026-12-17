package infra

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"finapp/internal/ledger/domain"
)

// ---------- Transactions ----------
type PgTransactionRepo struct{ pool *pgxpool.Pool }

func NewPgTransactionRepo(p *pgxpool.Pool) *PgTransactionRepo { return &PgTransactionRepo{pool: p} }

func (r *PgTransactionRepo) InsertWithBudget(ctx context.Context, tx domain.Transaction, budget *domain.Budget) (domain.Transaction, error) {
	dbtx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Transaction{}, err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()

	if budget != nil {
		var limit float64
		err = dbtx.QueryRow(ctx,
			`SELECT limit_amount FROM budgets
			 WHERE user_id=$1 AND category=$2 AND period=$3
			 FOR UPDATE`,
			tx.UserID, tx.Category, budget.Period,
		).Scan(&limit)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Transaction{}, fmt.Errorf("%w: budget changed concurrently", domain.ErrNotFound)
		}
		if err != nil {
			return domain.Transaction{}, err
		}

		var spent float64
		err = dbtx.QueryRow(ctx,
			`SELECT COALESCE(SUM(amount),0) FROM transactions
			 WHERE user_id=$1 AND category=$2 AND to_char(date,'YYYY-MM')=$3`,
			tx.UserID, tx.Category, budget.Period,
		).Scan(&spent)
		if err != nil {
			return domain.Transaction{}, err
		}
		if spent+tx.Amount > limit+1e-9 {
			return domain.Transaction{}, fmt.Errorf("%w: category=%s limit=%.2f spent=%.2f",
				domain.ErrBudgetExceeded, tx.Category, limit, spent)
		}
	}

	var id string
	err = dbtx.QueryRow(ctx,
		`INSERT INTO transactions(user_id, amount, category, description, date)
		 VALUES($1,$2,$3,$4,$5) RETURNING id`,
		tx.UserID, tx.Amount, tx.Category, tx.Description, tx.Date,
	).Scan(&id)
	if err != nil {
		return domain.Transaction{}, err
	}
	if _, err := dbtx.Exec(ctx,
		`INSERT INTO user_cache_versions(user_id, version)
		 VALUES($1, 1)
		 ON CONFLICT (user_id) DO UPDATE SET version = user_cache_versions.version + 1`,
		tx.UserID,
	); err != nil {
		return domain.Transaction{}, err
	}
	if err := dbtx.Commit(ctx); err != nil {
		return domain.Transaction{}, err
	}
	tx.ID = id
	return tx, nil
}

func (r *PgTransactionRepo) ListByPeriod(ctx context.Context, userID string, from, to time.Time) ([]domain.Transaction, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, amount, category, description, date
		 FROM transactions WHERE user_id=$1 AND date BETWEEN $2 AND $3
		 ORDER BY date DESC`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		if err := rows.Scan(&t.ID, &t.UserID, &t.Amount, &t.Category, &t.Description, &t.Date); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *PgTransactionRepo) SumByCategoryRange(ctx context.Context, userID string, from, to time.Time) (map[string]float64, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT category, SUM(amount) FROM transactions
		 WHERE user_id=$1 AND date BETWEEN $2 AND $3 GROUP BY category`,
		userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]float64{}
	for rows.Next() {
		var cat string
		var sum float64
		if err := rows.Scan(&cat, &sum); err != nil {
			return nil, err
		}
		m[cat] = sum
	}
	return m, rows.Err()
}

func (r *PgTransactionRepo) CacheVersion(ctx context.Context, userID string) (int64, error) {
	var version int64
	err := r.pool.QueryRow(ctx,
		`SELECT version FROM user_cache_versions WHERE user_id=$1`,
		userID,
	).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return version, err
}

// ---------- Budgets ----------
type PgBudgetRepo struct{ pool *pgxpool.Pool }

func NewPgBudgetRepo(p *pgxpool.Pool) *PgBudgetRepo { return &PgBudgetRepo{pool: p} }

func (r *PgBudgetRepo) Upsert(ctx context.Context, b domain.Budget) (domain.Budget, error) {
	dbtx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Budget{}, err
	}
	defer func() { _ = dbtx.Rollback(ctx) }()
	var id string
	if err := dbtx.QueryRow(ctx,
		`INSERT INTO budgets(user_id, category, limit_amount, period)
		 VALUES($1,$2,$3,$4)
		 ON CONFLICT (user_id, category, period)
		 DO UPDATE SET limit_amount = EXCLUDED.limit_amount
		 RETURNING id`,
		b.UserID, b.Category, b.Limit, b.Period,
	).Scan(&id); err != nil {
		return domain.Budget{}, err
	}
	if _, err := dbtx.Exec(ctx,
		`INSERT INTO user_cache_versions(user_id, version)
		 VALUES($1, 1)
		 ON CONFLICT (user_id) DO UPDATE SET version = user_cache_versions.version + 1`,
		b.UserID,
	); err != nil {
		return domain.Budget{}, err
	}
	if err := dbtx.Commit(ctx); err != nil {
		return domain.Budget{}, err
	}
	b.ID = id
	return b, nil
}

func (r *PgBudgetRepo) ListByUser(ctx context.Context, userID string) ([]domain.Budget, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, category, limit_amount, period FROM budgets WHERE user_id=$1 ORDER BY period DESC`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Budget
	for rows.Next() {
		var b domain.Budget
		if err := rows.Scan(&b.ID, &b.UserID, &b.Category, &b.Limit, &b.Period); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *PgBudgetRepo) FindByCategoryPeriod(ctx context.Context, userID, category, period string) (*domain.Budget, error) {
	var b domain.Budget
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, category, limit_amount, period FROM budgets
		 WHERE user_id=$1 AND category=$2 AND period=$3`,
		userID, category, period).Scan(&b.ID, &b.UserID, &b.Category, &b.Limit, &b.Period)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *PgBudgetRepo) SumLimitsInRange(ctx context.Context, userID, fromPeriod, toPeriod string) (map[string]float64, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT category, SUM(limit_amount) FROM budgets
		 WHERE user_id=$1 AND period BETWEEN $2 AND $3 GROUP BY category`,
		userID, fromPeriod, toPeriod)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]float64{}
	for rows.Next() {
		var cat string
		var sum float64
		if err := rows.Scan(&cat, &sum); err != nil {
			return nil, err
		}
		m[cat] = sum
	}
	return m, rows.Err()
}
