package orchd_test

import (
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestOptionalWritesNullWhenAbsentAndLeavesItOutUnderOmitzero(t *testing.T) {
	type row struct {
		Model orchd.Optional[string] `json:"model"`
		Turns orchd.Optional[int64]  `json:"turns,omitzero"`
	}
	for _, each := range []struct {
		given row
		want  string
	}{
		{row{}, `{"model":null}`},
		{row{Model: orchd.Some(""), Turns: orchd.Some[int64](0)}, `{"model":"","turns":0}`},
		{row{Model: orchd.NonEmpty(""), Turns: orchd.Maybe[int64](3, true)}, `{"model":null,"turns":3}`},
	} {
		written, err := json.Marshal(each.given)
		if err != nil || string(written) != each.want {
			t.Errorf("json.Marshal(%+v) = %s, %v; want %s", each.given, written, err, each.want)
		}
	}
}

func TestOptionalReadsNullAsAbsentAndAnyValueAsHeld(t *testing.T) {
	var held struct {
		Model orchd.Optional[string] `json:"model"`
		Turns orchd.Optional[int64]  `json:"turns"`
	}
	if err := json.Unmarshal([]byte(`{"model":null,"turns":0}`), &held); err != nil {
		t.Fatal(err)
	}
	if held.Model.Set || !held.Turns.Set || held.Turns.Value != 0 || held.Turns.Else(9).Value != 0 || held.Model.Else("x").Value != "x" {
		t.Errorf("read %+v", held)
	}
}
