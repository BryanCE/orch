package policy

import (
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
)

var fixedPathPattern = regexp.MustCompile(`(?:^|[` + js.SpaceClass + `"'=;(,])(?:[A-Za-z]:[\\/]|\\\\|~[\\/]|/[A-Za-z0-9_.-]+/)`)
var mountPathPattern = regexp.MustCompile(`^/mnt/([A-Za-z])(/.*)?$`)

// HasFixedPath reports whether a settings command carries an absolute path.
func HasFixedPath(command string) bool { return fixedPathPattern.MatchString(command) }

// FixedPathMessage tells the user to use the working-directory tokens.
const FixedPathMessage = "a command names no fixed directory; write {cwd} (or {wincwd} for a Windows tool) and orch fills in each agent's own directory"

// WindowsPath renders a directory in Windows form.
func WindowsPath(directory string, distro *string) string {
	match := mountPathPattern.FindStringSubmatch(directory)
	if match != nil {
		rest := `\`
		if match[2] != "" {
			rest = strings.ReplaceAll(match[2], "/", `\`)
		}
		return strings.ToUpper(match[1]) + ":" + rest
	}
	if strings.HasPrefix(directory, "/") && distro != nil && *distro != "" {
		return `\\wsl.localhost\` + *distro + strings.ReplaceAll(directory, "/", `\`)
	}
	return directory
}

// CommandIn replaces the working-directory tokens with the agent's directory.
func CommandIn(command, cwd string, distro *string) string {
	command = strings.ReplaceAll(command, "{cwd}", cwd)
	return strings.ReplaceAll(command, "{wincwd}", WindowsPath(cwd, distro))
}
