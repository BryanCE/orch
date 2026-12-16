package server

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// CommandNames is the name of every command orch registers, in the order the help map lists them. Each one
// ships its help document, which doctor's help docs check declares against what is on disk.
func (s *DaemonState) CommandNames() ([]string, error) {
	catalogue, err := orchd.CLI()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(catalogue.Commands))
	for _, command := range catalogue.Commands {
		names = append(names, command.Name)
	}
	return names, nil
}
