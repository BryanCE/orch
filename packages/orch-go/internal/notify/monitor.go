package notify

import (
	"slices"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// InWatcherScope reports whether one streamed event belongs on this caller's default stream.
func InWatcherScope(event View, scope types.ResolvedCallerScope, callerSpace *string) bool {
	key := event.Key
	// The key IS the minted id (A1), so there is one lookup and no second id space.
	agentID := shared.IsAgentId(key)
	// A message event is keyed by its RECIPIENT, so mail a worker sent this session
	// carries this session's own key. That is the only event of its own a session
	// watches: its own transitions are what it is doing, not what it owns.
	if scope.Address != nil && key == *scope.Address {
		return event.Type == "message"
	}
	if !agentID || !shared.WithinSpaceCeiling(event.Space, callerSpace) {
		return false
	}
	return policy.AgentInScope(policy.AgentScopeInput{
		SpaceWide:       !scope.Mine,
		MineAddress:     scope.Address,
		LeaseOwner:      event.Holder,
		RecordSpawnedBy: event.SpawnedBy,
	})
}

// OnMonitor returns whether one event belongs on the monitor: an agent state in `monitor.on`, a
// worker's report, or the end of a watched lock wait (got it, or gave up). A mid-turn
// flip (working, idle, a blocked signal and release) is the noise the monitor exists to drop.
func OnMonitor(on []orchd.AgentState) func(event View) bool {
	listed := func(state orchd.AgentState) bool {
		return slices.Contains(on, state)
	}
	waiting := orchd.AgentState("waiting")
	return func(event View) bool {
		if event.Type == "message" {
			return true
		}
		if event.Type == "transition" && orEmpty(event.OldState) == string(waiting) && listed(waiting) {
			return true
		}
		state := EventState(event)
		return state != nil && listed(*state)
	}
}

// RenderEventLine renders one readable line: what happened, and nothing about the fleet's books. Cost and pack
// capacity are `orch status` columns; on a stream they buried the one thing the line says.
func RenderEventLine(event View, coordinate *string, summaryChars int) string {
	// Mail is keyed by its recipient, so its line names the event, not that recipient.
	if event.Type == "message" {
		return mailLine(event.Mail, summaryChars)
	}
	// The plexer coordinate is opaque: echo it verbatim and never resolve it to a
	// configured label that could make the coordinate look like an orch-chosen name.
	titled := event
	titled.Space = new(string)
	if coordinate != nil {
		titled.Space = coordinate
	}
	title := NotificationText(titled, true, summaryChars).Title
	if event.Type == "harness" {
		return title
	}
	return title + "  " + eventStateChange(event)
}

// mailCode is the code `orch message read` takes: the first group of the mail's id.
func mailCode(id string) string {
	return strings.SplitN(id, "-", 2)[0]
}

// mailLine renders `MESSAGE <code> from <name>: <text>`, the text cut at `summaryChars`; the code reads all of it.
func mailLine(mail *orchd.NotifyMail, summaryChars int) string {
	if mail == nil {
		mail = &orchd.NotifyMail{}
	}
	sender := ""
	if mail.From != nil {
		sender = " from " + *mail.From
	}
	return "MESSAGE " + mailCode(mail.Id) + sender + ": " + text.Truncate(OneLine(mail.Text), summaryChars)
}

func eventStateChange(event View) string {
	oldState := orEmpty(event.OldState)
	switch event.Type {
	case "asking":
		gaveUp := ""
		if event.GaveUp {
			gaveUp = "; gave up"
		}
		return oldState + util.ARROW + "asking (asked " + strconv.FormatFloat(event.AskCount, 'f', -1, 64) + "x" + gaveUp + ")"
	case "transition", "closed", "task":
		return oldState + util.ARROW + event.NewState
	default:
		return ""
	}
}
