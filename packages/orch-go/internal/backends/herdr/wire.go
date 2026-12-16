// Package herdr contains Herdr wire shapes and their JSON parsers.
package herdr

import (
	"encoding/json"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type HerdrHandle string

// tabID is a herdr tab id.
type tabID string

// workspaceID is a herdr workspace id.
type workspaceID string

// requestID is a herdr request id.
type requestID string

type rect struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

func (r rect) backendRect() types.BackendRect {
	return types.BackendRect{Width: r.Width, Height: r.Height, X: r.X, Y: r.Y}
}

type agentSession struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}
type herdrPane struct {
	Label        orchd.Optional[string] `json:"label,omitzero"`
	Focused      orchd.Optional[bool]   `json:"focused,omitzero"`
	AgentStatus  orchd.Optional[string] `json:"agent_status,omitzero"`
	PaneID       types.PlacedHandle     `json:"pane_id"`
	TabID        orchd.Optional[string] `json:"tab_id,omitzero"`
	WorkspaceID  orchd.Optional[string] `json:"workspace_id,omitzero"`
	Name         orchd.Optional[string] `json:"name,omitzero"`
	Agent        orchd.Optional[string] `json:"agent,omitzero"`
	AgentSession *agentSession          `json:"agent_session,omitempty"`
	Rect         *rect                  `json:"rect,omitempty"`
}
type herdrTab struct {
	Label       orchd.Optional[string]      `json:"label,omitzero"`
	Focused     orchd.Optional[bool]        `json:"focused,omitzero"`
	AgentStatus orchd.Optional[string]      `json:"agent_status,omitzero"`
	Number      orchd.Optional[float64]     `json:"number,omitzero"`
	PaneCount   orchd.Optional[float64]     `json:"pane_count,omitzero"`
	TabID       tabID                       `json:"tab_id"`
	WorkspaceID orchd.Optional[workspaceID] `json:"workspace_id,omitzero"`
}
type herdrWorkspace struct {
	Label       orchd.Optional[string]  `json:"label,omitzero"`
	Focused     orchd.Optional[bool]    `json:"focused,omitzero"`
	AgentStatus orchd.Optional[string]  `json:"agent_status,omitzero"`
	Number      orchd.Optional[float64] `json:"number,omitzero"`
	PaneCount   orchd.Optional[float64] `json:"pane_count,omitzero"`
	WorkspaceID workspaceID             `json:"workspace_id"`
	TabCount    orchd.Optional[float64] `json:"tab_count,omitzero"`
}
type herdrAgent struct {
	PaneID orchd.Optional[types.PlacedHandle] `json:"pane_id,omitzero"`
	Name   orchd.Optional[string]             `json:"name,omitzero"`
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
type processInfo struct {
	ShellPID                 orchd.Optional[float64] `json:"shell_pid,omitzero"`
	ForegroundProcessGroupID orchd.Optional[float64] `json:"foreground_process_group_id,omitzero"`
	ForegroundProcesses      []struct {
		Name orchd.Optional[string] `json:"name,omitzero"`
	} `json:"foreground_processes,omitempty"`
}
type processInfoReply struct {
	ProcessInfo *processInfo `json:"process_info,omitempty"`
}
type notificationAnswer struct {
	Shown  bool                   `json:"shown"`
	Reason orchd.Optional[string] `json:"reason,omitzero"`
}
type tabOpenReply struct {
	Tab      herdrTab  `json:"tab"`
	RootPane herdrPane `json:"root_pane"`
}
type moveResult struct {
	Changed orchd.Optional[bool]   `json:"changed,omitzero"`
	Reason  orchd.Optional[string] `json:"reason,omitzero"`
	Pane    *struct {
		PaneID orchd.Optional[types.PlacedHandle] `json:"pane_id,omitzero"`
	} `json:"pane,omitempty"`
}
type moveReply struct {
	MoveResult *moveResult `json:"move_result,omitempty"`
}
type paneOpenReply struct {
	Pane     *herdrPane `json:"pane,omitempty"`
	RootPane *herdrPane `json:"root_pane,omitempty"`
}
type layoutPane struct {
	PaneID types.PlacedHandle `json:"pane_id"`
	Rect   rect               `json:"rect"`
}
type layout struct {
	TabID tabID        `json:"tab_id"`
	Panes []layoutPane `json:"panes"`
}
type layoutReply struct {
	Layout layout `json:"layout"`
}
type workspaceOpenReply struct {
	Workspace *herdrWorkspace `json:"workspace,omitempty"`
	RootPane  *herdrPane      `json:"root_pane,omitempty"`
}
type workspaceListReply struct {
	Workspaces []herdrWorkspace `json:"workspaces"`
}
type snapshot struct {
	Workspaces []struct {
		WorkspaceID workspaceID           `json:"workspace_id"`
		ActiveTabID orchd.Optional[tabID] `json:"active_tab_id,omitzero"`
	} `json:"workspaces"`
	Layouts []struct {
		TabID         tabID                              `json:"tab_id"`
		FocusedPaneID orchd.Optional[types.PlacedHandle] `json:"focused_pane_id,omitzero"`
	} `json:"layouts"`
}
type shownPanesReply struct {
	Snapshot snapshot `json:"snapshot"`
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

func (r *rect) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "width", "height", "x", "y"); err != nil {
		return err
	}
	type plain rect
	return json.Unmarshal(data, (*plain)(r))
}

func (p *layoutPane) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "pane_id", "rect"); err != nil {
		return err
	}
	type plain layoutPane
	return json.Unmarshal(data, (*plain)(p))
}

func (l *layout) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "tab_id", "panes"); err != nil {
		return err
	}
	type plain layout
	return json.Unmarshal(data, (*plain)(l))
}

func (s *snapshot) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "workspaces", "layouts"); err != nil {
		return err
	}
	if err := requireEach(data, "workspaces", "workspace_id"); err != nil {
		return err
	}
	if err := requireEach(data, "layouts", "tab_id"); err != nil {
		return err
	}
	type plain snapshot
	return json.Unmarshal(data, (*plain)(s))
}

// parse reads data as a T; T's UnmarshalJSON refuses data that lacks a required field.
func parse[T any](data json.RawMessage) (T, error) {
	var value T
	err := json.Unmarshal(data, &value)
	return value, err
}

func (r *paneListReply) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "panes"); err != nil {
		return err
	}
	type plain paneListReply
	return json.Unmarshal(data, (*plain)(r))
}

func (r *tabListReply) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "tabs"); err != nil {
		return err
	}
	type plain tabListReply
	return json.Unmarshal(data, (*plain)(r))
}

func (r *agentListReply) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "agents"); err != nil {
		return err
	}
	type plain agentListReply
	return json.Unmarshal(data, (*plain)(r))
}

func (r *notificationAnswer) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "shown"); err != nil {
		return err
	}
	type plain notificationAnswer
	return json.Unmarshal(data, (*plain)(r))
}

func (r *tabOpenReply) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "tab", "root_pane"); err != nil {
		return err
	}
	type plain tabOpenReply
	return json.Unmarshal(data, (*plain)(r))
}

func (r *layoutReply) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "layout"); err != nil {
		return err
	}
	type plain layoutReply
	return json.Unmarshal(data, (*plain)(r))
}

func (r *workspaceListReply) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "workspaces"); err != nil {
		return err
	}
	type plain workspaceListReply
	return json.Unmarshal(data, (*plain)(r))
}

func (r *shownPanesReply) UnmarshalJSON(data []byte) error {
	if err := requireFields(data, "snapshot"); err != nil {
		return err
	}
	type plain shownPanesReply
	return json.Unmarshal(data, (*plain)(r))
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
	return parse[notificationAnswer](unwrapped)
}

// readNotificationAnswer returns a valid notification answer, or nil for invalid JSON or data.
func readNotificationAnswer(output string) *notificationAnswer {
	answer, err := parseNotificationAnswer([]byte(output))
	if err != nil {
		return nil
	}
	return &answer
}
