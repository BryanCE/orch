package server

import (
	"encoding/json"
	"slices"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// cliCommandList is the part of the CLI declaration that names each top-level command.
type cliCommandList struct {
	Commands []struct {
		Name string `json:"name"`
	} `json:"commands"`
}

// cliCommandNames decodes the command names from orchd.CLIJSON once, in declaration order.
var cliCommandNames = sync.OnceValue(func() []string {
	var list cliCommandList
	if err := json.Unmarshal([]byte(orchd.CLIJSON), &list); err != nil {
		panic(err)
	}
	names := make([]string, 0, len(list.Commands))
	for _, command := range list.Commands {
		names = append(names, command.Name)
	}
	return names
})

// CommandNames is the name of every command orch registers, in the order the help map lists them. Each one
// ships its help document, which doctor's help docs check declares against what is on disk.
func (s *DaemonState) CommandNames() []string {
	return slices.Clone(cliCommandNames())
}
