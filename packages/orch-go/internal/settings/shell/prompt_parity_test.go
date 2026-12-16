package shell_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
)

func TestSettingsShellPromptParity(t *testing.T) {
	const base = `{"schemaVersion":1,"runtime":"node","fleet":{"cross_space":false}}`
	parity.EachCall(t, parity.Calls(t, "scripts/parity/settings/shell/prompt.ts"), func(t *testing.T, call parity.Call) {
		focus := parity.Arg[string](t, call, 0)
		keys := parity.Arg[[]string](t, call, 1)
		changes := make([]json.RawMessage, 0)
		reg, err := settings.LoadRegistry()
		if err != nil {
			t.Fatal(err)
		}
		layers := layersOver(reg, base)
		layers.Prompts = func(_ context.Context, change orchd.PromptChange) (wire.PromptEntriesResult, error) {
			recorded, err := recordedPromptChange(change)
			if err != nil {
				return wire.PromptEntriesResult{}, err
			}
			changes = append(changes, recorded)
			return promptEntriesResult(), nil
		}
		result := driven(t, layers, &focus, keys, func(ctx context.Context, session *shell.Session) (any, error) {
			return nil, shell.XEditPrompt(ctx, session)
		})
		result["changes"] = changes
		parity.Same(t, call, result)
	})
}

func promptEntriesResult() wire.PromptEntriesResult {
	return wire.PromptEntriesResult{
		File: struct {
			Kind orchd.PromptEntriesResultFileKind `json:"kind"`
			Path string                            `json:"path"`
		}{Kind: orchd.PromptEntriesResultFileKindDefault, Path: "/orch/settings.json"},
		Entries: []string{"Never pass --model.", "Keep tests focused."},
	}
}

func recordedPromptChange(change orchd.PromptChange) (json.RawMessage, error) {
	variant, err := change.Variant()
	if err != nil {
		return nil, err
	}
	switch set := variant.(type) {
	case orchd.PromptChangeSet:
		return json.Marshal(struct {
			Kind  orchd.PromptChangeSetKind `json:"kind"`
			Value string                    `json:"value"`
			Base  string                    `json:"base"`
		}{Kind: set.Kind, Value: set.Value, Base: "<cwd>"})
	case orchd.PromptChangeAdd, orchd.PromptChangeClear, orchd.PromptChangeList, orchd.PromptChangeRemove:
		return json.Marshal(change)
	}
	return nil, fmt.Errorf("prompt change: unhandled variant %T", variant)
}
