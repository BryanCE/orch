// Package dispatch is the control-plane dispatcher (L5 facade). It runs inside the daemon only; the
// CLI reaches it over the socket via the message and set-model RPC handlers. This package is the sole
// invoker of adapter control strategies: nothing else may call adapter.Message, answer or SetModel,
// or execute a returned AdapterCommand.
package dispatch

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/placement"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// promptAction is prompt text bound for a live agent: new work to submit, or a mid-run interjection.
type promptAction struct {
	kind types.ControlActionKind
	id   types.DeliveryId
	text string
}

// TargetRoute is the backend and native handle addressing an agent this orchd runs.
type TargetRoute struct {
	Backend types.Backend[types.PlacedHandle]
	Handle  types.PlacedHandle
}

// ResolveTargetAdapter resolves the adapter recorded for a target via presence status, then the spawn
// registry. It returns nil when the target records no harness.
func ResolveTargetAdapter(ctx context.Context, db *store.Store, book *presence.Book, packageRoot string, agent types.AgentId) (*types.AgentAdapter, error) {
	view, err := db.AgentView(ctx, agent)
	if err != nil {
		return nil, err
	}
	if view == nil || view.HarnessId == "" {
		return nil, nil
	}
	adapter, err := adapters.ResolveAdapter(types.AdapterId(view.HarnessId), packageRoot, book)
	if err != nil {
		return nil, err
	}
	return &adapter, nil
}

// agentInputOf is the backend's agent input role, or nil when it has none.
func agentInputOf(backend types.Backend[types.PlacedHandle]) types.AgentInputRole[types.PlacedHandle] {
	role := backend.Roles().AgentInput
	if role == nil {
		return nil
	}
	return *role
}

// hasPlacementInventory reports whether the backend has a placement inventory role.
func hasPlacementInventory(backend types.Backend[types.PlacedHandle]) bool {
	role := backend.Roles().PlacementInventory
	return role != nil && *role != nil
}

// ResolveTargetRoute resolves the backend and native handle addressing an agent this orchd runs. It
// returns nil when the agent has no registry pane.
func ResolveTargetRoute(ctx context.Context, backends *registry.Registry, db *store.Store, agent types.HereAgent) (*TargetRoute, error) {
	// Environment owns the live native handle; the identity carries no pane
	// information at all, so the composer is the only source for it.
	pane, err := db.PaneOf(ctx, agent)
	if err != nil {
		return nil, err
	}
	if pane.Plexer.Set && pane.Handle.Set {
		if registered, found := backends.GetBackend(types.BackendId(pane.Plexer.Value)); found {
			if backend, typed := registered.Placed(); typed {
				return &TargetRoute{Backend: backend, Handle: types.PlacedHandle(pane.Handle.Value)}, nil
			}
		}
	}
	// Without a registry row there is no pane handle to deliver to: the identity
	// id names the agent, never its backend pane.
	return nil, nil
}

// runAdapterCommand executes an adapter-built argv machine-locally, failing on spawn failure or nonzero exit.
func runAdapterCommand(ctx context.Context, command types.AdapterCommand, timeoutMs int64, runner run.Runner) error {
	if len(command.Argv) == 0 || command.Argv[0] == "" {
		return fmt.Errorf("adapter returned an empty command")
	}
	bin := command.Argv[0]
	input := ""
	if command.Stdin.Set {
		input = command.Stdin.Value
	}
	bounded, cancel := context.WithTimeout(ctx, time.Duration(timeoutMs)*time.Millisecond)
	defer cancel()
	if _, err := runner(bounded, run.Command{Name: bin, Args: command.Argv[1:], Input: input}); err != nil {
		return fmt.Errorf("%s failed: %s", bin, err.Error())
	}
	return nil
}

// requireLiveAgent refuses bridge delivery unless the agent is still running. A presence dir and its
// status file both outlive the process that wrote them, so an existence-only check pushes work toward a
// dead session: the write is "accepted", the agent sits idle with no task, and the only symptom is a
// generic RPC timeout further up. Orch owns this ruling for every harness; the adapter is named in the
// message, never branched on. The store decides liveness; a live agent whose bridge is not yet attached
// queues, it is not gone.
func requireLiveAgent(ctx context.Context, liveness *processplace.Liveness, agent types.HereAgent, adapter types.AgentAdapter, action string) error {
	live, err := liveness.HereIsLive(ctx, agent)
	if err != nil {
		return err
	}
	if !live {
		return control.NewAgentGoneError(string(agent.ID), fmt.Sprintf("%s process is gone; %s needs a respawn", adapter.Id, action))
	}
	return nil
}

// refuseMessageWhileAsking refuses a message queued before the agent started asking: it is not delivered
// into the blocked turn.
func refuseMessageWhileAsking(ctx context.Context, book *presence.Book, target types.AgentId, action promptAction) error {
	if action.kind != types.ControlActionMessage {
		return nil
	}
	entry, err := book.PresenceEntry(ctx, target)
	if err != nil {
		return err
	}
	if entry == nil || entry.Status == nil || string(entry.Status.State) != "asking" {
		return nil
	}
	return fmt.Errorf("cannot deliver a message to %s now: it is asking a question. A message sent down to it answers it: orch message %s \"<answer>\"", target, target)
}

// takesLinkAction reports whether the attached link, else the extension's bridge, takes the action.
func takesLinkAction(held *links.Held, agent types.HereAgent, extension types.ExtensionRole, action types.BridgeAction) bool {
	var takes []types.BridgeAction
	if held.WithAttachedLink(agent, func(link types.AgentLink) { takes = link.Takes() }) {
		return slices.Contains(takes, action)
	}
	if extension.Bridge != nil {
		return slices.Contains(extension.Bridge.Takes, action)
	}
	return false
}

// drivenExtension is the extension orch counts on in an agent's session: the one it launched. A session
// the human started holds a link only when its own extension opens one, so nothing waits for one there.
func drivenExtension(ctx context.Context, db *store.Store, agent types.HereAgent, adapter types.AgentAdapter) (types.ExtensionRole, error) {
	view, err := db.AgentView(ctx, agent.ID)
	if err != nil {
		return types.ExtensionRole{}, err
	}
	if view != nil && string(view.Kind) == "agent" {
		return db.AgentExtension(ctx, agent.ID, adapter)
	}
	return types.ExtensionRole{Id: "none"}, nil
}

// driven is the harness an agent runs and the extension its session reports through.
type driven struct {
	adapter   types.AgentAdapter
	extension types.ExtensionRole
}

// bridgeMessage is a message a bridge delivery carries: one variant of the delivery's message.
type bridgeMessage interface {
	orchd.BridgeMessageDispatch | orchd.BridgeMessageMessage | orchd.BridgeMessageAnswer | orchd.BridgeMessageModel | orchd.BridgeMessageAbort
}

// bridgeDelivery builds the delivery a link takes from its message.
func bridgeDelivery[Message bridgeMessage](id types.DeliveryId, message Message, from func(*orchd.BridgeMessage, Message) error) (orchd.BridgeDelivery, error) {
	var union orchd.BridgeMessage
	if err := from(&union, message); err != nil {
		return orchd.BridgeDelivery{}, err
	}
	return orchd.BridgeDelivery{Id: string(id), Message: union}, nil
}

// invoke is the outcome of a delivery that went through, with its acknowledgement mode.
func invoke(ack types.ControlAck) types.ControlBoundaryInvokeOutcome {
	return types.ControlBoundaryInvokeOutcome{Ack: ack}
}

// answer is the outcome of a boundary that answers instead of delivering.
func answer(reason, text string) types.ControlBoundaryAnswerOutcome {
	return types.ControlBoundaryAnswerOutcome{Reason: reason, Text: text}
}

func deliverPrompt(ctx context.Context, held *links.Held, liveness *processplace.Liveness, backends *registry.Registry, db *store.Store, book *presence.Book, prompts *control.Prompts, agent types.HereAgent, driven driven, action promptAction, timeouts types.OrchSettingsTimeouts, runner run.Runner) (types.ControlBoundaryOutcome, error) {
	adapter, extension := driven.adapter, driven.extension
	if err := refuseMessageWhileAsking(ctx, book, agent.ID, action); err != nil {
		return nil, err
	}
	bridgeAction := "message"
	if action.kind == types.ControlActionRun {
		bridgeAction = "dispatch"
	}
	if takesLinkAction(held, agent, extension, bridgeAction) {
		if err := requireLiveAgent(ctx, liveness, agent, adapter, string(action.kind)); err != nil {
			return nil, err
		}
		var delivery orchd.BridgeDelivery
		var err error
		if action.kind == types.ControlActionRun {
			delivery, err = bridgeDelivery(action.id, orchd.BridgeMessageDispatch{Action: orchd.BridgeMessageDispatchActionDispatch, Text: action.text}, (*orchd.BridgeMessage).FromBridgeMessageDispatch)
		} else {
			delivery, err = bridgeDelivery(action.id, orchd.BridgeMessageMessage{Action: orchd.BridgeMessageMessageActionMessage, Text: action.text}, (*orchd.BridgeMessage).FromBridgeMessageMessage)
		}
		if err != nil {
			return nil, err
		}
		if err := held.PushToLink(agent, delivery); err != nil {
			return nil, err
		}
		return invoke(types.ControlAckExpected), nil
	}
	command := adapter.Harness.Message(types.MessageRequest{Key: string(agent.ID), Text: action.text, Id: orchd.Some(string(action.id))})
	if command != nil {
		if err := runAdapterCommand(ctx, *command, timeouts.AdapterCommandMS, runner); err != nil {
			return nil, err
		}
		return invoke(types.ControlAckNone), nil
	}
	return typePrompt(ctx, backends, db, prompts, agent, extension, control.TypedPrompt{ID: action.id, Kind: string(action.kind), Text: action.text})
}

// typePrompt types the text into the agent's input. A session that reports each prompt it takes acks it that way.
func typePrompt(ctx context.Context, backends *registry.Registry, db *store.Store, prompts *control.Prompts, agent types.HereAgent, extension types.ExtensionRole, prompt control.TypedPrompt) (types.ControlBoundaryOutcome, error) {
	route, err := ResolveTargetRoute(ctx, backends, db, agent)
	if err != nil {
		return nil, err
	}
	// Input is the capability, not a pane: an environment that holds the agent's terminal
	// types into it as a pane would.
	var input types.AgentInputRole[types.PlacedHandle]
	if route != nil {
		input = agentInputOf(route.Backend)
	}
	if route == nil || (input == nil && !hasPlacementInventory(route.Backend)) {
		return answer("not-placed", fmt.Sprintf("%s is placed nowhere; %s does not apply.", agent.ID, prompt.Kind)), nil
	}
	if input == nil {
		return answer("no-environment-role", fmt.Sprintf("this environment does not provide %s", prompt.Kind)), nil
	}
	if err := input.Submit(ctx, route.Handle, prompt.Text); err != nil {
		return nil, err
	}
	if !shared.EchoesPrompts(extension) {
		return invoke(types.ControlAckNone), nil
	}
	prompts.ExpectEcho(string(agent.ID), prompt)
	return invoke(types.ControlAckEcho), nil
}

// RetypeOnReady types again every prompt a harness never took. Text typed while it was still starting is
// lost; its first status report says it is ready now.
func RetypeOnReady(ctx context.Context, backends *registry.Registry, db *store.Store, prompts *control.Prompts, agent types.HereAgent) error {
	held := prompts.HeldPrompts(string(agent.ID))
	if len(held) == 0 {
		return nil
	}
	route, err := ResolveTargetRoute(ctx, backends, db, agent)
	if err != nil || route == nil {
		return err
	}
	input := agentInputOf(route.Backend)
	if input == nil {
		return nil
	}
	for _, prompt := range held {
		if err := input.Submit(ctx, route.Handle, prompt.Text); err != nil {
			return err
		}
	}
	return nil
}

// deliverAnswer: a link applies the answer to the blocked tool call. A session whose question ends its
// turn takes it as its next prompt.
func deliverAnswer(ctx context.Context, held *links.Held, liveness *processplace.Liveness, backends *registry.Registry, db *store.Store, prompts *control.Prompts, agent types.HereAgent, driven driven, action types.ControlAnswer) (types.ControlBoundaryOutcome, error) {
	adapter, extension := driven.adapter, driven.extension
	bridged := takesLinkAction(held, agent, extension, "answer")
	if !bridged && !shared.EchoesPrompts(extension) {
		return answer("no-environment-role", fmt.Sprintf("cannot answer %s: adapter %s takes no answers", agent.ID, adapter.Id)), nil
	}
	if err := requireLiveAgent(ctx, liveness, agent, adapter, "answer"); err != nil {
		return nil, err
	}
	question, err := db.PendingQuestion(ctx, agent.ID)
	if err != nil {
		return nil, err
	}
	if question == nil {
		return answer("not-asking", fmt.Sprintf("%s is not asking a question", agent.ID)), nil
	}
	if !bridged {
		return typePrompt(ctx, backends, db, prompts, agent, extension, control.TypedPrompt{ID: action.Id, Kind: "answer", Text: action.Text})
	}
	delivery, err := bridgeDelivery(action.Id, orchd.BridgeMessageAnswer{Action: orchd.BridgeMessageAnswerActionAnswer, Text: action.Text, QuestionId: string(question.ID), OptionId: action.OptionId}, (*orchd.BridgeMessage).FromBridgeMessageAnswer)
	if err != nil {
		return nil, err
	}
	if err := held.PushToLink(agent, delivery); err != nil {
		return nil, err
	}
	return invoke(types.ControlAckExpected), nil
}

// deliverModel retargets an agent's model, then confirms the agent actually took it. Orch rules on the
// allowlist here, once, for every harness, and the agent reports back through the presence control
// outcome, so a model the harness could not resolve surfaces as an error instead of a false "accepted".
func deliverModel(ctx context.Context, held *links.Held, liveness *processplace.Liveness, db *store.Store, prompts *control.Prompts, settings types.OrchSettings, catalogue types.ModelCatalogue, agent types.HereAgent, driven driven, requested string, id types.DeliveryId, timeoutMs int64, now func() time.Time, runner run.Runner) (types.ControlBoundaryOutcome, error) {
	adapter, extension := driven.adapter, driven.extension
	if !shared.TakesModel(adapter, extension) && !takesLinkAction(held, agent, extension, "model") {
		return answer("no-environment-role", fmt.Sprintf("cannot set the model on %s: adapter %s has no running-session model control and no link that takes one", agent.ID, adapter.Id)), nil
	}
	// The daemon admits every caller's spec itself, so a short name from any RPC
	// client expands here exactly as it does at the CLI.
	model, err := placement.AdmitModel(settings, adapter, catalogue, requested)
	if err != nil {
		return nil, err
	}
	if err := requireLiveAgent(ctx, liveness, agent, adapter, "set model on"); err != nil {
		return nil, err
	}
	if err := setAdapterModel(ctx, adapter, agent, model, id, timeoutMs, runner); err != nil {
		return nil, err
	}
	if takesLinkAction(held, agent, extension, "model") {
		if err := pushModelToLink(held, agent, id, model); err != nil {
			return nil, err
		}
	}
	outcome, err := prompts.AwaitControlOutcome(ctx, string(id), float64(timeoutMs))
	if err != nil {
		return nil, err
	}
	tuning, err := verifyAppliedModel(model, outcome)
	if err != nil {
		return nil, err
	}
	if err := db.SetTuning(ctx, agent.ID, now().UnixMilli(), tuning); err != nil {
		return nil, err
	}
	return invoke(types.ControlAckNone), nil
}

// setAdapterModel runs the adapter's model-control command for the model, when the adapter has one that applies.
func setAdapterModel(ctx context.Context, adapter types.AgentAdapter, agent types.HereAgent, model string, id types.DeliveryId, timeoutMs int64, runner run.Runner) error {
	if adapter.ModelControl == nil {
		return nil
	}
	command := adapter.ModelControl.SetModel(types.ModelRequest{Key: string(agent.ID), Model: model, Id: id})
	if command == nil {
		return nil
	}
	return runAdapterCommand(ctx, *command, timeoutMs, runner)
}

// pushModelToLink sends the model change down the agent's link as a bridge message.
func pushModelToLink(held *links.Held, agent types.HereAgent, id types.DeliveryId, model string) error {
	delivery, err := bridgeDelivery(id, orchd.BridgeMessageModel{Action: orchd.BridgeMessageModelActionModel, Model: model}, (*orchd.BridgeMessage).FromBridgeMessageModel)
	if err != nil {
		return err
	}
	return held.PushToLink(agent, delivery)
}

// verifyAppliedModel checks the model and thinking level the agent reported back against those pinned,
// and returns the tuning the agent confirmed.
func verifyAppliedModel(model string, outcome types.ControlOutcomeReport) (types.TuningValues, error) {
	split := policy.SplitThinkingSuffix(model)
	var wanted orchd.Optional[string]
	if split.Thinking.Set {
		wanted = orchd.Some(string(split.Thinking.Value))
	}
	applied := outcome.Applied
	var reported orchd.Optional[string]
	reportedText := "missing applied result"
	if applied != nil {
		reportedText = applied.Model
		if applied.Thinking != "" {
			text := string(applied.Thinking)
			reported = orchd.Some(text)
			reportedText += ":" + text
		}
	}
	if applied == nil || applied.Model != split.Bare || reported != wanted {
		return types.TuningValues{}, fmt.Errorf("pinned %s, agent reports %s", model, reportedText)
	}
	return types.TuningValues{Model: applied.Model, Thinking: reported}, nil
}

// resolveBackendHandle is the backend holding a target, and its current handle. It reads the registry pane
// handle first, then asks a handle-owning backend: a detached agent records no pane handle at all, so only
// the backend can name its live one.
func resolveBackendHandle(ctx context.Context, backends *registry.Registry, orchDir types.OrchDir, db *store.Store, agent types.HereAgent) (*TargetRoute, error) {
	route, err := ResolveTargetRoute(ctx, backends, db, agent)
	if err != nil || route != nil {
		return route, err
	}
	pane, err := db.PaneOf(ctx, agent)
	if err != nil || !pane.Plexer.Set || pane.Plexer.Value == "" {
		return nil, err
	}
	registered, found := backends.GetBackend(types.BackendId(pane.Plexer.Value))
	if !found {
		return nil, nil
	}
	backend, typed := registered.Placed()
	if !typed {
		return nil, nil
	}
	lookup := backend.Roles().HandleLookup
	if lookup == nil || *lookup == nil {
		return nil, nil
	}
	handle, err := (*lookup).HandleFor(ctx, agent, orchDir)
	if err != nil || handle == nil {
		return nil, err
	}
	return &TargetRoute{Backend: backend, Handle: *handle}, nil
}

// deliverLifecycle applies a session-lifecycle verb through the mechanism the target actually has. A link
// that starts a fresh conversation takes `reset` itself. Otherwise a console-backed agent is sent the text
// its adapter declares for the verb. An agent with no console has neither a console to type into nor a
// session to carry over: it runs the prompt it launched on and exits, so the verb is refused. The branch
// is on the link's and the backend's declared capabilities, never an id.
func deliverLifecycle(ctx context.Context, held *links.Held, backends *registry.Registry, orchDir types.OrchDir, db *store.Store, agent types.HereAgent, adapter types.AgentAdapter, verb types.LifecycleVerb) (types.ControlBoundaryOutcome, error) {
	target := agent.ID
	if verb == types.LifecycleVerbReset {
		var reset func() error
		held.WithAttachedLink(agent, func(link types.AgentLink) { reset = link.Reset() })
		if reset != nil {
			if err := reset(); err != nil {
				return nil, err
			}
			return invoke(types.ControlAckNone), nil
		}
	}
	if adapter.LifecycleControl == nil {
		return answer("no-environment-role", fmt.Sprintf("this environment does not provide %s", verb)), nil
	}
	route, err := resolveBackendHandle(ctx, backends, orchDir, db, agent)
	if err != nil {
		return nil, err
	}
	if route == nil {
		return nil, fmt.Errorf("cannot %s %s: no live backend handle", verb, target)
	}
	input := agentInputOf(route.Backend)
	if input == nil {
		return nil, fmt.Errorf("cannot %s %s: target environment cannot take input", verb, target)
	}
	command := adapter.LifecycleControl.LifecycleCmd(verb)
	if command == nil {
		return nil, fmt.Errorf("cannot %s %s: adapter %s returned no %s command", verb, target, adapter.Id, verb)
	}
	if err := input.Submit(ctx, route.Handle, command.Text); err != nil {
		return nil, err
	}
	return invoke(types.ControlAckNone), nil
}

// inputRole is the input role of a pane and the handle it types into.
type inputRole struct {
	input  types.AgentInputRole[types.PlacedHandle]
	handle types.PlacedHandle
}

// deliverAbort cancels the current turn through the attached link's abort role, which reports the turn's
// end, otherwise through keys, which nothing reports.
func deliverAbort(ctx context.Context, held *links.Held, backends *registry.Registry, db *store.Store, agent types.HereAgent, timeouts types.OrchSettingsTimeouts) (types.ControlBoundaryOutcome, error) {
	var abort func()
	held.WithAttachedLink(agent, func(link types.AgentLink) { abort = link.Abort() })
	if abort != nil {
		abort()
		return invoke(types.ControlAckExpected), nil
	}
	route, err := ResolveTargetRoute(ctx, backends, db, agent)
	if err != nil {
		return nil, err
	}
	var pane *inputRole
	if route != nil {
		if input := agentInputOf(route.Backend); input != nil {
			pane = &inputRole{input: input, handle: route.Handle}
		}
	}
	name := string(agent.ID)
	view, err := db.AgentView(ctx, agent.ID)
	if err != nil {
		return nil, err
	}
	if view != nil {
		name = view.Name
	}
	plan := control.PaneBoundary(name, "abort", pane, route != nil)
	if plan.Outcome == "answer" {
		return answer(plan.Reason, plan.Text), nil
	}
	role := plan.Role
	if role == nil {
		return nil, fmt.Errorf("pane boundary gave no input role for %s", agent.ID)
	}
	if err := role.input.SendKeys(ctx, role.handle, []string{"Escape"}); err != nil {
		return nil, err
	}
	util.Sleep(float64(timeouts.AbortGapMS))
	if err := role.input.SendKeys(ctx, role.handle, []string{"Escape"}); err != nil {
		return nil, err
	}
	return invoke(types.ControlAckNone), nil
}

// DeliverControl applies one control action to an agent this orchd runs through its recorded adapter,
// failing loudly on any gap.
func DeliverControl(ctx context.Context, held *links.Held, liveness *processplace.Liveness, backends *registry.Registry, orchDir types.OrchDir, db *store.Store, book *presence.Book, prompts *control.Prompts, packageRoot string, settings types.OrchSettings, catalogue types.ModelCatalogue, agent types.HereAgent, action types.ControlAction, now func() time.Time, runner run.Runner) (types.ControlBoundaryOutcome, error) {
	switch action.(type) {
	case types.ControlAbort:
		return deliverAbort(ctx, held, backends, db, agent, settings.Timeouts)
	case types.ControlRun, types.ControlMessage, types.ControlAnswer, types.ControlModel, types.ControlLifecycle:
	}
	timeoutMs := settings.Timeouts.AdapterCommandMS
	resolved, err := ResolveTargetAdapter(ctx, db, book, packageRoot, agent.ID)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		return nil, fmt.Errorf("target %s has no recorded adapter (presence or spawn registry)", agent.ID)
	}
	adapter := *resolved
	extension, err := drivenExtension(ctx, db, agent, adapter)
	if err != nil {
		return nil, err
	}
	target := driven{adapter: adapter, extension: extension}
	switch value := action.(type) {
	case types.ControlRun:
		return deliverPrompt(ctx, held, liveness, backends, db, book, prompts, agent, target, promptAction{kind: types.ControlActionRun, id: value.Id, text: value.Text}, settings.Timeouts, runner)
	case types.ControlMessage:
		return deliverPrompt(ctx, held, liveness, backends, db, book, prompts, agent, target, promptAction{kind: types.ControlActionMessage, id: value.Id, text: value.Text}, settings.Timeouts, runner)
	// Return what deliverAnswer decided. Discarding it and reporting "invoke"
	// regardless turned every boundary answer into a silent success, which is the
	// one thing E14 says an absence must never become.
	case types.ControlAnswer:
		return deliverAnswer(ctx, held, liveness, backends, db, prompts, agent, target, value)
	case types.ControlLifecycle:
		return deliverLifecycle(ctx, held, backends, orchDir, db, agent, adapter, value.Verb)
	case types.ControlModel:
		return deliverModel(ctx, held, liveness, db, prompts, settings, catalogue, agent, target, value.Model, value.Id, timeoutMs, now, runner)
	}
	return nil, fmt.Errorf("unknown control action %s", action.Kind())
}
