// Package types holds the shapes that orch's TypeScript types declare, one Go file per TypeScript file.
package types

import (
	"encoding/json"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// lookupKind reads the discriminating kind of a lookup's JSON.
func lookupKind(raw json.RawMessage, name string) (string, error) {
	var head struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return "", fmt.Errorf("%s is not a JSON object: %w", name, err)
	}
	return head.Kind, nil
}

// decodeLookup decodes raw, a lookup named name whose kind is "found" or "missing", as F or M and
// gives it as L. found also checks a decoded F.
func decodeLookup[L, F, M any](raw json.RawMessage, name string, found func(F) (L, error), missing func(M) L) (L, error) {
	var none L
	kind, err := lookupKind(raw, name)
	if err != nil {
		return none, err
	}
	switch kind {
	case "found":
		var value F
		if err := json.Unmarshal(raw, &value); err != nil {
			return none, fmt.Errorf("malformed found %s: %w", name, err)
		}
		return found(value)
	case "missing":
		var value M
		if err := json.Unmarshal(raw, &value); err != nil {
			return none, fmt.Errorf("malformed missing %s: %w", name, err)
		}
		return missing(value), nil
	}
	return none, fmt.Errorf("unknown %s kind %q", name, kind)
}

// ParseResultLookup parses the Lookup JSON of an orchd.AgentReading that reads a result.
func ParseResultLookup(raw json.RawMessage) (ResultLookup, error) {
	return decodeLookup(raw, "result lookup", func(found FoundResultLookup) (ResultLookup, error) {
		if !found.Source.Valid() {
			return nil, fmt.Errorf("unknown result source %q", found.Source)
		}
		return found, nil
	}, func(missing MissingResultLookup) ResultLookup {
		return missing
	})
}

// ParseTailLookup parses the Lookup JSON of an orchd.AgentReading that reads a session tail.
func ParseTailLookup(raw json.RawMessage) (TailLookup, error) {
	return decodeLookup(raw, "tail lookup", func(found FoundTailLookup) (TailLookup, error) {
		return found, nil
	}, func(missing MissingTailLookup) TailLookup {
		return missing
	})
}

// ParseSessionLookup parses the Lookup JSON of an orchd.AgentReading that reads a session.
func ParseSessionLookup(raw json.RawMessage) (SessionLookup, error) {
	return decodeLookup(raw, "session lookup", func(found FoundSessionLookup) (SessionLookup, error) {
		return found, nil
	}, func(missing MissingSessionLookup) SessionLookup {
		return missing
	})
}

// ResultSources are the possible origins of a result.
var ResultSources = [...]ResultSource{ResultSourcePresence, ResultSourceDispatch, ResultSourceHistory, ResultSourceSession}

// ResultSource is where a result came from.
type ResultSource string

const (
	ResultSourcePresence ResultSource = "presence"
	ResultSourceDispatch ResultSource = "dispatch"
	ResultSourceHistory  ResultSource = "history"
	ResultSourceSession  ResultSource = "session"
)

// Valid reports whether the result source is declared.
func (v ResultSource) Valid() bool {
	return v == ResultSourcePresence || v == ResultSourceDispatch || v == ResultSourceHistory || v == ResultSourceSession
}

// ResultLookup is an agent result or the reason it is missing.
type ResultLookup interface{ Kind() ResultLookupKind }

// ResultLookupKind identifies a result lookup shape.
type ResultLookupKind string

const (
	ResultLookupKindFound   ResultLookupKind = "found"
	ResultLookupKindMissing ResultLookupKind = "missing"
)

// FoundResultLookup is a found result.
type FoundResultLookup struct {
	Source  ResultSource    `json:"source"`
	Payload orchd.JsonValue `json:"payload"`
}

// Kind identifies a found result.
func (FoundResultLookup) Kind() ResultLookupKind { return ResultLookupKindFound }

// MissingResultLookup is a missing result.
type MissingResultLookup struct {
	Reason string `json:"reason"`
}

// Kind identifies a missing result.
func (MissingResultLookup) Kind() ResultLookupKind { return ResultLookupKindMissing }

// TailLookup is the agent session tail or the reason it is missing.
type TailLookup interface{ Kind() TailLookupKind }

// TailLookupKind identifies a tail lookup shape.
type TailLookupKind string

const (
	TailLookupKindFound   TailLookupKind = "found"
	TailLookupKindMissing TailLookupKind = "missing"
)

// FoundTailLookup is the agent's session tail.
type FoundTailLookup struct {
	SessionPath *string           `json:"sessionPath"`
	View        orchd.SessionView `json:"view"`
}

// Kind identifies a found session tail.
func (FoundTailLookup) Kind() TailLookupKind { return TailLookupKindFound }

// MissingTailLookup explains why a session tail is missing.
type MissingTailLookup struct {
	Reason string `json:"reason"`
}

// Kind identifies a missing session tail.
func (MissingTailLookup) Kind() TailLookupKind { return TailLookupKindMissing }

// SessionLookup is the agent session or the reason it is missing.
type SessionLookup interface{ Kind() SessionLookupKind }

// SessionLookupKind identifies a session lookup shape.
type SessionLookupKind string

const (
	SessionLookupKindFound   SessionLookupKind = "found"
	SessionLookupKindMissing SessionLookupKind = "missing"
)

// FoundSessionLookup is the agent's session.
type FoundSessionLookup struct {
	SessionPath string             `json:"sessionPath"`
	View        *orchd.SessionView `json:"view"`
}

// Kind identifies a found session.
func (FoundSessionLookup) Kind() SessionLookupKind { return SessionLookupKindFound }

// MissingSessionLookup explains why a session is missing.
type MissingSessionLookup struct {
	Reason string `json:"reason"`
}

// Kind identifies a missing session.
func (MissingSessionLookup) Kind() SessionLookupKind { return SessionLookupKindMissing }

// ScreenLookup is the last lines of an agent's screen or why it has none.
type ScreenLookup interface{ Kind() ScreenLookupKind }

// ScreenLookupKind identifies a screen lookup shape.
type ScreenLookupKind string

const (
	ScreenLookupKindFound  ScreenLookupKind = "found"
	ScreenLookupKindAnswer ScreenLookupKind = "answer"
)

// FoundScreenLookup is the agent's screen text.
type FoundScreenLookup struct {
	Handle string `json:"handle"`
	Text   string `json:"text"`
}

// Kind identifies a found screen.
func (FoundScreenLookup) Kind() ScreenLookupKind { return ScreenLookupKindFound }

// AnswerScreenLookup explains why the agent has no screen.
type AnswerScreenLookup struct {
	Reason ScreenAnswerReason `json:"reason"`
	Text   string             `json:"text"`
}

// Kind identifies an answer with no screen.
func (AnswerScreenLookup) Kind() ScreenLookupKind { return ScreenLookupKindAnswer }

// ScreenAnswerReason is why a screen is unavailable.
type ScreenAnswerReason string

const (
	ScreenAnswerReasonNoPane            ScreenAnswerReason = "no-pane"
	ScreenAnswerReasonNoEnvironmentRole ScreenAnswerReason = "no-environment-role"
)

// Valid reports whether the screen answer reason is declared.
func (v ScreenAnswerReason) Valid() bool {
	return v == ScreenAnswerReasonNoPane || v == ScreenAnswerReasonNoEnvironmentRole
}

// LogFilter selects log records about an agent.
type LogFilter struct {
	Since    *int64    `json:"since,omitempty"`
	Level    *LogLevel `json:"level,omitempty"`
	Dispatch *string   `json:"dispatch,omitempty"`
}
