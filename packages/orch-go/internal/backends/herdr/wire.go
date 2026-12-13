// Package herdr contains Herdr wire shapes and their JSON parsers.
package herdr

import (
	"encoding/json"
	"fmt"
)

type HerdrHandle string

type Rect struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}
type AgentSession struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}
type HerdrPane struct {
	Label        *string       `json:"label,omitempty"`
	Focused      *bool         `json:"focused,omitempty"`
	AgentStatus  *string       `json:"agent_status,omitempty"`
	PaneID       string        `json:"pane_id"`
	TabID        *string       `json:"tab_id,omitempty"`
	WorkspaceID  *string       `json:"workspace_id,omitempty"`
	Name         *string       `json:"name,omitempty"`
	Agent        *string       `json:"agent,omitempty"`
	AgentSession *AgentSession `json:"agent_session,omitempty"`
	Rect         *Rect         `json:"rect,omitempty"`
}
type HerdrTab struct {
	Label       *string  `json:"label,omitempty"`
	Focused     *bool    `json:"focused,omitempty"`
	AgentStatus *string  `json:"agent_status,omitempty"`
	Number      *float64 `json:"number,omitempty"`
	PaneCount   *float64 `json:"pane_count,omitempty"`
	TabID       string   `json:"tab_id"`
	WorkspaceID *string  `json:"workspace_id,omitempty"`
}
type HerdrWorkspace struct {
	Label       *string  `json:"label,omitempty"`
	Focused     *bool    `json:"focused,omitempty"`
	AgentStatus *string  `json:"agent_status,omitempty"`
	Number      *float64 `json:"number,omitempty"`
	PaneCount   *float64 `json:"pane_count,omitempty"`
	WorkspaceID string   `json:"workspace_id"`
	TabCount    *float64 `json:"tab_count,omitempty"`
}
type HerdrAgent struct {
	PaneID *string `json:"pane_id,omitempty"`
	Name   *string `json:"name,omitempty"`
}
type PaneListReply struct {
	Panes []HerdrPane `json:"panes"`
}
type TabListReply struct {
	Tabs []HerdrTab `json:"tabs"`
}
type AgentListReply struct {
	Agents []HerdrAgent `json:"agents"`
}
type ProcessInfo struct {
	ShellPID                 *float64 `json:"shell_pid,omitempty"`
	ForegroundProcessGroupID *float64 `json:"foreground_process_group_id,omitempty"`
	ForegroundProcesses      []struct {
		Name *string `json:"name,omitempty"`
	} `json:"foreground_processes,omitempty"`
}
type ProcessInfoReply struct {
	ProcessInfo *ProcessInfo `json:"process_info,omitempty"`
}
type NotificationAnswer struct {
	Shown  bool    `json:"shown"`
	Reason *string `json:"reason,omitempty"`
}
type TabOpenReply struct {
	Tab      HerdrTab  `json:"tab"`
	RootPane HerdrPane `json:"root_pane"`
}
type MoveResult struct {
	Changed *bool   `json:"changed,omitempty"`
	Reason  *string `json:"reason,omitempty"`
	Pane    *struct {
		PaneID *string `json:"pane_id,omitempty"`
	} `json:"pane,omitempty"`
}
type MoveReply struct {
	MoveResult *MoveResult `json:"move_result,omitempty"`
}
type PaneOpenReply struct {
	Pane     *HerdrPane `json:"pane,omitempty"`
	RootPane *HerdrPane `json:"root_pane,omitempty"`
}
type LayoutPane struct {
	PaneID string `json:"pane_id"`
	Rect   Rect   `json:"rect"`
}
type Layout struct {
	TabID string       `json:"tab_id"`
	Panes []LayoutPane `json:"panes"`
}
type LayoutReply struct {
	Layout Layout `json:"layout"`
}
type WorkspaceOpenReply struct {
	Workspace *HerdrWorkspace `json:"workspace,omitempty"`
	RootPane  *HerdrPane      `json:"root_pane,omitempty"`
}
type WorkspaceListReply struct {
	Workspaces []HerdrWorkspace `json:"workspaces"`
}
type Snapshot struct {
	Workspaces []struct {
		WorkspaceID string  `json:"workspace_id"`
		ActiveTabID *string `json:"active_tab_id,omitempty"`
	} `json:"workspaces"`
	Layouts []struct {
		TabID         string  `json:"tab_id"`
		FocusedPaneID *string `json:"focused_pane_id,omitempty"`
	} `json:"layouts"`
}
type ShownPanesReply struct {
	Snapshot Snapshot `json:"snapshot"`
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
func ParsePane(data []byte) (HerdrPane, error) { return parse[HerdrPane](data, "pane_id") }
func ParseTab(data []byte) (HerdrTab, error)   { return parse[HerdrTab](data, "tab_id") }
func ParseWorkspace(data []byte) (HerdrWorkspace, error) {
	return parse[HerdrWorkspace](data, "workspace_id")
}
func ParsePaneListReply(data []byte) (PaneListReply, error) {
	return parse[PaneListReply](data, "panes")
}
func ParseTabListReply(data []byte) (TabListReply, error) { return parse[TabListReply](data, "tabs") }
func ParseAgentListReply(data []byte) (AgentListReply, error) {
	return parse[AgentListReply](data, "agents")
}
func ParseProcessInfoReply(data []byte) (ProcessInfoReply, error) {
	return parse[ProcessInfoReply](data)
}
func ParseNotificationAnswer(data []byte) (NotificationAnswer, error) {
	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return NotificationAnswer{}, err
	}
	if envelope, ok := value.(map[string]any); ok {
		if result, found := envelope["result"]; found {
			data, _ = json.Marshal(result)
		}
	}
	return parse[NotificationAnswer](data, "shown")
}
func ParseTabOpenReply(data []byte) (TabOpenReply, error) {
	return parse[TabOpenReply](data, "tab", "root_pane")
}
func ParseMoveReply(data []byte) (MoveReply, error)         { return parse[MoveReply](data) }
func ParsePaneOpenReply(data []byte) (PaneOpenReply, error) { return parse[PaneOpenReply](data) }
func ParseLayoutReply(data []byte) (LayoutReply, error)     { return parse[LayoutReply](data, "layout") }
func ParseWorkspaceOpenReply(data []byte) (WorkspaceOpenReply, error) {
	return parse[WorkspaceOpenReply](data)
}
func ParseWorkspaceListReply(data []byte) (WorkspaceListReply, error) {
	return parse[WorkspaceListReply](data, "workspaces")
}
func ParseShownPanesReply(data []byte) (ShownPanesReply, error) {
	return parse[ShownPanesReply](data, "snapshot")
}

// ReadNotificationAnswer returns a valid notification answer, or nil for invalid JSON or data.
func ReadNotificationAnswer(output string) *NotificationAnswer {
	var raw any
	if json.Unmarshal([]byte(output), &raw) != nil {
		return nil
	}
	if envelope, ok := raw.(map[string]any); ok {
		if result, found := envelope["result"]; found {
			raw = result
		}
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil
	}
	answer, err := ParseNotificationAnswer(encoded)
	if err != nil {
		return nil
	}
	return &answer
}
