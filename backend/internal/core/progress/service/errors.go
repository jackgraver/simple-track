package service

import (
	"errors"
	"net/http"

	"be-simpletracker/internal/api/apierr"

	"github.com/jackc/pgx/v5/pgconn"
)

func conflict(msg string) error { return apierr.New(http.StatusConflict, msg) }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
