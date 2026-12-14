package server

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// CommandNames is the name of every command orch registers, in the order the help map lists them. Each one
// ships its help document, which doctor's help docs check declares against what is on disk.
func (s *DaemonState) CommandNames() []string {
	commands := orchd.CLI().Commands
	names := make([]string, 0, len(commands))
	for _, command := range commands {
		names = append(names, command.Name)
	}
	return names
}
