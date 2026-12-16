package orca_test

import (
	"encoding/json"
	"testing"
)

type orcaParityResult[T any] struct {
	Value T          `json:"value"`
	Calls [][]string `json:"calls"`
}

type orcaParityError struct {
	Error string `json:"error"`
}

func result[T any](t *testing.T, value T, calls [][]string, err error) orcaParityResult[json.RawMessage] {
	t.Helper()
	if err != nil {
		encoded, marshalErr := json.Marshal(orcaParityError{Error: err.Error()})
		if marshalErr != nil {
			t.Fatalf("marshal error result: %v", marshalErr)
		}
		return orcaParityResult[json.RawMessage]{Value: encoded, Calls: calls}
	}
	encoded, marshalErr := json.Marshal(value)
	if marshalErr != nil {
		t.Fatalf("marshal parity result: %v", marshalErr)
	}
	return orcaParityResult[json.RawMessage]{Value: encoded, Calls: calls}
}
