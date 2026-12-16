package garm_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm"
	"os/exec"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestGarmIndexParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/grants/garm/index.ts") {
		t.Run(call.Fn+fmt.Sprint(call.Args), func(t *testing.T) {
			test := parity.Arg[struct {
				Method string `json:"method"`
				Mode   string `json:"mode"`
			}](t, call, 0)
			commands := make([]map[string]any, 0)
			runner := garmParityRunner(test.Mode, &commands)
			settings := types.GrantSettings{KeyName: "primary", ChallengeTTLMS: 1000, CallTimeoutMS: 1000, ApprovalTTLMS: 500}
			guard := garm.GarmOf(types.OrchDir("/orch"), settings, "/bin/garm", []string{"PATH=/bin"}, runner)
			action := types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"cmd": "ls"}}
			result, err := callGarmMethod(t, guard, test.Method, action)
			got := garmParityOutcome(test.Method, test.Mode, result, err, commands)
			parity.Same(t, call, got)
		})
	}
}

// garmParityRunner stands in for the garm binary. It records each command it is given and answers as the mode says.
func garmParityRunner(mode string, commands *[]map[string]any) run.Runner {
	return func(_ context.Context, command run.Command) ([]byte, error) {
		var input map[string]any
		var request struct {
			Op string `json:"op"`
		}
		if err := json.Unmarshal([]byte(command.Input), &input); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(command.Input), &request); err != nil {
			return nil, err
		}
		*commands = append(*commands, map[string]any{"args": command.Args, "input": input})
		switch mode {
		case "unstarted":
			return nil, errors.New("no such file")
		case "exit":
			return nil, &exec.ExitError{Stderr: []byte("pin wrong")}
		case "refused":
			return []byte(`{"refused":{"code":"not-approved","message":"nobody signed"}}`), nil
		case "shape":
			return []byte(`{"ok":"wrong shape"}`), nil
		}
		replies := map[string]any{
			"state": map[string]any{"signing": nil}, "pending": map[string]any{"requests": []any{}},
			"request": map[string]any{"request": map[string]any{"id": "r1", "action": map[string]any{"kind": "command.run", "params": map[string]string{"cmd": "ls"}}, "by": nil, "at": 5}, "new": true},
			"admit":   map[string]any{"granted": true}, "spend": map[string]any{"spent": true},
			"approve": map[string]any{"id": "r1", "expires": 500}, "deny": map[string]any{"id": "r1"},
			"challenge":      map[string]any{"id": "r1", "nonce": "n1", "action": map[string]any{"kind": "command.run", "params": map[string]string{"cmd": "ls"}}, "expires": 500, "signer": map[string]any{"signer": "pin", "key_name": "primary"}},
			"approve-signed": map[string]any{"id": "r1", "expires": 500}, "set-signing": map[string]any{"state": "ready", "key_name": "primary"},
		}
		return json.Marshal(map[string]any{"ok": replies[request.Op]})
	}
}

// callGarmMethod calls the Garm method that the parity case names.
func callGarmMethod(t *testing.T, guard garm.Garm, method string, action types.GrantAction) (any, error) {
	ctx := context.Background()
	switch method {
	case "Signing":
		return guard.Signing(ctx)
	case "Pending":
		return guard.Pending(ctx)
	case "Request":
		return guard.Request(ctx, action, orchd.Optional[string]{}, true)
	case "Gate":
		return guard.Gate(ctx, action, orchd.Optional[string]{})
	case "Spend":
		return guard.Spend(ctx, action, orchd.Optional[string]{})
	case "Approve":
		return guard.Approve(ctx, "r1")
	case "Deny":
		return nil, guard.Deny(ctx, "r1")
	case "Challenge":
		return guard.Challenge(ctx, "r1")
	case "ApproveSigned":
		return guard.ApproveSigned(ctx, "r1", "n1", "sig")
	case "SetSigning":
		return guard.SetSigning(ctx, "off", nil)
	default:
		t.Fatalf("unknown method %q", method)
		return nil, nil
	}
}

// garmParityOutcome shapes what one call returned into the value the recorded case compares.
func garmParityOutcome(method, mode string, result any, err error, commands []map[string]any) map[string]any {
	if err != nil {
		message := strings.ReplaceAll(err.Error(), "/bin/garm", "<garm>")
		if mode == "shape" {
			message = "wrong shape"
		}
		return map[string]any{"error": message, "commands": commands}
	}
	if method == "Deny" {
		return map[string]any{"commands": commands}
	}
	return map[string]any{"result": result, "commands": commands}
}
