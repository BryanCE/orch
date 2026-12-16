// Package notify formats notification events and remediation guidance.
package notify

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

var spaceColors = []string{"#2563eb", "#16a34a", "#d97706", "#dc2626", "#9333ea", "#0891b2", "#db2777", "#4f46e5"}
var spaceAnsi = []int{34, 32, 33, 31, 35, 36, 35, 34}

// OneLine returns text with whitespace collapsed to one line.
func OneLine(text string) string {
	return js.Trim(regexp.MustCompile(`[`+js.SpaceClass+`]+`).ReplaceAllString(text, " "))
}

// OneLineError returns an error's message with whitespace collapsed to one line.
func OneLineError(err error) string { return OneLine(err.Error()) }

// spaceColor returns the stable palette color for a space.
func spaceColor(space string) string {
	// FNV-1a over UTF-16 code units, as JavaScript charCodeAt does.
	value := uint32(2166136261)
	for _, r := range space {
		if r <= 0xffff {
			value = (value ^ uint32(r)) * 16777619
		} else {
			u := uint32(r) - 0x10000
			value = (value ^ (0xd800 + u>>10)) * 16777619
			value = (value ^ (0xdc00 + u&0x3ff)) * 16777619
		}
	}
	return spaceColors[value%uint32(len(spaceColors))]
}

// SpaceLabelForKey returns the generic label used for an unassigned key.
func SpaceLabelForKey(_ string) string { return "space" }

// AbstractAgentLabel builds the harness-neutral label used when presence has no assigned name.
func AbstractAgentLabel(space, key string) string {
	if index := strings.LastIndex(key, ":"); index >= 0 {
		key = key[index+1:]
	}
	return fmt.Sprintf("%s/agent-%s", space, key)
}

// spaceTag formats a space name, optionally coloring it with its stable ANSI color.
func spaceTag(space string, colorize bool) string {
	if !colorize {
		return "[" + space + "]"
	}
	return fmt.Sprintf("\x1b[%dm[%s]\x1b[0m", spaceAnsi[spaceColorIndex(space)], space)
}

func spaceColorIndex(space string) int {
	for index, color := range spaceColors {
		if color == spaceColor(space) { // duplicate colors are not present
			return index
		}
	}
	return 0
}

func trimmedText(value orchd.Optional[string]) orchd.Optional[string] {
	if !value.Set {
		return orchd.Optional[string]{}
	}
	return orchd.NonEmpty(js.Trim(value.Value))
}

func eventSpace(event view) string {
	if event.Space.Set {
		return event.Space.Value
	}
	return SpaceLabelForKey(event.Key)
}

func eventAgent(event view, space string) string {
	for _, name := range []orchd.Optional[string]{event.Name, event.Agent} {
		if trimmed := strings.TrimSpace(name.Value); trimmed != "" {
			return trimmed
		}
	}
	return AbstractAgentLabel(space, event.Key)
}

func lockWaitSummary(event view) string {
	if event.Reason.Set {
		return event.Reason.Value
	}
	if task := event.Task.Value; task != "" {
		return task
	}
	return "lock wait"
}

func transitionSummary(event view) string {
	task := event.Task.Value
	switch event.NewState {
	case "done":
		return doneSummary(event)
	case "error":
		if event.LastError.Set {
			return event.LastError.Value
		}
		return taskOr(task, "agent error")
	case "blocked":
		return taskOr(task, "agent needs input")
	case "waiting":
		return lockWaitSummary(event)
	default:
		if event.OldState.Value == "waiting" {
			return lockWaitSummary(event)
		}
		return taskOr(task, "state changed")
	}
}

// doneSummary is a finished agent's last text, else its trimmed task.
func doneSummary(event view) string {
	if last := trimmedText(event.LastText); last.Set {
		return last.Value
	}
	if trimmed := text.TextString(event.Task.Value); trimmed.Set {
		return trimmed.Value
	}
	return "state changed"
}

// taskOr is the task when there is one, else fallback.
func taskOr(task, fallback string) string {
	if task != "" {
		return task
	}
	return fallback
}

func mailSummary(mail *orchd.NotifyMail) string {
	if mail == nil {
		return ""
	}
	if from := mail.From.Value; from != "" {
		return from + ": " + mail.Text
	}
	return mail.Text
}

func summary(event view) string {
	task := event.Task.Value
	switch event.Type {
	case "transition":
		return transitionSummary(event)
	case "asking":
		if task != "" {
			return task
		}
		return "agent is asking"
	case "message":
		return mailSummary(event.Mail)
	case "closed":
		return "closed"
	case "harness":
		if event.Summary == "" {
			return event.Event
		}
		return event.Event + " " + event.Summary
	case "task":
		return task
	default:
		return ""
	}
}
func safeSummary(value string, max int) string {
	value = OneLine(value)
	value = regexp.MustCompile(`(?i)^Q:[`+js.SpaceClass+`]*`).ReplaceAllString(value, "")
	return text.Truncate(value, max)
}

// Text is the title and body of one notification.
type Text struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

func notificationDetails(event view, space, title string) []string {
	details := []string{title, fmt.Sprintf("Space: %s (%s)", space, spaceColor(space))}
	for _, field := range []struct{ label, value string }{{"Tab", event.Tab.Value}, {"Model", event.Model.Value}} {
		if field.value != "" {
			details = append(details, field.label+": "+field.value)
		}
	}
	if task := event.Task.Value; task != "" && event.NewState != "blocked" {
		details = append(details, "Task: "+OneLine(task))
	}
	if lastError := event.LastError.Value; lastError != "" && event.NewState != "error" {
		details = append(details, "Error: "+OneLine(lastError))
	}
	if event.Cost.Set {
		details = append(details, fmt.Sprintf("Cost: $%.2f", event.Cost.Value))
	}
	return details
}

// NotificationText builds the canonical notification title and body.
func NotificationText(event view, colorize bool, summaryChars int) Text {
	space := eventSpace(event)
	state := event.NewState
	if state == "" {
		state = "unknown"
	}
	heading := strings.ToUpper(OneLine(state)) + " "
	if space != "" {
		heading += spaceTag(space, colorize) + " "
	}
	title := heading + eventAgent(event, space) + ": " + safeSummary(summary(event), summaryChars)
	return Text{Title: title, Body: strings.Join(notificationDetails(event, space, title), "\n")}
}

// notificationPayload is the structured form of the canonical notification text and event metadata.
// Its fields are in the order the payload is written.
type notificationPayload struct {
	Title      string              `json:"title"`
	Body       string              `json:"body"`
	Space      string              `json:"space"`
	SpaceColor string              `json:"spaceColor"`
	Host       string              `json:"host"`
	Key        string              `json:"key"`
	Agent      string              `json:"agent"`
	Name       types.Null[string]  `json:"name"`
	Tab        types.Null[string]  `json:"tab"`
	Model      types.Null[string]  `json:"model"`
	OldState   types.Null[string]  `json:"oldState"`
	NewState   string              `json:"newState"`
	Seq        types.Null[float64] `json:"seq"`
	Task       types.Null[string]  `json:"task"`
	Cost       types.Null[float64] `json:"cost"`
	Ts         string              `json:"ts"`
	LastError  types.Null[string]  `json:"lastError"`
}

func payloadValue[T orchd.Scalar](value orchd.Optional[T]) types.Null[T] {
	return types.Null[T]{Set: value.Set, Value: value.Value}
}

// Payload builds the canonical structured payload consumed by non-text sinks, as JSON.
func Payload(event view, summaryChars int) string {
	notification := NotificationText(event, false, summaryChars)
	space := eventSpace(event)
	encoded, err := orchjson.Stringify(notificationPayload{
		Title:      notification.Title,
		Body:       notification.Body,
		Space:      space,
		SpaceColor: spaceColor(space),
		Host:       event.Host.Name,
		Key:        event.Key,
		Agent:      eventAgent(event, space),
		Name:       payloadValue(event.Name),
		Tab:        payloadValue(event.Tab),
		Model:      payloadValue(event.Model),
		OldState:   payloadValue(event.OldState),
		NewState:   event.NewState,
		Seq:        payloadValue(event.Seq),
		Task:       payloadValue(event.Task),
		Cost:       payloadValue(event.Cost),
		Ts:         event.Ts,
		LastError:  payloadValue(event.LastError),
	}, false)
	if err != nil {
		return ""
	}
	return encoded
}

// NotifySinkLabel returns the display label for a notification sink.
func NotifySinkLabel(sink types.NotifyEntry) string {
	switch sink.ID {
	case "webhook":
		if !sink.URL.Set {
			return "webhook "
		}
		return "webhook " + sink.URL.Value
	case "command":
		if sink.Command == nil {
			return "command "
		}
		if sink.Command.Argv != nil {
			return "command " + strings.Join(sink.Command.Argv, " ")
		}
		return "command "
	default:
		return string(sink.ID)
	}
}
