package terminal_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm/terminal"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestParity(t *testing.T) {
	for _, call := range parity.Calls(t, "scripts/parity/grants/garm.ts") {
		switch call.Fn {
		case "executableName":
			got := terminal.ExecutableName(parity.Arg[string](t, call, 0), runtime.GOOS)
			parity.Same(t, call, got)
		case "garmDir":
			got := terminal.GarmDir(parity.Arg[types.OrchDir](t, call, 0))
			parity.Same(t, call, got)
		default:
			t.Fatalf("unknown parity function %q", call.Fn)
		}
	}
}

type exitErr struct {
	code int
}

func (e exitErr) Error() string { return fmt.Sprintf("exit status %d", e.code) }
func (e exitErr) ExitCode() int { return e.code }

func TestGarmBinary(t *testing.T) {
	getenv := func(key string) string {
		if key == "ORCH_GARM_BINARY" {
			return "/custom/garm"
		}
		return ""
	}
	if got := terminal.GarmBinary(getenv, "/orch", "linux", "amd64"); got != "/custom/garm" {
		t.Fatalf("custom binary = %q", got)
	}
	if got := terminal.GarmBinary(func(string) string { return "" }, "/orch", "windows", "arm64"); got != filepath.Join("/orch", "dist", "garm", "garm-win32-arm64.exe") {
		t.Fatalf("shipped binary = %q", got)
	}
}

func TestGarmFileName(t *testing.T) {
	for _, test := range []struct {
		goos, goarch, want string
	}{
		{goos: "linux", goarch: "amd64", want: "garm-linux-x64"},
		{goos: "darwin", goarch: "arm64", want: "garm-darwin-arm64"},
		{goos: "windows", goarch: "amd64", want: "garm-win32-x64.exe"},
		{goos: "linux", goarch: "arm64", want: "garm-linux-arm64"},
		{goos: "linux", goarch: "386", want: "garm-linux-ia32"},
	} {
		if got := terminal.GarmFileName(test.goos, test.goarch); got != test.want {
			t.Fatalf("terminal.GarmFileName(%q, %q) = %q, want %q", test.goos, test.goarch, got, test.want)
		}
	}
}

func TestGarmEnv(t *testing.T) {
	got := terminal.GarmEnv([]string{"PATH=/bin", "GARM_DIR=/old", "HOME=/home/test"}, types.OrchDir("/orch"))
	want := []string{"PATH=/bin", "HOME=/home/test", "GARM_DIR=" + filepath.Join("/orch", "garm")}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("environment = %q, want %q", got, want)
	}
}

func TestRunGuardRecordsCommand(t *testing.T) {
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		return []byte(" signed output \n"), nil
	}}
	got, err := terminal.RunGuard(context.Background(), types.OrchDir("/orch"), "sign", types.GuardSigner{Kind: types.SignerKindPIN, KeyName: "primary"}, "payload", "/bin/garm", []string{"PATH=/bin"}, &bytes.Buffer{}, recorder.Run)
	if err != nil || got != "signed output" {
		t.Fatalf("terminal.RunGuard = %q, %v", got, err)
	}
	want := run.Recorded{Name: "/bin/garm", Args: []string{"sign", "--signer", "pin", "--key-name", "primary"}, Input: "payload"}
	if len(recorder.Calls) != 1 || fmt.Sprint(recorder.Calls[0]) != fmt.Sprint(want) {
		t.Fatalf("calls = %#v", recorder.Calls)
	}
}

func TestRunGuardErrors(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want string
	}{
		{name: "cancelled", err: exitErr{code: terminal.GuardCancelled}, want: "not approved: you did not sign."},
		{name: "refused", err: exitErr{code: 1}, want: "garm refused: its reason is above."},
		{name: "cannot run", err: errors.New("missing binary"), want: "orch cannot run its garm at /bin/garm: missing binary"},
	} {
		t.Run(test.name, func(t *testing.T) {
			runner := func(context.Context, run.Command) ([]byte, error) { return nil, test.err }
			_, err := terminal.RunGuard(context.Background(), types.OrchDir("/orch"), "sign", types.GuardSigner{}, "", "/bin/garm", nil, &bytes.Buffer{}, runner)
			if err == nil || err.Error() != test.want {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}
