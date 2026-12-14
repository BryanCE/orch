package shared

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// PlexerEnv is an environment to read plexer markers from: a process's own, or a caller's forwarded set.
type PlexerEnv map[string]string

// PlexerEnvMarkers returns the plexer-owned env vars set in env, raw, for a claim to carry to orchd.
func PlexerEnvMarkers(env PlexerEnv) map[string]string {
	markers := make(map[string]string)
	var prefixes []string
	for _, id := range orchd.BackendIdValues {
		if types.IsPlexer(id) {
			prefixes = append(prefixes, strings.ToUpper(string(id)))
		}
	}
	for name, value := range env {
		for _, prefix := range prefixes {
			if name == prefix || strings.HasPrefix(name, prefix+"_") {
				markers[name] = value
				break
			}
		}
	}
	return markers
}
