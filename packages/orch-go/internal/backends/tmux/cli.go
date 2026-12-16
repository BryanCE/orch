package tmux

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// windowID is a tmux window id.
type windowID string

// tmuxPane is one tmux pane row from the shared inventory query (D1).
type tmuxPane struct {
	PaneID          types.PlacedHandle `json:"paneId"`
	Session         string             `json:"session"`
	WindowID        windowID           `json:"windowId"`
	WindowIndex     string             `json:"windowIndex"`
	WindowName      string             `json:"windowName"`
	PaneTitle       string             `json:"paneTitle"`
	PaneActive      bool               `json:"paneActive"`
	WindowActive    bool               `json:"windowActive"`
	SessionAttached bool               `json:"sessionAttached"`
	AgentKey        string             `json:"agentKey"`
	Agent           string             `json:"agent"`
	AgentName       string             `json:"agentName"`
}

// tmuxPaneRect is one pane's id and cell geometry, for layout planning.
type tmuxPaneRect struct {
	PaneID types.PlacedHandle `json:"paneId"`
	Rect   struct {
		Width  int `json:"width"`
		Height int `json:"height"`
		X      int `json:"x"`
		Y      int `json:"y"`
	} `json:"rect"`
}

// noTmuxServer reports whether tmux answered that no server runs: an empty plexer, not a fault.
func noTmuxServer(err error) bool {
	return err != nil && noServerDetail(err.Error())
}

// noServerDetail reports whether the detail of a tmux failure says no server runs.
func noServerDetail(detail string) bool {
	return strings.Contains(detail, "no server running") || strings.Contains(detail, "error connecting to")
}

// execTmux runs tmux and lets a failure return as an error.
func execTmux(ctx context.Context, runner run.Runner, observe func(types.ToolExecRecord), now func() time.Time, args []string) (string, error) {
	policy := backends.RetryPolicyFor(func(err error) bool { return !noTmuxServer(err) })
	stdout, err := backends.RunTool("tmux", args, policy, backends.PlexerExecOptions(backends.PlexerCommandMs), backends.RunnerExec(ctx, runner), observe, now, util.Sleep)
	if err != nil {
		return "", err
	}
	return stdout, nil
}

// bestEffortTmux runs tmux and swallows any failure, returning nil instead of throwing.
func bestEffortTmux(ctx context.Context, runner run.Runner, observe func(types.ToolExecRecord), now func() time.Time, args []string) orchd.Optional[string] {
	stdout, err := execTmux(ctx, runner, observe, now, args)
	return orchd.Maybe(stdout, err == nil)
}

func parsePaneRow(line string) *tmuxPane {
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
	return &tmuxPane{PaneID: types.PlacedHandle(value(0)), Session: value(1), WindowID: windowID(value(2)), WindowIndex: value(3), WindowName: value(4), PaneTitle: value(5), PaneActive: value(6) == "1", WindowActive: value(7) == "1", SessionAttached: value(8) == "1", AgentKey: value(9), Agent: value(10), AgentName: value(11)}
}

// orchPanes returns panes stamped with an orch presence key.
func orchPanes(ctx context.Context, runner run.Runner, observe func(types.ToolExecRecord), now func() time.Time) []tmuxPane {
	format := "#{pane_id}\t#{session_name}\t#{window_id}\t#{window_index}\t#{window_name}\t#{pane_title}\t#{pane_active}\t#{window_active}\t#{session_attached}\t#{@orch_agent_key}\t#{@orch_agent}\t#{@orch_agent_name}"
	paneRows := bestEffortTmux(ctx, runner, observe, now, []string{"list-panes", "-a", "-F", format})
	if !paneRows.Set || paneRows.Value == "" {
		return []tmuxPane{}
	}
	panes := make([]tmuxPane, 0)
	for _, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(paneRows.Value, "\r\n", "\n"), "\n"), "\n") {
		pane := parsePaneRow(line)
		if pane != nil && pane.AgentKey != "" {
			panes = append(panes, *pane)
		}
	}
	return panes
}

// windowPaneRects returns every pane of one window with its geometry.
func windowPaneRects(ctx context.Context, runner run.Runner, observe func(types.ToolExecRecord), now func() time.Time, window string) ([]tmuxPaneRect, error) {
	format := "#{pane_id}\t#{pane_width}\t#{pane_height}\t#{pane_left}\t#{pane_top}"
	rows, err := execTmux(ctx, runner, observe, now, []string{"list-panes", "-t", window, "-F", format})
	if err != nil {
		return nil, err
	}
	rects := make([]tmuxPaneRect, 0)
	for _, line := range strings.Split(strings.TrimSuffix(strings.ReplaceAll(rows, "\r\n", "\n"), "\n"), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) == 0 || fields[0] == "" {
			continue
		}
		var pane tmuxPaneRect
		pane.PaneID = types.PlacedHandle(fields[0])
		for index, target := range []*int{&pane.Rect.Width, &pane.Rect.Height, &pane.Rect.X, &pane.Rect.Y} {
			field := index + 1
			if len(fields) <= field {
				continue
			}
			value, err := strconv.Atoi(fields[field])
			if err != nil {
				return nil, fmt.Errorf("parse tmux pane rectangle field %d: %w", field, err)
			}
			*target = value
		}
		rects = append(rects, pane)
	}
	return rects, nil
}
