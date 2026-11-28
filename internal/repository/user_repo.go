package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Sc4rlxrd/Trip-Weather-Go/internal/model"
)

var ErrEmailTaken = errors.New("repository: email already registered")

type UserRepo struct{ db *sql.DB }

func NewUserRepo(db *sql.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(ctx context.Context, u *model.User) error {
	now := time.Now().UTC().Truncate(time.Second)
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, created_at) VALUES (?,?,?,?)`,
		u.Email, u.PasswordHash, string(u.Role), now.Format(time.RFC3339))
	if err != nil {
		// Comparar a mensagem evita depender dos códigos internos do driver.
		if strings.Contains(err.Error(), "UNIQUE constraint failed: users.email") {
			return ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	u.ID, u.CreatedAt = id, now
	return nil
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (model.User, error) {
	return scanUser(r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, role, created_at FROM users WHERE email = ?`, email))
}

func (r *UserRepo) FindByID(ctx context.Context, id int64) (model.User, error) {
	return scanUser(r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, role, created_at FROM users WHERE id = ?`, id))
}

func scanUser(row *sql.Row) (model.User, error) {
	var u model.User
	var role, created string
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &role, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	u.Role = model.Role(role)
	if u.CreatedAt, err = time.Parse(time.RFC3339, created); err != nil {
		return model.User{}, err
	}
	return u, nil
}
