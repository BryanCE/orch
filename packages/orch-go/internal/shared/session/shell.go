package session

import (
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// ShellCommand returns argv as one line of dialect, each argument quoted for it.
func ShellCommand(dialect types.ShellDialect, argv []string) string {
	if dialect == types.ShellDialectPosix {
		return util.ShellLine(argv)
	}
	quoted := make([]string, len(argv))
	for i, value := range argv {
		quoted[i] = cmdQuote(value)
	}
	return strings.Join(quoted, " ")
}

func cmdQuote(value string) string { return `"` + strings.ReplaceAll(value, `"`, `""`) + `"` }

// ShellLaunchLine returns the line that starts argv in a shell that is already running, with env set and each name in unset removed.
func ShellLaunchLine(dialect types.ShellDialect, argv []string, env map[string]string, unset []string) string {
	removed := make([]string, 0, len(unset))
	for _, name := range unset {
		if _, ok := env[name]; !ok {
			removed = append(removed, name)
		}
	}
	if dialect == types.ShellDialectCmd {
		sets := make([]string, 0, len(removed)+len(env))
		for _, name := range removed {
			sets = append(sets, `set "`+name+`="`)
		}
		for name, value := range env {
			sets = append(sets, `set "`+name+`=`+value+`"`)
		}
		sets = append(sets, ShellCommand(dialect, argv))
		return strings.Join(sets, " & ")
	}
	parts := []string{"env"}
	for _, name := range removed {
		parts = append(parts, "-u", name)
	}
	for name, value := range env {
		parts = append(parts, name+"="+util.ShellQuote(value))
	}
	parts = append(parts, util.ShellLine(argv))
	return strings.Join(parts, " ")
}
