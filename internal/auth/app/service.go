package app

import (
	"context"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"finapp/internal/auth/domain"
	"finapp/internal/shared/jwtx"
)

type UserRepo interface {
	Create(ctx context.Context, u domain.User) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

type Service struct {
	repo   UserRepo
	secret string
	ttl    time.Duration
}

func New(repo UserRepo, secret string, ttl time.Duration) *Service {
	return &Service{repo: repo, secret: secret, ttl: ttl}
}

func (s *Service) Register(ctx context.Context, email, password string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") || len(password) < 6 {
		return "", domain.ErrValidation
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	u, err := s.repo.Create(ctx, domain.User{Email: email, PasswordHash: string(hash)})
	if err != nil {
		return "", err
	}
	if u.ID == "" {
		return "", domain.ErrInvalidUser
	}
	return jwtx.Issue(s.secret, u.ID, s.ttl)
}

func (s *Service) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return "", domain.ErrInvalidCreds
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return "", domain.ErrInvalidCreds
	}
	return jwtx.Issue(s.secret, u.ID, s.ttl)
}
