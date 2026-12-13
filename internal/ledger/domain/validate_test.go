package domain_test

import (
	"math"
	"testing"
	"time"

	"finapp/internal/ledger/domain"
)

func TestTransaction_Validate(t *testing.T) {
	now := time.Now()
	cases := []struct {
		name string
		tx   domain.Transaction
		want bool // true = err expected
	}{
		{"ok", domain.Transaction{UserID: "u", Amount: 10, Category: "food", Date: now}, false},
		{"zero amount", domain.Transaction{UserID: "u", Amount: 0, Category: "food", Date: now}, true},
		{"negative", domain.Transaction{UserID: "u", Amount: -1, Category: "food", Date: now}, true},
		{"empty category", domain.Transaction{UserID: "u", Amount: 1, Category: "", Date: now}, true},
		{"zero date", domain.Transaction{UserID: "u", Amount: 1, Category: "food"}, true},
		{"empty user", domain.Transaction{Amount: 1, Category: "food", Date: now}, true},
		{"NaN amount", domain.Transaction{UserID: "u", Amount: math.NaN(), Category: "food", Date: now}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.tx.Validate()
			if (err != nil) != c.want {
				t.Fatalf("want err=%v, got %v", c.want, err)
			}
		})
	}
}
