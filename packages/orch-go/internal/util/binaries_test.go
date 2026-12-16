package util_test

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"path/filepath"
	"testing"
)

func TestSiblingOf(t *testing.T) {
	windowsBin := filepath.Join(`C:\bin`, "orchd-go.exe")
	cases := []struct {
		name       string
		executable string
		want       util.Binary
		expected   string
	}{
		{"daemon to orch", filepath.Join("/a", "orchd-go"), util.BinaryOrch, filepath.Join("/a", "orch-go")},
		{"orch to daemon", filepath.Join("/a", "orch-go"), util.BinaryOrchd, filepath.Join("/a", "orchd-go")},
		{"bare orch to ding", filepath.Join("/a", "orch"), util.BinaryDing, filepath.Join("/a", "orch-ding")},
		{"hook to orch", filepath.Join("/a", "orch-claude-hook-go"), util.BinaryOrch, filepath.Join("/a", "orch-go")},
		{"windows daemon to orch", windowsBin, util.BinaryOrch, filepath.Join(`C:\bin`, "orch-go.exe")},
		{"ding to codex notify", filepath.Join("/a", "orch-ding"), util.BinaryCodexNotify, filepath.Join("/a", "orch-codex-notify")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := util.SiblingOf(tc.executable, tc.want)
			if err != nil {
				t.Fatalf("SiblingOf(%q, %q) error = %v", tc.executable, tc.want, err)
			}
			if got != tc.expected {
				t.Fatalf("SiblingOf(%q, %q) = %q, want %q", tc.executable, tc.want, got, tc.expected)
			}
		})
	}
}

func TestRunAsMakesSiblingAnswerForTheGivenExecutable(t *testing.T) {
	dir := t.TempDir()
	restore := util.RunAs(filepath.Join(dir, string(util.BinaryOrch)))
	defer restore()
	got, err := util.Sibling(util.BinaryDing)
	if err != nil {
		t.Fatalf("Sibling(BinaryDing) error = %v", err)
	}
	if want := filepath.Join(dir, string(util.BinaryDing)); got != want {
		t.Fatalf("Sibling(BinaryDing) = %q, want %q", got, want)
	}
}

func TestRunAsRestoresThePreviousExecutable(t *testing.T) {
	wantPath, wantErr := util.RunningExecutable()
	restore := util.RunAs(filepath.Join(t.TempDir(), string(util.BinaryOrch)))
	restore()
	gotPath, gotErr := util.RunningExecutable()
	if gotPath != wantPath || gotErr != wantErr {
		t.Fatalf("after restore runningExecutable() = (%q, %v), want (%q, %v)", gotPath, gotErr, wantPath, wantErr)
	}
}

func TestSiblingOfRejectsForeignBinary(t *testing.T) {
	_, err := util.SiblingOf(filepath.Join("/a", "python3"), util.BinaryOrch)
	if err == nil {
		t.Fatal("SiblingOf for python3 returned no error")
	}
	want := "python3 is not an orch binary, so its siblings cannot be found"
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
}
