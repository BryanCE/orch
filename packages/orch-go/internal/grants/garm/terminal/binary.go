// Package terminal starts garm on the human's terminal, to ask the human for the PIN.
package terminal

import (
	"path/filepath"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ExecutableName returns the file a program named base is on this platform: Windows names it with .exe.
func ExecutableName(base, goos string) string {
	if goos == "windows" {
		return base + ".exe"
	}
	return base
}

// GarmBinary returns the garm orch runs: ORCH_GARM_BINARY, else the one orch ships for this platform.
func GarmBinary(getenv func(string) string, packageRoot, goos, goarch string) string {
	named := getenv("ORCH_GARM_BINARY")
	if named != "" {
		return named
	}
	return filepath.Join(packageRoot, "dist", "garm", ExecutableName("garm-"+goos+"-"+goarch, goos))
}

// GarmDir returns the folder garm keeps its history and the pin signer's sealed key in, for this orch dir.
func GarmDir(orchDir types.OrchDir) string {
	return filepath.Join(string(orchDir), "garm")
}

// GarmEnv returns the environment orch runs garm in: this one, with garm's folder set to this orch dir's.
func GarmEnv(environment []string, orchDir types.OrchDir) []string {
	out := make([]string, 0, len(environment)+1)
	for _, entry := range environment {
		if !strings.HasPrefix(entry, "GARM_DIR=") {
			out = append(out, entry)
		}
	}
	return append(out, "GARM_DIR="+GarmDir(orchDir))
}
