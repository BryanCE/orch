package server

import (
	"context"
	"encoding/json"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// EventLogID is the identity of the event log this orchd writes: the store it is in, and the build
// writing it. A place held in a log continues only in that same log: a rebuilt store numbers its
// events from the start again, and another build may not write what the old one did. The build is
// bootCodeHash, the hash of the code this orchd booted from.
func EventLogID(ctx context.Context, db *store.Store, bootCodeHash string) (string, error) {
	id, err := db.StoreID(ctx)
	if err != nil {
		return "", err
	}
	return id + "@" + bootCodeHash, nil
}

// bufferedEvents is stored rows as the events a subscriber is sent; a row this build cannot read is left out.
func bufferedEvents(rows []types.StoredEvent) []types.BufferedEvent {
	events := make([]types.BufferedEvent, 0, len(rows))
	for _, row := range rows {
		encoded, err := json.Marshal(row.Event)
		if err != nil {
			continue
		}
		var event types.NotifyEvent
		if json.Unmarshal(encoded, &event) != nil {
			continue
		}
		events = append(events, types.BufferedEvent{Event: event, Seq: row.Seq})
	}
	return events
}

// ReplayWindow is the maximum number of durable events returned by one replay request. Retention is
// configured separately; this bound prevents a subscriber from being flooded by an unbounded replay.
const ReplayWindow = 1_000

// ReplayBuffer is the durable event log of one orchd: every event it publishes is appended to the
// store, and a subscriber that fell behind is sent what it missed.
type ReplayBuffer struct {
	db           *store.Store
	bootCodeHash string
}

// NewReplayBuffer makes the buffer over a store, for the build whose code hash is bootCodeHash.
func NewReplayBuffer(db *store.Store, bootCodeHash string) *ReplayBuffer {
	return &ReplayBuffer{db: db, bootCodeHash: bootCodeHash}
}

// Push appends an event to the log and returns it with the sequence number the log gave it.
func (b *ReplayBuffer) Push(ctx context.Context, event types.NotifyEvent) (types.BufferedEvent, error) {
	stored, err := b.db.AppendEvent(ctx, float64(time.Now().UnixMilli()), event)
	if err != nil {
		return types.BufferedEvent{}, err
	}
	return types.BufferedEvent{Event: event, Seq: stored.Seq}, nil
}

// Place is this log's current position.
func (b *ReplayBuffer) Place(ctx context.Context) (orchd.EventLogPlace, error) {
	seq, err := b.db.NewestEventSeq(ctx)
	if err != nil {
		return orchd.EventLogPlace{}, err
	}
	log, err := EventLogID(ctx, b.db, b.bootCodeHash)
	if err != nil {
		return orchd.EventLogPlace{}, err
	}
	return orchd.EventLogPlace{Seq: seq, Log: log}, nil
}

// Resume is what a linked host's orchd missed since the place it holds: the events about the agents
// it asked this host to run. The bool is false when that place does not continue here: it was read
// from another log, this log never issued it, events after it were pruned, or more wait than one
// replay carries. That host then reloads the state of its agents here instead.
func (b *ReplayBuffer) Resume(ctx context.Context, place orchd.EventLogPlace, origin *types.HostId) ([]types.BufferedEvent, bool, error) {
	log, err := EventLogID(ctx, b.db, b.bootCodeHash)
	if err != nil {
		return nil, false, err
	}
	newest, err := b.db.NewestEventSeq(ctx)
	if err != nil {
		return nil, false, err
	}
	if place.Log != log || place.Seq > newest {
		return nil, false, nil
	}
	oldest, err := b.db.OldestEventSeq(ctx)
	if err != nil {
		return nil, false, err
	}
	if oldest != nil && place.Seq < *oldest-1 {
		return nil, false, nil
	}
	missed, err := b.db.SelectEventsSince(ctx, place.Seq, ReplayWindow+1, origin)
	if err != nil {
		return nil, false, err
	}
	if len(missed) > ReplayWindow {
		return nil, false, nil
	}
	return bufferedEvents(missed), true, nil
}
