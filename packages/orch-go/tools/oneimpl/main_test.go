package oneimpl_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/tools/oneimpl"
)

func TestAnInterfaceWithOneAdapterFails(t *testing.T) {
	var out bytes.Buffer
	code := oneimpl.CheckRoot(filepath.Join("testdata", "fixture"), filepath.Join(t.TempDir(), "oneimpl-baseline.json"), false, &out)
	printed := out.String()
	if code != 1 || !strings.Contains(printed, "check:oneimpl FAIL internal/sample.Clock <- internal/sample.wall: one type implements this interface") {
		t.Fatalf("the sole adapter fails: %d %s", code, printed)
	}
	for _, spared := range []string{"Sink", "Reader", "Any"} {
		if strings.Contains(printed, "sample."+spared) {
			t.Errorf("%s is no finding: %s", spared, printed)
		}
	}
}
