package domain

import (
	"math"
	"strings"
	"time"
)

func (t *Transaction) Validate() error {
	if t.UserID == "" || math.IsNaN(t.Amount) || math.IsInf(t.Amount, 0) || t.Amount <= 0 {
		return ErrValidation
	}
	if strings.TrimSpace(t.Category) == "" {
		return ErrValidation
	}
	if t.Date.IsZero() {
		return ErrValidation
	}
	return nil
}

func (b *Budget) Validate() error {
	if b.UserID == "" || math.IsNaN(b.Limit) || math.IsInf(b.Limit, 0) || b.Limit < 0 {
		return ErrValidation
	}
	if strings.TrimSpace(b.Category) == "" {
		return ErrValidation
	}
	period, err := time.Parse("2006-01", b.Period)
	if err != nil || period.Format("2006-01") != b.Period {
		return ErrValidation
	}
	return nil
}
