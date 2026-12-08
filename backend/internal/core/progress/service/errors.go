package service

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ConflictError is a write that clashes with existing data (answered as 409).
type ConflictError struct{ Msg string }

func (e *ConflictError) Error() string { return e.Msg }

func conflict(msg string) error { return &ConflictError{msg} }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
