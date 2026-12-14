// Package testenv keeps a test run apart from the session that starts it.
package testenv

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// Isolated is environ without the variables that tell a process who calls it: every plexer's (a name
// whose first word is a backend id, so a new plexer is covered with no edit here), every harness
// session's, and the launch key. A test that wants a caller sets those itself.
func Isolated(environ []string) []string {
	dropped := map[string]bool{orchd.LaunchEnv: true}
	for _, env := range orchd.SessionEnvs {
		for _, name := range []string{env.Marker, env.SessionID, env.SessionPID} {
			if name != "" {
				dropped[name] = true
			}
		}
	}
	plexers := map[string]bool{}
	for _, id := range orchd.BackendIdValues {
		plexers[strings.ToUpper(string(id))] = true
	}
	kept := make([]string, 0, len(environ))
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")
		word, _, _ := strings.Cut(name, "_")
		if !dropped[name] && !plexers[word] {
			kept = append(kept, entry)
		}
	}
	return kept
}
