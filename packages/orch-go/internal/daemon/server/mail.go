// Messages: the edges a message may travel, how one lands, and its outbox row.
package server

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// LeadOf is an agent's lead: the holder of its lease, else the agent that spawned it. It is nil
// when the agent has neither.
func LeadOf(ctx context.Context, db *store.Store, id string) (orchd.Optional[string], error) {
	lease, err := db.CurrentLease(ctx, types.AgentId(id))
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	if lease != nil {
		return orchd.Some(string(lease.OrchID)), nil
	}
	view, err := db.AgentView(ctx, types.AgentId(id))
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	if view != nil {
		return view.SpawnedBy, nil
	}
	return orchd.Optional[string]{}, nil
}

// MessageEdge is the edge a message travels. `across` joins two leading orchs, `up` goes to the
// sender's lead, `down` is every other message, ruled by the drive gate as dispatch is.
type MessageEdge string

const (
	messageEdgeAcross MessageEdge = "across"
	messageEdgeUp     MessageEdge = "up"
	MessageEdgeDown   MessageEdge = "down"
)

// valid reports whether the edge is one of the declared edges.
func (v MessageEdge) valid() bool {
	return v == messageEdgeAcross || v == messageEdgeUp || v == MessageEdgeDown
}

// PeerEdge is the edge a message travels when it is `across` or `up`, ruled on here: two leading
// orchs pass only when the human paired them, and a message up passes the space wall. Nil for a
// message down, which the drive gate rules on.
func PeerEdge(ctx context.Context, thisHost hosts.Here, db *store.Store, fleet types.OrchSettingsFleet, from, target string) (*MessageEdge, error) {
	joined, err := joinsLeadingOrchs(ctx, db, from, target)
	if err != nil {
		return nil, err
	}
	if joined {
		if err := requirePaired(ctx, db, from, target); err != nil {
			return nil, err
		}
		edge := messageEdgeAcross
		return &edge, nil
	}
	lead, err := LeadOf(ctx, db, from)
	if err != nil {
		return nil, err
	}
	if !lead.Set || lead.Value != target {
		return nil, nil
	}
	if err := authority.SpaceWall(ctx, thisHost, db, from, target, fleet.CrossSpace); err != nil {
		return nil, err
	}
	edge := messageEdgeUp
	return &edge, nil
}

// landingSetting is the landing setting one message follows: `to_orch` across, `to_spawner` up,
// `to_worker` down.
func landingSetting(ctx context.Context, db *store.Store, mail types.OrchSettingsMail, from string, target types.HereAgent) (types.MailDelivery, error) {
	joined, err := joinsLeadingOrchs(ctx, db, from, string(target.ID))
	if err != nil {
		return "", err
	}
	if joined {
		return mail.ToOrch, nil
	}
	lead, err := LeadOf(ctx, db, from)
	if err != nil {
		return "", err
	}
	if lead.Set && lead.Value == string(target.ID) {
		return mail.ToSpawner, nil
	}
	return mail.ToWorker, nil
}

// MessageLanding is the landing one message gets. `prompt-unless-focused` resolves here: the stream
// while the human is in the recipient's pane and the recipient watches it, because keys typed there
// go out with whatever the human types. With no watch open, the stream reaches no one, so the input
// does. It is never `prompt-unless-focused`.
func MessageLanding(ctx context.Context, backends *registry.Registry, db *store.Store, mail types.OrchSettingsMail, from string, target types.HereAgent, watched bool) (types.MailDelivery, error) {
	setting, err := landingSetting(ctx, db, mail, from, target)
	if err != nil {
		return "", err
	}
	if setting != types.MailDeliveryPromptUnlessFocused {
		return setting, nil
	}
	if !watched {
		return types.MailDeliveryPrompt, nil
	}
	focused, err := targetPaneFocused(ctx, backends, db, target)
	if err != nil {
		return "", err
	}
	if focused {
		return types.MailDeliveryEvents, nil
	}
	return types.MailDeliveryPrompt, nil
}

// targetPaneFocused is whether the human is in the target's pane now, as the plexer reports it.
func targetPaneFocused(ctx context.Context, backends *registry.Registry, db *store.Store, target types.HereAgent) (bool, error) {
	route, err := dispatch.ResolveTargetRoute(ctx, backends, db, target)
	if err != nil {
		return false, err
	}
	if route == nil {
		return false, nil
	}
	inventory := route.Backend.Roles().PlacementInventory
	if inventory == nil || *inventory == nil {
		return false, nil
	}
	handle := fmt.Sprint(route.Handle)
	panes, err := (*inventory).List(ctx)
	if err != nil {
		return false, err
	}
	for _, pane := range panes {
		if fmt.Sprint(pane.Handle) == handle && pane.Focused {
			return true, nil
		}
	}
	return false, nil
}

// mail is the full text of one message.
type mail struct {
	ID   types.DeliveryId `json:"id"`
	Text string           `json:"text"`
}

// ReadMail is the full text of one message the caller sent or received, named by its id or the
// start of it.
func ReadMail(ctx context.Context, thisHost hosts.Here, db *store.Store, credential orchd.Caller, code string) (mail, error) {
	self, err := selfid.SelfIdentityOf(ctx, thisHost, db, credential)
	if err != nil {
		return mail{}, err
	}
	if self == nil {
		return mail{}, errors.New("only a registered caller has messages")
	}
	caller := self.ID
	rows, err := db.SelectOutboxByIDPrefix(ctx, code)
	if err != nil {
		return mail{}, err
	}
	mine := []mail{}
	for _, row := range rows {
		payload, ok := types.MessageOf(row.Payload)
		if !ok {
			continue
		}
		if row.Target == string(caller) || payload.From == string(caller) {
			mine = append(mine, mail{ID: row.ID, Text: payload.Text})
		}
	}
	if len(mine) > 1 {
		ids := make([]string, len(mine))
		for i, each := range mine {
			ids[i] = string(each.ID)
		}
		return mail{}, fmt.Errorf("%s names several messages; give more of the id: %s", code, strings.Join(ids, ", "))
	}
	if len(mine) == 0 {
		return mail{}, fmt.Errorf("no message %s to or from you; messages are kept for retention.outbox_days", code)
	}
	return mine[0], nil
}

// messageBody is a message row without its action: who sent it, the sender's name when it sent it,
// and the bare text.
type messageBody struct {
	From   string
	Sender string
	Text   string
}

// queuedMessage is the message orchd queued.
type queuedMessage struct {
	ID types.DeliveryId `json:"id"`
}

// queueMessage queues a message orchd sends on an agent's behalf: a settled task's result to its
// enqueuer. The task was ruled on when it was queued, so only the space wall rules here. The outbox
// drain delivers the row, and MessageLanding picks its route then. The logger may be nil.
func queueMessage(ctx context.Context, thisHost hosts.Here, wake *wakeSignal, db *store.Store, fleet types.OrchSettingsFleet, target string, row messageBody, at time.Time, logger types.Logger) (queuedMessage, error) {
	if err := authority.SpaceWall(ctx, thisHost, db, row.From, target, fleet.CrossSpace); err != nil {
		return queuedMessage{}, err
	}
	id := types.DeliveryId(util.RandomUUID())
	payload := types.MessagePayload{From: row.From, Sender: row.Sender, Text: row.Text}
	if err := db.InsertOutboxMessage(ctx, types.OutboxMessageInput{ID: id, Target: target, Payload: payload, CreatedAt: types.Millis(at)}); err != nil {
		return queuedMessage{}, err
	}
	OutboxQueued(ctx, wake, db)
	if logger != nil {
		logger.ForCorrelation(types.CorrelationId(id)).Info("message.accepted", orchlog.Text("from", row.From), orchlog.Text("target", target))
	}
	return queuedMessage{ID: id}, nil
}
