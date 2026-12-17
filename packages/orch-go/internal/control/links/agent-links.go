package links

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Held is the link each attached bridge holds, by canonical agent key, in the order each attached. It is
// one orchd's own; the zero value holds none.
type Held struct {
	mu    sync.Mutex
	links map[string]types.AgentLink
	order []string
}

// ClosedLinkError is the error a closed link reports for a delivery it can no longer send.
func ClosedLinkError(link string, delivery orchd.BridgeDelivery) error {
	messageKind, _ := delivery.Message.Kind()
	return fmt.Errorf("%s link is closed: %s %s was not sent", link, messageKind, delivery.Id)
}

// linkDetachedError means no link is held for the key: the row stays open and the drain retries.
type linkDetachedError struct {
	key string
}

// Error returns the message for a missing link.
func (e *linkDetachedError) Error() string { return "no link for " + e.key }

// IsLinkDetached reports whether error is a linkDetachedError.
func IsLinkDetached(err error) bool {
	var detached *linkDetachedError
	return errors.As(err, &detached)
}

// AttachLink replaces any link held for the key: a restarted bridge wins over the one it replaced.
// It returns the canonical key the link is held under, the key waiters on the agent are woken by.
func (agentLinks *Held) AttachLink(ctx context.Context, db *store.Store, book *presence.Book, key string, link types.AgentLink) (string, error) {
	canonical, err := NormalizeControlTarget(ctx, book.Here(), db, book, key)
	if err != nil {
		return "", err
	}
	agentLinks.mu.Lock()
	if agentLinks.links == nil {
		agentLinks.links = make(map[string]types.AgentLink)
	}
	prior, exists := agentLinks.links[canonical]
	if !exists {
		agentLinks.order = append(agentLinks.order, canonical)
	}
	agentLinks.links[canonical] = link
	agentLinks.mu.Unlock()
	if exists && !sameLink(prior, link) {
		prior.Close()
	}
	return canonical, nil
}

// DetachLink removes the link only if it is still the one held, so a stale close never drops a newer attach.
// It returns the key the link was held under, or nil when no key held it.
func (agentLinks *Held) DetachLink(ctx context.Context, db *store.Store, book *presence.Book, key string, link types.AgentLink) *string {
	canonical, err := NormalizeControlTarget(ctx, book.Here(), db, book, key)
	agentLinks.mu.Lock()
	defer agentLinks.mu.Unlock()
	if err == nil && sameLink(agentLinks.links[canonical], link) {
		delete(agentLinks.links, canonical)
		agentLinks.removeLinkKey(canonical)
		return &canonical
	}
	var released *string
	for _, held := range slices.Clone(agentLinks.order) {
		if sameLink(agentLinks.links[held], link) {
			delete(agentLinks.links, held)
			agentLinks.removeLinkKey(held)
			released = &held
		}
	}
	return released
}

// LinkAttached reports whether a bridge holds a link for this canonical key.
func (agentLinks *Held) LinkAttached(key string) bool {
	agentLinks.mu.Lock()
	defer agentLinks.mu.Unlock()
	return agentLinks.links[key] != nil
}

// WithAttachedLink runs use with the link attached to an agent this orchd runs, and reports whether one is attached.
// use runs outside the lock, so a link may call back into the bridge.
func (agentLinks *Held) WithAttachedLink(agent types.HereAgent, use func(link types.AgentLink)) bool {
	agentLinks.mu.Lock()
	link := agentLinks.links[string(agent.ID)]
	agentLinks.mu.Unlock()
	if link == nil {
		return false
	}
	use(link)
	return true
}

// PushToLink pushes down the link the bridge of an agent this orchd runs holds. It returns linkDetachedError when no link is held.
func (agentLinks *Held) PushToLink(agent types.HereAgent, delivery orchd.BridgeDelivery) error {
	if !agentLinks.WithAttachedLink(agent, func(link types.AgentLink) { link.Push(delivery) }) {
		return &linkDetachedError{key: string(agent.ID)}
	}
	return nil
}

// DropLinks closes every link, so each bridge attaches again to what orchd holds now. It returns how many closed.
func (agentLinks *Held) DropLinks() int {
	agentLinks.mu.Lock()
	held := make([]types.AgentLink, 0, len(agentLinks.links))
	for _, key := range agentLinks.order {
		held = append(held, agentLinks.links[key])
	}
	clear(agentLinks.links)
	agentLinks.order = nil
	agentLinks.mu.Unlock()
	for _, link := range held {
		link.Close()
	}
	return len(held)
}

// LinkTakes reports whether the link held for a target takes action.
func (agentLinks *Held) LinkTakes(ctx context.Context, db *store.Store, book *presence.Book, target string, action types.BridgeAction) (bool, error) {
	key, err := NormalizeControlTarget(ctx, book.Here(), db, book, target)
	if err != nil {
		return false, err
	}
	agentLinks.mu.Lock()
	link := agentLinks.links[key]
	agentLinks.mu.Unlock()
	if link == nil {
		return false, nil
	}
	for _, takes := range link.Takes() {
		if takes == action {
			return true, nil
		}
	}
	return false, nil
}

func sameLink(left, right types.AgentLink) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	leftValue := reflect.ValueOf(left)
	rightValue := reflect.ValueOf(right)
	return leftValue.Type() == rightValue.Type() && leftValue.Comparable() && leftValue.Interface() == rightValue.Interface()
}

func (agentLinks *Held) removeLinkKey(key string) {
	for index, held := range agentLinks.order {
		if held == key {
			agentLinks.order = append(agentLinks.order[:index], agentLinks.order[index+1:]...)
			return
		}
	}
}

// AttachedBridgeKeys returns the canonical keys of attached links.
func (agentLinks *Held) AttachedBridgeKeys() []string {
	agentLinks.mu.Lock()
	defer agentLinks.mu.Unlock()
	keys := make([]string, 0, len(agentLinks.links))
	keys = append(keys, agentLinks.order...)
	return keys
}
