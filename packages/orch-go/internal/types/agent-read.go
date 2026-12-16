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

// ResultSource is where a result came from.
type ResultSource = orchd.ResultSource

const (
	ResultSourcePresence = orchd.ResultSourcePresence
	ResultSourceDispatch = orchd.ResultSourceDispatch
	ResultSourceHistory  = orchd.ResultSourceHistory
	ResultSourceSession  = orchd.ResultSourceSession
)

// ResultLookup is an agent result or the reason it is missing.
type ResultLookup interface {
	Kind() resultLookupKind
	isResultLookup()
}

// resultLookupKind identifies a result lookup shape.
type resultLookupKind = orchd.AgentResultLookupKind

// FoundResultLookup is a found result.
type FoundResultLookup struct {
	Source  ResultSource    `json:"source"`
	Payload orchd.JsonValue `json:"payload"`
}

// Kind identifies a found result.
func (FoundResultLookup) Kind() resultLookupKind { return orchd.AgentResultLookupKindFound }
func (FoundResultLookup) isResultLookup()        {}

// MissingResultLookup is a missing result.
type MissingResultLookup struct {
	Reason string `json:"reason"`
}

// Kind identifies a missing result.
func (MissingResultLookup) Kind() resultLookupKind { return orchd.AgentResultLookupKindMissing }
func (MissingResultLookup) isResultLookup()        {}

// TailLookup is the agent session tail or the reason it is missing.
type TailLookup interface {
	Kind() tailLookupKind
	isTailLookup()
}

// tailLookupKind identifies a tail lookup shape.
type tailLookupKind = orchd.AgentTailLookupKind

// FoundTailLookup is the agent's session tail.
type FoundTailLookup struct {
	SessionPath orchd.Optional[string] `json:"sessionPath"`
	View        orchd.SessionView      `json:"view"`
}

// Kind identifies a found session tail.
func (FoundTailLookup) Kind() tailLookupKind { return orchd.AgentTailLookupKindFound }
func (FoundTailLookup) isTailLookup()        {}

// MissingTailLookup explains why a session tail is missing.
type MissingTailLookup struct {
	Reason string `json:"reason"`
}

// Kind identifies a missing session tail.
func (MissingTailLookup) Kind() tailLookupKind { return orchd.AgentTailLookupKindMissing }
func (MissingTailLookup) isTailLookup()        {}

// SessionLookup is the agent session or the reason it is missing.
type SessionLookup interface {
	Kind() orchd.AgentSessionLookupKind
	isSessionLookup()
}

// FoundSessionLookup is the agent's session.
type FoundSessionLookup struct {
	SessionPath string             `json:"sessionPath"`
	View        *orchd.SessionView `json:"view"`
}

// Kind identifies a found session.
func (FoundSessionLookup) Kind() orchd.AgentSessionLookupKind {
	return orchd.AgentSessionLookupKindFound
}
func (FoundSessionLookup) isSessionLookup() {}

// MissingSessionLookup explains why a session is missing.
type MissingSessionLookup struct {
	Reason string `json:"reason"`
}

// Kind identifies a missing session.
func (MissingSessionLookup) Kind() orchd.AgentSessionLookupKind {
	return orchd.AgentSessionLookupKindMissing
}
func (MissingSessionLookup) isSessionLookup() {}

// ScreenLookup is the last lines of an agent's screen or why it has none.
type ScreenLookup interface{ Kind() screenLookupKind }

// screenLookupKind identifies a screen lookup shape.
type screenLookupKind = orchd.AgentScreenLookupKind

// FoundScreenLookup is the agent's screen text.
type FoundScreenLookup struct {
	Handle string `json:"handle"`
	Text   string `json:"text"`
}

// Kind identifies a found screen.
func (FoundScreenLookup) Kind() screenLookupKind { return orchd.AgentScreenLookupKindFound }

// AnswerScreenLookup explains why the agent has no screen.
type AnswerScreenLookup struct {
	Reason ScreenAnswerReason `json:"reason"`
	Text   string             `json:"text"`
}

// Kind identifies an answer with no screen.
func (AnswerScreenLookup) Kind() screenLookupKind { return orchd.AgentScreenLookupKindAnswer }

// ScreenAnswerReason is why a screen is unavailable.
type ScreenAnswerReason = orchd.PaneAnswerReason
