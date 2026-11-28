package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

func TestUserRepo(t *testing.T) {
	ctx := context.Background()
	repo := NewUserRepo(newTestDB(t))

	u := model.User{Email: "admin@x.com", PasswordHash: "hash", Role: model.RoleAdmin}
	if err := repo.Create(ctx, &u); err != nil || u.ID == 0 {
		t.Fatalf("create: id=%d err=%v", u.ID, err)
	}

	got, err := repo.FindByEmail(ctx, "admin@x.com")
	if err != nil || got.ID != u.ID || got.Role != model.RoleAdmin || got.CreatedAt.IsZero() {
		t.Fatalf("FindByEmail = %+v, err = %v", got, err)
	}

	dup := model.User{Email: "admin@x.com", PasswordHash: "h", Role: model.RoleUser}
	if err := repo.Create(ctx, &dup); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("duplicado: err = %v, want ErrEmailTaken", err)
	}
	if _, err := repo.FindByEmail(ctx, "nao@existe.com"); !errors.Is(err, ErrNotFound) {
		t.Errorf("inexistente: err = %v, want ErrNotFound", err)
	}
}
