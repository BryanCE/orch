// Package agent reads an agent's result, transcript, screen, and log.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/sessionview"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AgentReader is what the reader reads with: this orch dir, its logger, and the PTYs this orchd holds.
type AgentReader struct {
	OrchDir     types.OrchDir
	PackageRoot string
	Logger      types.Logger
	Held        func() AgentReadHeld
	Store       *store.Store
}

// AgentReadHeld is the part of the PTY holder the reader reads a held screen with.
type AgentReadHeld interface {
	Has(terminal types.HeldTerminal) bool
	Text(terminal types.HeldTerminal, lines int64) (string, error)
}

type readSubject struct {
	ctx         context.Context
	orchDir     types.OrchDir
	key         string
	label       string
	presence    *orchd.PresenceEntry
	adapter     *types.AgentAdapter
	sessionPath *string
	transcript  string
	logger      types.Logger
	db          *store.Store
}

// AgentLogger returns the logger for lines about one agent: its own when the key is an agent id.
func AgentLogger(logger types.Logger, key string) types.Logger {
	if shared.IsAgentId(key) {
		return logger.ForAgent(key)
	}
	return logger
}

func subjectOf(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, agent types.HereAgent, logger types.Logger) (readSubject, error) {
	key := string(agent.ID)
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return readSubject{}, err
	}
	presenceEntry, err := presence.PresenceEntry(ctx, db, key)
	if err != nil {
		return readSubject{}, err
	}
	label := key
	transcript := "harness"
	var adapter *types.AgentAdapter
	if view != nil {
		label = view.Name
		if found, ok := adapters.GetAdapter(string(view.HarnessId), packageRoot, db); ok {
			adapter = found
		}
		if view.Form != nil {
			transcript = types.FormSessionOwner[types.FormId(*view.Form)]
		}
	}
	var sessionPath *string
	if presenceEntry != nil && presenceEntry.Status != nil {
		sessionPath = presenceEntry.Status.SessionPath
	}
	return readSubject{ctx: ctx, orchDir: orchDir, key: key, label: label, presence: presenceEntry, adapter: adapter, sessionPath: sessionPath, transcript: transcript, logger: AgentLogger(logger, key), db: db}, nil
}

func readSession(subject readSubject) (*orchd.SessionView, error) {
	if subject.transcript == "orchd" {
		if subject.sessionPath == nil {
			return nil, nil
		}
		data, err := os.ReadFile(*subject.sessionPath)
		if err != nil {
			return nil, err
		}
		entries, err := ParseSessionLog(string(data))
		if err != nil {
			return nil, err
		}
		view := &orchd.SessionView{Entries: &entries}
		for _, entry := range entries {
			if entry.Text == nil {
				continue
			}
			if string(entry.Role) == "user" {
				view.Task = entry.Text
			}
			if string(entry.Role) == "assistant" {
				view.LastText = entry.Text
			}
		}
		return view, nil
	}
	if subject.adapter == nil || subject.adapter.SessionView == nil {
		return nil, nil
	}
	return subject.adapter.SessionView.ReadSessionView(types.SessionViewInput{SessionPath: subject.sessionPath}), nil
}

func sessionResult(subject readSubject) (types.ResultLookup, error) {
	var view *orchd.SessionView
	var err error
	if subject.transcript == "orchd" {
		view, err = readSession(subject)
		if err != nil {
			return nil, err
		}
	}
	var resultText *string
	if subject.transcript == "orchd" {
		if view != nil {
			resultText = view.LastText
		}
	} else if subject.adapter != nil {
		resultText, err = subject.adapter.Harness.ExtractResult(subject.ctx, types.ResultExtractionInput{SessionPath: subject.sessionPath})
		if err != nil {
			return nil, err
		}
	}
	if resultText == nil || *resultText == "" {
		return nil, nil
	}
	if view == nil {
		view, err = readSession(subject)
		if err != nil {
			return nil, err
		}
	}
	subject.logger.Info("result.adapter-fallback", nil, nil)
	payload, err := jsonValue(map[string]any{
		"text":        *resultText,
		"task":        sessionview.SessionViewValue(view, "task"),
		"model":       sessionview.SessionViewValue(view, "model"),
		"thinking":    sessionview.SessionViewValue(view, "thinking"),
		"tokens":      sessionview.SessionViewValue(view, "tokens"),
		"cost":        sessionview.SessionViewValue(view, "cost"),
		"turns":       sessionview.SessionViewValue(view, "turns"),
		"sessionPath": subject.sessionPath,
	})
	if err != nil {
		return nil, err
	}
	return types.FoundResultLookup{Source: types.ResultSourceSession, Payload: *payload}, nil
}

func endedRunResult(subject readSubject, dispatchID, state string) (types.ResultLookup, error) {
	result, err := sessionResult(subject)
	if err != nil || result != nil {
		return result, err
	}
	status := (*orchd.AgentStatusRow)(nil)
	if subject.presence != nil {
		status = subject.presence.Status
	}
	if status != nil && status.LastText != nil && *status.LastText != "" {
		subject.logger.Info("result.status-fallback", map[string]types.LogValue{"dispatchId": logString(dispatchID)}, nil)
		payload, err := jsonValue(map[string]any{"text": *status.LastText, "dispatchId": dispatchID, "task": status.Task})
		if err != nil {
			return nil, err
		}
		return types.FoundResultLookup{Source: types.ResultSourcePresence, Payload: *payload}, nil
	}
	return types.MissingResultLookup{Reason: fmt.Sprintf("Dispatch %s ended (%s) and reported no text.", dispatchID, state)}, nil
}

func dispatchResult(subject readSubject, dispatchID string) (types.ResultLookup, error) {
	run, err := subject.db.SelectRun(subject.ctx, dispatchID)
	if err != nil {
		return nil, err
	}
	if run != nil && run.Result == nil && agentstate.IsRunEndState(run.State) {
		return endedRunResult(subject, dispatchID, run.State)
	}
	if run == nil || run.Result == nil {
		state := "unrecorded"
		if run != nil {
			state = run.State
		}
		return types.MissingResultLookup{Reason: fmt.Sprintf("Dispatch %s has not settled (%s). Watch it with `orch events`, or read the task history with `orch runs %s`.", dispatchID, state, subject.label)}, nil
	}
	subject.logger.Info("result.current-dispatch", map[string]types.LogValue{"dispatchId": logString(dispatchID)}, nil)
	return types.FoundResultLookup{Source: types.ResultSourceDispatch, Payload: *run.Result}, nil
}

// ReadAgentResult returns the agent's current dispatch's result, then its reported result, newest run, or session text.
func ReadAgentResult(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, agent types.HereAgent, logger types.Logger) (types.ResultLookup, error) {
	subject, err := subjectOf(ctx, orchDir, packageRoot, db, agent, logger)
	if err != nil {
		return nil, err
	}
	var dispatchID *string
	if subject.presence != nil && subject.presence.Status != nil {
		dispatchID = subject.presence.Status.DispatchId
	}
	if dispatchID != nil && *dispatchID != "" {
		return dispatchResult(subject, *dispatchID)
	}
	if subject.presence != nil && subject.presence.Result != nil {
		payload, err := decodeJsonValue([]byte(*subject.presence.Result))
		if err != nil {
			return nil, err
		}
		return types.FoundResultLookup{Source: types.ResultSourcePresence, Payload: *payload}, nil
	}
	key := subject.key
	limit := 1
	historical, err := db.SelectRuns(ctx, &key, &limit)
	if err != nil {
		return nil, err
	}
	if len(historical) > 0 && historical[0].Result != nil {
		subject.logger.Info("result.history-fallback", nil, nil)
		return types.FoundResultLookup{Source: types.ResultSourceHistory, Payload: *historical[0].Result}, nil
	}
	result, err := sessionResult(subject)
	if err != nil || result != nil {
		return result, err
	}
	return types.MissingResultLookup{Reason: fmt.Sprintf("No result available for %q (no settled dispatch, no reported result, and no adapter-extractable session text).", subject.label)}, nil
}

// ReadAgentTail returns the agent's transcript with only its last lines entries.
func ReadAgentTail(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, agent types.HereAgent, lines int64, logger types.Logger) (types.TailLookup, error) {
	subject, err := subjectOf(ctx, orchDir, packageRoot, db, agent, logger)
	if err != nil {
		return nil, err
	}
	adapter := subject.adapter
	if subject.transcript == "harness" && (adapter == nil || adapter.SessionView == nil) {
		adapterID := "unknown adapter"
		if adapter != nil {
			adapterID = string(adapter.Id)
		}
		return types.MissingTailLookup{Reason: fmt.Sprintf("Target %q (%s) exposes no session tail; a session is read only through an adapter that declares one.", subject.label, adapterID)}, nil
	}
	view, err := readSession(subject)
	if err != nil {
		return nil, err
	}
	if view == nil {
		path := "unknown path"
		if subject.sessionPath != nil {
			path = *subject.sessionPath
		}
		return types.MissingTailLookup{Reason: fmt.Sprintf("No session data for %q (%s).", subject.label, path)}, nil
	}
	if view.Entries != nil {
		entries := *view.Entries
		start := len(entries) - int(lines)
		if lines < 0 {
			start = int(-lines)
		}
		if start < 0 {
			start = 0
		}
		if start > len(entries) {
			start = len(entries)
		}
		entries = append([]orchd.SessionViewEntry{}, entries[start:]...)
		view.Entries = &entries
	}
	return types.FoundTailLookup{SessionPath: subject.sessionPath, View: *view}, nil
}

func readAgentSession(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, agent types.HereAgent, logger types.Logger) (types.SessionLookup, error) {
	subject, err := subjectOf(ctx, orchDir, packageRoot, db, agent, logger)
	if err != nil {
		return nil, err
	}
	if subject.sessionPath == nil {
		return types.MissingSessionLookup{Reason: fmt.Sprintf("No session path known for %q.", subject.label)}, nil
	}
	adapter := subject.adapter
	if subject.transcript == "harness" && (adapter == nil || adapter.SessionView == nil) {
		adapterID := "unknown adapter"
		if adapter != nil {
			adapterID = string(adapter.Id)
		}
		return types.MissingSessionLookup{Reason: fmt.Sprintf("Target %q (%s) exposes no session tail; a session is read only through an adapter that declares one.", subject.label, adapterID)}, nil
	}
	view, err := readSession(subject)
	if err != nil {
		return nil, err
	}
	return types.FoundSessionLookup{SessionPath: *subject.sessionPath, View: view}, nil
}

func readAgentScreen(ctx context.Context, reader AgentReader, agent types.HereAgent, lines int64) (types.ScreenLookup, error) {
	held := reader.Held()
	terminal := types.AgentHeldTerminal{Agent: agent}
	if held.Has(terminal) {
		text, err := held.Text(terminal, lines)
		if err != nil {
			return nil, err
		}
		return types.FoundScreenLookup{Handle: string(agent.ID), Text: text}, nil
	}
	route, err := dispatch.ResolveTargetRoute(ctx, reader.Store, agent)
	if err != nil {
		return nil, err
	}
	label := string(agent.ID)
	view, err := reader.Store.AgentView(ctx, string(agent.ID))
	if err != nil {
		return nil, err
	}
	if view != nil {
		label = view.Name
	}
	var pane any
	if route != nil && route.Backend.Screen() != nil {
		pane = route.Backend.Screen()
	}
	plan := control.PaneBoundary(label, "peek", pane, route != nil)
	if plan.Outcome == "answer" {
		return types.AnswerScreenLookup{Reason: types.ScreenAnswerReason(plan.Reason), Text: plan.Text}, nil
	}
	screen := *route.Backend.Screen()
	body, err := screen.Read(ctx, route.Handle, int(lines))
	if err != nil {
		return nil, err
	}
	return types.FoundScreenLookup{Handle: shared.DescribeHandle(fmt.Sprint(route.Handle)), Text: body}, nil
}

// ReadAgent answers one read of an agent this orchd runs.
func ReadAgent(ctx context.Context, reader AgentReader, agent types.HereAgent, read orchd.AgentRead) (orchd.AgentReading, error) {
	var input map[string]json.RawMessage
	encoded, err := json.Marshal(read)
	if err != nil {
		return orchd.AgentReading{}, err
	}
	if err := json.Unmarshal(encoded, &input); err != nil {
		return orchd.AgentReading{}, err
	}
	var kind string
	if err := json.Unmarshal(input["kind"], &kind); err != nil {
		return orchd.AgentReading{}, err
	}
	var reading any
	switch kind {
	case "result":
		lookup, err := ReadAgentResult(ctx, reader.OrchDir, reader.PackageRoot, reader.Store, agent, reader.Logger)
		if err != nil {
			return orchd.AgentReading{}, err
		}
		reading, err = readingValue("result", lookup)
		if err != nil {
			return orchd.AgentReading{}, err
		}
	case "tail":
		var lines int64
		_ = json.Unmarshal(input["lines"], &lines)
		lookup, err := ReadAgentTail(ctx, reader.OrchDir, reader.PackageRoot, reader.Store, agent, lines, reader.Logger)
		if err != nil {
			return orchd.AgentReading{}, err
		}
		reading, err = readingValue("tail", lookup)
		if err != nil {
			return orchd.AgentReading{}, err
		}
	case "session":
		lookup, err := readAgentSession(ctx, reader.OrchDir, reader.PackageRoot, reader.Store, agent, reader.Logger)
		if err != nil {
			return orchd.AgentReading{}, err
		}
		reading, err = readingValue("session", lookup)
		if err != nil {
			return orchd.AgentReading{}, err
		}
	case "screen":
		var lines int64
		_ = json.Unmarshal(input["lines"], &lines)
		lookup, err := readAgentScreen(ctx, reader, agent, lines)
		if err != nil {
			return orchd.AgentReading{}, err
		}
		reading, err = readingValue("screen", lookup)
		if err != nil {
			return orchd.AgentReading{}, err
		}
	case "log":
		var filter types.LogFilter
		_ = json.Unmarshal(encoded, &filter)
		agentID := string(agent.ID)
		var since *float64
		if filter.Since != nil {
			sinceValue := float64(*filter.Since)
			since = &sinceValue
		}
		records := log.ReadLogRecords(reader.OrchDir, log.RecordFilter{Since: since, Level: filter.Level, Agent: &agentID, Dispatch: filter.Dispatch})
		reading = map[string]any{"kind": "log", "records": records}
	default:
		return orchd.AgentReading{}, fmt.Errorf("unknown agent read %s", kind)
	}
	result, err := json.Marshal(reading)
	if err != nil {
		return orchd.AgentReading{}, err
	}
	var output orchd.AgentReading
	if err := json.Unmarshal(result, &output); err != nil {
		return orchd.AgentReading{}, err
	}
	return output, nil
}

// logString is a string as a log field value.
func logString(value string) types.LogValue {
	encoded, err := json.Marshal(value)
	if err != nil {
		return types.LogValue("null")
	}
	return types.LogValue(encoded)
}

func readingValue(kind string, lookup any) (any, error) {
	lookupValue, err := json.Marshal(lookup)
	if err != nil {
		return nil, err
	}
	var value any
	if err := json.Unmarshal(lookupValue, &value); err != nil {
		return nil, err
	}
	return map[string]any{"kind": kind, "lookup": value}, nil
}

func jsonValue(value any) (*orchd.JsonValue, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return decodeJsonValue(encoded)
}
func decodeJsonValue(encoded []byte) (*orchd.JsonValue, error) {
	var value orchd.JsonValue
	if err := json.Unmarshal(encoded, &value); err != nil {
		return nil, err
	}
	return &value, nil
}
