package app

import (
	"context"
	"testing"
	"time"

	"finapp/internal/auth/domain"
	"finapp/internal/shared/jwtx"
)

type fakeUserRepo struct {
	user domain.User
}

func (r *fakeUserRepo) Create(_ context.Context, u domain.User) (domain.User, error) {
	u.ID = r.user.ID
	return u, nil
}

func (r *fakeUserRepo) FindByEmail(context.Context, string) (*domain.User, error) {
	return &r.user, nil
}

func TestRegisterIssuesTokenForPersistedUser(t *testing.T) {
	svc := New(&fakeUserRepo{user: domain.User{ID: "user-1"}}, "test-secret", time.Hour)

	token, err := svc.Register(context.Background(), "user@example.com", "secret1")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := jwtx.Parse("test-secret", token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "user-1" {
		t.Fatalf("user ID = %q, want user-1", claims.UserID)
	}
}
