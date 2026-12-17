package verbs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// hostedResult is a result lookup, and the linked host it came from: nil when the agent runs here.
type hostedResult struct {
	host   orchd.Optional[string]
	Lookup types.ResultLookup
}

// readResult is the agent's result, read by the orchd whose store holds it.
func readResult(ctx context.Context, out *output.Output, services types.DaemonClient, key string) (hostedResult, error) {
	read, err := orchd.NewAgentReadResultVariant(orchd.AgentReadResultVariant{Kind: orchd.AgentReadResultVariantKindResult})
	if err != nil {
		return hostedResult{}, err
	}
	reading, err := commands.ReadAgentThroughOrchd(ctx, out, services, key, read)
	if err != nil {
		return hostedResult{}, err
	}
	lookup, err := types.ParseResultLookup(reading.Lookup)
	if err != nil {
		return hostedResult{}, err
	}
	return hostedResult{host: reading.Host, Lookup: lookup}, nil
}

func missingResult(reason string) hostedResult {
	return hostedResult{Lookup: types.MissingResultLookup{Reason: reason}}
}

// resolveResultTarget resolves the target to an entity, or, when the target is refused, to what run history holds of it.
func resolveResultTarget(ctx context.Context, out *output.Output, services types.DaemonClient, target string) (*commands.ResolvedTarget, *hostedResult, error) {
	resolved, err := commands.ResolveEntity(ctx, out, services, target, commands.ResolveOptions{})
	if err == nil {
		return &resolved, nil, nil
	}
	var refused refusal.CommandRefusal
	if !errors.As(err, &refused) {
		return nil, nil, err
	}
	limit := int64(1)
	runs, runsErr := commands.ReadRpc(ctx, out, services, wire.RunsCall(wire.RunsParams{Caller: identity.CallerCredential(services.Getenv), Target: target, Limit: orchd.Some(limit)}), nil)
	if runsErr == nil && len(runs.Runs) > 0 && runs.Runs[0].Result.Ptr() != nil {
		services.Logger.Info("result.history-fallback", orchlog.Text("target", target))
		return nil, &hostedResult{Lookup: types.FoundResultLookup{Source: types.ResultSourceHistory, Payload: *runs.Runs[0].Result.Ptr()}}, nil
	}
	missing := missingResult(refused.Message)
	return nil, &missing, nil
}

func lookupResultBody(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, target string, steal bool) (hostedResult, error) {
	entity, hosted, err := resolveResultTarget(ctx, out, services, target)
	if err != nil {
		return hostedResult{}, err
	}
	if hosted != nil {
		return *hosted, nil
	}
	if _, err := commands.ResolveOwnedTarget(ctx, out, services, self, target, commands.ResolveOwnedOptions{Override: steal}); err != nil {
		return hostedResult{}, err
	}
	return readResult(ctx, out, services, entity.Entity.Key)
}

// lookupResult resolves one target without writing output. Refusals become data for multi-target callers.
func lookupResult(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, target string, steal bool) (hostedResult, error) {
	hosted, err := lookupResultBody(ctx, out, services, self, target, steal)
	var refused refusal.CommandRefusal
	if err != nil && errors.As(err, &refused) {
		return missingResult(refused.Message), nil
	}
	return hosted, err
}

// HumanResult is a result payload as a person reads it.
func HumanResult(payload json.RawMessage) string {
	// Only a JSON string is plain text: null decodes into a string too, and it is not one.
	if trimmed := bytes.TrimSpace(payload); len(trimmed) > 0 && trimmed[0] == '"' {
		var plain string
		if json.Unmarshal(trimmed, &plain) == nil {
			return plain
		}
	}
	if text := commands.ResultText(payload); text.Set {
		return text.Value
	}
	return orchjson.Text(payload, false)
}

// resultEntry is one target's result.
type resultEntry struct {
	hostedResult
	Target string
}

func printHumanBody(out *output.Output, entry resultEntry) {
	switch lookup := entry.Lookup.(type) {
	case types.MissingResultLookup:
		out.Print("error: " + lookup.Reason + "\n")
	case types.FoundResultLookup:
		out.Print(commands.HostLine(entry.host))
		if lookup.Source == types.ResultSourceHistory {
			out.Print("(result from run history)\n")
		}
		if lookup.Source == types.ResultSourceSession {
			out.Print("(no reported result - read from the harness session)\n")
		}
		payload, err := json.Marshal(lookup.Payload)
		if err != nil {
			out.Print(orchjson.Text(lookup.Payload, false) + "\n")
			return
		}
		out.Print(HumanResult(payload) + "\n")
	}
}

func jsonEntry(entry resultEntry) (json.RawMessage, error) {
	switch lookup := entry.Lookup.(type) {
	case types.FoundResultLookup:
		return json.Marshal(struct {
			Target string                 `json:"target"`
			Host   orchd.Optional[string] `json:"host"`
			Source types.ResultSource     `json:"source"`
			Result orchd.JsonValue        `json:"result"`
		}{entry.Target, entry.host, lookup.Source, lookup.Payload})
	case types.MissingResultLookup:
		return json.Marshal(struct {
			Target string                 `json:"target"`
			Host   orchd.Optional[string] `json:"host"`
			Error  string                 `json:"error"`
		}{entry.Target, entry.host, lookup.Reason})
	default:
		return nil, fmt.Errorf("unknown result lookup kind %q", entry.Lookup.Kind())
	}
}

func printResults(out *output.Output, entries []resultEntry, asJSON bool) error {
	if len(entries) == 1 {
		switch lookup := entries[0].Lookup.(type) {
		case types.MissingResultLookup:
			return refusal.CommandRefusal{Message: lookup.Reason}
		case types.FoundResultLookup:
		}
	}
	if asJSON {
		items := make([]json.RawMessage, len(entries))
		for i, entry := range entries {
			item, err := jsonEntry(entry)
			if err != nil {
				return err
			}
			items[i] = item
		}
		out.Print(orchjson.Text(items, true) + "\n")
	} else {
		for _, entry := range entries {
			if len(entries) > 1 {
				out.Print("== " + entry.Target + "\n")
			}
			printHumanBody(out, entry)
		}
	}
	if len(entries) > 1 {
		for _, entry := range entries {
			if entry.Lookup.Kind() == orchd.AgentResultLookupKindMissing {
				return commands.ExitStatus(orchd.ExitCodeFailure)
			}
		}
	}
	return nil
}

// CmdResult is `orch result`: each target's result.
func CmdResult(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("result", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) == 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	steal := flags.Has("--steal")
	client := commands.DaemonClientOf(services)
	self, err := commands.WhoAmI(ctx, out, client)
	if err != nil {
		return err
	}
	// The targets are looked up together and reported in the order they were named.
	lookups, cancel := context.WithCancel(ctx)
	defer cancel()
	entries, errs := util.Concurrently(positional, func(_ int, target string) (resultEntry, error) {
		hosted, err := lookupResult(lookups, out, client, self, target, steal)
		if err != nil {
			cancel()
			return resultEntry{}, err
		}
		return resultEntry{hostedResult: hosted, Target: target}, nil
	})
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return printResults(out, entries, flags.Has("--json"))
}

type questionOptions struct{ all, json bool }

// CmdQuestions is `orch questions`: the agents blocked on a question.
func CmdQuestions(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("questions", args)
	if err != nil {
		return err
	}
	options := questionOptions{all: invocation.Flags.Has("--all"), json: invocation.Flags.Has("--json")}
	client := commands.DaemonClientOf(services)
	self, err := commands.WhoAmI(ctx, out, client)
	if err != nil {
		return err
	}
	if options.all {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return err
		}
	}
	return writeQuestions(ctx, out, client, options, types.Millis(services.Now()))
}

func orDash(value orchd.Optional[string]) string {
	if !value.Set || value.Value == "" {
		return "-"
	}
	return value.Value
}

func isoTime(millis float64) string {
	return time.UnixMilli(int64(millis)).UTC().Format("2006-01-02T15:04:05.000Z")
}

func writeQuestions(ctx context.Context, out *output.Output, services types.DaemonClient, options questionOptions, now float64) error {
	// Pending questions come from orchd; the daemon owns their answerable state.
	answer, err := commands.ReadRpc(ctx, out, services, wire.QuestionsCall(wire.QuestionsParams{Caller: identity.CallerCredential(services.Getenv), All: orchd.Some(options.all)}), nil)
	if err != nil {
		return err
	}
	pending := answer.Questions
	rows := make([]orchd.QuestionsRowOutput, len(pending))
	for i, view := range pending {
		rows[i] = orchd.QuestionsRowOutput{
			Key: view.Key, Name: view.Name, Age: format.FormatAgeAt(float64(view.AskedAt), now), Id: view.QuestionId,
			Question: view.Question, Options: view.Options, Ts: isoTime(float64(view.AskedAt)), Space: view.Space.Else("-").Value,
		}
	}
	if len(pending) == 0 {
		writeEmptyOrJson(out, pending, options.json, "No pending questions.")
		return nil
	}
	if options.json {
		encoded, err := json.Marshal(rows)
		if err != nil {
			return err
		}
		out.Print(orchjson.Text(json.RawMessage(encoded), true) + "\n")
		return nil
	}
	spaces := map[string]bool{}
	for _, view := range pending {
		spaces[view.Space.Else("-").Value] = true
	}
	showSpace := options.all && len(spaces) > 1
	blocks := make([]string, len(pending))
	for i, view := range pending {
		label := orDash(view.Name)
		name := label
		if showSpace {
			name = view.Space.Else("-").Value + " / " + label
		}
		lines := []string{fmt.Sprintf("%s  %s\n%s", name, format.FormatAgeAt(float64(view.AskedAt), now), view.Question)}
		for index, option := range view.Options {
			lines = append(lines, fmt.Sprintf("  %d. %s", index+1, option.Label))
		}
		blocks[i] = strings.Join(lines, "\n")
	}
	out.Print(strings.Join(blocks, "\n\n") + "\n")
	return nil
}

// formatViewModel is the model line for a session view: `provider/model:thinking`, or `fallback` when unknown.
func formatViewModel(view orchd.SessionView, fallback string) string {
	if view.Model == "" {
		return fallback
	}
	line := ""
	if view.Provider != "" {
		line += view.Provider + "/"
	}
	line += view.Model
	if view.Thinking != "" {
		line += ":" + view.Thinking
	}
	return line
}

// formatViewTokens is the token totals line from a session view's opaque token record.
func formatViewTokens(tokens *orchd.TokenTotals) string {
	if tokens == nil {
		return "in 0 / out 0 / cacheR 0 / cacheW 0"
	}
	count := func(value orchd.Optional[float64]) string {
		if !value.Set {
			return "0"
		}
		return js.Number(value.Value)
	}
	return fmt.Sprintf("in %s / out %s / cacheR %s / cacheW %s", count(tokens.Input), count(tokens.Output), count(tokens.CacheRead), count(tokens.CacheWrite))
}

// lastItems is `items.slice(-count)`.
func lastItems[T any](items []T, count int64) []T {
	start := int64(len(items)) - count
	if count == 0 {
		start = 0
	}
	if count < 0 {
		start = -count
	}
	if start < 0 {
		start = 0
	}
	if start > int64(len(items)) {
		start = int64(len(items))
	}
	return items[start:]
}

var lineBreak = regexp.MustCompile(`\r?\n`)

// tailLastText is the last assistant text of a session view, tailed to its final `lines` lines.
func tailLastText(view orchd.SessionView, lines int64) string {
	if view.LastText == "" {
		return "(no session text)"
	}
	return strings.Join(lastItems(lineBreak.Split(view.LastText, -1), lines), "\n")
}

// tailEntries is the last-N rendered per-turn rows of a session view, or the "(no entries)" marker.
func tailEntries(entries []orchd.SessionViewEntry, count int64) string {
	rows := []string{}
	for _, entry := range entries {
		if row := session.RenderViewEntry(entry); row != nil {
			rows = append(rows, *row)
		}
	}
	rows = lastItems(rows, count)
	if len(rows) == 0 {
		return "(no entries)"
	}
	return strings.Join(rows, "\n")
}

// readTail is the agent's session tail, read by the orchd whose store holds it. It refuses when there is none.
func readTail(ctx context.Context, out *output.Output, services types.DaemonClient, key string, lines int64) (orchd.Optional[string], orchd.Optional[string], orchd.SessionView, error) {
	read, err := orchd.NewAgentReadTail(orchd.AgentReadTail{Kind: orchd.AgentReadTailKindTail, Lines: lines})
	if err != nil {
		return orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.SessionView{}, err
	}
	reading, err := commands.ReadAgentThroughOrchd(ctx, out, services, key, read)
	if err != nil {
		return orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.SessionView{}, err
	}
	lookup, err := types.ParseTailLookup(reading.Lookup)
	if err != nil {
		return orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.SessionView{}, err
	}
	switch found := lookup.(type) {
	case types.MissingTailLookup:
		return orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.SessionView{}, refusal.Die(found.Reason)
	case types.FoundTailLookup:
		return reading.Host, found.SessionPath, found.View, nil
	}
	return orchd.Optional[string]{}, orchd.Optional[string]{}, orchd.SessionView{}, fmt.Errorf("unknown tail lookup")
}

func writeTailJSON(out *output.Output, target string, host, sessionPath orchd.Optional[string], view orchd.SessionView) {
	out.Print(orchjson.Text(struct {
		Target      string                   `json:"target"`
		Host        orchd.Optional[string]   `json:"host"`
		SessionPath orchd.Optional[string]   `json:"sessionPath"`
		Model       orchd.Optional[string]   `json:"model"`
		Provider    orchd.Optional[string]   `json:"provider"`
		Thinking    orchd.Optional[string]   `json:"thinking"`
		Cost        orchd.Optional[float64]  `json:"cost"`
		Tokens      *orchd.TokenTotals       `json:"tokens"`
		Turns       orchd.Optional[float64]  `json:"turns"`
		Task        orchd.Optional[string]   `json:"task"`
		LastText    orchd.Optional[string]   `json:"lastText"`
		Entries     []orchd.SessionViewEntry `json:"entries"`
	}{
		target, host, sessionPath,
		orchd.NonEmpty(view.Model), orchd.NonEmpty(view.Provider),
		orchd.NonEmpty(view.Thinking), view.Cost,
		view.Tokens, view.Turns,
		orchd.NonEmpty(view.Task), orchd.NonEmpty(view.LastText), view.Entries,
	}, true) + "\n")
}

func costOf(cost orchd.Optional[float64]) float64 {
	if !cost.Set {
		return 0
	}
	return cost.Value
}

func writeTailText(out *output.Output, host, sessionPath orchd.Optional[string], view orchd.SessionView, lines int64) {
	path := sessionPath.Else("null").Value
	turns := "0"
	if view.Turns.Set {
		turns = js.Number(float64(view.Turns.Value))
	}
	out.Print(fmt.Sprintf("%ssession: %s\nmodel: %s   cost: $%.4f   turns: %s\n\n", commands.HostLine(host), path, formatViewModel(view, "-"), costOf(view.Cost), turns))
	if len(view.Entries) > 0 {
		out.Print(tailEntries(view.Entries, lines) + "\n")
	} else {
		out.Print(tailLastText(view, lines) + "\n")
	}
}

// CmdTail is `orch tail`: the last session entries.
func CmdTail(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, target, err := sessionInvocation("tail", args)
	if err != nil {
		return err
	}
	count, err := countOr(services, invocation, func(counts types.OrchSettingsCounts) int64 { return counts.Tail })
	if err != nil {
		return err
	}
	lines := int64(count)
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveEntity(ctx, out, client, target, commands.ResolveOptions{})
	if err != nil {
		return err
	}
	host, sessionPath, view, err := readTail(ctx, out, client, resolved.Entity.Key, lines)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		writeTailJSON(out, target, host, sessionPath, view)
	} else {
		writeTailText(out, host, sessionPath, view, lines)
	}
	return nil
}

func sessionInvocation(verb string, args []string) (cli.Invocation, string, error) {
	invocation, err := commands.ParseCommand(verb, args)
	if err != nil {
		return cli.Invocation{}, "", err
	}
	target, err := commands.FirstPositional(invocation)
	if err != nil {
		return cli.Invocation{}, "", err
	}
	return invocation, target, nil
}

func entryCount(view *orchd.SessionView) int {
	if view == nil {
		return 0
	}
	return len(view.Entries)
}

func writeSessionJSON(out *output.Output, host orchd.Optional[string], sessionPath string, view *orchd.SessionView) {
	turns, cost := 0.0, 0.0
	var shown orchd.SessionView
	if view != nil {
		shown = *view
	}
	if shown.Turns.Set {
		turns = shown.Turns.Value
	}
	if shown.Cost.Set {
		cost = shown.Cost.Value
	}
	out.Print(orchjson.Text(struct {
		Host     orchd.Optional[string] `json:"host"`
		Path     string                 `json:"path"`
		Exists   bool                   `json:"exists"`
		Entries  int                    `json:"entries"`
		Turns    float64                `json:"turns"`
		Cost     float64                `json:"cost"`
		Tokens   *orchd.TokenTotals     `json:"tokens"`
		Model    orchd.Optional[string] `json:"model"`
		Provider orchd.Optional[string] `json:"provider"`
		Thinking orchd.Optional[string] `json:"thinking"`
	}{
		host, sessionPath, view != nil, entryCount(view), turns, cost,
		shown.Tokens, orchd.NonEmpty(shown.Model), orchd.NonEmpty(shown.Provider), orchd.NonEmpty(shown.Thinking),
	}, true) + "\n")
}

func writeSessionText(out *output.Output, host orchd.Optional[string], sessionPath string, view *orchd.SessionView) {
	turns, cost := "0", 0.0
	var tokens *orchd.TokenTotals
	model := "(none)"
	if view != nil {
		if view.Turns.Set {
			turns = js.Number(float64(view.Turns.Value))
		}
		cost = costOf(view.Cost)
		tokens = view.Tokens
		model = formatViewModel(*view, "(none)")
	}
	lines := []string{
		"path:    " + sessionPath, "exists:  " + strconv.FormatBool(view != nil), "entries: " + strconv.Itoa(entryCount(view)),
		"turns:   " + turns,
		fmt.Sprintf("cost:    $%.4f", cost),
		"tokens:  " + formatViewTokens(tokens),
		"model:   " + model,
	}
	out.Print(commands.HostLine(host) + strings.Join(lines, "\n") + "\n")
}

// CmdSession is `orch session`: the session path and stats.
func CmdSession(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("session", args)
	if err != nil {
		return err
	}
	target, err := commands.FirstPositional(invocation)
	if err != nil {
		return err
	}
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveEntity(ctx, out, client, target, commands.ResolveOptions{})
	if err != nil {
		return err
	}
	read, err := orchd.NewAgentReadSession(orchd.AgentReadSession{Kind: orchd.AgentReadSessionKindSession})
	if err != nil {
		return err
	}
	reading, err := commands.ReadAgentThroughOrchd(ctx, out, client, resolved.Entity.Key, read)
	if err != nil {
		return err
	}
	lookup, err := types.ParseSessionLookup(reading.Lookup)
	if err != nil {
		return err
	}
	switch found := lookup.(type) {
	case types.MissingSessionLookup:
		return refusal.Die(found.Reason)
	case types.FoundSessionLookup:
		if invocation.Flags.Has("--json") {
			writeSessionJSON(out, reading.Host, found.SessionPath, found.View)
		} else {
			writeSessionText(out, reading.Host, found.SessionPath, found.View)
		}
	}
	return nil
}
