package commands_test

import (
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func TestFormatRunDuration(t *testing.T) {
	cases := []struct {
		run  orchd.RunRecord
		want string
	}{
		{orchd.RunRecord{StartedAt: 1000}, "running"},
		{orchd.RunRecord{StartedAt: 0, FinishedAt: orchd.Some[float64](2500)}, "2.5s"},
		{orchd.RunRecord{StartedAt: 0, FinishedAt: orchd.Some[float64](12400)}, "12s"},
		{orchd.RunRecord{StartedAt: 0, FinishedAt: orchd.Some[float64](65000)}, "1m 05s"},
		{orchd.RunRecord{StartedAt: 5000, FinishedAt: orchd.Some[float64](1000)}, "0.0s"},
	}
	for _, c := range cases {
		if got := commands.FormatRunDuration(c.run); got != c.want {
			t.Errorf("formatRunDuration(%+v) = %q; want %q", c.run, got, c.want)
		}
	}
}

func TestToFixed(t *testing.T) {
	cases := []struct {
		value  float64
		digits int
		want   string
	}{
		{0.125, 2, "0.13"},
		{2.5, 0, "3"},
		{1.005, 2, "1.00"},
		{0, 2, "0.00"},
	}
	for _, c := range cases {
		if got := commands.ToFixed(c.value, c.digits); got != c.want {
			t.Errorf("toFixed(%v, %d) = %q; want %q", c.value, c.digits, got, c.want)
		}
	}
}

func TestFormatCost(t *testing.T) {
	if got := commands.FormatCost(orchd.Optional[float64]{}); got != "-" {
		t.Errorf("FormatCost(nil) = %q", got)
	}
	if got := commands.FormatCost(orchd.Some(1.5)); got != "$1.50" {
		t.Errorf("FormatCost(1.5) = %q", got)
	}
}

func TestRenderRuns(t *testing.T) {
	if got := commands.RenderRuns(nil); got != "No runs." {
		t.Errorf("RenderRuns(nil) = %q", got)
	}
	task := "  fix\n   the thing  "
	model := "pi/x"
	runs := []orchd.RunRecord{{StartedAt: 0, FinishedAt: orchd.Some[float64](3000), AgentKey: "abc", Model: model, State: "done", Cost: orchd.Some(0.5), TokensIn: orchd.Some[float64](10), Task: task}}
	got := commands.RenderRuns(runs)
	lines := strings.Split(got, "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %q", lines)
	}
	if !strings.HasPrefix(lines[0], "STARTED") {
		t.Errorf("header = %q", lines[0])
	}
	for _, want := range []string{"3.0s", "abc", "pi/x", "done", "$0.50", "10/0", "fix the thing"} {
		if !strings.Contains(lines[2], want) {
			t.Errorf("row %q lacks %q", lines[2], want)
		}
	}
}
