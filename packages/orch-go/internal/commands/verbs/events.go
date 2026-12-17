package verbs

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/agentstate"
	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/status"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// eventStreamOptions is what `orch events` and `orch monitor` were asked for.
type eventStreamOptions struct {
	JSON     bool
	SinceSeq orchd.Optional[int64]
	Once     bool
	Scope    policy.CallerScopeChoice
	// Only is `--only`: the states kept, or nil for every state, which is the default.
	Only map[string]struct{}
	// Hide is `--hide`: the states dropped, or nil for none.
	Hide    map[string]struct{}
	Targets []string
}

// eventsContext is what one running stream filters and writes with.
type eventsContext struct {
	options eventStreamOptions
	accepts func(event orchd.NotifyEvent) bool
	Emit    func(event orchd.NotifyEvent, streamSeq int64) bool
}

// eventAcceptor is whether one streamed event belongs on this caller's stream.
func eventAcceptor(options eventStreamOptions, items map[string]struct{}, scope policy.ResolvedCallerScope, callerSpace orchd.Optional[string]) func(orchd.NotifyEvent) bool {
	return func(event orchd.NotifyEvent) bool {
		fields := eventFieldsOf(event)
		if len(options.Targets) == 0 {
			return inWatcherScope(event, scope, callerSpace)
		}
		key := fields.key
		// A message event is keyed by its RECIPIENT, so mail a worker sent this session
		// carries this session's own key. That is the only event of its own a session
		// watches: its own transitions are what it is doing, not what it owns.
		if scope.Address.Set && key == scope.Address.Value {
			return fields.kind == orchd.NotifyEventKindMessage
		}
		if _, ok := items[key]; !ok {
			return false
		}
		return policy.AgentInScope(policy.AgentScopeInput{
			SpaceWide:       !scope.Mine,
			MineAddress:     scope.Address,
			LeaseOwner:      fields.holder,
			RecordSpawnedBy: fields.spawnedBy,
		})
	}
}

type eventFields struct {
	key       string
	kind      orchd.NotifyEventKind
	newState  string
	oldState  string
	space     string
	holder    string
	spawnedBy string
}

func eventFieldsOf(event orchd.NotifyEvent) eventFields {
	fields, _ := decodeEventFields(event)
	return fields
}

func decodeEventFields(event orchd.NotifyEvent) (eventFields, error) {
	kind, err := event.Kind()
	if err != nil {
		return eventFields{}, err
	}
	switch kind {
	case orchd.NotifyEventKindTransition:
		return decodedFields(event, func(value orchd.NotifyEventTransition) eventFields {
			return eventFields{key: value.Key, kind: kind, newState: string(value.NewState), oldState: string(value.OldState), space: value.Space, holder: value.Holder, spawnedBy: value.SpawnedBy}
		})
	case orchd.NotifyEventKindAsking:
		return decodedFields(event, func(value orchd.NotifyEventAsking) eventFields {
			return eventFields{key: value.Key, kind: kind, newState: string(value.NewState), oldState: string(value.OldState), space: value.Space, holder: value.Holder, spawnedBy: value.SpawnedBy}
		})
	case orchd.NotifyEventKindMessage:
		return decodedFields(event, func(value orchd.NotifyEventMessage) eventFields {
			return eventFields{key: value.Key, kind: kind, newState: string(value.NewState), space: value.Space, holder: value.Holder, spawnedBy: value.SpawnedBy}
		})
	case orchd.NotifyEventKindClosed:
		return decodedFields(event, func(value orchd.NotifyEventClosed) eventFields {
			return eventFields{key: value.Key, kind: kind, newState: string(value.NewState), oldState: string(value.OldState), space: value.Space, holder: value.Holder, spawnedBy: value.SpawnedBy}
		})
	case orchd.NotifyEventKindHarness:
		return decodedFields(event, func(value orchd.NotifyEventHarness) eventFields {
			return eventFields{key: value.Key, kind: kind, newState: string(value.NewState), space: value.Space, holder: value.Holder, spawnedBy: value.SpawnedBy}
		})
	case orchd.NotifyEventKindTask:
		return decodedFields(event, func(value orchd.NotifyEventTask) eventFields {
			return eventFields{key: value.Key, kind: kind, newState: string(value.NewState), oldState: string(value.OldState), space: value.Space, holder: value.Holder, spawnedBy: value.SpawnedBy}
		})
	default:
		return eventFields{}, fmt.Errorf("unknown notify event kind %q", kind)
	}
}

// decodedFields reads one event's variant and reports malformed wire data.
func decodedFields[T orchd.NotifyEventVariant](event orchd.NotifyEvent, build func(T) eventFields) (eventFields, error) {
	arm, err := orchd.ExpectNotifyEvent[T](event)
	if err != nil {
		return eventFields{}, err
	}
	return build(arm), nil
}

func inWatcherScope(event orchd.NotifyEvent, scope policy.ResolvedCallerScope, callerSpace orchd.Optional[string]) bool {
	fields := eventFieldsOf(event)
	if scope.Address.Set && fields.key == scope.Address.Value {
		return fields.kind == orchd.NotifyEventKindMessage
	}
	if !shared.IsAgentId(fields.key) || !shared.WithinSpaceCeiling(fields.space, callerSpace) {
		return false
	}
	return policy.AgentInScope(policy.AgentScopeInput{
		SpaceWide:       !scope.Mine,
		MineAddress:     scope.Address,
		LeaseOwner:      fields.holder,
		RecordSpawnedBy: fields.spawnedBy,
	})
}

// passesStates is whether one event survives the caller's `--only` and `--hide`.
func passesStates(options eventStreamOptions) func(orchd.NotifyEvent) bool {
	return func(event orchd.NotifyEvent) bool {
		state := eventFieldsOf(event).newState
		if options.Only != nil {
			if _, ok := options.Only[state]; !ok {
				return false
			}
		}
		if options.Hide != nil {
			if _, hidden := options.Hide[state]; hidden {
				return false
			}
		}
		return true
	}
}

// both is the predicate that passes when both predicates pass.
func both(first, second func(orchd.NotifyEvent) bool) func(orchd.NotifyEvent) bool {
	return func(event orchd.NotifyEvent) bool { return first(event) && second(event) }
}

// CmdEvents is `orch events`: every state transition, mid-turn flips included.
func CmdEvents(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	options, err := parseEventsOptions(args, orchd.StreamVerbEvents)
	if err != nil {
		return err
	}
	return streamEvents(ctx, out, services, orchd.StreamVerbEvents, options, passesStates(options))
}

// CmdMonitor is `orch monitor`: the push stream of the states an orch acts on.
func CmdMonitor(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	options, err := parseEventsOptions(args, orchd.StreamVerbMonitor)
	if err != nil {
		return err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	listed := func(event orchd.NotifyEvent) bool {
		fields := eventFieldsOf(event)
		if fields.kind == orchd.NotifyEventKindMessage {
			return true
		}
		waiting := orchd.AgentState("waiting")
		if fields.kind == orchd.NotifyEventKindTransition && orchd.AgentState(fields.oldState) == waiting && slices.Contains(settings.Monitor.On, waiting) {
			return true
		}
		if fields.kind != orchd.NotifyEventKindTransition && fields.kind != orchd.NotifyEventKindAsking {
			return false
		}
		return slices.Contains(settings.Monitor.On, orchd.AgentState(fields.newState))
	}
	shows := both(listed, passesStates(options))
	return streamEvents(ctx, out, services, orchd.StreamVerbMonitor, options, shows)
}

func streamEvents(ctx context.Context, out *output.Output, services types.Services, verb orchd.StreamVerb, options eventStreamOptions, shows func(orchd.NotifyEvent) bool) error {
	if err := client.EnsureDaemon(ctx, services.Now, services.Settings, services.Getenv, services.Environ, services.Start, services.OrchDir, services.Logger, out); err != nil {
		return err
	}
	daemon := commands.DaemonClientOf(services)
	self, fleet, err := commands.ReadCallerFleet(ctx, out, daemon, options.Scope == policy.CallerScopeAny)
	if err != nil {
		return err
	}
	items, err := eventsItems(ctx, out, daemon, options, fleet, self)
	if err != nil {
		return err
	}
	scope := policy.ResolveCallerScopeOf(options.Scope, struct {
		ID orchd.Optional[string] `json:"id"`
	}{self.Id})
	accepts := eventAcceptor(options, items, scope, self.Space)
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	eventsContext := eventsContext{options: options, accepts: accepts, Emit: eventWriter(out, options, shows, settings.Monitor.SummaryChars)}
	// Notification delivery is orchd's, not the client's: the daemon fans every
	// transition out to the sinks configured in settings.json whether or not
	// anyone is streaming. `orch events` only renders.
	ports := eventsLiveStreamPorts{
		verb:        verb,
		OwnedAgents: func() int { return ownedAgentCount(scope, fleet.Views) },
	}
	writeEventsNotices(out, options, scope, ports)
	transport := startEventsTransport(ctx, out, eventsContext, daemon, verb)
	signals, stopSignals := commands.TerminationSignals()
	defer stopSignals()
	go func() {
		select {
		case <-signals:
			transport.Close()
		case <-transport.Done():
		}
	}()
	<-transport.Done()
	return nil
}

// CmdNotify is `orch notify test`: send a synthetic transition through each configured sink.
func CmdNotify(ctx context.Context, out *output.Output, services types.Services, args []string) error {
	invocation, err := commands.ParseCommand("notify", args)
	if err != nil {
		return err
	}
	if string(invocation.Command.Name) != "test" || len(invocation.Positional) > 0 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	asJSON := invocation.Flags.Has("--json")
	state, err := testedState(invocation)
	if err != nil {
		return err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	if len(settings.Notify) == 0 {
		services.Logger.Error("notify.no-sinks", orchlog.Int("sinkCount", 0))
		out.Print("notify test: no sinks configured\n")
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	// The sinks run where notifications are delivered: in orchd.
	transition := orchd.TransitionState(agentstate.ParseAgentState(state))
	tested, err := commands.ReadRpc(ctx, out, commands.DaemonClientOf(services), wire.NotifyTestCall(wire.NotifyTestParams{State: transition}), nil)
	if err != nil {
		return err
	}
	if asJSON {
		out.Print(orchjson.Text(tested.Results, false) + "\n")
	} else {
		for _, result := range tested.Results {
			out.Print(fmt.Sprintf("notify %v: %s\n", result.Sink, map[bool]string{true: "ok", false: "fail"}[result.Ok]))
		}
	}
	if slices.ContainsFunc(tested.Results, func(result orchd.NotifySinkOutcome) bool { return !result.Ok }) {
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return nil
}

// testedState is the --state a notify test sends, blocked when none is given; asking is refused.
func testedState(invocation cli.Invocation) (string, error) {
	state := "blocked"
	if value, given := invocation.Flags.Value("--state"); given {
		state = value
	}
	if !orchd.AgentState(state).Valid() || state == "asking" {
		reason := fmt.Sprintf("--state cannot be \"%s\"", state)
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
	}
	return state, nil
}

// eventsLiveStreamPorts is what startEventsLiveStream reaches the machine through.
type eventsLiveStreamPorts struct {
	// verb is the verb that armed the stream, named in the notice so a person knows which one is silent. Empty means events.
	verb orchd.StreamVerb

	// ToTerminal is whether stdout is a terminal, so the banner reaches a person rather than a parser. Nil asks stdout.
	ToTerminal orchd.Optional[bool]
	// OwnedAgents is how many agents the caller owns. Injected like every other fact this
	// function needs, so the store stays out of the stream's setup. Nil means none.
	OwnedAgents func() int
}

// writeEventsNotices writes the notices a stream owes before its transport starts.
func writeEventsNotices(out *output.Output, options eventStreamOptions, scope policy.ResolvedCallerScope, ports eventsLiveStreamPorts) {
	// Ahead of the banner, and never suppressed: a parser and a person are equally
	// misled by a stream that cannot fire, and the harness reading it is the one
	// that will sit on it for an hour.
	owned := 0
	if ports.OwnedAgents != nil {
		owned = ports.OwnedAgents()
	}
	if !options.JSON && scope.Mine && owned == 0 {
		verb := ports.verb
		if verb == "" {
			verb = orchd.StreamVerbEvents
		}
		out.Print(emptyScopeNotice(verb))
	}
	if notice := eventsScopeNotice(options, scope, ports.ToTerminal); notice != nil {
		out.Print(*notice + "\n")
	}
}

// ownedAgentCount is the agents this caller owns right now. Zero leaves only the caller's own mail on its stream.
func ownedAgentCount(scope policy.ResolvedCallerScope, views []orchd.AgentView) int {
	if !scope.Mine || !scope.Address.Set {
		return 0
	}
	owned := 0
	for _, record := range views {
		leaseOwner, spawnedBy := "", ""
		if record.HeldBy != nil {
			leaseOwner = record.HeldBy.OrchId
		}
		if record.SpawnedBy.Set {
			spawnedBy = record.SpawnedBy.Value
		}
		if policy.AgentInMineScope(policy.AgentScopeInput{MineAddress: scope.Address, LeaseOwner: leaseOwner, RecordSpawnedBy: spawnedBy}) {
			owned++
		}
	}
	return owned
}

// emptyScopeNotice is what a caller owning nothing is told: its own mail is all the stream carries until it spawns.
func emptyScopeNotice(verb orchd.StreamVerb) string {
	return fmt.Sprintf("orch %s: you own no agents yet, so only mail sent to you arrives on this stream now.", verb) +
		" It covers whatever you spawn or dispatch to from here on; --all watches the rest of your space now.\n"
}

// eventsScopeNotice is the banner a person watching a stream is shown, or nil when none is owed. toTerminal nil asks stdout.
func eventsScopeNotice(options eventStreamOptions, scope policy.ResolvedCallerScope, toTerminal orchd.Optional[bool]) *string {
	if options.SinceSeq.Set || len(options.Targets) > 0 {
		return nil
	}
	terminal := toTerminal.Else(util.IsTerminal(os.Stdout)).Value
	// The notice is for a PERSON watching. json means a parser is reading stdout, and a
	// redirected stream means a harness is: there the banner is one more line to wake up
	// for, on a stream whose every other line is a real transition.
	if options.JSON || !terminal {
		return nil
	}
	notice := "watching all agents from now on"
	if scope.Mine {
		notice = "watching my agents from now on"
	}
	return &notice
}

// readSinceSeq is `--since-seq <seq>`, or a refusal: a replay point that is not an integer names no event.
func readSinceSeq(invocation cli.Invocation, value orchd.Optional[string]) (orchd.Optional[int64], error) {
	if !value.Set {
		return orchd.Optional[int64]{}, nil
	}
	parsed, numeric := wire.QueryNumber(value.Value)
	if !numeric || !js.IsSafeInteger(parsed) {
		reason := fmt.Sprintf("--since-seq needs an integer, got \"%s\"", value.Value)
		return orchd.Optional[int64]{}, cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
	}
	return orchd.Some(int64(parsed)), nil
}

// readStates is a state list as a set, or nil when the flag is absent.
func readStates(invocation cli.Invocation, flag string) (map[string]struct{}, error) {
	text, given := invocation.Flags.Value(flag)
	if !given {
		return nil, nil
	}
	names, err := status.ReadNameList(cli.CommandAt{Command: invocation.Command, Path: invocation.Path}, flag, orchd.Some(text))
	if err != nil {
		return nil, err
	}
	if names == nil {
		return nil, nil
	}
	return util.StringSet(names), nil
}

// namedTarget is a named target, refused when blank so it cannot widen the stream.
func namedTarget(invocation cli.Invocation, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		reason := "--agent needs a target"
		return "", cli.UsageErrorFor(invocation.Command, invocation.Path, reason)
	}
	return trimmed, nil
}

// parseEventsOptions reads what `orch events` or `orch monitor` was asked for.
func parseEventsOptions(args []string, verb orchd.StreamVerb) (eventStreamOptions, error) {
	// Bare `orch events` is every state of every agent you own, in readable lines,
	// self-contained enough to act on without a second command. Flags narrow the states
	// (`--only`, `--hide`) or widen it to the rest of your space (`--all`).
	// `orch monitor` takes the same flags over the `monitor.on` states.
	invocation, flags, err := commands.ParseCommandWithoutPositionals(string(verb), args)
	if err != nil {
		return eventStreamOptions{}, err
	}
	sinceSeq, err := readSinceSeq(invocation, orchd.Maybe(flags.Value("--since-seq")))
	if err != nil {
		return eventStreamOptions{}, err
	}
	only, err := readStates(invocation, "--only")
	if err != nil {
		return eventStreamOptions{}, err
	}
	hide, err := readStates(invocation, "--hide")
	if err != nil {
		return eventStreamOptions{}, err
	}
	targets := []string{}
	for _, value := range flags.Values("--agent") {
		target, err := namedTarget(invocation, value)
		if err != nil {
			return eventStreamOptions{}, err
		}
		targets = append(targets, target)
	}
	scope := policy.CallerScopeAuto
	if flags.Has("--all") {
		scope = policy.CallerScopeAny
	}
	return eventStreamOptions{JSON: flags.Has("--json"), SinceSeq: sinceSeq, Once: flags.Has("--once"), Scope: scope, Only: only, Hide: hide, Targets: targets}, nil
}

// eventsItems is the presence keys a `--agent` narrowed stream accepts; every live scoped key when unnarrowed.
func eventsItems(ctx context.Context, out *output.Output, services types.DaemonClient, options eventStreamOptions, fleet commands.FleetSnapshot, self commands.CallerSelf) (map[string]struct{}, error) {
	items := map[string]struct{}{}
	if len(options.Targets) == 0 {
		views := make(map[string]orchd.AgentView, len(fleet.Views))
		for _, view := range fleet.Views {
			views[view.Id] = view
		}
		live := []orchd.PresenceEntry{}
		for _, presence := range fleet.Presence {
			if string(presence.Liveness) != "dead" && shared.IsAgentId(presence.Key) {
				live = append(live, presence)
			}
		}
		scoped := shared.ScopeToSpace(shared.SpaceOfIn(views), live, func(presence orchd.PresenceEntry) string { return presence.Key }, self.Space, false)
		for _, presence := range scoped {
			items[presence.Key] = struct{}{}
		}
	}
	for _, target := range options.Targets {
		resolved, err := commands.ResolveEntity(ctx, out, services, target, commands.ResolveOptions{All: false})
		if err != nil {
			return nil, err
		}
		if resolved.Entity.Presence == nil {
			return nil, refusal.Die(fmt.Sprintf("Target \"%s\" has no agent dir to watch.", target))
		}
		items[resolved.Entity.Presence.Key] = struct{}{}
	}
	// An empty fleet is a valid watch: workers may be spawned after this command starts.
	return items, nil
}

// renderEvent is one event as a line. summaryChars is `monitor.summary_chars`: how much of a report a text line keeps.
// The space defaults to the event's own; a nil space passed in is no space.
func renderEvent(event orchd.NotifyEvent, asJSON bool, streamSeq int64, summaryChars int64, space ...string) string {
	fields := eventFieldsOf(event)
	spaceName := fields.space
	if len(space) > 0 {
		spaceName = space[0]
	}
	if asJSON {
		return renderEventJSON(event, spaceName, streamSeq)
	}
	view, err := notify.ViewOf(event)
	if err != nil {
		return ""
	}
	return notify.RenderEventLine(view, spaceName, int(summaryChars))
}

// renderEventJSON is the event without its space, then the coordinate when there is one, then the stream sequence.
func renderEventJSON(event orchd.NotifyEvent, coordinate string, streamSeq int64) string {
	data, err := json.Marshal(event)
	if err != nil {
		return "null"
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if _, err := decoder.Token(); err != nil {
		return string(data)
	}
	var out bytes.Buffer
	out.WriteByte('{')
	first := true
	if err := copyEventJSONFields(decoder, &out, &first); err != nil {
		return string(data)
	}
	if coordinate != "" {
		if err := writeEventJSONField(&out, &first, "space", []byte(orchjson.Text(coordinate, false))); err != nil {
			return string(data)
		}
	}
	if err := writeEventJSONField(&out, &first, "streamSeq", []byte(fmt.Sprint(streamSeq))); err != nil {
		return string(data)
	}
	out.WriteByte('}')
	return out.String()
}

func copyEventJSONFields(decoder *json.Decoder, out *bytes.Buffer, first *bool) error {
	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		var key string
		switch held := token.(type) {
		case string:
			key = held
		case json.Delim, bool, float64, json.Number, nil:
			return fmt.Errorf("event JSON key is not a string")
		}
		var raw json.RawMessage
		if decoder.Decode(&raw) != nil {
			break
		}
		if key != "space" {
			if err := writeEventJSONField(out, first, key, raw); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeEventJSONField(out *bytes.Buffer, first *bool, key string, value []byte) error {
	name, err := json.Marshal(key)
	if err != nil {
		return err
	}
	if !*first {
		out.WriteByte(',')
	}
	*first = false
	out.Write(name)
	out.WriteByte(':')
	out.Write(value)
	return nil
}

func eventWriter(out *output.Output, options eventStreamOptions, shows func(orchd.NotifyEvent) bool, summaryChars int64) func(orchd.NotifyEvent, int64) bool {
	return func(event orchd.NotifyEvent, streamSeq int64) bool {
		if !shows(event) {
			return false
		}
		out.Print(renderEvent(event, options.JSON, streamSeq, summaryChars) + "\n")
		return true
	}
}

// pendingQuestionEvent is the durable question row rendered as the same asking event shape as a live transition.
func pendingQuestionEvent(question orchd.PendingQuestion) (orchd.NotifyEvent, error) {
	task := "Q: " + question.Question
	asking := orchd.NotifyEventAsking{
		Key:      question.AgentId,
		Host:     question.Host,
		Agent:    question.Name,
		Name:     question.Name.PatchOrKeep(),
		Space:    question.Space.Value,
		Type:     orchd.NotifyEventAskingTypeAsking,
		OldState: orchd.AgentStateAsking,
		NewState: orchd.NotifyEventAskingNewStateAsking,
		Task:     task,
		Ts:       time.UnixMilli(int64(question.AskedAt)).UTC().Format("2006-01-02T15:04:05.000Z"),
		AskCount: 1,
		GaveUp:   false,
	}
	event, err := orchd.NewNotifyEventAsking(asking)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	return event, nil
}

type eventsTransport struct {
	done         chan struct{}
	mu           sync.Mutex
	closed       bool
	subscription *client.Subscription
}

func (transport *eventsTransport) Done() <-chan struct{} { return transport.done }

func (transport *eventsTransport) Close() {
	transport.mu.Lock()
	defer transport.mu.Unlock()
	if transport.closed {
		return
	}
	transport.closed = true
	if transport.subscription != nil {
		transport.subscription.Close()
	}
	close(transport.done)
}

// startEventsTransport is the daemon subscription that outlives the daemon: a
// daemon restart drops the socket, the subscriber redials with backoff and
// replays what the new instance still holds. One subscription covers the whole
// session, so an orchestrator never has to poll `orch status` to notice a
// worker went blocked.
func startEventsTransport(ctx context.Context, out *output.Output, eventsContext eventsContext, services types.DaemonClient, verb orchd.StreamVerb) *eventsTransport {
	transport := &eventsTransport{done: make(chan struct{})}
	// One event is accepted and written at a time, as it is on one thread.
	var delivery sync.Mutex
	daemonSettings := services.Settings.Effective().Daemon
	timeoutMs := daemonSettings.RequestTimeoutMs
	orchDir := string(services.OrchDir)
	caller := identity.CallerCredential(services.Getenv)
	stream := int64(os.Getpid())
	reconnectBaseMs := daemonSettings.ReconnectBaseMs
	reconnectCapMs := daemonSettings.ReconnectCapMs
	pending := make(chan struct {
		answer wire.QuestionsResult
		err    error
	}, 1)
	go func() {
		answer, err := client.RpcCall(ctx, orchDir, wire.QuestionsCall(wire.QuestionsParams{Caller: caller}), timeoutMs)
		pending <- struct {
			answer wire.QuestionsResult
			err    error
		}{answer, err}
	}()
	openSubscription := func(place *orchd.EventLogPlace) {
		transport.mu.Lock()
		defer transport.mu.Unlock()
		if transport.closed {
			return
		}
		transport.subscription = client.SubscribeEvents(ctx, orchDir, client.SubscribeOptions{
			Place:           place,
			Logger:          services.Logger,
			Stream:          orchd.Some(stream),
			Verb:            verb,
			Caller:          &caller,
			TimeoutMs:       timeoutMs,
			ReconnectBaseMs: reconnectBaseMs,
			ReconnectCapMs:  reconnectCapMs,
		}, func(value types.NotifyEvent, streamSeq int64) {
			event := value
			if _, err := decodeEventFields(event); err != nil {
				out.Print(fmt.Sprintf("orch events: could not decode event: %s\n", err))
				return
			}
			delivery.Lock()
			defer delivery.Unlock()
			if !eventsContext.accepts(event) {
				return
			}
			if eventsContext.Emit(event, streamSeq) && eventsContext.options.Once {
				go transport.Close()
			}
		}, func(refusal string) {
			out.Print(refusal + "\n")
			go transport.Close()
		})
	}
	if !eventsContext.options.SinceSeq.Set {
		openSubscription(nil)
	} else {
		sinceSeq := eventsContext.options.SinceSeq.Value
		go func() {
			subscribed, err := client.RpcCall(ctx, orchDir, wire.SubscribeEventsCall(wire.SubscribeEventsParams{}), timeoutMs)
			if err != nil {
				openSubscription(nil)
				return
			}
			place := subscribed.Place
			place.Seq = sinceSeq
			openSubscription(&place)
		}()
	}
	go func() {
		result := <-pending
		if result.err != nil {
			// The live subscription remains authoritative if the snapshot RPC is unavailable.
			return
		}
		for _, question := range result.answer.Questions {
			event, err := pendingQuestionEvent(question)
			if err != nil {
				out.Print(fmt.Sprintf("orch events: could not build pending question event: %s\n", err))
				continue
			}
			delivery.Lock()
			accepted := eventsContext.accepts(event)
			emitted := accepted && eventsContext.Emit(event, 0)
			delivery.Unlock()
			if emitted && eventsContext.options.Once {
				transport.Close()
				break
			}
		}
	}()
	return transport
}
