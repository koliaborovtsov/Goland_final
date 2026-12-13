package domain

import "errors"

var (
	ErrEmailTaken   = errors.New("email already registered")
	ErrInvalidCreds = errors.New("invalid credentials")
	ErrInvalidUser  = errors.New("invalid user")
	ErrValidation   = errors.New("validation failed")
)
