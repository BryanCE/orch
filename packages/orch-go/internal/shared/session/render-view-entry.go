// Package shared contains helpers shared by the CLI and orchd.
package session

import (
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

const sessionViewArrow = "→"

func hms(timestamp *string) string {
	if timestamp == nil || *timestamp == "" {
		return "        "
	}
	when, err := time.Parse(time.RFC3339Nano, *timestamp)
	if err != nil {
		return "        "
	}
	return when.Local().Format("15:04:05")
}

// RenderViewEntry lays out one normalized session-view turn as a tail row, or nil to skip a pure-thinking turn.
func RenderViewEntry(entry orchd.SessionViewEntry) *string {
	timestamp := hms(entry.Timestamp)
	value := ""
	switch entry.Role {
	case orchd.SessionViewEntryRole("user"):
		content := ""
		if entry.Text != nil {
			content = util.Collapse(*entry.Text)
		}
		if content == "" {
			return nil
		}
		value = timestamp + " user      | " + text.Truncate(content, 200)
	case orchd.SessionViewEntryRole("assistant"):
		content := ""
		if entry.Text != nil {
			content = util.Collapse(*entry.Text)
		}
		if content != "" {
			value = timestamp + " assistant | " + text.Truncate(content, 200)
		} else if entry.ToolCalls != nil && len(*entry.ToolCalls) > 0 {
			calls := make([]string, len(*entry.ToolCalls))
			for i, call := range *entry.ToolCalls {
				calls[i] = call.Name + "(" + util.Collapse(text.Truncate(call.Arg, 60)) + ")"
			}
			value = timestamp + " assistant | [tools] " + strings.Join(calls, ", ")
		} else {
			return nil
		}
	case orchd.SessionViewEntryRole("tool"):
		tool := "tool"
		if entry.Tool != nil {
			tool = *entry.Tool
		}
		mark := ""
		if entry.IsError != nil && *entry.IsError {
			mark = " [err]"
		}
		content := ""
		if entry.Text != nil {
			content = util.Collapse(*entry.Text)
		}
		value = timestamp + " tool      | " + tool + mark + " " + sessionViewArrow + " " + text.Truncate(content, 120)
	}
	return &value
}
