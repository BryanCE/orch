package commands

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// TestCLIJSONNamesMatchRegistry asserts the command names decoded from orchd.CLIJSON are the registry's, in order.
func TestCLIJSONNamesMatchRegistry(t *testing.T) {
	var list struct {
		Commands []struct {
			Name string `json:"name"`
		} `json:"commands"`
	}
	if err := json.Unmarshal([]byte(orchd.CLIJSON), &list); err != nil {
		t.Fatal(err)
	}
	fromJSON := make([]string, 0, len(list.Commands))
	for _, command := range list.Commands {
		fromJSON = append(fromJSON, command.Name)
	}
	fromRegistry := make([]string, 0, len(Commands))
	for _, spec := range Commands {
		fromRegistry = append(fromRegistry, spec.Name)
	}
	if !slices.Equal(fromJSON, fromRegistry) {
		t.Fatalf("CLIJSON names = %v, registry names = %v", fromJSON, fromRegistry)
	}
}
