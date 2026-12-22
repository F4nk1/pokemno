package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/auth"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

func (s *service) Register(ctx context.Context, username, password string) (*model.User, error) {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &model.User{}
	err = s.conn.Db.QueryRowContext(ctx, `
		INSERT INTO users (username, password_hash, role)
		VALUES ($1, $2, 'player')
		RETURNING id, username::text, role, is_active, created_at, updated_at
	`, username, hash).Scan(&u.ID, &u.Username, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, classifyError(err, false)
	}
	return u, nil
}

func (s *service) Login(ctx context.Context, username, password string) (*model.User, error) {
	u := &model.User{}
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT id, username::text, password_hash, role, is_active, created_at, updated_at
		FROM users
		WHERE username = $1
	`, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, classifyError(err, false)
	}
	if !u.IsActive {
		return nil, ErrInactiveUser
	}
	if !auth.VerifyPassword(u.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}
	return u, nil
}

func (s *service) GetUser(ctx context.Context, id string) (*model.User, error) {
	u := &model.User{}
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT id, username::text, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id).Scan(&u.ID, &u.Username, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, classifyError(err, false)
	}
	return u, nil
}

func (s *service) CreateSession(ctx context.Context, userId, refreshHash string, expiresAtUnix int64) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO sessions (user_id, refresh_token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userId, refreshHash, time.Unix(expiresAtUnix, 0).UTC())
	return classifyError(err, false)
}

func (s *service) ValidateSession(ctx context.Context, refreshHash string) (*model.User, error) {
	var userId string
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT user_id
		FROM sessions
		WHERE refresh_token_hash = $1 AND revoked_at IS NULL AND expires_at > NOW()
	`, refreshHash).Scan(&userId)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, classifyError(err, false)
	}
	user, err := s.GetUser(ctx, userId)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, ErrInactiveUser
	}
	return user, nil
}

func (s *service) RevokeSession(ctx context.Context, refreshHash string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE refresh_token_hash = $1 AND revoked_at IS NULL
	`, refreshHash)
	return classifyError(err, false)
}
