package media

import "be-simpletracker/internal/api/optional"

type Optional[T any] = optional.Field[T]

func Some[T any](v T) Optional[T] { return optional.Some(v) }

func Null[T any]() Optional[T] { return optional.Null[T]() }
