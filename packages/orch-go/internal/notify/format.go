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

// SpaceColor returns the stable palette color for a space.
func SpaceColor(space string) string {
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

// SpaceTag formats a space name, optionally coloring it with its stable ANSI color.
func SpaceTag(space string, colorize bool) string {
	if !colorize {
		return "[" + space + "]"
	}
	return fmt.Sprintf("\x1b[%dm[%s]\x1b[0m", spaceAnsi[spaceColorIndex(space)], space)
}

func spaceColorIndex(space string) int {
	for index, color := range spaceColors {
		if color == SpaceColor(space) { // duplicate colors are not present
			return index
		}
	}
	return 0
}

func orEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func trimmedText(value *string) *string {
	if value == nil {
		return nil
	}
	return text.TextString(*value)
}

func eventSpace(event View) string {
	if event.Space != nil {
		return *event.Space
	}
	return SpaceLabelForKey(event.Key)
}

func eventAgent(event View, space string) string {
	for _, name := range []*string{event.Name, event.Agent} {
		if trimmed := strings.TrimSpace(orEmpty(name)); trimmed != "" {
			return trimmed
		}
	}
	return AbstractAgentLabel(space, event.Key)
}

func lockWaitSummary(event View) string {
	if event.Reason != nil {
		return *event.Reason
	}
	if task := orEmpty(event.Task); task != "" {
		return task
	}
	return "lock wait"
}

func transitionSummary(event View) string {
	task := orEmpty(event.Task)
	switch event.NewState {
	case "done":
		if last := trimmedText(event.LastText); last != nil {
			return *last
		}
		if trimmed := text.TextString(task); trimmed != nil {
			return *trimmed
		}
		return "state changed"
	case "error":
		if event.LastError != nil {
			return *event.LastError
		}
		if task != "" {
			return task
		}
		return "agent error"
	case "blocked":
		if task != "" {
			return task
		}
		return "agent needs input"
	case "waiting":
		return lockWaitSummary(event)
	default:
		if orEmpty(event.OldState) == "waiting" {
			return lockWaitSummary(event)
		}
		if task != "" {
			return task
		}
		return "state changed"
	}
}

func mailSummary(mail *orchd.NotifyMail) string {
	if mail == nil {
		return ""
	}
	if from := orEmpty(mail.From); from != "" {
		return from + ": " + mail.Text
	}
	return mail.Text
}

func summary(event View) string {
	task := orEmpty(event.Task)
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

func notificationDetails(event View, space, title string) []string {
	details := []string{title, fmt.Sprintf("Space: %s (%s)", space, SpaceColor(space))}
	for _, field := range []struct{ label, value string }{{"Tab", orEmpty(event.Tab)}, {"Model", orEmpty(event.Model)}} {
		if field.value != "" {
			details = append(details, field.label+": "+field.value)
		}
	}
	if task := orEmpty(event.Task); task != "" && event.NewState != "blocked" {
		details = append(details, "Task: "+OneLine(task))
	}
	if lastError := orEmpty(event.LastError); lastError != "" && event.NewState != "error" {
		details = append(details, "Error: "+OneLine(lastError))
	}
	if event.Cost != nil {
		details = append(details, fmt.Sprintf("Cost: $%.2f", *event.Cost))
	}
	return details
}

// NotificationText builds the canonical notification title and body.
func NotificationText(event View, colorize bool, summaryChars int) Text {
	space := eventSpace(event)
	state := event.NewState
	if state == "" {
		state = "unknown"
	}
	heading := strings.ToUpper(OneLine(state)) + " "
	if space != "" {
		heading += SpaceTag(space, colorize) + " "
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

func payloadValue[T any](value *T) types.Null[T] {
	if value == nil {
		return types.Null[T]{}
	}
	return types.Null[T]{Set: true, Value: *value}
}

// Payload builds the canonical structured payload consumed by non-text sinks, as JSON.
func Payload(event View, summaryChars int) string {
	notification := NotificationText(event, false, summaryChars)
	space := eventSpace(event)
	encoded, err := orchjson.Stringify(notificationPayload{
		Title:      notification.Title,
		Body:       notification.Body,
		Space:      space,
		SpaceColor: SpaceColor(space),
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
		if sink.URL == nil {
			return "webhook "
		}
		return "webhook " + *sink.URL
	case "command":
		if sink.Command == nil {
			return "command "
		}
		if sink.Command.Argv != nil {
			return "command " + strings.Join(sink.Command.Argv, " ")
		}
		return "command "
	default:
		return sink.ID
	}
}
