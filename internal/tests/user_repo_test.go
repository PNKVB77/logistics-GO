package tests

import (
	"context"
	"errors"
	"testing"

	"kultura-logistics/internal/domain"
	"kultura-logistics/internal/repo"
)

func TestUserRepo(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE users RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate users: %v", err)
	}
	r := repo.NewUserRepo(pool)

	created, err := r.Create(ctx, domain.User{
		Email:        "User@Example.com",
		PasswordHash: "hashed",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if created.Role != domain.RoleUser {
		t.Fatalf("role: got %q, want %q", created.Role, domain.RoleUser)
	}

	// дубль в другом регистре -> ErrEmailExists
	if _, err := r.Create(ctx, domain.User{
		Email:        "user@example.com",
		PasswordHash: "other-hash",
	}); !errors.Is(err, domain.ErrEmailExists) {
		t.Fatalf("duplicate email: got %v, want ErrEmailExists", err)
	}

	// поиск без учёта регистра
	got, err := r.GetByEmail(ctx, "USER@EXAMPLE.COM")
	if err != nil {
		t.Fatalf("get by email: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("id: got %d, want %d", got.ID, created.ID)
	}
}
