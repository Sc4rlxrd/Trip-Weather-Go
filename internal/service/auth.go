package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"sync"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/auth"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/repository"
)

var (
	ErrInvalidCredentials = errors.New("auth: invalid email or password")
	ErrInvalidEmail       = errors.New("auth: invalid email")
	ErrWeakPassword       = errors.New("auth: password must have between 8 and 72 bytes")
	ErrEmailTaken         = repository.ErrEmailTaken
)

// Interfaces declaradas no consumidor: o repository e o auth só as implementam.
type UserStore interface {
	Create(ctx context.Context, u *model.User) error
	FindByEmail(ctx context.Context, email string) (model.User, error)
}

type TokenIssuer interface {
	Issue(u model.User) (string, error)
}

type AuthService struct {
	users  UserStore
	tokens TokenIssuer
}

func NewAuthService(users UserStore, tokens TokenIssuer) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

// Hash descartável para gastar o mesmo tempo quando o e-mail não existe.
var dummyHash = sync.OnceValue(func() string {
	h, _ := auth.HashPassword("timing-equalizer")
	return h
})

// Register sempre cria USER; papel nunca vem do request.
func (s *AuthService) Register(ctx context.Context, email, password string) (model.User, error) {
	return s.create(ctx, email, password, model.RoleUser)
}

// EnsureAdmin cria o admin se o e-mail ainda não existir. Nunca altera usuário existente.
func (s *AuthService) EnsureAdmin(ctx context.Context, email, password string) (bool, error) {
	norm, err := normalizeEmail(email)
	if err != nil {
		return false, err
	}
	_, err = s.users.FindByEmail(ctx, norm)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return false, err
	}
	if _, err := s.create(ctx, norm, password, model.RoleAdmin); err != nil {
		return false, err
	}
	return true, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	norm, err := normalizeEmail(email)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	u, err := s.users.FindByEmail(ctx, norm)
	if errors.Is(err, repository.ErrNotFound) {
		auth.CheckPassword(dummyHash(), password)
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if !auth.CheckPassword(u.PasswordHash, password) {
		return "", ErrInvalidCredentials
	}
	return s.tokens.Issue(u)
}

func (s *AuthService) create(ctx context.Context, email, password string, role model.Role) (model.User, error) {
	norm, err := normalizeEmail(email)
	if err != nil {
		return model.User{}, err
	}
	if len(password) < 8 || len(password) > 72 {
		return model.User{}, ErrWeakPassword
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return model.User{}, err
	}
	u := model.User{Email: norm, PasswordHash: hash, Role: role}
	if err := s.users.Create(ctx, &u); err != nil {
		return model.User{}, err
	}
	return u, nil
}

func normalizeEmail(raw string) (string, error) {
	addr, err := mail.ParseAddress(strings.TrimSpace(raw))
	if err != nil || addr.Name != "" {
		return "", ErrInvalidEmail
	}
	return strings.ToLower(addr.Address), nil
}
