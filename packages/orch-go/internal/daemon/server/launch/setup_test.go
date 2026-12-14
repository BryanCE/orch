package launch

import (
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

// stubShim is a shim role whose calls succeed; PlanShimInstall only needs its presence.
type stubShim struct{}

func (stubShim) InstallShim(types.OrchDir, types.OrchSettings, types.Logger, *types.ShimInstallOpts) error {
	return nil
}

func (stubShim) DiagnoseShim(types.OrchDir, types.OrchSettings, types.Logger) (types.CheckResult, error) {
	return types.CheckResult{}, nil
}

// fakeLogger records the event names it is asked to warn about.
type fakeLogger struct {
	warnings []string
}

func (l *fakeLogger) SetLevel(types.LogLevel) {}

func (l *fakeLogger) ForCorrelation(string) types.Logger { return l }

func (l *fakeLogger) ForAgent(string) types.Logger { return l }

func (l *fakeLogger) Error(string, map[string]types.LogValue, *types.LogContext) {}

func (l *fakeLogger) Warn(event string, _ map[string]types.LogValue, _ *types.LogContext) {
	l.warnings = append(l.warnings, event)
}

func (l *fakeLogger) Info(string, map[string]types.LogValue, *types.LogContext) {}

func (l *fakeLogger) Debug(string, map[string]types.LogValue, *types.LogContext) {}

func (l *fakeLogger) Trace(string, map[string]types.LogValue, *types.LogContext) {}

func TestSetupParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/setup.ts") {
		switch c.Fn {
		case "PlanShimInstall":
			adapter := types.AgentAdapter{Id: orchd.AdapterId(parity.Arg[string](t, c, 0))}
			if parity.Arg[bool](t, c, 1) {
				adapter.Shim = stubShim{}
			}
			role, answer := PlanShimInstall(adapter)
			if role != nil {
				parity.Same(t, c, map[string]string{"outcome": "invoke"})
			} else {
				parity.Same(t, c, answer)
			}
		default:
			t.Fatalf("no Go port for %s", c.Fn)
		}
	}
}

func TestPresenceLine(t *testing.T) {
	if got := presenceLine(true, "claude", "/bin/claude"); got != "  ok      claude  (/bin/claude)" {
		t.Fatalf("found line %q", got)
	}
	if got := presenceLine(false, "pi", ""); got != "  MISSING pi" {
		t.Fatalf("missing line %q", got)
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

	if err := linkBin(src, dest, false, say); err != nil {
		t.Fatal(err)
	}
	if target, err := os.Readlink(dest); err != nil || target != src {
		t.Fatalf("link target %q, %v", target, err)
	}
	if err := linkBin(src, dest, true, say); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(dest)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("copy mode left a link: %v %v", info, err)
	}
	if data, err := os.ReadFile(dest); err != nil || string(data) != "bin" {
		t.Fatalf("copy contents %q, %v", data, err)
	}
	if len(lines) != 2 || !strings.HasSuffix(lines[1], "(copy)") {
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
	logger := &fakeLogger{}
	var lines []string
	runInstall(context.Background(), logger, "bun", "echo hi", func(line string) { lines = append(lines, line) }, recorder.Run)
	shell, args := installShell("echo hi")
	if len(recorder.Calls) != 1 || recorder.Calls[0].Name != shell || strings.Join(recorder.Calls[0].Args, " ") != strings.Join(args, " ") {
		t.Fatalf("recorded %+v", recorder.Calls)
	}
	if len(logger.warnings) != 0 || len(lines) != 1 {
		t.Fatalf("success warned %q or printed %q", logger.warnings, lines)
	}
}

func TestRunInstallFailureNamesTheCommand(t *testing.T) {
	recorder := &run.Recorder{Reply: func(run.Command) ([]byte, error) { return nil, errors.New("exit 1") }}
	logger := &fakeLogger{}
	var lines []string
	runInstall(context.Background(), logger, "bun", "install-bun", func(line string) { lines = append(lines, line) }, recorder.Run)
	if len(logger.warnings) != 1 || logger.warnings[0] != "setup.install-failed" {
		t.Fatalf("warnings %q", logger.warnings)
	}
	if len(lines) != 2 || !strings.Contains(lines[1], "run manually: install-bun") {
		t.Fatalf("lines %q", lines)
	}
}
