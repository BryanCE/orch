// Package herdr contains Herdr wire shapes and their JSON parsers.
package herdr

import (
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type HerdrHandle string

type Rect struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

func (r Rect) BackendRect() types.BackendRect {
	return types.BackendRect{Width: r.Width, Height: r.Height, X: r.X, Y: r.Y}
}

type AgentSession struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}
type herdrPane struct {
	Label        *string            `json:"label,omitempty"`
	Focused      *bool              `json:"focused,omitempty"`
	AgentStatus  *string            `json:"agent_status,omitempty"`
	PaneID       types.PlacedHandle `json:"pane_id"`
	TabID        *string            `json:"tab_id,omitempty"`
	WorkspaceID  *string            `json:"workspace_id,omitempty"`
	Name         *string            `json:"name,omitempty"`
	Agent        *string            `json:"agent,omitempty"`
	AgentSession *AgentSession      `json:"agent_session,omitempty"`
	Rect         *Rect              `json:"rect,omitempty"`
}
type herdrTab struct {
	Label       *string  `json:"label,omitempty"`
	Focused     *bool    `json:"focused,omitempty"`
	AgentStatus *string  `json:"agent_status,omitempty"`
	Number      *float64 `json:"number,omitempty"`
	PaneCount   *float64 `json:"pane_count,omitempty"`
	TabID       string   `json:"tab_id"`
	WorkspaceID *string  `json:"workspace_id,omitempty"`
}
type herdrWorkspace struct {
	Label       *string  `json:"label,omitempty"`
	Focused     *bool    `json:"focused,omitempty"`
	AgentStatus *string  `json:"agent_status,omitempty"`
	Number      *float64 `json:"number,omitempty"`
	PaneCount   *float64 `json:"pane_count,omitempty"`
	WorkspaceID string   `json:"workspace_id"`
	TabCount    *float64 `json:"tab_count,omitempty"`
}
type herdrAgent struct {
	PaneID *types.PlacedHandle `json:"pane_id,omitempty"`
	Name   *string             `json:"name,omitempty"`
}
type paneListReply struct {
	Panes []herdrPane `json:"panes"`
}
type tabListReply struct {
	Tabs []herdrTab `json:"tabs"`
}
type agentListReply struct {
	Agents []herdrAgent `json:"agents"`
}
type ProcessInfo struct {
	ShellPID                 *float64 `json:"shell_pid,omitempty"`
	ForegroundProcessGroupID *float64 `json:"foreground_process_group_id,omitempty"`
	ForegroundProcesses      []struct {
		Name *string `json:"name,omitempty"`
	} `json:"foreground_processes,omitempty"`
}
type processInfoReply struct {
	ProcessInfo *ProcessInfo `json:"process_info,omitempty"`
}
type notificationAnswer struct {
	Shown  bool    `json:"shown"`
	Reason *string `json:"reason,omitempty"`
}
type tabOpenReply struct {
	Tab      herdrTab  `json:"tab"`
	RootPane herdrPane `json:"root_pane"`
}
type MoveResult struct {
	Changed *bool   `json:"changed,omitempty"`
	Reason  *string `json:"reason,omitempty"`
	Pane    *struct {
		PaneID *types.PlacedHandle `json:"pane_id,omitempty"`
	} `json:"pane,omitempty"`
}
type moveReply struct {
	MoveResult *MoveResult `json:"move_result,omitempty"`
}
type paneOpenReply struct {
	Pane     *herdrPane `json:"pane,omitempty"`
	RootPane *herdrPane `json:"root_pane,omitempty"`
}
type layoutPane struct {
	PaneID types.PlacedHandle `json:"pane_id"`
	Rect   Rect               `json:"rect"`
}
type Layout struct {
	TabID string       `json:"tab_id"`
	Panes []layoutPane `json:"panes"`
}
type layoutReply struct {
	Layout Layout `json:"layout"`
}
type workspaceOpenReply struct {
	Workspace *herdrWorkspace `json:"workspace,omitempty"`
	RootPane  *herdrPane      `json:"root_pane,omitempty"`
}
type workspaceListReply struct {
	Workspaces []herdrWorkspace `json:"workspaces"`
}
type Snapshot struct {
	Workspaces []struct {
		WorkspaceID string  `json:"workspace_id"`
		ActiveTabID *string `json:"active_tab_id,omitempty"`
	} `json:"workspaces"`
	Layouts []struct {
		TabID         string              `json:"tab_id"`
		FocusedPaneID *types.PlacedHandle `json:"focused_pane_id,omitempty"`
	} `json:"layouts"`
}
type shownPanesReply struct {
	Snapshot Snapshot `json:"snapshot"`
}

// requireFields fails unless data is a JSON object holding every named field with a non-null value,
// as a zod object schema with required fields does.
func requireFields(data []byte, fields ...string) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return err
	}
	if object == nil {
		return fmt.Errorf("expected object, received null")
	}
	for _, field := range fields {
		raw, ok := object[field]
		if !ok || string(raw) == "null" {
			return fmt.Errorf("missing required field %q", field)
		}
	}
	return nil
}

// requireEach fails unless the named field of data is an array of objects that each hold every
// required field with a non-null value.
func requireEach(data []byte, field string, required ...string) error {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil {
		return err
	}
	var items []json.RawMessage
	if err := json.Unmarshal(object[field], &items); err != nil {
		return err
	}
	for _, item := range items {
		if err := requireFields(item, required...); err != nil {
			return err
		}
	}
	return nil
}

func (p *herdrPane) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "pane_id"); err != nil {
		return err
	}
	type plain herdrPane
	return json.Unmarshal(data, (*plain)(p))
}

func (t *herdrTab) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "tab_id"); err != nil {
		return err
	}
	type plain herdrTab
	return json.Unmarshal(data, (*plain)(t))
}

func (w *herdrWorkspace) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "workspace_id"); err != nil {
		return err
	}
	type plain herdrWorkspace
	return json.Unmarshal(data, (*plain)(w))
}

func (r *Rect) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "width", "height", "x", "y"); err != nil {
		return err
	}
	type plain Rect
	return json.Unmarshal(data, (*plain)(r))
}

func (p *layoutPane) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "pane_id", "rect"); err != nil {
		return err
	}
	type plain layoutPane
	return json.Unmarshal(data, (*plain)(p))
}

func (l *Layout) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "tab_id", "panes"); err != nil {
		return err
	}
	type plain Layout
	return json.Unmarshal(data, (*plain)(l))
}

func (s *Snapshot) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "workspaces", "layouts"); err != nil {
		return err
	}
	if err := requireEach(data, "workspaces", "workspace_id"); err != nil {
		return err
	}
	if err := requireEach(data, "layouts", "tab_id"); err != nil {
		return err
	}
	type plain Snapshot
	return json.Unmarshal(data, (*plain)(s))
}

func parse[T any](data []byte, required ...string) (T, error) {
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return value, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return value, err
	}
	for _, field := range required {
		if _, ok := fields[field]; !ok {
			return value, fmt.Errorf("missing required field %q", field)
		}
	}
	return value, nil
}
func parsePane(data json.RawMessage) (herdrPane, error) { return parse[herdrPane](data, "pane_id") }
func parseTab(data json.RawMessage) (herdrTab, error)   { return parse[herdrTab](data, "tab_id") }
func parsePaneListReply(data json.RawMessage) (paneListReply, error) {
	return parse[paneListReply](data, "panes")
}
func parseTabListReply(data json.RawMessage) (tabListReply, error) {
	return parse[tabListReply](data, "tabs")
}
func parseAgentListReply(data json.RawMessage) (agentListReply, error) {
	return parse[agentListReply](data, "agents")
}
func parseProcessInfoReply(data json.RawMessage) (processInfoReply, error) {
	return parse[processInfoReply](data)
}

// herdrReply unwraps a herdr {result} envelope, or returns a bare reply unchanged.
func herdrReply(data []byte) ([]byte, error) {
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, err
	}
	if result, found := envelope["result"]; found {
		return result, nil
	}
	return data, nil
}

func parseNotificationAnswer(data json.RawMessage) (notificationAnswer, error) {
	unwrapped, err := herdrReply(data)
	if err != nil {
		return notificationAnswer{}, err
	}
	return parse[notificationAnswer](unwrapped, "shown")
}
func parseTabOpenReply(data json.RawMessage) (tabOpenReply, error) {
	return parse[tabOpenReply](data, "tab", "root_pane")
}
func parseMoveReply(data json.RawMessage) (moveReply, error) { return parse[moveReply](data) }
func parsePaneOpenReply(data json.RawMessage) (paneOpenReply, error) {
	return parse[paneOpenReply](data)
}
func parseLayoutReply(data json.RawMessage) (layoutReply, error) {
	return parse[layoutReply](data, "layout")
}
func parseWorkspaceOpenReply(data json.RawMessage) (workspaceOpenReply, error) {
	return parse[workspaceOpenReply](data)
}
func parseWorkspaceListReply(data json.RawMessage) (workspaceListReply, error) {
	return parse[workspaceListReply](data, "workspaces")
}
func parseShownPanesReply(data json.RawMessage) (shownPanesReply, error) {
	return parse[shownPanesReply](data, "snapshot")
}

// ReadNotificationAnswer returns a valid notification answer, or nil for invalid JSON or data.
func ReadNotificationAnswer(output string) *notificationAnswer {
	answer, err := parseNotificationAnswer([]byte(output))
	if err != nil {
		return nil
	}
	return &answer
}
