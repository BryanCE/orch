package verbs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/format"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// HostedResult is a result lookup, and the linked host it came from: nil when the agent runs here.
type HostedResult struct {
	Host   *string
	Lookup types.ResultLookup
}

// readResult is the agent's result, read by the orchd whose store holds it.
func readResult(ctx context.Context, services types.DaemonClient, key string) (HostedResult, error) {
	read, err := orchd.NewAgentReadResultVariant(orchd.AgentReadResultVariant{Kind: orchd.AgentRead0KindResult})
	if err != nil {
		return HostedResult{}, err
	}
	reading, err := commands.ReadAgentThroughOrchd(ctx, services, key, read)
	if err != nil {
		return HostedResult{}, err
	}
	lookup, err := types.ParseResultLookup(reading.Lookup)
	if err != nil {
		return HostedResult{}, err
	}
	return HostedResult{Host: reading.Host, Lookup: lookup}, nil
}

func missingResult(reason string) HostedResult {
	return HostedResult{Lookup: types.MissingResultLookup{Reason: reason}}
}

// resolveResultTarget resolves the target to an entity, or, when the target is refused, to what run history holds of it.
func resolveResultTarget(ctx context.Context, services types.DaemonClient, target string) (*commands.ResolvedTarget, *HostedResult, error) {
	resolved, err := commands.ResolveEntity(ctx, services, target, commands.ResolveOptions{})
	if err == nil {
		return &resolved, nil, nil
	}
	var refused refusal.CommandRefusal
	if !errors.As(err, &refused) {
		return nil, nil, err
	}
	limit := int64(1)
	runs, runsErr := commands.ReadRpc(ctx, services, wire.RunsCall(wire.RunsParams{Caller: commands.CallerParam(), Target: &target, Limit: &limit}), nil)
	if runsErr == nil && len(runs.Runs) > 0 && runs.Runs[0].Result != nil {
		services.Logger.Info("result.history-fallback", orchlog.Fields(map[string]any{"target": target}), nil)
		return nil, &HostedResult{Lookup: types.FoundResultLookup{Source: types.ResultSourceHistory, Payload: *runs.Runs[0].Result}}, nil
	}
	missing := missingResult(refused.Message)
	return nil, &missing, nil
}

func lookupResultBody(ctx context.Context, services types.DaemonClient, self commands.CallerSelf, target string, steal bool) (HostedResult, error) {
	entity, hosted, err := resolveResultTarget(ctx, services, target)
	if err != nil {
		return HostedResult{}, err
	}
	if hosted != nil {
		return *hosted, nil
	}
	if _, err := commands.ResolveOwnedTarget(ctx, services, self, target, commands.ResolveOwnedOptions{Override: steal}); err != nil {
		return HostedResult{}, err
	}
	return readResult(ctx, services, entity.Entity.Key)
}

// lookupResult resolves one target without writing output. Refusals become data for multi-target callers.
func lookupResult(ctx context.Context, services types.DaemonClient, self commands.CallerSelf, target string, steal bool) (HostedResult, error) {
	hosted, err := lookupResultBody(ctx, services, self, target, steal)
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
	if text := commands.ResultText(payload); text != nil {
		return *text
	}
	return orchjson.Text(payload, false)
}

// ResultEntry is one target's result.
type ResultEntry struct {
	HostedResult
	Target string
}

func printHumanBody(entry ResultEntry) {
	switch lookup := entry.Lookup.(type) {
	case types.MissingResultLookup:
		commands.WriteStdout("error: " + lookup.Reason + "\n")
	case types.FoundResultLookup:
		commands.WriteStdout(commands.HostLine(entry.Host))
		if lookup.Source == types.ResultSourceHistory {
			commands.WriteStdout("(result from run history)\n")
		}
		if lookup.Source == types.ResultSourceSession {
			commands.WriteStdout("(no reported result - read from the harness session)\n")
		}
		payload, err := json.Marshal(lookup.Payload)
		if err != nil {
			commands.WriteStdout(orchjson.Text(lookup.Payload, false) + "\n")
			return
		}
		commands.WriteStdout(HumanResult(payload) + "\n")
	}
}

func jsonEntry(entry ResultEntry) any {
	if found, ok := entry.Lookup.(types.FoundResultLookup); ok {
		return struct {
			Target string             `json:"target"`
			Host   *string            `json:"host"`
			Source types.ResultSource `json:"source"`
			Result any                `json:"result"`
		}{entry.Target, entry.Host, found.Source, found.Payload}
	}
	reason := ""
	if missing, ok := entry.Lookup.(types.MissingResultLookup); ok {
		reason = missing.Reason
	}
	return struct {
		Target string  `json:"target"`
		Host   *string `json:"host"`
		Error  string  `json:"error"`
	}{entry.Target, entry.Host, reason}
}

func printResults(entries []ResultEntry, asJSON bool) error {
	if len(entries) == 1 {
		if missing, ok := entries[0].Lookup.(types.MissingResultLookup); ok {
			return refusal.CommandRefusal{Message: missing.Reason}
		}
	}
	if asJSON {
		items := make([]any, len(entries))
		for i, entry := range entries {
			items[i] = jsonEntry(entry)
		}
		commands.WriteStdout(orchjson.Text(items, true) + "\n")
	} else {
		for _, entry := range entries {
			if len(entries) > 1 {
				commands.WriteStdout("== " + entry.Target + "\n")
			}
			printHumanBody(entry)
		}
	}
	if len(entries) > 1 {
		for _, entry := range entries {
			if entry.Lookup.Kind() == types.ResultLookupKindMissing {
				commands.ExitCode = orchd.ExitCodeFailure
				break
			}
		}
	}
	return nil
}

// CmdResult is `orch result`: each target's result.
func CmdResult(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("result", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	if len(positional) == 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	steal := flags.Has("--steal")
	client := commands.DaemonClientOf(services)
	self, err := commands.WhoAmI(ctx, client)
	if err != nil {
		return err
	}
	// The targets are looked up together and reported in the order they were named.
	lookups, cancel := context.WithCancel(ctx)
	defer cancel()
	entries, errs := util.Concurrently(positional, func(_ int, target string) (ResultEntry, error) {
		hosted, err := lookupResult(lookups, client, self, target, steal)
		if err != nil {
			cancel()
			return ResultEntry{}, err
		}
		return ResultEntry{HostedResult: hosted, Target: target}, nil
	})
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return printResults(entries, flags.Has("--json"))
}

type questionOptions struct{ all, json bool }

// CmdQuestions is `orch questions`: the agents blocked on a question.
func CmdQuestions(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("questions", args)
	if err != nil {
		return err
	}
	options := questionOptions{all: invocation.Flags.Has("--all"), json: invocation.Flags.Has("--json")}
	client := commands.DaemonClientOf(services)
	self, err := commands.WhoAmI(ctx, client)
	if err != nil {
		return err
	}
	if options.all {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return err
		}
	}
	return writeQuestions(ctx, client, options)
}

func orDash(value *string) string {
	if value == nil || *value == "" {
		return "-"
	}
	return *value
}

func isoTime(millis float64) string {
	return time.UnixMilli(int64(millis)).UTC().Format("2006-01-02T15:04:05.000Z")
}

func writeQuestions(ctx context.Context, services types.DaemonClient, options questionOptions) error {
	// Pending questions come from orchd; the daemon owns their answerable state.
	answer, err := commands.ReadRpc(ctx, services, wire.QuestionsCall(wire.QuestionsParams{Caller: commands.CallerParam(), All: &options.all}), nil)
	if err != nil {
		return err
	}
	pending := answer.Questions
	type questionRow struct {
		Key      string                 `json:"key"`
		Name     *string                `json:"name"`
		Age      string                 `json:"age"`
		ID       string                 `json:"id"`
		Question string                 `json:"question"`
		Options  []orchd.QuestionOption `json:"options"`
		Ts       string                 `json:"ts"`
		Space    string                 `json:"space"`
	}
	rows := make([]questionRow, len(pending))
	for i, view := range pending {
		rows[i] = questionRow{
			Key: view.Key, Name: view.Name, Age: format.FormatAge(float64(view.AskedAt)), ID: view.QuestionId,
			Question: view.Question, Options: view.Options, Ts: isoTime(float64(view.AskedAt)), Space: orDash(view.Space),
		}
	}
	if WriteEmptyOrJson(pending, options.json, "No pending questions.", rows) {
		return nil
	}
	spaces := map[string]bool{}
	for _, view := range pending {
		spaces[orDash(view.Space)] = true
	}
	showSpace := options.all && len(spaces) > 1
	blocks := make([]string, len(pending))
	for i, view := range pending {
		label := orDash(view.Name)
		name := label
		if showSpace {
			name = orDash(view.Space) + " / " + label
		}
		lines := []string{fmt.Sprintf("%s  %s\n%s", name, format.FormatAge(float64(view.AskedAt)), view.Question)}
		for index, option := range view.Options {
			lines = append(lines, fmt.Sprintf("  %d. %s", index+1, option.Label))
		}
		blocks[i] = strings.Join(lines, "\n")
	}
	commands.WriteStdout(strings.Join(blocks, "\n\n") + "\n")
	return nil
}

// formatViewModel is the model line for a session view: `provider/model:thinking`, or `fallback` when unknown.
func formatViewModel(view orchd.SessionView, fallback string) string {
	if view.Model == nil || *view.Model == "" {
		return fallback
	}
	line := ""
	if view.Provider != nil && *view.Provider != "" {
		line += *view.Provider + "/"
	}
	line += *view.Model
	if view.Thinking != nil && *view.Thinking != "" {
		line += ":" + *view.Thinking
	}
	return line
}

// formatViewTokens is the token totals line from a session view's opaque token record.
func formatViewTokens(tokens any) string {
	record, err := orchjson.Reshape[map[string]any](tokens)
	if err != nil || record == nil {
		return "in 0 / out 0 / cacheR 0 / cacheW 0"
	}
	count := func(value any) string {
		if number, ok := value.(float64); ok {
			return js.Number(number)
		}
		return "0"
	}
	return fmt.Sprintf("in %s / out %s / cacheR %s / cacheW %s", count(record["input"]), count(record["output"]), count(record["cacheRead"]), count(record["cacheWrite"]))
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
	if view.LastText == nil || *view.LastText == "" {
		return "(no session text)"
	}
	return strings.Join(lastItems(lineBreak.Split(*view.LastText, -1), lines), "\n")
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
func readTail(ctx context.Context, services types.DaemonClient, key string, lines int64) (*string, *string, orchd.SessionView, error) {
	read, err := orchd.NewAgentReadTail(orchd.AgentReadTail{Kind: orchd.AgentRead1KindTail, Lines: lines})
	if err != nil {
		return nil, nil, orchd.SessionView{}, err
	}
	reading, err := commands.ReadAgentThroughOrchd(ctx, services, key, read)
	if err != nil {
		return nil, nil, orchd.SessionView{}, err
	}
	lookup, err := types.ParseTailLookup(reading.Lookup)
	if err != nil {
		return nil, nil, orchd.SessionView{}, err
	}
	switch found := lookup.(type) {
	case types.MissingTailLookup:
		return nil, nil, orchd.SessionView{}, commands.Die(found.Reason)
	case types.FoundTailLookup:
		return reading.Host, found.SessionPath, found.View, nil
	}
	return nil, nil, orchd.SessionView{}, fmt.Errorf("unknown tail lookup")
}

func writeTailJSON(target string, host, sessionPath *string, view orchd.SessionView) {
	var entries any
	if view.Entries != nil {
		entries = view.Entries
	}
	commands.WriteStdout(orchjson.Text(struct {
		Target      string  `json:"target"`
		Host        *string `json:"host"`
		SessionPath *string `json:"sessionPath"`
		Model       any     `json:"model"`
		Provider    any     `json:"provider"`
		Thinking    any     `json:"thinking"`
		Cost        any     `json:"cost"`
		Tokens      any     `json:"tokens"`
		Turns       any     `json:"turns"`
		Task        any     `json:"task"`
		LastText    any     `json:"lastText"`
		Entries     any     `json:"entries"`
	}{
		target, host, sessionPath,
		shared.SessionViewValue(&view, "model"), shared.SessionViewValue(&view, "provider"),
		shared.SessionViewValue(&view, "thinking"), shared.SessionViewValue(&view, "cost"),
		shared.SessionViewValue(&view, "tokens"), shared.SessionViewValue(&view, "turns"),
		shared.SessionViewValue(&view, "task"), shared.SessionViewValue(&view, "lastText"), entries,
	}, true) + "\n")
}

func costOf(cost *float64) float64 {
	if cost == nil {
		return 0
	}
	return *cost
}

func writeTailText(host, sessionPath *string, view orchd.SessionView, lines int64) {
	path := "null"
	if sessionPath != nil {
		path = *sessionPath
	}
	turns := "0"
	if view.Turns != nil {
		turns = js.Number(float64(*view.Turns))
	}
	commands.WriteStdout(fmt.Sprintf("%ssession: %s\nmodel: %s   cost: $%.4f   turns: %s\n\n", commands.HostLine(host), path, formatViewModel(view, "-"), costOf(view.Cost), turns))
	if view.Entries != nil {
		commands.WriteStdout(tailEntries(*view.Entries, lines) + "\n")
	} else {
		commands.WriteStdout(tailLastText(view, lines) + "\n")
	}
}

// CmdTail is `orch tail`: the last session entries.
func CmdTail(ctx context.Context, services types.Services, args []string) error {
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
	resolved, err := commands.ResolveEntity(ctx, client, target, commands.ResolveOptions{})
	if err != nil {
		return err
	}
	host, sessionPath, view, err := readTail(ctx, client, resolved.Entity.Key, lines)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		writeTailJSON(target, host, sessionPath, view)
	} else {
		writeTailText(host, sessionPath, view, lines)
	}
	return nil
}

func sessionInvocation(verb string, args []string) (cli.Invocation, string, error) {
	invocation, err := parseVerbInvocation(verb, args)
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
	if view == nil || view.Entries == nil {
		return 0
	}
	return len(*view.Entries)
}

func writeSessionJSON(host *string, sessionPath string, view *orchd.SessionView) {
	var turns, cost any = 0, 0
	if view != nil && view.Turns != nil {
		turns = *view.Turns
	}
	if view != nil && view.Cost != nil {
		cost = *view.Cost
	}
	commands.WriteStdout(orchjson.Text(struct {
		Host     *string `json:"host"`
		Path     string  `json:"path"`
		Exists   bool    `json:"exists"`
		Entries  int     `json:"entries"`
		Turns    any     `json:"turns"`
		Cost     any     `json:"cost"`
		Tokens   any     `json:"tokens"`
		Model    any     `json:"model"`
		Provider any     `json:"provider"`
		Thinking any     `json:"thinking"`
	}{
		host, sessionPath, view != nil, entryCount(view), turns, cost,
		shared.SessionViewValue(view, "tokens"), shared.SessionViewValue(view, "model"),
		shared.SessionViewValue(view, "provider"), shared.SessionViewValue(view, "thinking"),
	}, true) + "\n")
}

func writeSessionText(host *string, sessionPath string, view *orchd.SessionView) {
	turns, cost := "0", 0.0
	var tokens any
	model := "(none)"
	if view != nil {
		if view.Turns != nil {
			turns = js.Number(float64(*view.Turns))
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
	commands.WriteStdout(commands.HostLine(host) + strings.Join(lines, "\n") + "\n")
}

// CmdSession is `orch session`: the session path and stats.
func CmdSession(ctx context.Context, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("session", args)
	if err != nil {
		return err
	}
	target, err := commands.FirstPositional(invocation)
	if err != nil {
		return err
	}
	client := commands.DaemonClientOf(services)
	resolved, err := commands.ResolveEntity(ctx, client, target, commands.ResolveOptions{})
	if err != nil {
		return err
	}
	read, err := orchd.NewAgentReadSession(orchd.AgentReadSession{Kind: orchd.AgentRead2KindSession})
	if err != nil {
		return err
	}
	reading, err := commands.ReadAgentThroughOrchd(ctx, client, resolved.Entity.Key, read)
	if err != nil {
		return err
	}
	lookup, err := types.ParseSessionLookup(reading.Lookup)
	if err != nil {
		return err
	}
	switch found := lookup.(type) {
	case types.MissingSessionLookup:
		return commands.Die(found.Reason)
	case types.FoundSessionLookup:
		if invocation.Flags.Has("--json") {
			writeSessionJSON(reading.Host, found.SessionPath, found.View)
		} else {
			writeSessionText(reading.Host, found.SessionPath, found.View)
		}
	}
	return nil
}
