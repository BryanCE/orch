package util

import (
	"path/filepath"
	"testing"
)

func TestSiblingOf(t *testing.T) {
	windowsBin := filepath.Join(`C:\bin`, "orchd-go.exe")
	cases := []struct {
		name       string
		executable string
		want       Binary
		expected   string
	}{
		{"daemon to orch", filepath.Join("/a", "orchd-go"), BinaryOrch, filepath.Join("/a", "orch-go")},
		{"orch to daemon", filepath.Join("/a", "orch-go"), BinaryOrchd, filepath.Join("/a", "orchd-go")},
		{"bare orch to ding", filepath.Join("/a", "orch"), BinaryDing, filepath.Join("/a", "orch-ding")},
		{"hook to orch", filepath.Join("/a", "orch-claude-hook-go"), BinaryOrch, filepath.Join("/a", "orch-go")},
		{"windows daemon to orch", windowsBin, BinaryOrch, filepath.Join(`C:\bin`, "orch-go.exe")},
		{"ding to codex notify", filepath.Join("/a", "orch-ding"), BinaryCodexNotify, filepath.Join("/a", "orch-codex-notify")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SiblingOf(tc.executable, tc.want)
			if err != nil {
				t.Fatalf("SiblingOf(%q, %q) error = %v", tc.executable, tc.want, err)
			}
			if got != tc.expected {
				t.Fatalf("SiblingOf(%q, %q) = %q, want %q", tc.executable, tc.want, got, tc.expected)
			}
		})
	}
}

func TestSiblingOfRejectsForeignBinary(t *testing.T) {
	_, err := SiblingOf(filepath.Join("/a", "python3"), BinaryOrch)
	if err == nil {
		t.Fatal("SiblingOf for python3 returned no error")
	}
	want := "python3 is not an orch binary, so its siblings cannot be found"
	if err.Error() != want {
		t.Fatalf("error = %q, want %q", err.Error(), want)
	}
}
