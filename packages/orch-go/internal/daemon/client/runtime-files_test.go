package client_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
)

// The script sets ORCH_DAEMON_DISCOVERY_DIR to the empty string and XDG_RUNTIME_DIR to a root.

func TestReadPortPath(t *testing.T) {
	for _, test := range []struct {
		input string
		want  int64
		ok    bool
	}{{" 1234\n", 1234, true}, {"0", 0, false}, {"65536", 0, false}, {"bad", 0, false}} {
		file := filepath.Join(t.TempDir(), "orchd.port")
		if err := os.WriteFile(file, []byte(test.input), 0600); err != nil {
			t.Fatal(err)
		}
		got := client.ReadPortPath(file)
		if (got != nil) != test.ok || got != nil && *got != test.want {
			t.Errorf("ReadPortPath(%q) = %v", test.input, got)
		}
	}
}
