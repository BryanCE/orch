package floatverb_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/tools/floatverb"
	"github.com/BryanCE/orch/packages/orch-go/tools/loader"
)

func TestAFloatPrintedWithTheLooseVerbFails(t *testing.T) {
	module, err := loader.LoadModule(filepath.Join("testdata", "fixture"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := floatverb.Check(module, filepath.Join(t.TempDir(), "floatverb-baseline.json"), false, &out)
	printed := out.String()
	if code != 1 || !strings.Contains(printed, "check:floatverb FAIL internal/sample/sample.go Running: %v of status.Pid.") {
		t.Fatalf("the loose float fails: %d %s", code, printed)
	}
	if !strings.Contains(printed, "check:floatverb FAIL internal/sample/sample.go Indexed: %v of status.Pid.") {
		t.Fatalf("a float that an explicit index names fails: %s", printed)
	}
	for _, function := range []string{"Printed", "PrintedLine", "PrintedToWriter", "PrintedLineToWriter", "PrintedToStdout", "PrintedLineToStdout"} {
		if !strings.Contains(printed, "check:floatverb FAIL internal/sample/sample.go "+function+": a float passed to fmt.Sprint (1.5).") {
			t.Errorf("a float passed to fmt.%s fails: %s", function, printed)
		}
	}
	if strings.Contains(printed, "status.Held") || strings.Contains(printed, "status.Socket") || strings.Contains(printed, "Exact") {
		t.Fatalf("an integer, a string and an exact verb pass: %s", printed)
	}
}
