package tmux

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/config"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TmuxPane is one tmux pane row from the shared inventory query (D1).
type TmuxPane struct {
	PaneID          string `json:"paneId"`
	Session         string `json:"session"`
	WindowID        string `json:"windowId"`
	WindowIndex     string `json:"windowIndex"`
	WindowName      string `json:"windowName"`
	PaneTitle       string `json:"paneTitle"`
	PaneActive      bool   `json:"paneActive"`
	WindowActive    bool   `json:"windowActive"`
	SessionAttached bool   `json:"sessionAttached"`
	AgentKey        string `json:"agentKey"`
	Agent           string `json:"agent"`
	AgentName       string `json:"agentName"`
}

// TmuxPaneRect is one pane's id and cell geometry, for layout planning.
type TmuxPaneRect struct {
	PaneID string `json:"paneId"`
	Rect   struct {
		Width  int `json:"width"`
		Height int `json:"height"`
		X      int `json:"x"`
		Y      int `json:"y"`
	} `json:"rect"`
}

// NoTmuxServer reports whether tmux answered that no server runs.
func NoTmuxServer(err any) bool {
	detail := backends.ToolErrorDetail(err)
	return strings.Contains(detail, "no server running") || strings.Contains(detail, "error connecting to")
}

// TmuxRetry is the retry policy for tmux commands.
var TmuxRetry = types.RetryPolicy{Attempts: backends.DefaultToolRetry.Attempts, DelayMs: backends.DefaultToolRetry.DelayMs, Backoff: backends.DefaultToolRetry.Backoff, Retryable: func(err error) bool { return !NoTmuxServer(err) }}

func executeTmux(ctx context.Context, runner run.Runner, args []string, tolerateFailure bool) (string, error) {
	policy := TmuxRetry
	if tolerateFailure {
		policy = types.RetryPolicy{Attempts: TmuxRetry.Attempts, DelayMs: TmuxRetry.DelayMs, Backoff: TmuxRetry.Backoff}
		policy.Retryable = func(err error) bool { return !NoTmuxServer(err) }
	}
	output, err := backends.RunTool("tmux", args, policy, backends.PlexerExecOptions(config.PlexerTimeouts.CommandMs), func(name string, argv []string, _ types.ExecFileSyncOptionsWithStringEncoding) (string, error) {
		bytes, runErr := runner(ctx, run.Command{Name: name, Args: argv})
		return string(bytes), runErr
	}, nil, nil, nil)
	if err != nil {
		return "", err
	}
	return output, nil
}

// BestEffortTmux runs tmux and swallows any failure, returning nil instead of throwing.
func BestEffortTmux(ctx context.Context, runner run.Runner, args []string) *string {
	output, err := executeTmux(ctx, runner, args, true)
	if err != nil {
		return nil
	}
	return &output
}

// ExecTmux runs tmux and lets a failure return as an error.
func ExecTmux(ctx context.Context, runner run.Runner, args []string) (string, error) {
	return executeTmux(ctx, runner, args, false)
}

func parsePaneRow(line string) *TmuxPane {
	fields := strings.Split(line, "\t")
	if len(fields) == 0 || fields[0] == "" {
		return nil
	}
	value := func(i int) string {
		if i < len(fields) {
			return fields[i]
		}
		return ""
	}
	return &TmuxPane{PaneID: value(0), Session: value(1), WindowID: value(2), WindowIndex: value(3), WindowName: value(4), PaneTitle: value(5), PaneActive: value(6) == "1", WindowActive: value(7) == "1", SessionAttached: value(8) == "1", AgentKey: value(9), Agent: value(10), AgentName: value(11)}
}

// OrchPanes returns panes stamped with an orch presence key.
func OrchPanes(ctx context.Context, runner run.Runner) []TmuxPane {
	format := "#{pane_id}\t#{session_name}\t#{window_id}\t#{window_index}\t#{window_name}\t#{pane_title}\t#{pane_active}\t#{window_active}\t#{session_attached}\t#{@orch_agent_key}\t#{@orch_agent}\t#{@orch_agent_name}"
	output := BestEffortTmux(ctx, runner, []string{"list-panes", "-a", "-F", format})
	if output == nil || *output == "" {
		return []TmuxPane{}
	}
	panes := make([]TmuxPane, 0)
	for _, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(*output, "\r\n", "\n"), "\n"), "\n") {
		pane := parsePaneRow(line)
		if pane != nil && pane.AgentKey != "" {
			panes = append(panes, *pane)
		}
	}
	return panes
}

// WindowPaneRects returns every pane of one window with its geometry.
func WindowPaneRects(ctx context.Context, runner run.Runner, window string) ([]TmuxPaneRect, error) {
	format := "#{pane_id}\t#{pane_width}\t#{pane_height}\t#{pane_left}\t#{pane_top}"
	output, err := ExecTmux(ctx, runner, []string{"list-panes", "-t", window, "-F", format})
	if err != nil {
		return nil, err
	}
	result := make([]TmuxPaneRect, 0)
	for _, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(output, "\r\n", "\n"), "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) == 0 || fields[0] == "" {
			continue
		}
		var pane TmuxPaneRect
		pane.PaneID = fields[0]
		if len(fields) > 1 {
			_, _ = fmt.Sscan(fields[1], &pane.Rect.Width)
		}
		if len(fields) > 2 {
			_, _ = fmt.Sscan(fields[2], &pane.Rect.Height)
		}
		if len(fields) > 3 {
			_, _ = fmt.Sscan(fields[3], &pane.Rect.X)
		}
		if len(fields) > 4 {
			_, _ = fmt.Sscan(fields[4], &pane.Rect.Y)
		}
		result = append(result, pane)
	}
	return result, nil
}
