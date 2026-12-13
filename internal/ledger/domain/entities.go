package domain

import "time"

type Transaction struct {
	ID          string
	UserID      string
	Amount      float64
	Category    string
	Description string
	Date        time.Time
}

type Budget struct {
	ID       string
	UserID   string
	Category string
	Limit    float64
	Period   string // YYYY-MM
}

type CategoryTotal struct {
	Category      string  `json:"category"`
	Total         float64 `json:"total"`
	BudgetLimit   float64 `json:"budget_limit"`
	BudgetPercent float64 `json:"budget_percent"`
}

type ReportSummary struct {
	Categories []CategoryTotal `json:"categories"`
	Total      float64         `json:"total"`
	From       string          `json:"from"`
	To         string          `json:"to"`
	CacheHit   bool            `json:"cache_hit"`
}
