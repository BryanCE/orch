package terminal_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm/terminal"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type terminalParityExit struct{ code int }

func (e terminalParityExit) Error() string { return fmt.Sprintf("exit status %d", e.code) }
func (e terminalParityExit) ExitCode() int { return e.code }

func TestGarmTerminalParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/grants/garm/terminal.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			test := parity.Arg[struct {
				Verb string `json:"verb"`
				Mode string `json:"mode"`
			}](t, call, 0)
			commands := make([]map[string]any, 0, 1)
			runner := func(_ context.Context, command run.Command) ([]byte, error) {
				commands = append(commands, map[string]any{"args": command.Args, "input": command.Input})
				switch test.Mode {
				case "unstarted":
					return nil, errors.New("no such file")
				case "cancel":
					return nil, terminalParityExit{code: 3}
				case "exit":
					return nil, terminalParityExit{code: 4}
				default:
					return []byte(" signed output \n"), nil
				}
			}
			output, err := terminal.RunGuard(context.Background(), types.OrchDir("/orch"), test.Verb, types.GuardSigner{Kind: types.SignerKindPIN, KeyName: "primary"}, "payload", "/bin/garm", []string{"PATH=/bin"}, &bytes.Buffer{}, runner)
			got := map[string]any{"result": output, "commands": commands}
			if err != nil {
				message := strings.ReplaceAll(err.Error(), "/bin/garm", "<garm>")
				got = map[string]any{"error": message, "commands": commands}
			}
			parity.Same(t, call, got)
		})
	}
}
