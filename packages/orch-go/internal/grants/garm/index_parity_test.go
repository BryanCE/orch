package garm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
			runner := func(_ context.Context, command run.Command) ([]byte, error) {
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
				commands = append(commands, map[string]any{"args": command.Args, "input": input})
				switch test.Mode {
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
			settings := types.GrantSettings{KeyName: "primary", ChallengeTTLMS: 1000, CallTimeoutMS: 1000, ApprovalTTLMS: 500}
			garm := GarmOf(types.OrchDir("/orch"), settings, "/bin/garm", []string{"PATH=/bin"}, runner)
			action := types.GrantAction{Kind: types.GrantKindCommandRun, Params: map[string]string{"cmd": "ls"}}
			var result any
			var err error
			switch test.Method {
			case "Signing":
				result, err = garm.Signing(context.Background())
			case "Pending":
				result, err = garm.Pending(context.Background())
			case "Request":
				result, err = garm.Request(context.Background(), action, orchd.Optional[string]{}, true)
			case "Gate":
				result, err = garm.Gate(context.Background(), action, orchd.Optional[string]{})
			case "Spend":
				result, err = garm.Spend(context.Background(), action, orchd.Optional[string]{})
			case "Approve":
				result, err = garm.Approve(context.Background(), "r1")
			case "Deny":
				err = garm.Deny(context.Background(), "r1")
			case "Challenge":
				result, err = garm.Challenge(context.Background(), "r1")
			case "ApproveSigned":
				result, err = garm.ApproveSigned(context.Background(), "r1", "n1", "sig")
			case "SetSigning":
				result, err = garm.SetSigning(context.Background(), "off", nil)
			default:
				t.Fatalf("unknown method %q", test.Method)
			}
			got := map[string]any{"result": result, "commands": commands}
			if err != nil {
				message := strings.ReplaceAll(err.Error(), "/bin/garm", "<garm>")
				if test.Mode == "shape" {
					message = "wrong shape"
				}
				got = map[string]any{"error": message, "commands": commands}
			} else if test.Method == "Deny" {
				got = map[string]any{"commands": commands}
			}
			parity.Same(t, call, got)
		})
	}
}
