// Package notify formats notification events and remediation guidance.
package notify

import (
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"regexp"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

var spaceColors = []string{"#2563eb", "#16a34a", "#d97706", "#dc2626", "#9333ea", "#0891b2", "#db2777", "#4f46e5"}
var spaceAnsi = []int{34, 32, 33, 31, 35, 36, 35, 34}

// OneLine returns an error message with whitespace collapsed to one line.
func OneLine(value any) string {
	return js.Trim(regexp.MustCompile(`[`+js.SpaceClass+`]+`).ReplaceAllString(util.ErrorMessage(value), " "))
}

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

func stringField(event map[string]any, key string) string {
	value, _ := event[key].(string)
	return value
}
func optionalTrimmed(event map[string]any, key string) string {
	return strings.TrimSpace(stringField(event, key))
}
func eventSpace(event map[string]any) string {
	if value, ok := event["space"].(string); ok {
		return value
	}
	return SpaceLabelForKey(stringField(event, "key"))
}
func eventAgent(event map[string]any, space string) string {
	for _, key := range []string{"name", "agent"} {
		if value := optionalTrimmed(event, key); value != "" {
			return value
		}
	}
	return AbstractAgentLabel(space, stringField(event, "key"))
}
func summary(event map[string]any) string {
	task := stringField(event, "task")
	switch stringField(event, "type") {
	case "transition":
		state := stringField(event, "newState")
		switch state {
		case "done":
			if value := text.TextValue(event["lastText"]); value != nil {
				return *value
			}
			if value := text.TextValue(task); value != nil {
				return *value
			}
			return "state changed"
		case "error":
			if value, ok := event["lastError"].(string); ok {
				return value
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
			if value, ok := event["reason"].(string); ok {
				return value
			}
			if task != "" {
				return task
			}
			return "lock wait"
		default:
			if stringField(event, "oldState") == "waiting" {
				if value, ok := event["reason"].(string); ok {
					return value
				}
				if task != "" {
					return task
				}
				return "lock wait"
			}
			if task != "" {
				return task
			}
			return "state changed"
		}
	case "asking":
		if task != "" {
			return task
		}
		return "agent is asking"
	case "message":
		mail, _ := event["mail"].(map[string]any)
		from, _ := mail["from"].(string)
		message := stringField(mail, "text")
		if from == "" {
			return message
		}
		return from + ": " + message
	case "closed":
		return "closed"
	case "harness":
		if stringField(event, "summary") == "" {
			return stringField(event, "event")
		}
		return stringField(event, "event") + " " + stringField(event, "summary")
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
func notificationText(event map[string]any, colorize bool, summaryChars int) (string, string) {
	space := eventSpace(event)
	state := stringField(event, "newState")
	if state == "" {
		state = "unknown"
	}
	heading := strings.ToUpper(OneLine(state)) + " "
	if space != "" {
		heading += SpaceTag(space, colorize) + " "
	}
	title := heading + eventAgent(event, space) + ": " + safeSummary(summary(event), summaryChars)
	details := []string{title, fmt.Sprintf("Space: %s (%s)", space, SpaceColor(space))}
	for _, field := range []struct{ key, label string }{{"tab", "Tab"}, {"model", "Model"}} {
		if value := stringField(event, field.key); value != "" {
			details = append(details, field.label+": "+value)
		}
	}
	if task := stringField(event, "task"); task != "" && stringField(event, "newState") != "blocked" {
		details = append(details, "Task: "+OneLine(task))
	}
	if lastError := stringField(event, "lastError"); lastError != "" && stringField(event, "newState") != "error" {
		details = append(details, "Error: "+OneLine(lastError))
	}
	if cost, ok := event["cost"].(float64); ok {
		details = append(details, fmt.Sprintf("Cost: $%.2f", cost))
	}
	return title, strings.Join(details, "\n")
}

// notificationPayload is the structured form of the canonical notification text and event metadata.
// Its fields are in the order the payload is written.
type notificationPayload struct {
	Title      string   `json:"title"`
	Body       string   `json:"body"`
	Space      string   `json:"space"`
	SpaceColor string   `json:"spaceColor"`
	Host       string   `json:"host"`
	Key        string   `json:"key"`
	Agent      string   `json:"agent"`
	Name       *string  `json:"name"`
	Tab        *string  `json:"tab"`
	Model      *string  `json:"model"`
	OldState   *string  `json:"oldState"`
	NewState   string   `json:"newState"`
	Seq        *float64 `json:"seq"`
	Task       *string  `json:"task"`
	Cost       *float64 `json:"cost"`
	Ts         string   `json:"ts"`
	LastError  *string  `json:"lastError"`
}

// eventString is a string field of the event, or nil when it is absent or null.
func eventString(event map[string]any, key string) *string {
	if value, ok := event[key].(string); ok {
		return &value
	}
	return nil
}

// eventNumber is a number field of the event, or nil when it is absent or null.
func eventNumber(event map[string]any, key string) *float64 {
	if value, ok := event[key].(float64); ok {
		return &value
	}
	return nil
}

// Payload builds the canonical structured payload consumed by non-text sinks, as JSON.
func Payload(event map[string]any, summaryChars int) string {
	title, body := notificationText(event, false, summaryChars)
	space := eventSpace(event)
	hostName := ""
	if host, ok := event["host"].(map[string]any); ok {
		hostName = stringField(host, "name")
	}
	payload := notificationPayload{
		Title:      title,
		Body:       body,
		Space:      space,
		SpaceColor: SpaceColor(space),
		Host:       hostName,
		Key:        stringField(event, "key"),
		Agent:      eventAgent(event, space),
		Name:       eventString(event, "name"),
		Tab:        eventString(event, "tab"),
		Model:      eventString(event, "model"),
		OldState:   eventString(event, "oldState"),
		NewState:   stringField(event, "newState"),
		Seq:        eventNumber(event, "seq"),
		Task:       eventString(event, "task"),
		Cost:       eventNumber(event, "cost"),
		Ts:         stringField(event, "ts"),
		LastError:  eventString(event, "lastError"),
	}
	text, err := orchjson.Stringify(payload, false)
	if err != nil {
		return ""
	}
	return text
}

// NotificationText builds the canonical notification title and body.
func NotificationText(event map[string]any, colorize bool, summaryChars int) map[string]string {
	title, body := notificationText(event, colorize, summaryChars)
	return map[string]string{"title": title, "body": body}
}

// NotifySinkLabel returns the display label for a notification sink.
func NotifySinkLabel(sink map[string]any) string {
	id := stringField(sink, "id")
	switch id {
	case "webhook":
		return "webhook " + stringField(sink, "url")
	case "command":
		parts, ok := sink["command"].([]any)
		if !ok {
			return "command "
		}
		values := make([]string, 0, len(parts))
		for _, part := range parts {
			values = append(values, fmt.Sprint(part))
		}
		return "command " + strings.Join(values, " ")
	default:
		return id
	}
}
