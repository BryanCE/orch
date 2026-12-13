package server

import "github.com/BryanCE/orch/packages/orch-go/internal/commands"

// CommandNames is the name of every command orch registers, in the order the help map lists them. Each one
// ships its help document, which doctor's help docs check declares against what is on disk.
func (s *DaemonState) CommandNames() []string {
	names := make([]string, 0, len(commands.Commands))
	for _, spec := range commands.Commands {
		names = append(names, spec.Name)
	}
	return names
}
