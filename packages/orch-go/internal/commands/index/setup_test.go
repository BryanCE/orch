package index

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestSetupRequiredMessage(t *testing.T) {
	message := SetupRequiredMessage(types.OrchDir("/tmp/orch"))
	lines := strings.Split(message, "\n")
	if len(lines) != 3 {
		t.Fatalf("got %q", message)
	}
	if !strings.HasPrefix(lines[0], "orch is not set up yet - no harness/backend recorded in ") || !strings.HasSuffix(lines[0], ".") {
		t.Fatalf("got %q", lines[0])
	}
	if lines[1] != "Run: orch setup" {
		t.Fatalf("got %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "Non-interactive: orch setup --yes --harness <") || !strings.Contains(lines[2], "> --plexer <") || !strings.Contains(lines[2], "> [--runtime ") {
		t.Fatalf("got %q", lines[2])
	}
}

func TestOfferReapMalformedRecordsWithNone(t *testing.T) {
	results := []orchd.CheckFinding{{Id: "other"}}
	reaped, err := OfferReapMalformedRecords(t.Context(), types.Services{}, results, true, func(int) (bool, error) {
		t.Fatal("nothing to reap, nothing to ask")
		return false, nil
	})
	if err != nil || reaped != nil {
		t.Fatalf("got %v, %v", reaped, err)
	}
}

func TestContains(t *testing.T) {
	if !contains([]string{"a", "b"}, "b") || contains([]string{"a"}, "c") || contains(nil, "a") {
		t.Fatal("contains is wrong")
	}
}

func TestPrintLinesAndGaps(t *testing.T) {
	gaps := Integration{Gaps: []string{"one"}}
	if len(gaps.Gaps) != 1 || gaps.SmokeBlocker != nil {
		t.Fatalf("got %+v", gaps)
	}
}
