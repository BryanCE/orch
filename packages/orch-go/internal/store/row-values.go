// Package store formats nullable database values.
package store

import (
	"database/sql"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// nullableJSONText returns JSON text for a value, or nil (SQL NULL) when the value is undefined, which is a nil
// value here. A value that cannot be encoded is an error.
func nullableJSONText[T any](value *T) (*string, error) {
	if value == nil {
		return nil, nil
	}
	text, err := json.Marshal(*value)
	if err != nil {
		return nil, err
	}
	encoded := string(text)
	return &encoded, nil
}

// floatColumn is a nullable integer column as the number the protocol carries.
func floatColumn(column orchd.Optional[int64]) orchd.Optional[float64] {
	return orchd.Maybe(float64(column.Value), column.Set)
}

// nullable is an optional as a nullable column value: NULL when it is absent.
func nullable[T orchd.Scalar](o orchd.Optional[T]) sql.Null[T] {
	return sql.Null[T]{V: o.Value, Valid: o.Set}
}

// held is a scanned nullable column as an optional: absent when it is NULL.
func held[T orchd.Scalar](column sql.Null[T]) orchd.Optional[T] {
	return orchd.Maybe(column.V, column.Valid)
}
