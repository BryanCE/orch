package handlers

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/control"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// dbOf is the store connection orchd holds for its whole life.
func dbOf(state *server.DaemonState) *store.Store { return state.Store.Get() }

// logFields turns plain values into the fields of a log record.
func logFields(values map[string]any) map[string]types.LogValue {
	fields := make(map[string]types.LogValue, len(values))
	for name, value := range values {
		encoded, err := json.Marshal(value)
		if err != nil {
			encoded = []byte("null")
		}
		fields[name] = types.LogValue(encoded)
	}
	return fields
}

// agentLogContext is the log context of one agent.
func agentLogContext(agentID string) *types.LogContext {
	return &types.LogContext{AgentID: &agentID}
}

// linkedOf is every linked host, as place functions take them.
func linkedOf(ctx context.Context, db *store.Store) (map[orchd.HostId]store.LinkedHost, error) {
	return db.LinkedHosts(ctx)
}

// sessionMail is the mail a message event carries, before it has an id.
type sessionMail struct {
	From *string
	Text string
}

// Accepted is what a write answers: it was taken, under this id, and sits at this ack.
type Accepted = orchd.Accepted

// MessageSent is what `message` answers.
type MessageSent = orchd.MessageSent

// TextPayload is an outbox write that carries text: a task or a message.
type TextPayload struct {
	Action string `json:"action"`
	Text   string `json:"text"`
	From   string `json:"from,omitempty"`
	Sender string `json:"sender,omitempty"`
}

// MessageBody is a message row without its action.
type MessageBody struct {
	From   string
	Sender string
	Text   string
}

// WriteGate rules on one write inside the transaction that records it, by its correlation id.
type WriteGate func(correlationID string) error

// sessionMessageEvent builds the event carrying mail for a live session with no bridge route.
func sessionMessageEvent(ctx context.Context, state *server.DaemonState, agent types.HereAgent, id string, mail sessionMail) (orchd.NotifyEvent, error) {
	db := dbOf(state)
	key := string(agent.ID)
	view, err := db.AgentView(ctx, key)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	lease, err := db.CurrentLease(ctx, key)
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	host, err := hosts.HostIdentity()
	if err != nil {
		return orchd.NotifyEvent{}, err
	}
	message := orchd.NotifyEvent2{
		Type:       orchd.NotifyEvent2TypeMessage,
		Key:        key,
		Host:       host,
		NewState:   orchd.NotifyEvent2NewStateMessage,
		DispatchId: id,
		Ts:         time.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Mail:       &orchd.NotifyMail{Id: id, From: mail.From, Text: mail.Text},
	}
	if view != nil {
		message.Space = view.Environment.Space
		message.Agent = &view.Name
		message.Name = &view.Name
	}
	if lease != nil {
		message.Holder = &lease.OrchID
	}
	var event orchd.NotifyEvent
	if err := event.FromNotifyEvent2(message); err != nil {
		return orchd.NotifyEvent{}, err
	}
	return event, nil
}

// deliverToSessionStream publishes one write as a `message` event on a live target's stream. The
// target's input is never touched; a dead target has no stream, so the write is gone.
func deliverToSessionStream(ctx context.Context, state *server.DaemonState, agent types.HereAgent, action string, id string, mail sessionMail, log types.Logger) (types.OutboxDelivery, error) {
	live, err := processplace.HereIsLive(ctx, dbOf(state), agent)
	if err != nil {
		return "", err
	}
	if !live {
		log.Warn("dispatch.gone", logFields(map[string]any{"target": string(agent.ID), "reason": "no delivery route"}), nil)
		return types.OutboxDeliveryGone, nil
	}
	event, err := sessionMessageEvent(ctx, state, agent, id, mail)
	if err != nil {
		return "", err
	}
	server.PublishFromOrchd(state, types.NotifyEvent(event))
	log.Info("dispatch.delivered", logFields(map[string]any{"target": string(agent.ID), "action": action, "reason": "session-stream"}), nil)
	return types.OutboxDeliveryAcked, nil
}

// deliverOutboxWrite delivers one outbox write to the agent it names, where it runs. Only an agent
// here has a delivery route on this machine; a write recorded for one on another host is that
// host's orchd's to deliver, writes to it go over its link, so it is gone from here.
func deliverOutboxWrite(ctx context.Context, state *server.DaemonState, target string, payload json.RawMessage, id string) (types.OutboxDelivery, error) {
	db := dbOf(state)
	canonicalTarget, err := links.NormalizeControlTarget(ctx, db, target)
	if err != nil {
		return "", err
	}
	log := state.Services.Logger.ForCorrelation(id)
	linked, err := linkedOf(ctx, db)
	if err != nil {
		return "", err
	}
	place, err := processplace.PlaceAgentIfAny(ctx, db, canonicalTarget, linked)
	if err != nil {
		return "", err
	}
	if place == nil {
		log.Warn("dispatch.gone", logFields(map[string]any{"target": canonicalTarget, "reason": "no agent row"}), nil)
		return types.OutboxDeliveryGone, nil
	}
	switch p := place.(type) {
	case types.HereAgentPlace:
		return DeliverWrite(ctx, state, p.Agent, payload, id)
	case types.LinkedAgentPlace, types.UnreachableAgentPlace:
		host, err := processplace.HostOfPlace(place)
		if err != nil {
			return "", err
		}
		log.Warn("dispatch.gone", logFields(map[string]any{"target": canonicalTarget, "reason": fmt.Sprintf("runs on host %s, whose orchd delivers its writes", host)}), nil)
		return types.OutboxDeliveryGone, nil
	default:
		return "", fmt.Errorf("unknown agent place %v", place)
	}
}

// textWriteOf reads one outbox write that carries text: a task or a message.
func textWriteOf(payload json.RawMessage) *TextPayload {
	var parsed TextPayload
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil
	}
	if parsed.Action != "dispatch" && parsed.Action != "message" {
		return nil
	}
	return &parsed
}

// DeliverWrite sends one outbox write into the text channel of an agent this orchd runs. A task and
// a message differ only in the action kind; both go through the one control dispatcher. A message
// lands as its edge's `mail` setting says: in the prompt, or as a stream event.
func DeliverWrite(ctx context.Context, state *server.DaemonState, agent types.HereAgent, payload json.RawMessage, id string) (types.OutboxDelivery, error) {
	db := dbOf(state)
	canonicalTarget := string(agent.ID)
	log := state.Services.Logger.ForCorrelation(id)
	write := textWriteOf(payload)
	if write == nil {
		log.Warn("dispatch.malformed", logFields(map[string]any{"target": canonicalTarget}), nil)
		return types.OutboxDeliveryGone, nil
	}
	state.Mu.Lock()
	watched := state.Server != nil && state.Server.Watching(canonicalTarget)
	state.Mu.Unlock()
	peerTools := state.Services.Settings.Effective().Fleet.WorkerPeerTools
	stream, text, err := writeForms(ctx, db, *write, canonicalTarget, watched, peerTools)
	if err != nil {
		return "", err
	}
	if write.Action == "message" {
		settings, err := server.InstallSettings(ctx, state)
		if err != nil {
			return "", err
		}
		landing, err := server.MessageLanding(ctx, db, settings.Mail, write.From, agent, watched)
		if err != nil {
			return "", err
		}
		if string(landing) == "events" {
			return deliverToSessionStream(ctx, state, agent, write.Action, id, stream, log)
		}
	}
	kind := "message"
	if write.Action == "dispatch" {
		kind = "run"
	}
	route, err := dispatch.ResolveTargetRoute(ctx, db, agent)
	if err != nil {
		return "", err
	}
	// A raw session registered itself; orch launched none of it, so nothing composes a bridge for
	// it and its event stream is its channel. The row's kind says so, never its spawner: an agent
	// a linked host asked for has no spawner here and is still orch's launch, bridge and all.
	view, err := db.AgentView(ctx, canonicalTarget)
	if err != nil {
		return "", err
	}
	var caller *string
	if view != nil {
		kindOfView := string(view.Kind)
		caller = &kindOfView
	}
	if usesSessionStream(caller, canonicalTarget, route) {
		return deliverToSessionStream(ctx, state, agent, write.Action, id, stream, log)
	}
	adapter, err := dispatch.ResolveTargetAdapter(ctx, db, state.PackageRoot(), types.AgentId(canonicalTarget))
	if err != nil {
		return "", err
	}
	if adapter == nil {
		if !routeHasInput(route) {
			log.Warn("dispatch.gone", logFields(map[string]any{"target": canonicalTarget, "reason": "no delivery route"}), nil)
			return types.OutboxDeliveryGone, nil
		}
		if err := (*route.Backend.AgentInput()).Submit(ctx, route.Handle, text); err != nil {
			return "", err
		}
		return types.OutboxDeliveryAcked, nil
	}
	return deliverControlledWrite(ctx, state, agent, kind, text, id, log)
}

// usesSessionStream reports whether a registered raw session without another input route receives
// stream mail.
func usesSessionStream(caller *string, key string, route *dispatch.TargetRoute) bool {
	return caller != nil && *caller != "agent" && !links.LinkAttached(key) && !routeHasInput(route)
}

// routeHasInput reports whether the route's backend has an agent input role.
func routeHasInput(route *dispatch.TargetRoute) bool {
	if route == nil {
		return false
	}
	input := route.Backend.AgentInput()
	return input != nil && *input != nil
}

// deliverControlledWrite delivers through the control boundary and translates its outcome for the
// outbox.
func deliverControlledWrite(ctx context.Context, state *server.DaemonState, agent types.HereAgent, kind string, text string, id string, log types.Logger) (types.OutboxDelivery, error) {
	canonicalTarget := string(agent.ID)
	settings, err := server.AgentSettings(ctx, state, canonicalTarget)
	if err != nil {
		return "", err
	}
	var action types.ControlAction = types.ControlMessage{Text: text, Id: id}
	if kind == "run" {
		action = types.ControlRun{Text: text, Id: id}
	}
	outcome, err := dispatch.DeliverControl(ctx, state.Directory, dbOf(state), state.PackageRoot(), settings, state.Services.Models, agent, action, time.Now, run.Exec)
	if err != nil {
		if control.IsAgentGone(err) {
			log.Warn("dispatch.gone", logFields(map[string]any{"target": canonicalTarget, "reason": err.Error()}), nil)
			return types.OutboxDeliveryGone, nil
		}
		log.Error("dispatch.failed", logFields(map[string]any{"target": canonicalTarget, "error": err.Error()}), nil)
		return types.OutboxDeliveryFailed, nil
	}
	switch o := outcome.(type) {
	case types.ControlBoundaryAnswerOutcome:
		state.Services.Logger.ForCorrelation(id).ForAgent(canonicalTarget).Debug("boundary.answer", logFields(map[string]any{
			"target": canonicalTarget,
			"reason": o.Reason,
		}), nil)
		log.Warn("dispatch.refused", logFields(map[string]any{"target": canonicalTarget, "reason": o.Reason, "text": o.Text}), nil)
		return types.OutboxDeliveryAcked, nil
	case types.ControlBoundaryInvokeOutcome:
		if o.Ack == types.ControlAckExpected {
			return types.OutboxDeliveryQueued, nil
		}
		return types.OutboxDeliveryAcked, nil
	default:
		return "", fmt.Errorf("unknown control outcome %v", outcome)
	}
}

// OutboxDeps is what the outbox delivers with, built from this orchd's state.
func OutboxDeps(state *server.DaemonState) types.OutboxDeps {
	logger := state.Services.Logger
	return types.OutboxDeps{
		// The outbox's deliver takes no context: a delivery runs on its own.
		Deliver: func(target string, payload json.RawMessage, id string) (types.OutboxDelivery, error) {
			return deliverOutboxWrite(context.Background(), state, target, payload, id)
		},
		Now:         func() int64 { return time.Now().UnixMilli() },
		MaxAttempts: state.Services.Settings.Effective().Daemon.OutboxMaxAttempts,
		Logger:      &logger,
	}
}

// GovernWrite enforces the space wall, then lease authority, before a write is accepted.
//
// A1: ownership IS the lease. There is no second `ownership` id space beside `agent_leases` for
// this gate to consult, so the whole rule is stated once, on the one lease. An open lease is mutual
// exclusion for every driving verb, but ONLY while its holder is alive: Rule 11 - a dead holder is
// not a collision, it is a stale row, and gating on one strands a whole fleet with nothing able to
// drive it. Exclusion is never authorization: `abort`/`close`/`reap` do not come through here at
// all.
//
// Across hosts the gate runs once, here, on the host the caller typed the verb on; a target on a
// linked host is then driven by that host's orchd, which takes this ruling and never gates again.
// Only the HOLDER's liveness is read, never the target's, so a far target whose host is offline
// cannot make a write refuse here: the link refuses it, by name, after the gate. A holder that
// itself runs on a linked host reads as alive while its liveness is unknown (unknown is never
// dead), so a foreign live-or-unknown holder still excludes, exactly as a local live one does.
func GovernWrite(ctx context.Context, state *server.DaemonState, target string, params orchd.Governance, logContext types.LogContext) error {
	db := dbOf(state)
	var actor *string
	if params.Actor != nil && len(*params.Actor) > 0 {
		actor = params.Actor
	}
	cross, err := crossesSpaces(state, params)
	if err != nil {
		return err
	}
	wall, err := authority.CheckWall(ctx, db, actor, &target, cross)
	if err != nil {
		return err
	}
	if !wall.Allowed {
		if wall.Reason != nil {
			return errors.New(*wall.Reason)
		}
		return errors.New("space wall denied the write")
	}
	lease, err := db.CurrentLease(ctx, target)
	if err != nil {
		return err
	}
	holderAlive := false
	if lease != nil {
		holderAlive, err = server.LeaseHolderIsAlive(ctx, db, lease.OrchID)
		if err != nil {
			return err
		}
	}
	logContext.AgentID = &target
	if lease != nil && holderAlive && (actor == nil || lease.OrchID != *actor) {
		if err := refuseLiveHolder(ctx, state, target, params, actor, lease.OrchID, logContext); err != nil {
			return err
		}
	}
	// Every allowed lease is part of the decision trail, not just the interesting ones: a
	// dispatch whose lease step left no record cannot be told apart from one that never reached the
	// lease step at all.
	var holderID *string
	if lease != nil {
		holderID = &lease.OrchID
	}
	state.Services.Logger.Debug("lease.allowed", logFields(map[string]any{"target": target, "holderId": holderID, "holderAlive": holderAlive}), &logContext)
	return nil
}

// crossesSpaces reports whether this write may cross a space wall: the caller asked, or the
// settings say so.
func crossesSpaces(state *server.DaemonState, params orchd.Governance) (bool, error) {
	if params.CrossSpace != nil && *params.CrossSpace {
		return true, nil
	}
	return state.Services.Settings.Effective().Fleet.CrossSpace, nil
}

// refuseLiveHolder refuses a write to an agent another live orch holds, unless the space's
// operator makes it.
func refuseLiveHolder(ctx context.Context, state *server.DaemonState, target string, params orchd.Governance, actor *string, holderID string, logContext types.LogContext) error {
	// The space's human operator keeps control of every fleet keyed into their space, whichever
	// orch holds it; a spawned agent's actor token is its own id, never `operator`, so this lane
	// gives an agent no control.
	controls, err := authority.OperatorControls(ctx, dbOf(state), actor, &target, params.ActorSpace, params.ActorIsOperator != nil && *params.ActorIsOperator)
	if err != nil {
		return err
	}
	if controls {
		return nil
	}
	steal := params.Steal != nil && *params.Steal
	state.Services.Logger.Debug("lease.refused", logFields(map[string]any{"target": target, "holderId": holderID, "holderAlive": true, "steal": steal}), &logContext)
	// C4: taking an agent from a LIVE orch is deliberate and has its own verb. A driving verb must
	// never transfer a holding as a side effect, so the refusal names the verb that does it instead
	// of doing it here.
	if steal {
		return fmt.Errorf("agent is leased by %s; take it deliberately with 'orch adopt %s --steal', then drive it", holderID, target)
	}
	return fmt.Errorf("agent is leased by %s; only its lease holder may drive it", holderID)
}

// writeAck is what the caller of one write waits on, read from the row its delivery attempt left.
func writeAck(ctx context.Context, state *server.DaemonState, id string, target string, action string) (types.WriteAck, error) {
	log := state.Services.Logger.ForCorrelation(id)
	deliveryState, err := dbOf(state).OutboxMessageState(ctx, id)
	if err != nil {
		return "", err
	}
	var current types.OutboxState
	if deliveryState != nil {
		current = *deliveryState
	}
	if current == types.OutboxStateUndeliverable {
		return "", fmt.Errorf("write %s: agent %s is gone", id, target)
	}
	if current == types.OutboxStatePending {
		log.Info("dispatch.queued", logFields(map[string]any{"target": target, "action": action, "reason": "bridge-detached"}), nil)
		return types.WriteAckQueued, nil
	}
	if current == types.OutboxStateAwaiting {
		return types.WriteAckExpected, nil
	}
	if current == types.OutboxStateDelivered {
		log.Info("dispatch.delivered", logFields(map[string]any{"target": target, "action": action}), nil)
	}
	if control.EchoAwaited(id) {
		return types.WriteAckEcho, nil
	}
	return types.WriteAckNone, nil
}

// deliveryAck is what the sender learns from one delivery attempt: a channel that will take the
// prompt later holds it queued; one that took it already sent it.
func deliveryAck(ack types.WriteAck) types.DeliveryAck {
	if ack == types.WriteAckQueued || ack == types.WriteAckExpected {
		return types.DeliveryAckQueued
	}
	return types.DeliveryAckSent
}

func acceptTextWrite(ctx context.Context, state *server.DaemonState, target string, payload TextPayload, id string, gate WriteGate) (types.WriteAck, error) {
	db := dbOf(state)
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	err = db.WithTransaction(ctx, func(_ *sql.Tx) error {
		if err := gate(id); err != nil {
			return err
		}
		return db.InsertOutboxMessage(ctx, types.OutboxMessageInput{ID: id, Target: target, Payload: encoded})
	})
	if err != nil {
		return "", err
	}
	state.Services.Logger.ForCorrelation(id).Info("dispatch.accepted", logFields(map[string]any{"target": target, "action": payload.Action}), nil)
	if err := server.DeliverOutboxMessage(ctx, state, id, OutboxDeps(state)); err != nil {
		return "", err
	}
	return writeAck(ctx, state, id, target, payload.Action)
}

// DeliverTaskPrompt records a queued task's prompt as a dispatch in its agent's outbox, under the
// dispatch id its attempt holds, and delivers it as any dispatch goes: the agent's bridge acks the
// row, and the prompt it reports binds the run to that id. The task was ruled on when it was
// queued, so its gate rules on nothing here.
func DeliverTaskPrompt(ctx context.Context, state *server.DaemonState, key string, text string, id string) (types.DeliveryAck, error) {
	ack, err := acceptTextWrite(ctx, state, key, TextPayload{Action: "dispatch", Text: text}, id, func(string) error { return nil })
	if err != nil {
		return "", err
	}
	return deliveryAck(ack), nil
}

// ConfirmTextWrite records one text write to an agent this orchd runs and delivers it. A write a
// linked host asked for was ruled on there, so its gate rules on nothing here.
func ConfirmTextWrite(ctx context.Context, state *server.DaemonState, agent types.HereAgent, payload TextPayload, gate WriteGate) (Accepted, error) {
	id, err := randomUUID()
	if err != nil {
		return Accepted{}, err
	}
	return confirmWrite(id, func() (types.WriteAck, error) {
		return acceptTextWrite(ctx, state, string(agent.ID), payload, id, gate)
	})
}

// confirmWrite delivers one outbox write and answers at once with where it sits.
func confirmWrite(id string, send func() (types.WriteAck, error)) (Accepted, error) {
	ack, err := send()
	if err != nil {
		return Accepted{}, err
	}
	return Accepted{Accepted: true, Id: id, Ack: orchd.DeliveryAck(deliveryAck(ack))}, nil
}

// placedKey is the agent a write names, for placing it. A target that names no agent stays as
// written, and this host's delivery answers for it as it always has.
func placedKey(ctx context.Context, state *server.DaemonState, target string) string {
	key, err := links.NormalizeControlTarget(ctx, dbOf(state), target)
	if err != nil {
		return target
	}
	return key
}

func governanceOfDispatch(params wire.DispatchParams) orchd.Governance {
	return orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
}

func governanceOfMessage(params wire.MessageParams) orchd.Governance {
	return orchd.Governance{Caller: params.Caller, Actor: params.Actor, ActorSpace: params.ActorSpace, ActorIsOperator: params.ActorIsOperator, Steal: params.Steal, CrossSpace: params.CrossSpace}
}

// Dispatch is work for an agent, ruled on here and delivered where the agent runs: by this orchd,
// or by its host's orchd over the link, which delivers it with its own code and answers for the
// ack. A worker header uses its project's rules on the host where it runs.
func Dispatch(ctx context.Context, state *server.DaemonState, params wire.DispatchParams) (Accepted, error) {
	target, text := params.Target, params.Text
	key := placedKey(ctx, state, target)
	governance := governanceOfDispatch(params)
	return AtAgentHost(ctx, state, key, AgentHostActs[Accepted]{
		Here: func(_ context.Context, agent types.HereAgent) (Accepted, error) {
			body := text
			if params.Worker != nil {
				projectSettings, err := server.AgentProjectSettings(ctx, state, string(agent.ID))
				if err != nil {
					return Accepted{}, err
				}
				body, err = server.WorkerText(os.Getenv, ctx, state, string(agent.ID), projectSettings, text, *params.Worker, types.WorkerHeaderContext{}, nil)
				if err != nil {
					return Accepted{}, err
				}
			}
			return ConfirmTextWrite(ctx, state, agent, TextPayload{Action: "dispatch", Text: body}, func(id string) error {
				return GovernWrite(ctx, state, target, governance, types.LogContext{CorrelationID: &id})
			})
		},
		There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (Accepted, error) {
			if err := GovernWrite(ctx, state, target, governance, types.LogContext{}); err != nil {
				return Accepted{}, err
			}
			var drive orchd.PeerDrive
			if err := drive.FromPeerDrive0(orchd.PeerDrive0{Action: orchd.PeerDrive0ActionDispatch, Actor: params.Actor, Key: key, Text: text, Worker: params.Worker}); err != nil {
				return Accepted{}, err
			}
			driven, err := DriveOnHost(ctx, state, hostLink, drive)
			if err != nil {
				return Accepted{}, err
			}
			result, err := driven.AsPeerDriveResult0()
			if err != nil {
				return Accepted{}, err
			}
			return Accepted{Accepted: orchd.AcceptedAccepted(result.Accepted), Id: result.Id, Ack: result.Ack}, nil
		},
	})
}

func senderName(ctx context.Context, state *server.DaemonState, from string) (string, error) {
	view, err := dbOf(state).AgentView(ctx, from)
	if err != nil {
		return "", err
	}
	if view == nil {
		return from, nil
	}
	return view.Name, nil
}

// writeForms is a write as a stream shows it, sender apart, and as a prompt types it, sender in
// front.
func writeForms(ctx context.Context, db *store.Store, payload TextPayload, target string, watched bool, peerTools bool) (sessionMail, string, error) {
	if payload.Action != "message" {
		return sessionMail{From: nil, Text: payload.Text}, payload.Text, nil
	}
	header, err := messageHeader(ctx, db, payload, target, watched, peerTools)
	if err != nil {
		return sessionMail{}, "", err
	}
	sender := payload.Sender
	return sessionMail{From: &sender, Text: payload.Text}, header + payload.Text, nil
}

// messageHeader is the header a message opens with: who sent it and how this recipient answers. A
// worker runs no orch verb, so it is told the way it has: `orch_send` when
// `fleet.worker_peer_tools` gives it the peer tools, else its final reply when the sender is its
// lead, else nothing.
func messageHeader(ctx context.Context, db *store.Store, row TextPayload, target string, watched bool, peerTools bool) (string, error) {
	hint, err := replyHint(ctx, db, row, target, watched, peerTools)
	if err != nil {
		return "", err
	}
	return "[from " + row.Sender + hint + "] ", nil
}

func replyHint(ctx context.Context, db *store.Store, row TextPayload, target string, watched bool, peerTools bool) (string, error) {
	worker, err := db.IsWorkerAgent(ctx, target)
	if err != nil {
		return "", err
	}
	if worker {
		if peerTools {
			return "; reply: orch_send to " + row.Sender, nil
		}
		lead, err := server.LeadOf(ctx, db, target)
		if err != nil {
			return "", err
		}
		if lead == row.From {
			return "; your final reply reaches it", nil
		}
		return "", nil
	}
	recipient, err := db.AgentByID(ctx, target)
	if err != nil {
		return "", err
	}
	keepTalking := ""
	if !watched && recipient != nil {
		leading, err := server.IsLeadingOrch(ctx, db, *recipient)
		if err != nil {
			return "", err
		}
		if leading {
			keepTalking = "; to keep talking, arm orch monitor"
		}
	}
	return "; reply: orch message " + row.Sender + ` "<text>"` + keepTalking, nil
}

// messageEdge is the edge a message takes from its sender to its target, ruled on: across two
// paired leading orchs, up to the sender's lead, or down, where the drive gate rules as it does on
// dispatch.
func messageEdge(ctx context.Context, state *server.DaemonState, from string, target string, params orchd.Governance) (server.MessageEdge, error) {
	settings, err := server.InstallSettings(ctx, state)
	if err != nil {
		return "", err
	}
	edge, err := server.PeerEdge(ctx, dbOf(state), settings.Fleet, from, target)
	if err != nil {
		return "", err
	}
	if edge != nil {
		return *edge, nil
	}
	if err := GovernWrite(ctx, state, target, params, types.LogContext{}); err != nil {
		return "", err
	}
	return server.MessageEdgeDown, nil
}

// Message is text in front of an agent, from the caller, along an edge orchd rules on, and
// delivered where the agent runs.
func Message(ctx context.Context, state *server.DaemonState, params wire.MessageParams) (MessageSent, error) {
	if params.Actor == nil || len(*params.Actor) == 0 {
		return MessageSent{}, errors.New("a message goes out as its caller, and orchd knows no caller for this one: register first")
	}
	from := *params.Actor
	key := placedKey(ctx, state, params.Target)
	edge, err := messageEdge(ctx, state, from, key, governanceOfMessage(params))
	if err != nil {
		return MessageSent{}, err
	}
	down := edge == server.MessageEdgeDown
	sender, err := senderName(ctx, state, from)
	if err != nil {
		return MessageSent{}, err
	}
	text := params.Text
	return AtAgentHost(ctx, state, key, AgentHostActs[MessageSent]{
		Here: func(_ context.Context, agent types.HereAgent) (MessageSent, error) {
			return MessageHere(ctx, state, agent, MessageBody{From: from, Sender: sender, Text: text}, down, params.QuestionID)
		},
		There: func(ctx context.Context, hostLink *link.HostLink, host types.LinkedHost) (MessageSent, error) {
			var drive orchd.PeerDrive
			if err := drive.FromPeerDrive1(orchd.PeerDrive1{Action: orchd.PeerDrive1ActionMessage, Actor: &from, Down: down, From: from, Key: key, QuestionId: params.QuestionID, Sender: sender, Text: text}); err != nil {
				return MessageSent{}, err
			}
			driven, err := DriveOnHost(ctx, state, hostLink, drive)
			if err != nil {
				return MessageSent{}, err
			}
			result, err := driven.AsPeerDriveResult1()
			if err != nil {
				return MessageSent{}, err
			}
			return MessageSent{Accepted: orchd.MessageSentAccepted(result.Accepted), Id: result.Id, Ack: result.Ack, Answered: result.Answered}, nil
		},
	})
}

// MessageHere is one message to an agent this orchd runs, its edge ruled on already. Down the tree
// to an agent that is asking, it is the answer. Anything else goes to the agent's outbox and lands
// as its route says. `questionID`, when given, must name the question pending.
func MessageHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, row MessageBody, down bool, questionID *string) (MessageSent, error) {
	db := dbOf(state)
	pending, err := db.PendingQuestion(ctx, string(agent.ID))
	if err != nil {
		return MessageSent{}, err
	}
	if down && pending != nil {
		answered, err := answerHere(ctx, state, agent, row.Text, questionID)
		if err != nil {
			return MessageSent{}, err
		}
		return MessageSent{Accepted: orchd.MessageSentAccepted(answered.Accepted), Id: answered.Id, Ack: answered.Ack, Answered: true}, nil
	}
	if questionID != nil {
		return MessageSent{}, fmt.Errorf("%s is not asking question %s", agent.ID, *questionID)
	}
	accepted, err := ConfirmTextWrite(ctx, state, agent, TextPayload{Action: "message", From: row.From, Sender: row.Sender, Text: row.Text}, func(string) error { return nil })
	if err != nil {
		return MessageSent{}, err
	}
	return MessageSent{Accepted: orchd.MessageSentAccepted(accepted.Accepted), Id: accepted.Id, Ack: accepted.Ack, Answered: false}, nil
}

var allDigits = regexp.MustCompile(`^\d+$`)

// answerHere answers the question an agent this orchd runs is asking: deliver the answer, then
// settle the question. `questionID`, when given, must name the pending one.
func answerHere(ctx context.Context, state *server.DaemonState, agent types.HereAgent, text string, questionID *string) (Accepted, error) {
	db := dbOf(state)
	current, err := db.PendingQuestion(ctx, string(agent.ID))
	if err != nil {
		return Accepted{}, err
	}
	if current == nil || (questionID != nil && current.ID != *questionID) {
		if questionID == nil {
			return Accepted{}, fmt.Errorf("%s is not asking a question", agent.ID)
		}
		return Accepted{}, fmt.Errorf("question %s is not pending for %s", *questionID, agent.ID)
	}
	options, err := db.QuestionOptionsOf(ctx, current.ID)
	if err != nil {
		return Accepted{}, err
	}
	var optionID *string
	if len(options) > 0 {
		position := -1
		if allDigits.MatchString(text) {
			if parsed, err := strconv.ParseInt(text, 10, 64); err == nil && parsed <= 1<<53-1 {
				position = int(parsed)
			}
		}
		if position < 1 || position > len(options) {
			return Accepted{}, fmt.Errorf("answer with a number from 1 to %d", len(options))
		}
		option := options[position-1]
		id := option.Id
		optionID = &id
		text = option.Label
	}
	id, err := randomUUID()
	if err != nil {
		return Accepted{}, err
	}
	settings, err := server.AgentSettings(ctx, state, string(agent.ID))
	if err != nil {
		return Accepted{}, err
	}
	outcome, err := dispatch.DeliverControl(ctx, state.Directory, db, state.PackageRoot(), settings, state.Services.Models, agent, types.ControlAnswer{Text: text, OptionId: optionID, Id: id}, time.Now, run.Exec)
	if err != nil {
		return Accepted{}, err
	}
	var ack types.DeliveryAck
	switch o := outcome.(type) {
	case types.ControlBoundaryAnswerOutcome:
		return Accepted{}, errors.New(o.Text)
	case types.ControlBoundaryInvokeOutcome:
		ack = deliveryAck(types.WriteAck(o.Ack))
	default:
		return Accepted{}, fmt.Errorf("unknown control outcome %v", outcome)
	}
	settled, err := db.SettleQuestion(ctx, current.ID, text, time.Now().UnixMilli())
	if err != nil {
		return Accepted{}, err
	}
	if !settled {
		return Accepted{}, fmt.Errorf("question %s is no longer pending", current.ID)
	}
	server.QuestionsChanged(state, string(agent.ID))
	return Accepted{Accepted: true, Id: id, Ack: orchd.DeliveryAck(ack)}, nil
}
