package launch_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/launch"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// stubShim is a shim role whose calls succeed; launch.PlanShimInstall only needs its presence.
type stubShim struct{}

func (stubShim) InstallShim(types.OrchDir, types.OrchSettings, types.Logger, *types.ShimInstallOpts) error {
	return nil
}

func (stubShim) DiagnoseShim(types.OrchDir, types.OrchSettings, types.Logger) (types.CheckResult, error) {
	return types.CheckResult{}, nil
}

func TestSetupParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/setup.ts") {
		switch c.Fn {
		case "PlanShimInstall":
			adapter := types.AgentAdapter{Id: orchd.AdapterId(parity.Arg[string](t, c, 0))}
			if parity.Arg[bool](t, c, 1) {
				adapter.Shim = stubShim{}
			}
			plan := launch.PlanShimInstall(adapter)
			if plan.Role != nil {
				parity.Same(t, c, map[string]string{"outcome": "invoke"})
			} else {
				parity.Same(t, c, plan.Answer)
			}
		default:
			t.Fatalf("no Go port for %s", c.Fn)
		}
	}
}

func TestPresenceLine(t *testing.T) {
	if got := launch.PresenceLine(true, "claude", "/bin/claude"); got != "  ok      claude  (/bin/claude)" {
		t.Fatalf("found line %q", got)
	}
	if got := launch.PresenceLine(false, "pi", ""); got != "  MISSING pi" {
		t.Fatalf("missing line %q", got)
	}
}

// wiredLabel is how LinkBin wired a bin, from the line it printed: "copy" for a copy, else "link".
func wiredLabel(line string) string {
	if strings.HasSuffix(line, "(copy)") {
		return "copy"
	}
	return "link"
}

// wiredAs is how dest is wired: "link" for a symlink, "copy" for a file.
func wiredAs(t *testing.T, dest string) string {
	t.Helper()
	info, err := os.Lstat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "link"
	}
	return "copy"
}

// readsBin fails the test unless dest reads as the bin src holds.
func readsBin(t *testing.T, dest string) {
	t.Helper()
	if contents, err := os.ReadFile(dest); err != nil || string(contents) != "bin" {
		t.Fatalf("contents %q, %v", contents, err)
	}
}

func TestLinkBinLinksThenCopies(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "orch.js")
	if err := os.WriteFile(src, []byte("bin"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "bin", "orch")
	var lines []string
	say := func(line string) { lines = append(lines, line) }

	if err := launch.LinkBin(src, dest, false, say); err != nil {
		t.Fatal(err)
	}
	if wired := wiredAs(t, dest); wiredLabel(lines[0]) != wired {
		t.Fatalf("LinkBin printed %q for a %s", lines[0], wired)
	}
	readsBin(t, dest)
	if err := launch.LinkBin(src, dest, true, say); err != nil {
		t.Fatal(err)
	}
	if wiredAs(t, dest) != "copy" {
		t.Fatal("copy mode left a link")
	}
	readsBin(t, dest)
	if len(lines) != 2 || wiredLabel(lines[1]) != "copy" {
		t.Fatalf("lines %q", lines)
	}
}

func TestCopyTreeCopiesNestedFiles(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := os.MkdirAll(filepath.Join(src, "inner"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "inner", "file.txt"), []byte("nested"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(dir, "dest")
	if err := util.CopyTree(src, dest); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(dest, "inner", "file.txt")); err != nil || string(data) != "nested" {
		t.Fatalf("copied file %q, %v", data, err)
	}
}

func TestRunInstallRecordsTheCommand(t *testing.T) {
	recorder := &run.Recorder{}
	logger := logtest.NewRecorder()
	var lines []string
	launch.RunInstall(launch.HostFacts{Os: orchd.HostOsLinux}, context.Background(), logger, "bun", "echo hi", func(line string) { lines = append(lines, line) }, recorder.Run)
	shell, args := launch.InstallShell(launch.HostFacts{Os: orchd.HostOsLinux}, "echo hi")
	if len(recorder.Calls) != 1 || recorder.Calls[0].Name != shell || strings.Join(recorder.Calls[0].Args, " ") != strings.Join(args, " ") {
		t.Fatalf("recorded %+v", recorder.Calls)
	}
	if warnings := logger.Events(types.LogLevelWarn); len(warnings) != 0 || len(lines) != 1 {
		t.Fatalf("success warned %q or printed %q", warnings, lines)
	}
}

func TestRunInstallFailureNamesTheCommand(t *testing.T) {
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) { return nil, errors.New("exit 1") }}
	logger := logtest.NewRecorder()
	var lines []string
	launch.RunInstall(launch.HostFacts{Os: orchd.HostOsLinux}, context.Background(), logger, "bun", "install-bun", func(line string) { lines = append(lines, line) }, recorder.Run)
	if warnings := logger.Events(types.LogLevelWarn); len(warnings) != 1 || warnings[0] != "setup.install-failed" {
		t.Fatalf("warnings %q", warnings)
	}
	if len(lines) != 2 || !strings.Contains(lines[1], "run manually: install-bun") {
		t.Fatalf("lines %q", lines)
	}
}
