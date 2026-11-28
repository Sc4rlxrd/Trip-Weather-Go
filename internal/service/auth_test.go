package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
)

type fakeUsers struct {
	byEmail map[string]model.User
	nextID  int64
}

func newFakeUsers() *fakeUsers { return &fakeUsers{byEmail: map[string]model.User{}} }

func (f *fakeUsers) Create(_ context.Context, u *model.User) error {
	if _, ok := f.byEmail[u.Email]; ok {
		return repository.ErrEmailTaken
	}
	f.nextID++
	u.ID = f.nextID
	f.byEmail[u.Email] = *u
	return nil
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (model.User, error) {
	u, ok := f.byEmail[email]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	return u, nil
}

func newTestAuth(t *testing.T) (*AuthService, *fakeUsers, *auth.TokenService) {
	t.Helper()
	users := newFakeUsers()
	tokens := auth.NewTokenService(strings.Repeat("s", 32), time.Hour)
	return NewAuthService(users, tokens), users, tokens
}

func TestRegister(t *testing.T) {
	tests := []struct {
		name, email, password string
		wantErr               error
	}{
		{"ok", "Ana@Teste.com", "senha-forte-1", nil},
		{"e-mail inválido", "sem-arroba", "senha-forte-1", ErrInvalidEmail},
		{"senha curta", "a@b.com", "curta", ErrWeakPassword},
		{"senha acima de 72 bytes", "a@b.com", strings.Repeat("x", 73), ErrWeakPassword},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, users, _ := newTestAuth(t)
			u, err := svc.Register(context.Background(), tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err == nil {
				if u.Role != model.RoleUser || u.Email != "ana@teste.com" {
					t.Errorf("user = %+v (role deve ser USER e e-mail normalizado)", u)
				}
				if _, ok := users.byEmail["ana@teste.com"]; !ok {
					t.Error("usuário não foi gravado")
				}
			}
		})
	}
}

func TestRegisterDuplicate(t *testing.T) {
	svc, _, _ := newTestAuth(t)
	ctx := context.Background()
	if _, err := svc.Register(ctx, "a@b.com", "senha-forte-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Register(ctx, "A@B.com", "senha-forte-1"); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("err = %v, want ErrEmailTaken", err)
	}
}

func TestLogin(t *testing.T) {
	svc, _, tokens := newTestAuth(t)
	ctx := context.Background()
	if _, err := svc.Register(ctx, "a@b.com", "senha-forte-1"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, email, password string
		wantErr               error
	}{
		{"ok", "a@b.com", "senha-forte-1", nil},
		{"e-mail com outra caixa", "A@B.COM", "senha-forte-1", nil},
		{"senha errada", "a@b.com", "senha-errada-1", ErrInvalidCredentials},
		{"e-mail inexistente", "x@y.com", "senha-forte-1", ErrInvalidCredentials},
		{"e-mail inválido", "lixo", "senha-forte-1", ErrInvalidCredentials},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := svc.Login(ctx, tt.email, tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err == nil {
				if id, err := tokens.Parse(token); err != nil || id.Role != model.RoleUser {
					t.Errorf("token inválido: %+v, %v", id, err)
				}
			}
		})
	}
}

func TestEnsureAdmin(t *testing.T) {
	svc, users, _ := newTestAuth(t)
	ctx := context.Background()

	created, err := svc.EnsureAdmin(ctx, "Admin@X.com", "uma-senha-bem-longa")
	if err != nil || !created {
		t.Fatalf("1ª chamada: created=%v err=%v", created, err)
	}
	if users.byEmail["admin@x.com"].Role != model.RoleAdmin {
		t.Error("usuário criado não é ADMIN")
	}

	hashBefore := users.byEmail["admin@x.com"].PasswordHash
	created, err = svc.EnsureAdmin(ctx, "admin@x.com", "outra-senha-qualquer")
	if err != nil || created {
		t.Fatalf("2ª chamada: created=%v err=%v, want created=false", created, err)
	}
	if users.byEmail["admin@x.com"].PasswordHash != hashBefore {
		t.Error("EnsureAdmin não pode sobrescrever a senha de um usuário existente")
	}
}
