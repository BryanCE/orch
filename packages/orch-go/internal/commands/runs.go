package commands

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/units"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// toFixed formats a number with a fixed count of decimals the way JavaScript's toFixed does: an exact
// tie rounds away from zero, where Go rounds it to even.
func toFixed(value float64, digits int) string {
	exact := strconv.FormatFloat(value, 'f', digits+30, 64)
	if strings.HasSuffix(exact, "5"+strings.Repeat("0", 29)) {
		return strconv.FormatFloat(math.Nextafter(value, math.Copysign(math.Inf(1), value)), 'f', digits, 64)
	}
	return strconv.FormatFloat(value, 'f', digits, 64)
}

// formatRunDuration is a running row's "running": it has no duration yet, and never turns that into a
// misleading zero.
func formatRunDuration(run orchd.RunRecord) string {
	if !run.FinishedAt.Set {
		return "running"
	}
	started := run.StartedAt
	finished := run.FinishedAt.Value
	if math.IsNaN(started) || math.IsInf(started, 0) || math.IsNaN(finished) || math.IsInf(finished, 0) {
		return "?"
	}
	seconds := math.Max(0, (finished-started)/units.MSPerSecond)
	if seconds < units.SecondsPerMinute {
		if seconds < 10 {
			return toFixed(seconds, 1) + "s"
		}
		return strconv.FormatFloat(math.Round(seconds), 'f', 0, 64) + "s"
	}
	minutes := math.Floor(seconds / units.SecondsPerMinute)
	remainder := math.Round(math.Mod(seconds, units.SecondsPerMinute))
	return fmt.Sprintf("%.0fm %02.0fs", minutes, remainder)
}

// FormatCost is a cost in dollars, or a dash when the harness reported none.
func FormatCost(cost orchd.Optional[float64]) string {
	if !cost.Set {
		return "-"
	}
	return "$" + toFixed(cost.Value, 2)
}

func formatCount(value orchd.Optional[float64]) string {
	if !value.Set {
		return "0"
	}
	return js.Number(value.Value)
}

func formatTokens(run orchd.RunRecord) string {
	if !run.TokensIn.Set && !run.TokensOut.Set {
		return "-"
	}
	return formatCount(run.TokensIn) + "/" + formatCount(run.TokensOut)
}

// renderRuns converts stored rows into the glanceable table used by `orch runs`.
func renderRuns(runs []orchd.RunRecord) string {
	if len(runs) == 0 {
		return "No runs."
	}
	rows := make([][]string, len(runs))
	for i, run := range runs {
		model := "-"
		if run.Model != "" {
			model = run.Model
		}
		task := ""
		if run.Task != "" {
			task = run.Task
		}
		rows[i] = []string{
			format.FormatTimestamp(run.StartedAt, ""),
			formatRunDuration(run),
			run.AgentKey,
			model,
			string(run.State),
			FormatCost(run.Cost),
			formatTokens(run),
			text.Truncate(util.Collapse(task), 60),
		}
	}
	return text.RenderTable([]string{"STARTED", "DURATION", "AGENT", "MODEL", "STATE", "COST", "TOKENS", "TASK"}, rows, []int{19, 10, 30, 28, 12, 10, 14, 60})
}

// CmdRuns lists durable dispatch history, optionally narrowed to one resolved agent.
func CmdRuns(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	invocation, err := ParseCommand("runs", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) > 1 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	limit, err := cli.ReadCount(invocation)
	if err != nil {
		return err
	}
	json := flags.Has("--json")
	params := wire.RunsParams{Caller: identity.CallerCredential(services.Getenv)}
	if len(positional) > 0 {
		params.Target = positional[0]
	}
	if limit != nil {
		count := int64(*limit)
		params.Limit = orchd.Some(count)
	}
	answer, err := ReadRpc(ctx, out, services, wire.RunsCall(params), nil)
	if err != nil {
		return err
	}
	if json {
		runs := answer.Runs
		if runs == nil {
			runs = []orchd.RunRecord{}
		}
		return PrintJSON(out, runs, true)
	}
	out.Print(renderRuns(answer.Runs) + "\n")
	return nil
}
