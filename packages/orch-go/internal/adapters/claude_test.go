package adapters_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// claudePluginAnswers maps each TypeScript function the parity script calls to the Go answer for one call.

func TestClaudePluginPathsAndText(t *testing.T) {
	root := types.OrchDir(filepath.Join(string(filepath.Separator)+"tmp", "orch"))
	if got := adapters.XclaudeSettingsPath(root); got != filepath.Join(string(root), "claude", "settings.json") {
		t.Fatal(got)
	}
	if got := adapters.XclaudeWorkerSettingsPath(filepath.Join(string(filepath.Separator), "a", "settings.json"), "abc"); got != filepath.Join(string(filepath.Separator), "a", "settings.abc.json") {
		t.Fatal(got)
	}
	if got := adapters.XclaudePluginDir(root); got != filepath.Join(string(root), "claude", "plugin") {
		t.Fatal(got)
	}
	if got := adapters.XclaudeMarketplaceDir(root); got != filepath.Join(string(root), "claude") {
		t.Fatal(got)
	}
	if got := adapters.XclaudeMarketplaceFile(root); got != filepath.Join(string(root), "claude", ".claude-plugin", "marketplace.json") {
		t.Fatal(got)
	}
	if got := adapters.XclaudeModBundlePath(filepath.Join(string(filepath.Separator), "pkg")); got != filepath.Join(string(filepath.Separator), "pkg", "dist", "extensions", "claude-mod.js") {
		t.Fatal(got)
	}
	if got := adapters.XclaudeMarketplaceText; got == "" {
		t.Fatal("empty marketplace")
	}
}

func TestWithLeadPluginAndPluginFiles(t *testing.T) {
	settings := adapters.UserSettings{"enabledPlugins": json.RawMessage(`{"other":true}`)}
	result := adapters.XwithLeadPlugin(settings, types.OrchDir(filepath.Join(string(filepath.Separator), "orch")))
	var plugins map[string]bool
	if err := json.Unmarshal(result["enabledPlugins"], &plugins); err != nil {
		t.Fatal(err)
	}
	if !plugins[adapters.XclaudePluginID] || !plugins["other"] {
		t.Fatalf("plugins: %#v", plugins)
	}
	if adapters.XclaudeUserSettingsPath(func(key string) string {
		if key == "HOME" {
			return filepath.Join(string(filepath.Separator), "home", "test")
		}
		return ""
	}) != filepath.Join(string(filepath.Separator), "home", "test", ".claude", "settings.json") {
		t.Fatal("user settings path")
	}
	files := adapters.XclaudePluginFiles(types.OrchDir("/orch"), types.OrchSettings{}, "1.0.0", "mod")
	if files[adapters.XclaudeModFile] != "mod" || len(files) != 3 {
		t.Fatalf("plugin files: %#v", files)
	}
}

// The TypeScript script writes the file with the default mode, so it is not executable.

func TestClaudeVersionWithFakeRunner(t *testing.T) {
	dir := t.TempDir()
	bin, hostOS := "claude", runtime.GOOS
	for _, name := range []string{"claude", "claude.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("fake"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	getenv := func(key string) string {
		if key == "PATH" {
			return dir
		}
		return ""
	}
	got := adapters.XinstalledBinaryVersion(context.Background(), getenv, bin, hostOS, 50, func(_ context.Context, file string, _ int64) (string, error) {
		if filepath.Dir(file) != dir || (filepath.Base(file) != "claude" && filepath.Base(file) != "claude.exe") {
			t.Fatalf("file %s", file)
		}
		return "Claude Code 2.3.4", nil
	})
	if got != orchd.Some("2.3.4") {
		t.Fatalf("version %v", got)
	}
}
