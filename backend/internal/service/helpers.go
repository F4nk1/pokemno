package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound           = errors.New("resource not found")
	ErrAlreadyExists      = errors.New("resource already exists")
	ErrConflict           = errors.New("operation conflicts with current state")
	ErrInvalidInput       = errors.New("invalid input or reference")
	ErrUnprocessable      = errors.New("unprocessable business rule")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInactiveUser       = errors.New("user is inactive")
)

type BusinessError struct {
	Message string
}

func (e *BusinessError) Error() string {
	return e.Message
}

func (e *BusinessError) Is(target error) bool {
	return target == ErrConflict
}

// classifyDBError maps PostgreSQL SQLSTATE / PL/pgSQL RAISE EXCEPTION codes to domain errors.
func classifyDBError(err error) error {
	return classifyError(err, false)
}

func classifyError(err error, isDelete bool) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return ErrAlreadyExists
		case "23503":
			if isDelete {
				return ErrConflict
			}
			return ErrInvalidInput
		case "23514", "22001", "23502", "22P02":
			return ErrInvalidInput
		case "P0001":
			return &BusinessError{Message: pgErr.Message}
		case "P0002":
			return ErrNotFound
		}
	}
	return err
}

func queryRows[T any](ctx context.Context, db *sql.DB, query string, scan func(*sql.Rows) (T, error), args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, classifyError(err, false)
	}
	defer rows.Close()

	items := make([]T, 0)
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
