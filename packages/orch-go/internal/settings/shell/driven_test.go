package shell_test

import (
	"context"
	"testing"
	"unicode/utf8"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings/shell"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// settingsFile is the file every driven session edits, on both sides.
const settingsFile = types.SettingsFilePath("/orch/settings.json")

// scriptKey is the key a script names: a key name, or one character.
func scriptKey(key string) shell.Key {
	if key == "space" {
		return shell.Key{Name: "space", Char: " "}
	}
	if utf8.RuneCountInString(key) > 1 {
		return shell.Key{Name: key}
	}
	return shell.Key{Char: key}
}

// layersOver is layers over one in-memory global settings file, each write made at once. It is what
// the TypeScript layersOver of scripts/parity/settings/shell/driven.ts builds.
func layersOver(reg *settings.Registry, text string) shell.SettingsLayers {
	return shell.SettingsLayers{
		Registry: reg,
		Global:   settings.SettingsManagerOver(reg, settings.InMemorySettingsStorage(orchd.Some(text), settingsFile)),
		Save:     func(_ context.Context, write func() error) error { return write() },
		Prompts: func(context.Context, orchd.PromptChange) (wire.PromptEntriesResult, error) {
			return wire.PromptEntriesResult{}, nil
		},
	}
}

// driven runs one editor function on a session over layers, focused on the row focus names, with
// keys typed at it, and returns what the run left behind: what the TypeScript driven returns.
func driven(t *testing.T, layers shell.SettingsLayers, focus *string, keys []string, run func(ctx context.Context, session *shell.Session) (any, error)) map[string]any {
	t.Helper()
	typed := make([]shell.Key, len(keys))
	for i, key := range keys {
		typed[i] = scriptKey(key)
	}
	terminal := scripted(typed...)
	session, err := shell.XOpenSession(layers, shell.GlobalSaveMode{}, terminal)
	if err != nil {
		t.Fatal(err)
	}
	if focus != nil {
		index := -1
		for i, row := range session.State.Settings {
			if row.Spec.Key == *focus {
				index = i
			}
		}
		if index < 0 {
			t.Fatalf("no setting %s", *focus)
		}
		session.State.FocusedIndex = int64(index)
	}
	returned, runErr := run(t.Context(), session)
	var failure *string
	if runErr != nil {
		text := runErr.Error()
		failure = &text
	}
	current, err := layers.Global.Current()
	if err != nil {
		t.Fatal(err)
	}
	var focused *string
	if index := int(session.State.FocusedIndex); index >= 0 && index < len(session.State.Settings) {
		focused = &session.State.Settings[index].Spec.Key
	}
	return map[string]any{
		"returned":  returned,
		"error":     failure,
		"settings":  current,
		"focused":   focused,
		"filter":    session.Filter,
		"searching": session.Searching,
		"status":    session.Status,
		"quit":      session.Quit,
		"keysLeft":  len(terminal.keys),
	}
}
