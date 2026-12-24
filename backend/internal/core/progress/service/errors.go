package service

import (
	"net/http"

	"be-simpletracker/internal/api/apierr"
)

func conflict(msg string) error { return apierr.New(http.StatusConflict, msg) }
