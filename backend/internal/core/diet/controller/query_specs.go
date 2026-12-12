package controller

import (
	"be-simpletracker/internal/api/query"
)

var (
	monthOffsetQuery = query.IntVar{
		Key:        "monthoffset",
		Default:    0,
		ErrInvalid: "monthoffset must be an integer",
	}
)
