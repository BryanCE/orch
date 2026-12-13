// Messages: the edges a message may travel, how one lands, and its outbox row.
package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	dispatch "github.com/BryanCE/orch/packages/orch-go/internal/control/dispatch"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// LeadOf is an agent's lead: the holder of its lease, else the agent that spawned it. It is empty
// when the agent has neither.
func LeadOf(ctx context.Context, db *store.Store, id string) (string, error) {
	lease, err := db.CurrentLease(ctx, id)
	if err != nil {
		return "", err
	}
	if lease != nil {
		return lease.OrchID, nil
	}
	view, err := db.AgentView(ctx, id)
	if err != nil {
		return "", err
	}
	if view != nil && view.SpawnedBy != nil {
		return *view.SpawnedBy, nil
	}
	return "", nil
}

// MessageEdge is the edge a message travels. `across` joins two leading orchs, `up` goes to the
// sender's lead, `down` is every other message, ruled by the drive gate as dispatch is.
type MessageEdge string

const (
	MessageEdgeAcross MessageEdge = "across"
	MessageEdgeUp     MessageEdge = "up"
	MessageEdgeDown   MessageEdge = "down"
)

// Valid reports whether the edge is one of the declared edges.
func (v MessageEdge) Valid() bool {
	return v == MessageEdgeAcross || v == MessageEdgeUp || v == MessageEdgeDown
}

// PeerEdge is the edge a message travels when it is `across` or `up`, ruled on here: two leading
// orchs pass only when the human paired them, and a message up passes the space wall. Nil for a
// message down, which the drive gate rules on.
func PeerEdge(ctx context.Context, db *store.Store, fleet types.OrchSettingsFleet, from, target string) (*MessageEdge, error) {
	joined, err := JoinsLeadingOrchs(ctx, db, from, target)
	if err != nil {
		return nil, err
	}
	if joined {
		if err := RequirePaired(ctx, db, from, target); err != nil {
			return nil, err
		}
		edge := MessageEdgeAcross
		return &edge, nil
	}
	lead, err := LeadOf(ctx, db, from)
	if err != nil {
		return nil, err
	}
	if lead != target {
		return nil, nil
	}
	if err := passWall(ctx, db, from, target, fleet.CrossSpace); err != nil {
		return nil, err
	}
	edge := MessageEdgeUp
	return &edge, nil
}

// passWall refuses a message the space wall does not let through.
func passWall(ctx context.Context, db *store.Store, from, target string, crossSpace bool) error {
	wall, err := authority.CheckWall(ctx, db, &from, &target, crossSpace)
	if err != nil {
		return err
	}
	if wall.Allowed {
		return nil
	}
	if wall.Reason != nil {
		return errors.New(*wall.Reason)
	}
	return errors.New("space wall denied the message")
}

// landingSetting is the landing setting one message follows: `to_orch` across, `to_spawner` up,
// `to_worker` down.
func landingSetting(ctx context.Context, db *store.Store, mail types.OrchSettingsMail, from string, target types.HereAgent) (types.MailDelivery, error) {
	joined, err := JoinsLeadingOrchs(ctx, db, from, string(target.ID))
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
	if lead == string(target.ID) {
		return mail.ToSpawner, nil
	}
	return mail.ToWorker, nil
}

// MessageLanding is the landing one message gets. `prompt-unless-focused` resolves here: the stream
// while the human is in the recipient's pane and the recipient watches it, because keys typed there
// go out with whatever the human types. With no watch open, the stream reaches no one, so the input
// does. It is never `prompt-unless-focused`.
func MessageLanding(ctx context.Context, db *store.Store, mail types.OrchSettingsMail, from string, target types.HereAgent, watched bool) (types.MailDelivery, error) {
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
	focused, err := targetPaneFocused(ctx, db, target)
	if err != nil {
		return "", err
	}
	if focused {
		return types.MailDeliveryEvents, nil
	}
	return types.MailDeliveryPrompt, nil
}

// targetPaneFocused is whether the human is in the target's pane now, as the plexer reports it.
func targetPaneFocused(ctx context.Context, db *store.Store, target types.HereAgent) (bool, error) {
	route, err := dispatch.ResolveTargetRoute(ctx, db, target)
	if err != nil {
		return false, err
	}
	if route == nil {
		return false, nil
	}
	inventory := route.Backend.PlacementInventory()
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

// Mail is the full text of one message.
type Mail struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// OutboxPayload is the shape every outbox row's payload carries: the action it asks for, who sent
// it, the sender's name when it sent it, and the text.
type OutboxPayload struct {
	Action string `json:"action"`
	From   string `json:"from"`
	Sender string `json:"sender"`
	Text   string `json:"text"`
}

// outboxPayloadOf reads an outbox row's payload as the shape every outbox row carries.
func outboxPayloadOf(payload any) (OutboxPayload, bool) {
	var raw []byte
	switch value := payload.(type) {
	case json.RawMessage:
		raw = value
	case []byte:
		raw = value
	case string:
		raw = []byte(value)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return OutboxPayload{}, false
		}
		raw = encoded
	}
	var parsed OutboxPayload
	if json.Unmarshal(raw, &parsed) != nil {
		return OutboxPayload{}, false
	}
	return parsed, true
}

// ReadMail is the full text of one message the caller sent or received, named by its id or the
// start of it.
func ReadMail(ctx context.Context, db *store.Store, credential orchd.Caller, code string) (Mail, error) {
	self, err := identity.SelfIdentityOf(ctx, db, credential)
	if err != nil {
		return Mail{}, err
	}
	if self == nil {
		return Mail{}, errors.New("only a registered caller has messages")
	}
	caller := self.ID
	rows, err := db.SelectOutboxByIDPrefix(ctx, code)
	if err != nil {
		return Mail{}, err
	}
	mine := []Mail{}
	for _, row := range rows {
		payload, ok := outboxPayloadOf(row.Payload)
		if !ok || payload.Action != "message" {
			continue
		}
		if row.Target == caller || payload.From == caller {
			mine = append(mine, Mail{ID: row.ID, Text: payload.Text})
		}
	}
	if len(mine) > 1 {
		ids := make([]string, len(mine))
		for i, each := range mine {
			ids[i] = each.ID
		}
		return Mail{}, fmt.Errorf("%s names several messages; give more of the id: %s", code, strings.Join(ids, ", "))
	}
	if len(mine) == 0 {
		return Mail{}, fmt.Errorf("no message %s to or from you; messages are kept for retention.outbox_days", code)
	}
	return mine[0], nil
}

// MessageBody is a message row without its action: who sent it, the sender's name when it sent it,
// and the bare text.
type MessageBody struct {
	From   string
	Sender string
	Text   string
}

// QueuedMessage is the message orchd queued.
type QueuedMessage struct {
	ID string `json:"id"`
}

// mailID mints a version 4 UUID.
func mailID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// QueueMessage queues a message orchd sends on an agent's behalf: a settled task's result to its
// enqueuer. The task was ruled on when it was queued, so only the space wall rules here. The outbox
// drain delivers the row, and MessageLanding picks its route then. The logger may be nil.
func QueueMessage(ctx context.Context, db *store.Store, fleet types.OrchSettingsFleet, target string, row MessageBody, logger types.Logger) (QueuedMessage, error) {
	if err := passWall(ctx, db, row.From, target, fleet.CrossSpace); err != nil {
		return QueuedMessage{}, err
	}
	id := mailID()
	encoded, err := json.Marshal(OutboxPayload{Action: "message", From: row.From, Sender: row.Sender, Text: row.Text})
	if err != nil {
		return QueuedMessage{}, err
	}
	if err := db.InsertOutboxMessage(ctx, types.OutboxMessageInput{ID: id, Target: target, Payload: encoded}); err != nil {
		return QueuedMessage{}, err
	}
	if logger != nil {
		fields := map[string]types.LogValue{}
		for name, value := range map[string]string{"from": row.From, "target": target} {
			encodedValue, _ := json.Marshal(value)
			fields[name] = types.LogValue(encodedValue)
		}
		logger.ForCorrelation(id).Info("message.accepted", fields, nil)
	}
	return QueuedMessage{ID: id}, nil
}
