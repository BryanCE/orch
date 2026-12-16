package worktrees_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ranCommand is one command a provider ran through its exec, as the TypeScript parity script records it.
type ranCommand struct {
	File      string   `json:"file"`
	Args      []string `json:"args"`
	TimeoutMs *int64   `json:"timeoutMs"`
}

// fakeExec records each command and reports a successful empty response.
func fakeExec(ran *[]ranCommand) types.WorktreeExec {
	return func(file string, args []string, timeoutMs *int64) (string, error) {
		*ran = append(*ran, ranCommand{File: file, Args: args, TimeoutMs: timeoutMs})
		return "", nil
	}
}
