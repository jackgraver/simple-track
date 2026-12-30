package optional

import (
	"bytes"
	"encoding/json"
)

// Field is a JSON field that tells "absent" (Set false) from "null" (Set true, Value nil), for
// PATCH bodies where null clears a value and a missing field leaves it alone.
type Field[T any] struct {
	Set   bool
	Value *T
}

func Some[T any](v T) Field[T] { return Field[T]{Set: true, Value: &v} }

func Null[T any]() Field[T] { return Field[T]{Set: true} }

func (o *Field[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}
	var v T
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	o.Value = &v
	return nil
}
