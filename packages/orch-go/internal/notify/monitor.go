package notify

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// monitorText reads a string field of an event, and whether it is one.
func monitorText(event map[string]any, key string) (string, bool) {
	value, ok := event[key].(string)
	return value, ok
}

// monitorOptional reads an optional string field of an event.
func monitorOptional(event map[string]any, key string) *string {
	if value, ok := monitorText(event, key); ok {
		return &value
	}
	return nil
}

// InWatcherScope reports whether one streamed event belongs on this caller's default stream.
func InWatcherScope(event map[string]any, scope types.ResolvedCallerScope, callerSpace *string) bool {
	key, _ := monitorText(event, "key")
	eventType, _ := monitorText(event, "type")
	// The key IS the minted id (A1), so there is one lookup and no second id space.
	agentID := shared.IsAgentId(key)
	// A message event is keyed by its RECIPIENT, so mail a worker sent this session
	// carries this session's own key. That is the only event of its own a session
	// watches: its own transitions are what it is doing, not what it owns.
	if scope.Address != nil && key == *scope.Address {
		return eventType == "message"
	}
	if !agentID || !shared.WithinSpaceCeiling(monitorOptional(event, "space"), callerSpace) {
		return false
	}
	return policy.AgentInScope(policy.AgentScopeInput{
		SpaceWide:       !scope.Mine,
		MineAddress:     scope.Address,
		LeaseOwner:      monitorOptional(event, "holder"),
		RecordSpawnedBy: monitorOptional(event, "spawnedBy"),
	})
}

// OnMonitor returns whether one event belongs on the monitor: an agent state in `monitor.on`, a
// worker's report, or the end of a watched lock wait (got it, or gave up). A mid-turn
// flip (working, idle, a blocked signal and release) is the noise the monitor exists to drop.
func OnMonitor(on []orchd.AgentState) func(event map[string]any) bool {
	listed := func(state orchd.AgentState) bool {
		for _, candidate := range on {
			if candidate == state {
				return true
			}
		}
		return false
	}
	waiting := orchd.AgentState("waiting")
	return func(event map[string]any) bool {
		eventType, _ := monitorText(event, "type")
		if eventType == "message" {
			return true
		}
		oldState, _ := monitorText(event, "oldState")
		if eventType == "transition" && oldState == string(waiting) && listed(waiting) {
			return true
		}
		var newState *orchd.AgentState
		if value, ok := monitorText(event, "newState"); ok {
			state := orchd.AgentState(value)
			newState = &state
		}
		state := EventState(Event{Type: eventType, NewState: newState})
		return state != nil && listed(*state)
	}
}

// RenderEventLine renders one readable line: what happened, and nothing about the fleet's books. Cost and pack
// capacity are `orch status` columns; on a stream they buried the one thing the line says.
func RenderEventLine(event map[string]any, coordinate *string, summaryChars int) string {
	// The plexer coordinate is opaque: echo it verbatim and never resolve it to a
	// configured label that could make the coordinate look like an orch-chosen name.
	textEvent := make(map[string]any, len(event)+1)
	for key, value := range event {
		textEvent[key] = value
	}
	textEvent["space"] = ""
	if coordinate != nil {
		textEvent["space"] = *coordinate
	}
	eventType, _ := monitorText(event, "type")
	// Mail is keyed by its recipient, so its line names the event, not that recipient.
	if eventType == "message" {
		mail, _ := event["mail"].(map[string]any)
		return mailLine(mail, summaryChars)
	}
	title := NotificationText(textEvent, true, summaryChars)["title"]
	if eventType == "harness" {
		return title
	}
	return title + "  " + eventStateChange(event)
}

// mailCode is the code `orch message read` takes: the first group of the mail's id.
func mailCode(id string) string {
	return strings.SplitN(id, "-", 2)[0]
}

// mailLine renders `MESSAGE <code> from <name>: <text>`, the text cut at `summaryChars`; the code reads all of it.
func mailLine(mail map[string]any, summaryChars int) string {
	sender := ""
	if from, ok := monitorText(mail, "from"); ok {
		sender = " from " + from
	}
	id, _ := monitorText(mail, "id")
	body, _ := monitorText(mail, "text")
	return "MESSAGE " + mailCode(id) + sender + ": " + text.Truncate(OneLine(body), summaryChars)
}

// monitorNumber prints a number as JavaScript does: a whole one without a decimal point.
func monitorNumber(value any) string {
	if number, ok := value.(float64); ok {
		return strconv.FormatFloat(number, 'f', -1, 64)
	}
	return fmt.Sprint(value)
}

func eventStateChange(event map[string]any) string {
	eventType, _ := monitorText(event, "type")
	oldState, _ := monitorText(event, "oldState")
	switch eventType {
	case "asking":
		gaveUp := ""
		if value, _ := event["gaveUp"].(bool); value {
			gaveUp = "; gave up"
		}
		return oldState + util.ARROW + "asking (asked " + monitorNumber(event["askCount"]) + "x" + gaveUp + ")"
	case "transition", "closed", "task":
		newState, _ := monitorText(event, "newState")
		return oldState + util.ARROW + newState
	default:
		return ""
	}
}
