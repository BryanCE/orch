package worktrees_test

import (
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ranCommand is one command a provider ran through its exec, as the TypeScript parity script records it.
type ranCommand struct {
	File      string   `json:"file"`
	Args      []string `json:"args"`
	TimeoutMs *int64   `json:"timeoutMs"`
}

// providerRun is what a parity case of a provider method returns: the value the method returned and the
// commands it ran.
type providerRun struct {
	Value    any          `json:"value"`
	Commands []ranCommand `json:"commands"`
}

// fakeExec answers every command with reply and records each command in ran. The reply THROW fails each
// command, as a tool that exits non-zero does.
func fakeExec(reply string, ran *[]ranCommand) types.WorktreeExec {
	return func(file string, args []string, timeoutMs *int64) (string, error) {
		*ran = append(*ran, ranCommand{File: file, Args: args, TimeoutMs: timeoutMs})
		if reply == "THROW" {
			return "", fmt.Errorf("%s failed", file)
		}
		return reply, nil
	}
}

// envWith returns an environment whose WORKTRUNK_BIN is override, or unset when override is nil, and whose
// other variables are the process's.
func envWith(override *string) func(string) string {
	return func(key string) string {
		if key != "WORKTRUNK_BIN" {
			return os.Getenv(key)
		}
		if override == nil {
			return ""
		}
		return *override
	}
}
