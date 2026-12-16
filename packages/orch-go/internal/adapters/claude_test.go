package adapters_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClaudePluginParity(t *testing.T) {
	answers := claudePluginAnswers()
	for _, c := range parity.LiveCalls(t, "scripts/parity/adapters/claude-plugin.ts") {
		answer, known := answers[c.Fn]
		if !known {
			t.Fatalf("unknown parity function %s", c.Fn)
		}
		parity.Same(t, c, answer(t, c))
	}
}

// claudePluginAnswers maps each TypeScript function the parity script calls to the Go answer for one call.
func claudePluginAnswers() map[string]func(*testing.T, parity.Call) any {
	return map[string]func(*testing.T, parity.Call) any{
		"ClaudeSettingsPath": func(t *testing.T, c parity.Call) any {
			return adapters.XclaudeSettingsPath(parity.Arg[types.OrchDir](t, c, 0))
		},
		"ClaudeWorkerSettingsPath": func(t *testing.T, c parity.Call) any {
			return adapters.XclaudeWorkerSettingsPath(parity.Arg[string](t, c, 0), parity.Arg[string](t, c, 1))
		},
		"ClaudePluginDir": func(t *testing.T, c parity.Call) any {
			return adapters.XclaudePluginDir(parity.Arg[types.OrchDir](t, c, 0))
		},
		"ClaudeMarketplaceDir": func(t *testing.T, c parity.Call) any {
			return adapters.XclaudeMarketplaceDir(parity.Arg[types.OrchDir](t, c, 0))
		},
		"ClaudeMarketplaceFile": func(t *testing.T, c parity.Call) any {
			return adapters.XclaudeMarketplaceFile(parity.Arg[types.OrchDir](t, c, 0))
		},
		"ClaudeMarketplaceText":  func(t *testing.T, c parity.Call) any { return adapters.XclaudeMarketplaceText },
		"ClaudeUserSettingsPath": func(t *testing.T, c parity.Call) any { return adapters.XclaudeUserSettingsPath(os.Getenv) },
		"WithLeadPlugin": func(t *testing.T, c parity.Call) any {
			return adapters.XwithLeadPlugin(parity.Arg[adapters.UserSettings](t, c, 0), parity.Arg[types.OrchDir](t, c, 1))
		},
		"ClaudeModBundlePath": func(t *testing.T, c parity.Call) any {
			return adapters.XclaudeModBundlePath(parity.Arg[string](t, c, 0))
		},
		"ClaudePluginFiles": func(t *testing.T, c parity.Call) any {
			return adapters.XclaudePluginFiles(parity.Arg[types.OrchDir](t, c, 0), parity.Arg[types.OrchSettings](t, c, 1), parity.Arg[string](t, c, 2), parity.Arg[string](t, c, 3))
		},
	}
}

func TestClaudePluginPathsAndText(t *testing.T) {
	root := types.OrchDir("/tmp/orch")
	if got := adapters.XclaudeSettingsPath(root); got != filepath.Join("/tmp/orch", "claude", "settings.json") {
		t.Fatal(got)
	}
	if got := adapters.XclaudeWorkerSettingsPath("/a/settings.json", "abc"); got != "/a/settings.abc.json" {
		t.Fatal(got)
	}
	if got := adapters.XclaudePluginDir(root); got != "/tmp/orch/claude/plugin" {
		t.Fatal(got)
	}
	if got := adapters.XclaudeMarketplaceDir(root); got != "/tmp/orch/claude" {
		t.Fatal(got)
	}
	if got := adapters.XclaudeMarketplaceFile(root); got != "/tmp/orch/claude/.claude-plugin/marketplace.json" {
		t.Fatal(got)
	}
	if got := adapters.XclaudeModBundlePath("/pkg"); got != "/pkg/dist/extensions/claude-mod.js" {
		t.Fatal(got)
	}
	if got := adapters.XclaudeMarketplaceText; got == "" {
		t.Fatal("empty marketplace")
	}
}

func TestWithLeadPluginAndPluginFiles(t *testing.T) {
	settings := adapters.UserSettings{"enabledPlugins": json.RawMessage(`{"other":true}`)}
	result := adapters.XwithLeadPlugin(settings, types.OrchDir("/orch"))
	var plugins map[string]bool
	if err := json.Unmarshal(result["enabledPlugins"], &plugins); err != nil {
		t.Fatal(err)
	}
	if !plugins[adapters.XclaudePluginID] || !plugins["other"] {
		t.Fatalf("plugins: %#v", plugins)
	}
	if adapters.XclaudeUserSettingsPath(func(key string) string {
		if key == "HOME" {
			return "/home/test"
		}
		return ""
	}) != "/home/test/.claude/settings.json" {
		t.Fatal("user settings path")
	}
	files := adapters.XclaudePluginFiles(types.OrchDir("/orch"), types.OrchSettings{}, "1.0.0", "mod")
	if files[adapters.XclaudeModFile] != "mod" || len(files) != 3 {
		t.Fatalf("plugin files: %#v", files)
	}
}

func TestClaudeVersionParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/adapters/claude-version.ts") {
		bin := parity.Arg[string](t, c, 0)
		timeout := parity.Arg[int64](t, c, 1)
		dir := t.TempDir()
		binary := filepath.Join(dir, bin)
		if bin != "missing" {
			// The TypeScript script writes the file with the default mode, so it is not executable.
			if err := os.WriteFile(binary, []byte("fake"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		getenv := func(key string) string {
			if key == "PATH" {
				return dir
			}
			return ""
		}
		got := adapters.XinstalledBinaryVersion(getenv, bin, "linux", timeout, func(string, int64) (string, error) { return "Claude Code 2.3.4", nil })
		parity.Same(t, c, got)
	}
}

func TestClaudeVersionWithFakeRunner(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "claude")
	if err := os.WriteFile(binary, []byte("fake"), 0o755); err != nil {
		t.Fatal(err)
	}
	getenv := func(key string) string {
		if key == "PATH" {
			return dir
		}
		return ""
	}
	got := adapters.XinstalledBinaryVersion(getenv, "claude", "linux", 50, func(file string, _ int64) (string, error) {
		if file != binary {
			t.Fatalf("file %s", file)
		}
		return "Claude Code 2.3.4", nil
	})
	if got != orchd.Some("2.3.4") {
		t.Fatalf("version %v", got)
	}
}
