package commands

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// recordingLogger is a logger that keeps the events it was given.
type recordingLogger struct {
	types.Logger
	warned []string
}

func (l *recordingLogger) Warn(event string, _ map[string]types.LogValue, _ *types.LogContext) {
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
	if keyed(nil) != nil {
		t.Fatal("an unchosen signer is keyed")
	}
	if keyed(signingView(t, `{"kind":"orch"}`)) != nil {
		t.Fatal("orch's own grants are keyed")
	}
	signer := keyed(signingView(t, `{"kind":"pin","keyName":"main"}`))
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
	services := types.DaemonClient{Logger: &recordingLogger{}}
	before := &types.GuardSigner{Kind: types.SignerKind("pin"), KeyName: "main"}
	forgetReplaced(context.Background(), services, before, nil, runner)
	if len(calls) != 1 || calls[0][0] != "forget" {
		t.Fatalf("garm calls = %v", calls)
	}
	forgetReplaced(context.Background(), services, before, before, runner)
	forgetReplaced(context.Background(), services, nil, before, runner)
	if len(calls) != 1 {
		t.Fatalf("a kept or absent key was forgotten: %v", calls)
	}
}

func TestGuardSignerOf(t *testing.T) {
	signer, err := guardSignerOf(map[string]any{"kind": "tpm", "keyName": "k"})
	if err != nil || signer.Kind != types.SignerKind("tpm") || signer.KeyName != "k" {
		t.Fatalf("guardSignerOf = %+v, %v", signer, err)
	}
}

func TestTextOrEmpty(t *testing.T) {
	text := "x"
	if textOrEmpty(&text) != "x" || textOrEmpty(nil) != "" {
		t.Fatal("textOrEmpty")
	}
}
