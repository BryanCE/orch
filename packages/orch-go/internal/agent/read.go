// Package agent reads an agent's result, transcript, screen, and log.
package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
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
	Presence    *presence.Book
	Backends    *registry.Registry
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
	sessionPath orchd.Optional[string]
	transcript  string
	logger      types.Logger
	db          *store.Store
}

func (subject readSubject) sessionAdapterMissing() (string, bool) {
	adapter := subject.adapter
	if subject.transcript != "harness" || adapter != nil && adapter.SessionView != nil {
		return "", false
	}
	adapterID := "unknown adapter"
	if adapter != nil {
		adapterID = string(adapter.Id)
	}
	return adapterID, true
}

func subjectOf(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, book *presence.Book, agent types.HereAgent, logger types.Logger) (readSubject, error) {
	key := string(agent.ID)
	view, err := db.AgentView(ctx, agent.ID)
	if err != nil {
		return readSubject{}, err
	}
	presenceEntry, err := book.PresenceEntry(ctx, agent.ID)
	if err != nil {
		return readSubject{}, err
	}
	label := key
	transcript := "harness"
	var adapter *types.AgentAdapter
	if view != nil {
		label = view.Name
		if found, ok := adapters.GetAdapter(types.AdapterId(view.HarnessId), packageRoot, book); ok {
			adapter = found
		}
		if view.Form.Set {
			transcript = types.FormSessionOwner(types.FormId(view.Form.Value))
		}
	}
	var sessionPath orchd.Optional[string]
	if presenceEntry != nil && presenceEntry.Status != nil {
		sessionPath = presenceEntry.Status.SessionPath
	}
	return readSubject{ctx: ctx, orchDir: orchDir, key: key, label: label, presence: presenceEntry, adapter: adapter, sessionPath: sessionPath, transcript: transcript, logger: shared.AgentLogger(logger, key), db: db}, nil
}

func readSession(subject readSubject) (*orchd.SessionView, error) {
	if subject.transcript == "orchd" {
		if !subject.sessionPath.Set {
			return nil, nil
		}
		data, err := os.ReadFile(subject.sessionPath.Value)
		if err != nil {
			return nil, err
		}
		entries, err := parseSessionLog(string(data))
		if err != nil {
			return nil, err
		}
		view := &orchd.SessionView{Entries: entries}
		for _, entry := range entries {
			if entry.Text == "" {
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

// sessionResult is the result that the agent's session holds, when it holds one.
func sessionResult(subject readSubject) (types.FoundResultLookup, bool, error) {
	var view *orchd.SessionView
	var err error
	if subject.transcript == "orchd" {
		view, err = readSession(subject)
		if err != nil {
			return types.FoundResultLookup{}, false, err
		}
	}
	var resultText orchd.Optional[string]
	if subject.transcript == "orchd" {
		if view != nil {
			resultText = orchd.Some(view.LastText)
		}
	} else if subject.adapter != nil {
		resultText, err = subject.adapter.Harness.ExtractResult(subject.ctx, types.ResultExtractionInput{SessionPath: subject.sessionPath})
		if err != nil {
			return types.FoundResultLookup{}, false, err
		}
	}
	if resultText.Value == "" {
		return types.FoundResultLookup{}, false, nil
	}
	if view == nil {
		view, err = readSession(subject)
		if err != nil {
			return types.FoundResultLookup{}, false, err
		}
	}
	subject.logger.Info("result.adapter-fallback")
	var held orchd.SessionView
	if view != nil {
		held = *view
	}
	payload, err := jsonValue(struct {
		Cost        orchd.Optional[float64] `json:"cost"`
		Model       orchd.Optional[string]  `json:"model"`
		SessionPath orchd.Optional[string]  `json:"sessionPath"`
		Task        orchd.Optional[string]  `json:"task"`
		Text        string                  `json:"text"`
		Thinking    orchd.Optional[string]  `json:"thinking"`
		Tokens      *orchd.TokenTotals      `json:"tokens"`
		Turns       orchd.Optional[float64] `json:"turns"`
	}{held.Cost, orchd.NonEmpty(held.Model), subject.sessionPath, orchd.NonEmpty(held.Task), resultText.Value, orchd.NonEmpty(held.Thinking), held.Tokens, held.Turns})
	if err != nil {
		return types.FoundResultLookup{}, false, err
	}
	return types.FoundResultLookup{Source: types.ResultSourceSession, Payload: *payload}, true, nil
}

func endedRunResult(subject readSubject, dispatchID types.DispatchId, state string) (types.ResultLookup, error) {
	found, held, err := sessionResult(subject)
	if err != nil {
		return nil, err
	}
	if held {
		return found, nil
	}
	status := (*orchd.AgentStatusRow)(nil)
	if subject.presence != nil {
		status = subject.presence.Status
	}
	if status != nil && status.LastText.Set && status.LastText.Value != "" {
		subject.logger.Info("result.status-fallback", log.Text("dispatchId", string(dispatchID)))
		payload, err := jsonValue(struct {
			DispatchID types.DispatchId       `json:"dispatchId"`
			Task       orchd.Optional[string] `json:"task"`
			Text       string                 `json:"text"`
		}{dispatchID, status.Task, status.LastText.Value})
		if err != nil {
			return nil, err
		}
		return types.FoundResultLookup{Source: types.ResultSourcePresence, Payload: *payload}, nil
	}
	return types.MissingResultLookup{Reason: fmt.Sprintf("Dispatch %s ended (%s) and reported no text.", dispatchID, state)}, nil
}

func dispatchResult(subject readSubject, dispatchID types.DispatchId) (types.ResultLookup, error) {
	run, err := subject.db.SelectRun(subject.ctx, dispatchID)
	if err != nil {
		return nil, err
	}
	if run != nil && run.Result.Ptr() == nil && agentstate.IsRunEndState(orchd.AgentState(run.State)) {
		return endedRunResult(subject, dispatchID, run.State)
	}
	if run == nil || run.Result.Ptr() == nil {
		state := "unrecorded"
		if run != nil {
			state = run.State
		}
		return types.MissingResultLookup{Reason: fmt.Sprintf("Dispatch %s has not settled (%s). Watch it with `orch events`, or read the task history with `orch runs %s`.", dispatchID, state, subject.label)}, nil
	}
	subject.logger.Info("result.current-dispatch", log.Text("dispatchId", string(dispatchID)))
	return types.FoundResultLookup{Source: types.ResultSourceDispatch, Payload: *run.Result.Ptr()}, nil
}

// readAgentResult returns the agent's current dispatch's result, then its reported result, newest run, or session text.
func readAgentResult(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, book *presence.Book, agent types.HereAgent, logger types.Logger) (types.ResultLookup, error) {
	subject, err := subjectOf(ctx, orchDir, packageRoot, db, book, agent, logger)
	if err != nil {
		return nil, err
	}
	if dispatchID := currentDispatchID(subject); dispatchID != "" {
		return dispatchResult(subject, types.DispatchId(dispatchID))
	}
	reported, ok, err := reportedResult(subject)
	if err != nil || ok {
		return reported, err
	}
	historical, ok, err := historyResult(ctx, db, subject)
	if err != nil || ok {
		return historical, err
	}
	found, held, err := sessionResult(subject)
	if err != nil {
		return nil, err
	}
	if held {
		return found, nil
	}
	return types.MissingResultLookup{Reason: fmt.Sprintf("No result available for %q (no settled dispatch, no reported result, and no adapter-extractable session text).", subject.label)}, nil
}

// currentDispatchID returns the dispatch the agent is running, or empty when it has none.
func currentDispatchID(subject readSubject) string {
	if subject.presence == nil || subject.presence.Status == nil {
		return ""
	}
	dispatchID := subject.presence.Status.DispatchId
	if !dispatchID.Set {
		return ""
	}
	return dispatchID.Value
}

// reportedResult returns the result the agent reported through presence, when it reported one.
func reportedResult(subject readSubject) (types.ResultLookup, bool, error) {
	if subject.presence == nil || !subject.presence.Result.Set {
		return nil, false, nil
	}
	payload, err := decodeJsonValue([]byte(subject.presence.Result.Value))
	if err != nil {
		return nil, false, err
	}
	return types.FoundResultLookup{Source: types.ResultSourcePresence, Payload: *payload}, true, nil
}

// historyResult returns the result of the agent's newest run, when that run has one.
func historyResult(ctx context.Context, db *store.Store, subject readSubject) (types.ResultLookup, bool, error) {
	limit := 1
	historical, err := db.SelectRuns(ctx, subject.key, &limit)
	if err != nil {
		return nil, false, err
	}
	if len(historical) == 0 || historical[0].Result.Ptr() == nil {
		return nil, false, nil
	}
	subject.logger.Info("result.history-fallback")
	return types.FoundResultLookup{Source: types.ResultSourceHistory, Payload: *historical[0].Result.Ptr()}, true, nil
}

// readAgentTail returns the agent's transcript with only its last lines entries.
func readAgentTail(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, book *presence.Book, agent types.HereAgent, lines int64, logger types.Logger) (types.TailLookup, error) {
	subject, err := subjectOf(ctx, orchDir, packageRoot, db, book, agent, logger)
	if err != nil {
		return nil, err
	}
	adapterID, missing := subject.sessionAdapterMissing()
	if missing {
		return types.MissingTailLookup{Reason: fmt.Sprintf("Target %q (%s) exposes no session tail; a session is read only through an adapter that declares one.", subject.label, adapterID)}, nil
	}
	view, err := readSession(subject)
	if err != nil {
		return nil, err
	}
	if view == nil {
		path := "unknown path"
		if subject.sessionPath.Set {
			path = subject.sessionPath.Value
		}
		return types.MissingTailLookup{Reason: fmt.Sprintf("No session data for %q (%s).", subject.label, path)}, nil
	}
	if view.Entries != nil {
		entries := view.Entries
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
		view.Entries = entries
	}
	return types.FoundTailLookup{SessionPath: subject.sessionPath, View: *view}, nil
}

func readAgentSession(ctx context.Context, orchDir types.OrchDir, packageRoot string, db *store.Store, book *presence.Book, agent types.HereAgent, logger types.Logger) (types.SessionLookup, error) {
	subject, err := subjectOf(ctx, orchDir, packageRoot, db, book, agent, logger)
	if err != nil {
		return nil, err
	}
	if !subject.sessionPath.Set {
		return types.MissingSessionLookup{Reason: fmt.Sprintf("No session path known for %q.", subject.label)}, nil
	}
	adapterID, missing := subject.sessionAdapterMissing()
	if missing {
		return types.MissingSessionLookup{Reason: fmt.Sprintf("Target %q (%s) exposes no session tail; a session is read only through an adapter that declares one.", subject.label, adapterID)}, nil
	}
	view, err := readSession(subject)
	if err != nil {
		return nil, err
	}
	return types.FoundSessionLookup{SessionPath: subject.sessionPath.Value, View: view}, nil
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
	route, err := dispatch.ResolveTargetRoute(ctx, reader.Backends, reader.Store, agent)
	if err != nil {
		return nil, err
	}
	label := string(agent.ID)
	view, err := reader.Store.AgentView(ctx, agent.ID)
	if err != nil {
		return nil, err
	}
	if view != nil {
		label = view.Name
	}
	var pane *types.ScreenRole[types.PlacedHandle]
	if route != nil {
		pane = route.Backend.Roles().Screen
	}
	plan := control.PaneBoundary(label, "peek", pane, route != nil)
	if plan.Outcome == "answer" {
		return types.AnswerScreenLookup{Reason: types.ScreenAnswerReason(plan.Reason), Text: plan.Text}, nil
	}
	screen := *route.Backend.Roles().Screen
	body, err := screen.Read(ctx, route.Handle, int(lines))
	if err != nil {
		return nil, err
	}
	return types.FoundScreenLookup{Handle: shared.DescribeHandle(fmt.Sprint(route.Handle)), Text: body}, nil
}

// ReadAgent answers one read of an agent this orchd runs.
func ReadAgent(ctx context.Context, reader AgentReader, agent types.HereAgent, read orchd.AgentRead) (orchd.AgentReading, error) {
	kind, err := read.Kind()
	if err != nil {
		return orchd.AgentReading{}, err
	}
	switch kind {
	case orchd.AgentReadKindResult:
		return readResultReading(ctx, reader, agent)
	case orchd.AgentReadKindTail:
		return readTailReading(ctx, reader, agent, read)
	case orchd.AgentReadKindSession:
		return readSessionReading(ctx, reader, agent)
	case orchd.AgentReadKindScreen:
		return readScreenReading(ctx, reader, agent, read)
	case orchd.AgentReadKindLog:
		return readLogReading(reader, agent, read)
	default:
		return orchd.AgentReading{}, fmt.Errorf("unknown agent read %s", kind)
	}
}

// readResultReading answers a result read of the agent.
func readResultReading(ctx context.Context, reader AgentReader, agent types.HereAgent) (orchd.AgentReading, error) {
	return readLookupReading(ctx, reader, agent, readAgentResult, resultReading)
}

// readTailReading answers a tail read of the agent.
func readTailReading(ctx context.Context, reader AgentReader, agent types.HereAgent, read orchd.AgentRead) (orchd.AgentReading, error) {
	tail, err := read.AsTail()
	if err != nil {
		return orchd.AgentReading{}, err
	}
	lookup, err := readAgentTail(ctx, reader.OrchDir, reader.PackageRoot, reader.Store, reader.Presence, agent, tail.Lines, reader.Logger)
	if err != nil {
		return orchd.AgentReading{}, err
	}
	return tailReading(lookup)
}

// readSessionReading answers a session read of the agent.
func readSessionReading(ctx context.Context, reader AgentReader, agent types.HereAgent) (orchd.AgentReading, error) {
	return readLookupReading(ctx, reader, agent, readAgentSession, sessionReading)
}

func readLookupReading[L any](ctx context.Context, reader AgentReader, agent types.HereAgent, lookup func(context.Context, types.OrchDir, string, *store.Store, *presence.Book, types.HereAgent, types.Logger) (L, error), convert func(L) (orchd.AgentReading, error)) (orchd.AgentReading, error) {
	value, err := lookup(ctx, reader.OrchDir, reader.PackageRoot, reader.Store, reader.Presence, agent, reader.Logger)
	if err != nil {
		return orchd.AgentReading{}, err
	}
	return convert(value)
}

// readScreenReading answers a screen read of the agent.
func readScreenReading(ctx context.Context, reader AgentReader, agent types.HereAgent, read orchd.AgentRead) (orchd.AgentReading, error) {
	screen, err := read.AsScreen()
	if err != nil {
		return orchd.AgentReading{}, err
	}
	lookup, err := readAgentScreen(ctx, reader, agent, screen.Lines)
	if err != nil {
		return orchd.AgentReading{}, err
	}
	return screenReading(lookup)
}

// readLogReading answers a log read of the agent.
func readLogReading(reader AgentReader, agent types.HereAgent, read orchd.AgentRead) (orchd.AgentReading, error) {
	filter, err := read.AsLog()
	if err != nil {
		return orchd.AgentReading{}, err
	}
	agentID := string(agent.ID)
	records := log.ReadLogRecords(reader.OrchDir, log.RecordFilter{Since: filter.Since, Level: filter.Level, Agent: agentID, Dispatch: filter.Dispatch})
	return orchd.NewAgentReadingLog(orchd.AgentReadingLog{Kind: orchd.AgentReadingLogKindLog, Records: records})
}

// resultReading builds the answer to a result read from its lookup.
func resultReading(lookup types.ResultLookup) (orchd.AgentReading, error) {
	return readingFromLookup(lookup, resultLookupValue, resultReadingValue)
}

// tailReading builds the answer to a tail read from its lookup.
func tailReading(lookup types.TailLookup) (orchd.AgentReading, error) {
	return readingFromLookup(lookup, tailLookupValue, tailReadingValue)
}

// sessionReading builds the answer to a session read from its lookup.
func sessionReading(lookup types.SessionLookup) (orchd.AgentReading, error) {
	return readingFromLookup(lookup, sessionLookupValue, sessionReadingValue)
}

// readingFromLookup converts a lookup to its protocol form and wraps it as the reading of its kind.
func readingFromLookup[L any, V any](lookup L, value func(L) (V, error), reading func(V) (orchd.AgentReading, error)) (orchd.AgentReading, error) {
	converted, err := value(lookup)
	if err != nil {
		return orchd.AgentReading{}, err
	}
	return reading(converted)
}

func resultReadingValue(value orchd.AgentResultLookup) (orchd.AgentReading, error) {
	return orchd.NewAgentReadingResult(orchd.AgentReadingResult{Kind: orchd.AgentReadingResultKindResult, Lookup: value})
}

func tailReadingValue(value orchd.AgentTailLookup) (orchd.AgentReading, error) {
	return orchd.NewAgentReadingTail(orchd.AgentReadingTail{Kind: orchd.AgentReadingTailKindTail, Lookup: value})
}

func sessionReadingValue(value orchd.AgentSessionLookup) (orchd.AgentReading, error) {
	return orchd.NewAgentReadingSession(orchd.AgentReadingSession{Kind: orchd.AgentReadingSessionKindSession, Lookup: value})
}

func resultLookupValue(lookup types.ResultLookup) (orchd.AgentResultLookup, error) {
	switch found := lookup.(type) {
	case types.FoundResultLookup:
		return orchd.NewAgentResultLookupFound(orchd.AgentResultLookupFound{Kind: orchd.AgentResultLookupFoundKindFound, Payload: &found.Payload, Source: found.Source})
	case types.MissingResultLookup:
		return orchd.NewAgentResultLookupMissing(orchd.ReadMissing{Kind: orchd.Missing, Reason: found.Reason})
	default:
		return orchd.AgentResultLookup{}, fmt.Errorf("unknown result lookup %T", lookup)
	}
}

func tailLookupValue(lookup types.TailLookup) (orchd.AgentTailLookup, error) {
	switch found := lookup.(type) {
	case types.FoundTailLookup:
		return orchd.NewAgentTailLookupFound(orchd.AgentTailLookupFound{Kind: orchd.AgentTailLookupFoundKindFound, SessionPath: found.SessionPath, View: found.View})
	case types.MissingTailLookup:
		return orchd.NewAgentTailLookupMissing(orchd.ReadMissing{Kind: orchd.Missing, Reason: found.Reason})
	default:
		return orchd.AgentTailLookup{}, fmt.Errorf("unknown tail lookup %T", lookup)
	}
}

func sessionLookupValue(lookup types.SessionLookup) (orchd.AgentSessionLookup, error) {
	switch found := lookup.(type) {
	case types.FoundSessionLookup:
		return orchd.NewAgentSessionLookupFound(orchd.AgentSessionLookupFound{Kind: orchd.AgentSessionLookupFoundKindFound, SessionPath: found.SessionPath, View: found.View})
	case types.MissingSessionLookup:
		return orchd.NewAgentSessionLookupMissing(orchd.ReadMissing{Kind: orchd.Missing, Reason: found.Reason})
	default:
		return orchd.AgentSessionLookup{}, fmt.Errorf("unknown session lookup %T", lookup)
	}
}

// screenReading builds the answer to a screen read from its lookup.
func screenReading(lookup types.ScreenLookup) (orchd.AgentReading, error) {
	var value orchd.AgentScreenLookup
	var err error
	switch found := lookup.(type) {
	case types.FoundScreenLookup:
		value, err = orchd.NewAgentScreenLookupFound(orchd.AgentScreenLookupFound{Kind: orchd.AgentScreenLookupFoundKindFound, Handle: found.Handle, Text: found.Text})
	case types.AnswerScreenLookup:
		value, err = orchd.NewAgentScreenLookupAnswer(orchd.PaneAnswer{Kind: orchd.PaneAnswerKindAnswer, Reason: found.Reason, Text: found.Text})
	default:
		return orchd.AgentReading{}, fmt.Errorf("unknown screen lookup %T", lookup)
	}
	if err != nil {
		return orchd.AgentReading{}, err
	}
	return orchd.NewAgentReadingScreen(orchd.AgentReadingScreen{Kind: orchd.AgentReadingScreenKindScreen, Lookup: value})
}

func jsonValue[T any](value T) (*orchd.JsonValue, error) {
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
