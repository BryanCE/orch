package adapters

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestClaudePluginParity(t *testing.T) {
	for _, c := range parity.LiveCalls(t, "scripts/parity/adapters/claude-plugin.ts") {
		switch c.Fn {
		case "ClaudeSettingsPath":
			parity.Same(t, c, claudeSettingsPath(parity.Arg[types.OrchDir](t, c, 0)))
		case "ClaudeWorkerSettingsPath":
			parity.Same(t, c, claudeWorkerSettingsPath(parity.Arg[string](t, c, 0), parity.Arg[string](t, c, 1)))
		case "ClaudePluginDir":
			parity.Same(t, c, claudePluginDir(parity.Arg[types.OrchDir](t, c, 0)))
		case "ClaudeMarketplaceDir":
			parity.Same(t, c, claudeMarketplaceDir(parity.Arg[types.OrchDir](t, c, 0)))
		case "ClaudeMarketplaceFile":
			parity.Same(t, c, claudeMarketplaceFile(parity.Arg[types.OrchDir](t, c, 0)))
		case "ClaudeMarketplaceText":
			parity.Same(t, c, claudeMarketplaceText)
		case "ClaudeUserSettingsPath":
			parity.Same(t, c, claudeUserSettingsPath(os.Getenv))
		case "WithLeadPlugin":
			parity.Same(t, c, withLeadPlugin(parity.Arg[UserSettings](t, c, 0), parity.Arg[types.OrchDir](t, c, 1)))
		case "ClaudeModBundlePath":
			parity.Same(t, c, claudeModBundlePath(parity.Arg[string](t, c, 0)))
		case "ClaudePluginFiles":
			parity.Same(t, c, claudePluginFiles(parity.Arg[types.OrchDir](t, c, 0), parity.Arg[types.OrchSettings](t, c, 1), parity.Arg[string](t, c, 2), parity.Arg[string](t, c, 3)))
		default:
			t.Fatalf("unknown parity function %s", c.Fn)
		}
	}
}

func TestClaudePluginPathsAndText(t *testing.T) {
	root := types.OrchDir("/tmp/orch")
	if got := claudeSettingsPath(root); got != filepath.Join("/tmp/orch", "claude", "settings.json") {
		t.Fatal(got)
	}
	if got := claudeWorkerSettingsPath("/a/settings.json", "abc"); got != "/a/settings.abc.json" {
		t.Fatal(got)
	}
	if got := claudePluginDir(root); got != "/tmp/orch/claude/plugin" {
		t.Fatal(got)
	}
	if got := claudeMarketplaceDir(root); got != "/tmp/orch/claude" {
		t.Fatal(got)
	}
	if got := claudeMarketplaceFile(root); got != "/tmp/orch/claude/.claude-plugin/marketplace.json" {
		t.Fatal(got)
	}
	if got := claudeModBundlePath("/pkg"); got != "/pkg/dist/extensions/claude-mod.js" {
		t.Fatal(got)
	}
	if got := claudeMarketplaceText; got == "" {
		t.Fatal("empty marketplace")
	}
}

func TestWithLeadPluginAndPluginFiles(t *testing.T) {
	settings := UserSettings{"enabledPlugins": json.RawMessage(`{"other":true}`)}
	result := withLeadPlugin(settings, types.OrchDir("/orch"))
	var plugins map[string]bool
	if err := json.Unmarshal(result["enabledPlugins"], &plugins); err != nil {
		t.Fatal(err)
	}
	if !plugins[claudePluginID] || !plugins["other"] {
		t.Fatalf("plugins: %#v", plugins)
	}
	if claudeUserSettingsPath(func(key string) string {
		if key == "HOME" {
			return "/home/test"
		}
		return ""
	}) != "/home/test/.claude/settings.json" {
		t.Fatal("user settings path")
	}
	files := claudePluginFiles(types.OrchDir("/orch"), types.OrchSettings{}, "1.0.0", "mod")
	if files[claudeModFile] != "mod" || len(files) != 3 {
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
		got := installedBinaryVersion(&versionCache{}, getenv, bin, "linux", timeout, func(string, int64) (string, error) { return "Claude Code 2.3.4", nil })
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
	got := installedBinaryVersion(&versionCache{}, getenv, "claude", "linux", 50, func(file string, _ int64) (string, error) {
		if file != binary {
			t.Fatalf("file %s", file)
		}
		return "Claude Code 2.3.4", nil
	})
	if got != orchd.Some("2.3.4") {
		t.Fatalf("version %v", got)
	}
}
