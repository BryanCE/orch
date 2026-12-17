package commands_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordingLogger is a logger that keeps the events it was given.
type recordingLogger struct {
	types.Logger
	warned []string
}

func (l *recordingLogger) Warn(event string, _ ...types.LogField) {
	l.warned = append(l.warned, event)
}

func signingView(t *testing.T, text string) *orchd.SigningView {
	t.Helper()
	var view orchd.SigningView
	if err := json.Unmarshal([]byte(text), &view); err != nil {
		t.Fatal(err)
	}
	return &view
}

func TestKeyedIsNilForOrchAndUnchosen(t *testing.T) {
	if commands.Keyed(nil) != nil {
		t.Fatal("an unchosen signer is keyed")
	}
	if commands.Keyed(signingView(t, `{"kind":"orch"}`)) != nil {
		t.Fatal("orch's own grants are keyed")
	}
	signer := commands.Keyed(signingView(t, `{"kind":"pin","keyName":"main"}`))
	if signer == nil || signer.Kind != types.SignerKind("pin") || signer.KeyName != "main" {
		t.Fatalf("keyed = %+v", signer)
	}
}

func TestForgetReplacedRunsGarmForAReplacedKey(t *testing.T) {
	var calls [][]string
	runner := func(_ context.Context, command run.Command) ([]byte, error) {
		calls = append(calls, command.Args)
		return []byte("ok\n"), nil
	}
	services := types.DaemonClient{Logger: &recordingLogger{}, Getenv: func(string) string { return "" }, Environ: func() []string { return nil }}
	before := &types.GuardSigner{Kind: types.SignerKind("pin"), KeyName: "main"}
	commands.ForgetReplaced(context.Background(), services, before, nil, runner)
	if len(calls) != 1 || calls[0][0] != "forget" {
		t.Fatalf("garm calls = %v", calls)
	}
	commands.ForgetReplaced(context.Background(), services, before, before, runner)
	commands.ForgetReplaced(context.Background(), services, nil, before, runner)
	if len(calls) != 1 {
		t.Fatalf("a kept or absent key was forgotten: %v", calls)
	}
}
