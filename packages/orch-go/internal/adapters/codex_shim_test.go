package adapters

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// warningLog records the name of each warning.
type warningLog struct {
	types.Logger
	warnings []string
}

func (log *warningLog) Warn(event string, _ map[string]types.LogValue, _ *types.LogContext) {
	log.warnings = append(log.warnings, event)
}

// codexInstall is a codex home that does not exist yet, beside an install whose notify binary is at shim.
func codexInstall(t *testing.T) (getenv func(string) string, configPath, shim string) {
	t.Helper()
	home := filepath.Join(t.TempDir(), "codex")
	shim = filepath.Join(stubSibling(t), "orch-codex-notify")
	getenv = func(name string) string {
		if name == "CODEX_HOME" {
			return home
		}
		return ""
	}
	return getenv, filepath.Join(home, "config.toml"), shim
}

func installedCodexNotify(t *testing.T, getenv func(string) string) (string, []string) {
	t.Helper()
	var out bytes.Buffer
	log := &warningLog{}
	if err := installCodexNotifyShim(getenv, &out, log); err != nil {
		t.Fatal(err)
	}
	return out.String(), log.warnings
}

func TestInstallCodexNotifyShimWritesTheNotifyKeyOnce(t *testing.T) {
	getenv, configPath, shim := codexInstall(t)
	writeTestFile(t, shim, "")
	out, warnings := installedCodexNotify(t, getenv)
	if want := "Codex notify: added in " + configPath + "\n"; out != want || len(warnings) != 0 {
		t.Fatalf("first install printed %q with warnings %v, want %q", out, warnings, want)
	}
	written, err := os.ReadFile(configPath)
	if want := `notify = ["` + shim + `"]` + "\n"; err != nil || string(written) != want {
		t.Fatalf("config = %q, %v, want %q", written, err, want)
	}
	out, _ = installedCodexNotify(t, getenv)
	if want := "Codex notify: already configured in " + configPath + "\n"; out != want {
		t.Fatalf("second install printed %q, want %q", out, want)
	}
}

func TestInstallCodexNotifyShimReplacesAnOlderOrchValueAndKeepsOtherKeys(t *testing.T) {
	getenv, configPath, shim := codexInstall(t)
	writeTestFile(t, shim, "")
	writeTestFile(t, configPath, "model = \"o3\"\nnotify = [\"node\", \"/old/dist/scripts/codex-notify.js\"]\n\n[profiles.a]\nnotify = 1\n")
	out, _ := installedCodexNotify(t, getenv)
	if want := "Codex notify: updated in " + configPath + "\n"; out != want {
		t.Fatalf("install printed %q, want %q", out, want)
	}
	written, _ := os.ReadFile(configPath)
	if want := "model = \"o3\"\nnotify = [\"" + shim + "\"]\n\n[profiles.a]\nnotify = 1\n"; string(written) != want {
		t.Fatalf("config = %q, want %q", written, want)
	}
}

func TestInstallCodexNotifyShimLeavesAForeignOrUnreadableKey(t *testing.T) {
	for name, held := range map[string]struct{ config, warning, printed string }{
		"foreign":   {"notify = [\"terminal-notifier\"]\n", "codex.notify-foreign", "already has a non-orch notify program ([\"terminal-notifier\"]); leaving it"},
		"ambiguous": {"notify = [\"a\"]\nnotify = [\"b\"]\n", "codex.notify-config-ambiguous", "could not read the top-level notify key"},
	} {
		t.Run(name, func(t *testing.T) {
			getenv, configPath, shim := codexInstall(t)
			writeTestFile(t, shim, "")
			writeTestFile(t, configPath, held.config)
			out, warnings := installedCodexNotify(t, getenv)
			if !strings.Contains(out, held.printed) || !slices.Equal(warnings, []string{held.warning}) {
				t.Fatalf("install printed %q with warnings %v", out, warnings)
			}
			if kept, _ := os.ReadFile(configPath); string(kept) != held.config {
				t.Fatalf("config changed to %q", kept)
			}
		})
	}
}

func TestInstallCodexNotifyShimNamesTheReinstallWhenTheBinaryIsMissing(t *testing.T) {
	previousName, previousVersion := buildstamp.PackageName, buildstamp.PackageVersion
	t.Cleanup(func() { buildstamp.PackageName, buildstamp.PackageVersion = previousName, previousVersion })
	buildstamp.PackageName, buildstamp.PackageVersion = "@bryance/orch", "0.0.0"
	getenv, configPath, shim := codexInstall(t)
	out, warnings := installedCodexNotify(t, getenv)
	want := "Codex notify: added in " + configPath + "\n  warning: " + shim + " is missing from the install; fix: npm install -g @bryance/orch\n"
	if out != want || !slices.Equal(warnings, []string{"codex.shim-missing"}) {
		t.Fatalf("install printed %q with warnings %v, want %q", out, warnings, want)
	}
}

func TestDiagnoseCodexNotifyShimReadsWhatInstallWrote(t *testing.T) {
	getenv, configPath, shim := codexInstall(t)
	writeTestFile(t, shim, "")
	reinstall := types.FixDescriptor{Description: "register orch's codex notify shim", Apply: func() error {
		return installCodexNotifyShim(getenv, &bytes.Buffer{}, &warningLog{})
	}}
	diagnosed := func() types.CheckResult {
		t.Helper()
		check, err := diagnoseCodexNotifyShim(getenv, reinstall)
		if err != nil || check.ID != "codex-notify" || check.Label != "Codex notify shim" {
			t.Fatalf("diagnose = %+v, %v", check, err)
		}
		return check
	}
	missing := diagnosed()
	if missing.Status != types.CheckStatusWarn || missing.Detail != "missing "+configPath || missing.Fix == nil {
		t.Fatalf("no config file diagnosed as %+v", missing)
	}
	writeTestFile(t, configPath, "model = \"o3\"\n")
	if keyless := diagnosed(); keyless.Status != types.CheckStatusWarn || keyless.Detail != "missing notify in "+configPath || keyless.Fix == nil {
		t.Fatalf("a config with no notify key diagnosed as %+v", keyless)
	}
	writeTestFile(t, configPath, "  notify = [\"terminal-notifier\"]\n")
	if foreign := diagnosed(); foreign.Status != types.CheckStatusWarn || foreign.Detail != "foreign notify in "+configPath+"; orch notify is disabled" || foreign.Fix != nil {
		t.Fatalf("a foreign notify diagnosed as %+v", foreign)
	}
	if err := os.Remove(configPath); err != nil {
		t.Fatal(err)
	}
	if err := missing.Fix.Apply(); err != nil {
		t.Fatal(err)
	}
	if current := diagnosed(); current.Status != types.CheckStatusOk || current.Detail != "Codex notify shim is current ("+shim+")" {
		t.Fatalf("an installed notify diagnosed as %+v", current)
	}
}

func TestCodexAdapterShimRoleInstallsAndDiagnosesInCodexHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CODEX_HOME", filepath.Join(home, "codex"))
	shim := filepath.Join(stubSibling(t), "orch-codex-notify")
	writeTestFile(t, shim, "")
	adapter := &CodexAdapter{}
	before, err := adapter.DiagnoseShim("", types.OrchSettings{}, &warningLog{})
	if err != nil || before.Status != types.CheckStatusWarn || before.Fix == nil {
		t.Fatalf("diagnose before install = %+v, %v", before, err)
	}
	if err := before.Fix.Apply(); err != nil {
		t.Fatal(err)
	}
	written, err := os.ReadFile(filepath.Join(home, "codex", "config.toml"))
	if want := `notify = ["` + shim + `"]` + "\n"; err != nil || string(written) != want {
		t.Fatalf("config = %q, %v, want %q", written, err, want)
	}
	after, err := adapter.DiagnoseShim("", types.OrchSettings{}, &warningLog{})
	if err != nil || after.Status != types.CheckStatusOk {
		t.Fatalf("diagnose after install = %+v, %v", after, err)
	}
}
