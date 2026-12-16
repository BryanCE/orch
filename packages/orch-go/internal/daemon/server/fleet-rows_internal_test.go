package server

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestStatusRowJSONWritesAbsentFactsAsNull(t *testing.T) {
	views := map[string]orchd.AgentView{"a1": {Id: "a1"}}
	row, err := statusRowFromEntity(
		context.Background(),
		nil,
		"",
		nil,
		orchd.Entity{Key: "a1"},
		views,
		shared.LeaseFacts{
			ViewOf:      shared.ViewLookup(views),
			HolderAlive: func(types.AgentId) (bool, error) { return false, nil },
		},
		func(types.AgentId) (orchd.Optional[string], error) { return orchd.Optional[string]{}, nil },
		func(types.AgentId) (*rowProcess, error) { return nil, nil },
		func(types.AgentId) orchd.Optional[string] { return orchd.Optional[string]{} },
		orchd.Optional[string]{},
	)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	for _, absent := range []string{`"cwd":null`, `"spaceId":null`} {
		if !strings.Contains(string(encoded), absent) {
			t.Fatalf("row JSON = %s, want %s", encoded, absent)
		}
	}
}
