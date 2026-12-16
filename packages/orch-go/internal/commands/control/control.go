package control

import (
	"context"
	jsonpkg "encoding/json"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"os"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/verbs"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared/session"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
	"github.com/BryanCE/orch/packages/orch-go/internal/workerprompt"
)

// dispatchFlagSet is the flags a dispatch reads.
type dispatchFlagSet struct {
	types.AgentFlags
	Raw  bool
	JSON bool
	// PromptFile is the path the prompt body is read from, or "-" for stdin. Unset means the positionals are the prompt.
	PromptFile orchd.Optional[string]
	// WithPaths is where the agent's context lives; each --with adds one. Orch checks each exists and never reads it.
	WithPaths []string
	// keepContext sends the work onto the session the agent already has, instead of a clean one.
	KeepContext bool
	Positional  []string
	Rename      orchd.Optional[string]
}

// dispatchSettings is what one dispatch resolved before it sends.
type dispatchSettings struct {
	adapter types.AdapterId
	// model is set only when this dispatch named a model; "" leaves the agent on the one it spawned with.
	model string
	raw   bool
	json  bool
	ent   orchd.Entity
	view  *orchd.AgentView
	// Handle is what the caller called the agent back to itself: its handle, else its key.
	Handle      string
	prompt      string
	keepContext bool
}

// resolveDriveTarget is a target a drive verb may take from a live holder with --steal, and the handle that
// reaches it: its pane, else its key.
func resolveDriveTarget(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, target string, gov types.WriteGovernance) (commands.ResolvedTarget, string, error) {
	resolved, err := commands.ResolveOwnedTarget(ctx, out, services, self, target, commands.ResolveOwnedOptions{ResolveOptions: commands.ResolveOptions{CrossSpace: gov.CrossSpace}, Override: gov.Steal})
	if err != nil {
		return resolved, "", err
	}
	return resolved, resolved.Entity.PaneId.Else(resolved.Entity.Key).Value, nil
}

// pipedText is the text the second agent of a pipe receives.
func pipedText(sourceName, instruction, result string) string {
	body := ""
	if instruction != "" {
		body = instruction + "\n"
	}
	return "[piped from " + sourceName + "] " + body + result
}

// deliveryIdentity is who a delivery went to and what it was.
type deliveryIdentity struct {
	target string
	name   string
	Action shared.DeliveryAction
}

func reportDelivery(out *output.Output, identity deliveryIdentity, id string, ack types.DeliveryAck, json bool, suffix string) error {
	if json {
		switch identity.Action {
		case shared.DeliveryActionDispatch:
			return commands.PrintJSON(out, orchd.DispatchOutput{Target: identity.target, Name: identity.name, Action: orchd.DispatchOutputActionDispatch, Id: string(id), Ack: orchd.DeliveryAck(ack)}, false)
		case shared.DeliveryActionMessage, shared.DeliveryActionAnswer:
			action := orchd.MessageSentOutputActionMessage
			if identity.Action == shared.DeliveryActionAnswer {
				action = orchd.MessageSentOutputActionAnswer
			}
			return commands.PrintJSON(out, orchd.MessageSentOutput{Target: identity.target, Name: identity.name, Action: action, Id: string(id), Ack: orchd.DeliveryAck(ack)}, false)
		case shared.DeliveryActionPipe:
			return commands.PrintJSON(out, orchd.PipeOutput{Target: identity.target, Name: identity.name, Action: orchd.Pipe, Id: string(id), Ack: orchd.DeliveryAck(ack)}, false)
		case shared.DeliveryActionTask:
			return fmt.Errorf("unsupported delivery action %s", identity.Action)
		}
	}
	return shared.WriteDelivery(out, orchd.DispatchOutput{Target: identity.target, Name: identity.name, Action: orchd.DispatchOutputAction(identity.Action), Id: id, Ack: ack}, shared.DeliveryOptions{JSON: false, Suffix: orchd.Some(suffix)})
}

// CmdPipe hands the first agent's result to the second.
func CmdPipe(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	_, invocation, err := commands.CallerInvocation(ctx, out, services, "pipe", args)
	if err != nil {
		return err
	}
	flags, positional := invocation.Flags, invocation.Positional
	json := flags.Has("--json")
	src, dst, err := commands.TwoWords(invocation)
	if err != nil {
		return err
	}
	instruction := strings.Join(positional[2:], " ")
	resolvedSource, err := commands.ResolveEntity(ctx, out, services, src, commands.ResolveOptions{})
	if err != nil {
		return err
	}
	sourceKey := resolvedSource.Entity.Key
	request, err := orchd.NewAgentReadResultVariant(orchd.AgentReadResultVariant{Kind: orchd.AgentReadResultVariantKindResult})
	if err != nil {
		return err
	}
	read, err := commands.ReadAgentThroughOrchd(ctx, out, services, sourceKey, request)
	if err != nil {
		return err
	}
	resultTextValue := ""
	var lookup struct {
		Kind    string             `json:"kind"`
		Payload jsonpkg.RawMessage `json:"payload"`
	}
	if err := jsonpkg.Unmarshal(read.Lookup, &lookup); err != nil {
		return err
	}
	if lookup.Kind == "found" {
		resultTextValue = verbs.HumanResult(lookup.Payload)
	}
	if resultTextValue == "" {
		return refusal.Die(fmt.Sprintf("No result text available for \"%s\".", src))
	}
	resolvedDestination, err := commands.ResolveEntity(ctx, out, services, dst, commands.ResolveOptions{})
	if err != nil {
		return err
	}
	destinationKey := resolvedDestination.Entity.Key
	sourceName := commands.TargetName(resolvedSource)
	body := pipedText(sourceName, instruction, resultTextValue)
	result, err := commands.WriteRpc(ctx, out, services, wire.MessageCall(wire.MessageParams{Target: destinationKey, Text: body}), types.WriteGovernance{}, nil)
	if err != nil {
		return err
	}
	return reportDelivery(out, deliveryIdentity{target: destinationKey, name: commands.TargetName(resolvedDestination), Action: shared.DeliveryActionPipe}, result.Id, types.DeliveryAck(result.Ack), json, " from "+sourceName)
}

func readMessage(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) error {
	if len(invocation.Positional) != 1 {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	code := invocation.Positional[0]
	mail, err := commands.ReadRpc(ctx, out, services, wire.MailTextCall(wire.MailTextParams{Caller: identity.CallerCredential(services.Getenv), Code: code}), nil)
	if err != nil {
		return err
	}
	if invocation.Flags.Has("--json") {
		return commands.PrintJSON(out, mail, false)
	}
	out.Print(fmt.Sprintf("%s\n", mail.Text))
	return nil
}

// messageOutcome is what one message of a fan-out did: it was sent, or it was refused.
type messageOutcome struct {
	sent   bool
	key    string
	name   string
	Result wire.MessageResult
	reason string
}

// namedTarget is an agent a message goes to.
type namedTarget struct {
	Key  string
	Name string
}

// pairedOrchIn is the one paired leading orch working in the project or directory a target names.
func pairedOrchIn(ctx context.Context, out *output.Output, services types.DaemonClient, target string, unresolved error) (namedTarget, error) {
	orchs, err := commands.ReadOrchs(ctx, out, types.Services{OrchDir: services.OrchDir, Settings: services.Settings, Logger: services.Logger})
	if err != nil {
		orchs = nil
	}
	matched := commands.MatchOrchs(orchs, target)
	if len(matched) != 1 {
		return namedTarget{}, unresolved
	}
	return namedTarget{Key: matched[0].Id, Name: matched[0].Name}, nil
}

// messageTarget is the agent a message target names: an agent by name, id or label, else the one paired
// leading orch working in that project or directory. A message to anyone but the caller's own lead obeys
// the drive gate as dispatch does: an agent a live foreign holder leases takes --steal.
func messageTarget(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, target string, gov types.WriteGovernance) (namedTarget, error) {
	if gov.CrossSpace {
		if err := commands.RefuseNonOperatorOverride(self, "--space"); err != nil {
			return namedTarget{}, err
		}
	}
	resolved, err := commands.ResolveEntity(ctx, out, services, target, commands.ResolveOptions{CrossSpace: gov.CrossSpace})
	if err != nil {
		return pairedOrchIn(ctx, out, services, target, err)
	}
	if self.View == nil || !self.View.SpawnedBy.Set || resolved.Entity.Key != self.View.SpawnedBy.Value {
		if err := commands.RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, gov.Steal); err != nil {
			return namedTarget{}, err
		}
	}
	return namedTarget{Key: resolved.Entity.Key, Name: commands.TargetName(resolved)}, nil
}

// heldTargets is every live agent the caller holds, for --all: operator-only.
func heldTargets(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf) ([]namedTarget, error) {
	if _, err := commands.RegisteredId(self); err != nil {
		return nil, err
	}
	if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
		return nil, err
	}
	fleet, err := commands.ReadFleet(ctx, out, services, true)
	if err != nil {
		return nil, err
	}
	keys, err := commands.OwnedAgentKeys(ctx, out, services, true)
	if err != nil {
		return nil, err
	}
	targets := make([]namedTarget, len(keys))
	for i, key := range keys {
		var name orchd.Optional[string]
		for _, view := range fleet.Views {
			if view.Id == key {
				name = orchd.Some(view.Name)
				break
			}
		}
		targets[i] = namedTarget{Key: key, Name: shared.DisplayName(name, key)}
	}
	return targets, nil
}

// messageEach sends one message to each target. Per target, never all-or-nothing: one refusal must not
// hide which of the others got the text.
func messageEach(ctx context.Context, out *output.Output, services types.DaemonClient, targets []namedTarget, body string, gov types.WriteGovernance) ([]messageOutcome, error) {
	return util.MapWithLimit(ctx.Done(), targets, max(1, len(targets)), func(target namedTarget) (messageOutcome, error) {
		result, err := commands.WriteRpc(ctx, out, services, wire.MessageCall(wire.MessageParams{Target: target.Key, Text: body}), gov, nil)
		if err != nil {
			return messageOutcome{key: target.Key, name: target.Name, reason: err.Error()}, nil
		}
		return messageOutcome{sent: true, key: target.Key, name: target.Name, Result: result}, nil
	})
}

// CmdMessage puts text in front of an agent: your worker, your lead, or a paired orch.
func CmdMessage(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	invocation, err := commands.ParseCommand("message", args)
	if err != nil {
		return err
	}
	if invocation.Command.Name == "read" {
		return readMessage(ctx, out, services, invocation)
	}
	flags, positional := invocation.Flags, invocation.Positional
	json := flags.Has("--json")
	all := flags.Has("--all")
	names, body := splitMessageArgs(positional, all)
	if len(body) == 0 || (!all && len(names) == 0) {
		return cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	gov := commands.GovernanceFlags(flags)
	self, err := commands.WhoAmI(ctx, out, services)
	if err != nil {
		return err
	}
	var targets []namedTarget
	if all {
		targets, err = heldTargets(ctx, out, services, self)
	} else {
		targets, err = util.MapWithLimit(ctx.Done(), names, max(1, len(names)), func(name string) (namedTarget, error) {
			return messageTarget(ctx, out, services, self, name, gov)
		})
	}
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return refusal.Die("No live agent you hold to message.")
	}
	outcomes, err := messageEach(ctx, out, services, targets, body, gov)
	if err != nil {
		return err
	}
	suffix := " " + util.ARROW + " " + text.Truncate(util.Collapse(body), 60)
	return reportMessageOutcomes(out, services, outcomes, suffix, json)
}

// splitMessageArgs reads a message's positional args: the target names (the first arg, comma
// separated, unless --all) and the body text that follows.
func splitMessageArgs(positional []string, all bool) ([]string, string) {
	if all {
		return []string{}, strings.Join(positional, " ")
	}
	if len(positional) == 0 {
		return []string{}, ""
	}
	return util.CommaList(positional[0]), strings.Join(positional[1:], " ")
}

// reportMessageOutcomes reports each target's outcome and fails the command when every target refused.
func reportMessageOutcomes(out *output.Output, services types.DaemonClient, outcomes []messageOutcome, suffix string, json bool) error {
	allRefused := true
	for _, outcome := range outcomes {
		if outcome.sent {
			allRefused = false
			if err := reportSentMessage(out, outcome, suffix, json); err != nil {
				return err
			}
			continue
		}
		if err := reportRefusedMessage(out, services, outcome, json); err != nil {
			return err
		}
	}
	if allRefused {
		return commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return nil
}

// reportSentMessage reports a delivered message, as an answer when the agent answered it.
func reportSentMessage(out *output.Output, outcome messageOutcome, suffix string, json bool) error {
	action := shared.DeliveryActionMessage
	if outcome.Result.Answered {
		action = shared.DeliveryActionAnswer
	}
	return reportDelivery(out, deliveryIdentity{target: outcome.key, name: outcome.name, Action: action}, outcome.Result.Id, types.DeliveryAck(outcome.Result.Ack), json, suffix)
}

// reportRefusedMessage logs and reports a target that refused the message.
func reportRefusedMessage(out *output.Output, services types.DaemonClient, outcome messageOutcome, json bool) error {
	services.Logger.ForAgent(types.AgentId(outcome.key)).Warn("message.refused", orchlog.Text("reason", outcome.reason), orchlog.Text("target", outcome.key))
	if json {
		return commands.PrintJSON(out, orchd.MessageRefusedOutput{Target: outcome.key, Name: outcome.name, Refused: outcome.reason}, false)
	}
	out.Print(fmt.Sprintf("Refused %s: %s\n", outcome.name, outcome.reason))
	return nil
}

// CmdModel changes an agent's model.
func CmdModel(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	self, invocation, err := commands.CallerInvocation(ctx, out, services, "model", args)
	if err != nil {
		return err
	}
	flags := invocation.Flags
	json := flags.Has("--json")
	gov := commands.GovernanceFlags(flags)
	target, modelArg, err := commands.TwoWords(invocation)
	if err != nil {
		return err
	}
	resolved, handle, err := resolveDriveTarget(ctx, out, services, self, target, gov)
	if err != nil {
		return err
	}
	ent := resolved.Entity
	spec, err := modelSpecFor(ctx, out, services, resolved, target, modelArg)
	if err != nil {
		return err
	}
	label := commands.TargetName(resolved)
	result, err := setAgentModel(ctx, out, services, ent.Key, spec, gov)
	if err != nil {
		return err
	}
	if json {
		return commands.PrintJSON(out, orchd.ModelOutput{Target: handle, Name: label, Requested: modelArg, Old: result.old, Now: result.now, Unchanged: result.unchanged}, false)
	}
	if result.unchanged {
		out.Print(fmt.Sprintf("Kept %s on %s; no change.\n", label, result.now))
		return nil
	}
	previous := "(unknown)"
	if result.old.Set {
		previous = result.old.Value
	}
	out.Print(fmt.Sprintf("Changed %s's model: %s %s %s.\n", label, previous, util.ARROW, result.now))
	return nil
}

// modelSpecFor resolves the requested model for the target's harness and has orchd admit it, returning
// the model spec the agent is pinned to.
func modelSpecFor(ctx context.Context, out *output.Output, services types.DaemonClient, resolved commands.ResolvedTarget, target, modelArg string) (string, error) {
	if resolved.View == nil || resolved.View.HarnessId == "" {
		return "", refusal.Die(fmt.Sprintf("Target \"%s\" has no recorded harness - cannot determine its model mechanism.", target))
	}
	adapter, err := commands.AdapterIdOrDie(resolved.View.HarnessId)
	if err != nil {
		return "", err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return "", err
	}
	tuning, err := session.ResolveTuningOrDie(types.AgentFlags{ModelFlag: orchd.Some(modelArg)}, settings, adapter, nil)
	if err != nil {
		return "", err
	}
	// Admitted by orchd before the pin, so a short name is expanded once and the spec this command
	// reports back is the one the agent was actually pinned to.
	label := commands.TargetName(resolved)
	admitted, err := spawn.AdmitModel(ctx, out, services, adapter, tuning.Model, orchd.Some(label))
	if err != nil {
		return "", err
	}
	thinking := string(tuning.Thinking)
	return policy.ModelSpec(admitted.Model, orchd.Some(thinking)), nil
}

// modelChange is what retargeting an agent's model found: the model it held, the one it holds now,
// and whether the two are the same.
type modelChange struct {
	old       orchd.Optional[string]
	now       string
	unchanged bool
}

// setAgentModel retargets an agent's model. It returns the agent's own reason when it refuses — the
// daemon does not return until the agent has confirmed the change.
func setAgentModel(ctx context.Context, out *output.Output, services types.DaemonClient, agentKey, modelArg string, gov types.WriteGovernance) (modelChange, error) {
	answer, err := commands.ReadRpc(ctx, out, services, wire.AgentStatusCall(wire.AgentStatusParams{Target: agentKey}), nil)
	if err != nil {
		return modelChange{}, err
	}
	// A presence record stores the model structurally; render it in the same provider/id:thinking form
	// the caller passes, so the reported previous value and the no-op comparison both work.
	var previous orchd.Optional[string]
	if old := answer.Status; old != nil && old.ModelId.Set && old.ModelId.Value != "" {
		provider := ""
		if old.ModelProvider.Set {
			provider = old.ModelProvider.Value
		}
		var thinking orchd.Optional[string]
		if old.Thinking.Set {
			thinking = orchd.Some(string(old.Thinking.Value))
		}
		spec := policy.ModelSpec(provider+"/"+old.ModelId.Value, thinking)
		previous = orchd.Some(spec)
	}
	if _, err := commands.WriteRpc(ctx, out, services, wire.SetModelCall(wire.SetModelParams{Target: agentKey, Model: modelArg}), gov, nil); err != nil {
		return modelChange{}, err
	}
	return modelChange{old: previous, now: modelArg, unchanged: previous == orchd.Some(modelArg)}, nil
}

// dispatched is what orchd accepted for one dispatch.
type dispatched struct {
	accepted bool
	ID       types.DispatchId
	Ack      types.DeliveryAck
}

func governanceValue(value *types.WriteGovernance) types.WriteGovernance {
	if value == nil {
		return types.WriteGovernance{}
	}
	return *value
}

// DispatchToAgent delivers a prompt through orchd's canonical dispatch path.
func DispatchToAgent(ctx context.Context, out *output.Output, services types.DaemonClient, logger types.Logger, key, body string, options types.DispatchToAgentOptions) (dispatched, error) {
	params := wire.DispatchParams{Target: key, Text: body}
	if !options.Raw {
		worker := orchd.WorkerRequest{}
		if options.Harness != "" {
			harness := options.Harness
			worker.Harness = orchd.Some(harness)
		}
		if options.Context != nil {
			worker.Context = *options.Context
		}
		params.Worker = &worker
	}
	delivered, err := commands.WriteRpc(ctx, out, services, wire.DispatchCall(params), governanceValue(options.Gov), nil)
	if err != nil {
		return dispatched{}, err
	}
	// The CLI end of the correlation chain. The id is minted by the daemon, so this is the first moment
	// the CLI can name the dispatch it just made — without this record half the system writes nothing
	// anywhere, ever.
	logger.ForCorrelation(types.CorrelationId(delivered.Id)).ForAgent(types.AgentId(key)).Info("dispatch.cli-accepted", orchlog.Text("target", key))
	return dispatched{accepted: true, ID: types.DispatchId(delivered.Id), Ack: types.DeliveryAck(delivered.Ack)}, nil
}

// recordAdoptedAgent records the row for an agent this dispatch just adopted. A spawned agent already
// has one; an adopted agent needs it under the SAME key we dispatched to, carrying the dispatcher's
// owner token or it stays open to every other orchestrator. orchd reads the process its pane runs.
func recordAdoptedAgent(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, key string, settings dispatchSettings, tuning policy.Tuning) error {
	ent := settings.ent
	// An agent whose environment can address nothing has no process orch can watch, and adopting it
	// would register a row that reads as dead at once.
	if !ent.Backend.Set || !ent.PaneId.Set {
		return refusal.Die(fmt.Sprintf("cannot adopt %s: it sits in no pane orch can read, so orch cannot watch it. Spawn it with orch instead.", shared.DisplayName(ent.Name, ent.Key)))
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	name := key
	if ent.Name.Set {
		name = ent.Name.Value
	}
	params := wire.AdoptAgentParams{Form: orchd.Tui, Key: key, HarnessId: string(settings.adapter), BackendId: ent.Backend.Value, Handle: ent.PaneId.Value, Cwd: cwd, Name: name, Model: tuning.Model, Thinking: tuning.Thinking, Spawner: self.Id}
	if ent.Space.Set {
		params.Space = ent.Space.Value
	}
	if self.Id.Set {
		params.Owner = self.Id.Value
	}
	_, err = commands.CallDaemon(ctx, out, services, wire.AdoptAgentCall(params), types.WriteGovernance{}, nil)
	return err
}

// renameBeforeDispatch is `dispatch --rename`: the same rename `orch rename` does, before the task is sent.
func renameBeforeDispatch(ctx context.Context, out *output.Output, services types.DaemonClient, settings dispatchSettings, currentName, newName string, gov types.WriteGovernance) error {
	resolved, err := commands.ResolveLifecycle(ctx, out, services, settings.ent.Key)
	if err != nil {
		return refusal.Die("orch dispatch: " + err.Error())
	}
	outcome, err := lifecycle.RenameAgent(ctx, out, services, resolved, newName, gov)
	if err != nil {
		return refusal.Die("orch dispatch: " + err.Error())
	}
	if outcome == nil {
		return refusal.Die(fmt.Sprintf("Could not rename %s.", currentName))
	}
	if !settings.json {
		out.Print(fmt.Sprintf("%s\n", lifecycle.RenamedLine(currentName, newName, *outcome)))
	}
	return nil
}

// admittedTuning is the tuning a dispatch runs on, and whether its harness takes a pin.
type admittedTuning struct {
	tuning     policy.Tuning
	takesModel bool
}

// admitDispatchTuning is the tuning this dispatch runs on: the one the agent holds unless the dispatch
// names another, and whether its harness takes a pin. It refuses before any side effect, so a refused
// model leaves no rename behind.
func admitDispatchTuning(ctx context.Context, out *output.Output, services types.DaemonClient, settings dispatchSettings, flags dispatchFlagSet, name string) (admittedTuning, error) {
	current, err := services.Settings.Current()
	if err != nil {
		return admittedTuning{}, err
	}
	adapter := settings.adapter
	pinned := policy.AgentTuning{}
	var pinnedModel orchd.Optional[string]
	if settings.view != nil {
		pinned = policy.PinnedTuning(*settings.view)
		pinnedModel = pinned.Model
	}
	tuning, err := session.ResolveTuningOrDie(flags.AgentFlags, current, adapter, &pinned)
	if err != nil {
		return admittedTuning{}, err
	}
	admitted, err := spawn.AdmitModel(ctx, out, services, adapter, tuning.Model, orchd.Some(name))
	if err != nil {
		return admittedTuning{}, err
	}
	if err := spawn.RefuseModelChange(adapter, admitted, pinnedModel, admitted.Model); err != nil {
		return admittedTuning{}, err
	}
	return admittedTuning{tuning: policy.Tuning{Model: admitted.Model, Thinking: tuning.Thinking}, takesModel: admitted.TakesModel}, nil
}

// prepareSession gives new work a clean session unless the caller asked to keep the old one. The model
// is pinned AFTER the clear, because a clear drops it.
func prepareSession(ctx context.Context, out *output.Output, services types.DaemonClient, settings dispatchSettings, admitted admittedTuning, key, name string, steal bool) (policy.Tuning, error) {
	tuning := admitted.tuning
	if !settings.keepContext {
		if _, err := lifecycle.ClearSession(ctx, out, services, key, steal); err != nil {
			return policy.Tuning{}, err
		}
	}
	if !admitted.takesModel {
		return tuning, nil
	}
	pin := spawn.ModelPin{Key: key, Handle: settings.Handle, Name: name, Model: tuning.Model, Thinking: types.ThinkingLevel(tuning.Thinking)}
	warnings := spawn.PinModels(ctx, out, services, services.Logger, []spawn.ModelPin{pin})
	if len(warnings) > 0 {
		return tuning, commands.ExitStatus(orchd.ExitCodeFailure)
	}
	return tuning, nil
}

// CmdDispatch sends a task onto a clean session. Durable.
func CmdDispatch(ctx context.Context, out *output.Output, services types.DaemonClient, args []string) error {
	self, invocation, err := commands.CallerInvocation(ctx, out, services, "dispatch", args)
	if err != nil {
		return err
	}
	gov := commands.GovernanceFlags(invocation.Flags)
	flags := dispatchFlags(invocation)
	resolved, err := resolveDispatchSettings(ctx, out, services, self, invocation, flags, gov)
	if err != nil {
		return err
	}
	currentName := commands.TargetName(commands.ResolvedTarget{View: resolved.view, Entity: resolved.ent})
	effectiveName := currentName
	if flags.Rename.Set {
		effectiveName = flags.Rename.Value
	}
	admitted, err := admitDispatchTuning(ctx, out, services, resolved, flags, currentName)
	if err != nil {
		return err
	}
	if err := renameForDispatch(ctx, out, services, resolved, currentName, flags, gov); err != nil {
		return err
	}
	// Address the daemon by the one canonical identity, never the handle: a second registry row keyed by
	// handle forks the agent and makes every later control target ambiguous (dispatch/message/reset all
	// fail post-first-run).
	key := resolved.ent.Key
	tuning, err := prepareSession(ctx, out, services, resolved, admitted, key, effectiveName, gov.Steal)
	if err != nil {
		return err
	}
	current, err := services.Settings.Current()
	if err != nil {
		return err
	}
	headerContext := placement.WorkerHeaderContextOf(self, current, dispatchWorkerPlace(resolved))
	result, err := DispatchToAgent(ctx, out, services, services.Logger, key, resolved.prompt, types.DispatchToAgentOptions{Raw: resolved.raw, Harness: resolved.adapter, Context: &headerContext, Gov: &gov})
	if err != nil {
		return err
	}
	if resolved.view == nil {
		if err := recordAdoptedAgent(ctx, out, services, self, key, resolved, tuning); err != nil {
			return err
		}
	}
	// The id names this dispatch in `orch status` (.dispatchId): matching the two proves the agent runs
	// the prompt this command sent, not some other delivery.
	return reportDelivery(out, deliveryIdentity{target: key, name: effectiveName, Action: shared.DeliveryActionDispatch}, string(result.ID), result.Ack, resolved.json, "")
}

// renameForDispatch renames the agent before the dispatch, when --rename was given.
func renameForDispatch(ctx context.Context, out *output.Output, services types.DaemonClient, resolved dispatchSettings, currentName string, flags dispatchFlagSet, gov types.WriteGovernance) error {
	if !flags.Rename.Set {
		return nil
	}
	return renameBeforeDispatch(ctx, out, services, resolved, currentName, flags.Rename.Value, gov)
}

// dispatchWorkerPlace is the checkout the dispatched worker runs in: the recorded view's, when the agent has one.
func dispatchWorkerPlace(resolved dispatchSettings) *placement.WorkerPlace {
	if resolved.view == nil {
		return nil
	}
	place := &placement.WorkerPlace{}
	place.Environment.Cwd = resolved.view.Environment.Cwd
	place.Environment.Branch = resolved.view.Environment.Branch
	return place
}

// dispatchFlags is the dispatch spec's flags as the resolvers read them.
func dispatchFlags(invocation cli.Invocation) dispatchFlagSet {
	flags := invocation.Flags
	return dispatchFlagSet{
		AgentFlags:  commands.AgentFlags(flags),
		Raw:         flags.Has("--raw"),
		JSON:        flags.Has("--json"),
		PromptFile:  orchd.Maybe(flags.Value("--file")),
		WithPaths:   flags.Values("--with"),
		KeepContext: flags.Has("--keep-context"),
		Positional:  invocation.Positional,
		Rename:      orchd.Maybe(flags.Value("--rename")),
	}
}

// promptBody is the prompt body a control verb sends: typed after the target, or read from --file.
func promptBody(flags dispatchFlagSet) (string, error) {
	typed := ""
	if len(flags.Positional) > 1 {
		typed = strings.Join(flags.Positional[1:], " ")
	}
	if !flags.PromptFile.Set {
		return typed, nil
	}
	if typed != "" {
		return "", refusal.Die("Give the prompt as arguments or as --file, not both.")
	}
	return commands.ReadPromptFile(flags.PromptFile.Value)
}

func resolveDispatchSettings(ctx context.Context, out *output.Output, services types.DaemonClient, self commands.CallerSelf, invocation cli.Invocation, flags dispatchFlagSet, gov types.WriteGovernance) (dispatchSettings, error) {
	settings, err := services.Settings.Current()
	if err != nil {
		return dispatchSettings{}, err
	}
	target, prompt, err := dispatchTargetAndPrompt(invocation, flags)
	if err != nil {
		return dispatchSettings{}, err
	}
	resolved, handle, err := resolveDriveTarget(ctx, out, services, self, target, gov)
	if err != nil {
		return dispatchSettings{}, err
	}
	ent := resolved.Entity
	recorded := ent.Agent
	if resolved.View != nil && resolved.View.HarnessId != "" {
		recorded = orchd.Some(resolved.View.HarnessId)
	}
	adapter, err := commands.AgentAdapter(flags.AgentFlags, settings, recorded)
	if err != nil {
		return dispatchSettings{}, err
	}
	references, err := contextReferences(flags.WithPaths)
	if err != nil {
		return dispatchSettings{}, err
	}
	return dispatchSettings{adapter: adapter, model: session.RequestedModel(flags.AgentFlags).Value, raw: flags.Raw, json: flags.JSON, ent: ent, view: resolved.View, Handle: handle, prompt: workerprompt.TaskWithReferences(prompt, references), keepContext: flags.KeepContext}, nil
}

// dispatchTargetAndPrompt reads the dispatch target (the first positional) and the prompt body; both are required.
func dispatchTargetAndPrompt(invocation cli.Invocation, flags dispatchFlagSet) (string, string, error) {
	if len(flags.Positional) == 0 || flags.Positional[0] == "" {
		return "", "", cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	prompt, err := promptBody(flags)
	if err != nil {
		return "", "", err
	}
	if prompt == "" {
		return "", "", cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return flags.Positional[0], prompt, nil
}

// contextReferences resolves each --with path into a context reference, in order.
func contextReferences(paths []string) ([]types.ContextReference, error) {
	references := make([]types.ContextReference, len(paths))
	for i, path := range paths {
		reference, err := commands.ContextReference(path)
		if err != nil {
			return nil, err
		}
		references[i] = reference
	}
	return references, nil
}
