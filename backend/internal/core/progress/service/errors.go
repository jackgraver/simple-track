package service

import (
	"be-simpletracker/internal/api/apierr"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

// conflict is a write that clashes with existing data, answered as 409 with msg.
func conflict(msg string) error { return apierr.New(http.StatusConflict, msg) }

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
