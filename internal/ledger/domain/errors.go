package domain

import "errors"

var (
	ErrValidation     = errors.New("validation failed")
	ErrBudgetExceeded = errors.New("budget exceeded")
	ErrNotFound       = errors.New("not found")
)
