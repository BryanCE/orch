package entities

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"unicode/utf16"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// fleet is the fleet as one read: every agent by id, the presence that names it, and what each
// reachable plexer says it still holds.
type fleet struct {
	views map[string]orchd.AgentView
	// order is the views in the order the store lists them.
	order []orchd.AgentView
	// presence is the presence by key, and presenceKeys its keys in order.
	presence     map[string]orchd.PresenceEntry
	presenceKeys []string
	presenceByID map[string]orchd.PresenceEntry
	census       CensusSnapshot
}

// handleString is a pane handle as the TypeScript String() reads it: a placed handle is its coordinate,
// a headless handle is its pid and key.
func handleString(handle types.BackendHandle) string {
	switch placed := handle.(type) {
	case types.PlacedHandle:
		return string(placed)
	case types.HeadlessHandle:
		return strconv.FormatInt(placed.PID, 10) + ":" + placed.Key
	}
	return ""
}

func handlesByKey(f fleet, backend registry.Backend) map[string]string {
	keyByHandle := map[string]string{}
	for _, view := range f.order {
		plexer, handle := view.Environment.Plexer, view.Environment.Handle
		if plexer != nil && *plexer == string(backend.ID()) && handle != nil {
			keyByHandle[*handle] = shared.AddressOf(view, f.presenceByID)
		}
	}
	return keyByHandle
}

// registryFields are the fields orch's own registry owns for a listed pane.
type registryFields struct {
	managed bool
	ended   bool
	name    orchd.Optional[string]
	space   orchd.Optional[string]
	host    orchd.HostIdentity
}

func registryFieldsOf(view *orchd.AgentView, target types.BackendTarget[types.BackendHandle]) (registryFields, error) {
	subject := entitySubject{kind: entitySubjectPane}
	if view != nil {
		subject = entitySubject{kind: entitySubjectAgent, view: view}
	}
	host, err := entityHost(subject)
	if err != nil {
		return registryFields{}, err
	}
	fields := registryFields{
		managed: view != nil,
		ended:   view != nil && view.EndedAt != nil,
		// Orch's registry owns the name; the backend's own pane label is only a
		// fallback for panes orch never spawned.
		name: target.Name,
		// ADR 0001: `target.workspace` is the PLEXER's own grouping: a plexer's workspace id
		// or session. It is environment, never orch's space, and preferring it
		// here is exactly how a plexer id got shown as a name the user had chosen. orch's
		// space is read from orch's own record or it is absent.
		host: host,
	}
	if view != nil {
		fields.name = orchd.Some(view.Name)
		fields.space = orchd.OfPointer(view.Environment.Space)
	}
	return fields, nil
}

// presenceFields are the fields the agent's captured presence owns.
type presenceFields struct {
	backendStatus orchd.Optional[string]
	presence      *orchd.PresenceEntry
	sessionPath   orchd.Optional[string]
}

func presenceFieldsOf(pres *orchd.PresenceEntry) presenceFields {
	fields := presenceFields{presence: pres}
	if pres != nil && pres.Status != nil {
		// Captured orch presence is authoritative; plexer-reported status is
		// inventory metadata only and never becomes agent truth.
		fields.backendStatus = orchd.Some(pres.Status.State)
		// Bridge-first: the adapter's own presence status tracks the LIVE session
		// and follows a `/new` reset; the backend's agent_session is launch-time
		// and goes stale, which is what makes mid-run `tail` read an empty session.
		fields.sessionPath = orchd.OfPointer(pres.Status.SessionPath)
	}
	return fields
}

func entityFromBackendTarget(backend registry.Backend, target types.BackendTarget[types.BackendHandle], keyByHandle map[string]string, f fleet, usedPresence map[string]struct{}) (orchd.Entity, error) {
	paneID := handleString(target.Handle)
	key, found := keyByHandle[paneID]
	if !found {
		key = paneID
	}
	var pres *orchd.PresenceEntry
	if entry, held := f.presence[key]; held {
		pres = &entry
	}
	view := shared.ViewForKey(f.views, key)
	if pres != nil {
		usedPresence[pres.Key] = struct{}{}
	}
	owned, err := registryFieldsOf(view, target)
	if err != nil {
		return orchd.Entity{}, err
	}
	fromPresence := presenceFieldsOf(pres)
	backendID := string(backend.ID())
	return orchd.Entity{
		Key:           key,
		PaneId:        &paneID,
		Managed:       owned.managed,
		Ended:         owned.ended,
		Name:          owned.name.Pointer(),
		Space:         owned.space.Pointer(),
		Host:          owned.host,
		TabLabel:      target.GroupLabel.Pointer(),
		Agent:         target.Agent.Pointer(),
		Focused:       target.Focused,
		BackendStatus: fromPresence.backendStatus.Pointer(),
		Presence:      fromPresence.presence,
		SessionPath:   fromPresence.sessionPath.Pointer(),
		Backend:       &backendID,
		PresenceOnly:  false,
	}, nil
}

// entitySubjectKind is what an inventory entity stands for.
type entitySubjectKind string

const (
	entitySubjectAgent  entitySubjectKind = "agent"
	entitySubjectPane   entitySubjectKind = "pane"
	entitySubjectReport entitySubjectKind = "report"
)

// entitySubject is what an inventory entity stands for: an agent the store holds, a pane this machine's
// own plexer listed, or a status report this orchd took for a key the store holds no agent for. A pane
// and a report are not agents.
type entitySubject struct {
	kind entitySubjectKind
	// view is the agent, when the subject is one.
	view *orchd.AgentView
}

// entityHost is where an entity runs: an agent on its recorded host. A pane is on the machine whose
// plexer listed it, this one; a report reached this orchd's own socket, from a bridge on this host.
func entityHost(subject entitySubject) (orchd.HostIdentity, error) {
	switch subject.kind {
	case entitySubjectAgent:
		return subject.view.Environment.Host, nil
	case entitySubjectPane, entitySubjectReport:
		return hosts.HostIdentity()
	default:
		return orchd.HostIdentity{}, fmt.Errorf("unknown entity subject %s", subject.kind)
	}
}

func entitiesFromBackend(backend registry.Backend, f fleet, usedPresence map[string]struct{}) ([]orchd.Entity, error) {
	listed, held := f.census[string(backend.ID())]
	if !held {
		return []orchd.Entity{}, nil
	}
	keyByHandle := handlesByKey(f, backend)
	handles := slices.Sorted(maps.Keys(listed))
	entities := make([]orchd.Entity, 0, len(handles))
	for _, handle := range handles {
		entity, err := entityFromBackendTarget(backend, listed[handle], keyByHandle, f, usedPresence)
		if err != nil {
			return nil, err
		}
		entities = append(entities, entity)
	}
	return entities, nil
}

func presenceOnlyEntity(entry orchd.PresenceEntry, f fleet) (orchd.Entity, error) {
	view := shared.ViewForKey(f.views, entry.Key)
	var agent, sessionPath *string
	if view != nil {
		agent = &view.HarnessId
	}
	if entry.Status != nil {
		sessionPath = entry.Status.SessionPath
	}
	// U1: a pane is environment, so orch's own record answers for it. The agent's
	// self-report reached `peek` as a handle no plexer had.
	var plexer, handle, name, space *string
	subject := entitySubject{kind: entitySubjectReport}
	if view != nil {
		plexer, handle = view.Environment.Plexer, view.Environment.Handle
		name = &view.Name
		space = view.Environment.Space
		subject = entitySubject{kind: entitySubjectAgent, view: view}
	}
	host, err := entityHost(subject)
	if err != nil {
		return orchd.Entity{}, err
	}
	return orchd.Entity{
		Key:           entry.Key,
		Agent:         agent,
		SessionPath:   sessionPath,
		PaneId:        confirmedHandle(f.census, plexer, handle),
		Managed:       view != nil,
		Ended:         view != nil && view.EndedAt != nil,
		Name:          name,
		TabLabel:      nil,
		Focused:       false,
		BackendStatus: nil,
		Backend:       plexer,
		Presence:      &entry,
		PresenceOnly:  true,
		Space:         space,
		Host:          host,
	}, nil
}

func entitiesFromPresence(f fleet, usedPresence map[string]struct{}) ([]orchd.Entity, error) {
	entities := make([]orchd.Entity, 0)
	for _, key := range f.presenceKeys {
		entry := f.presence[key]
		if _, used := usedPresence[entry.Key]; used {
			continue
		}
		entity, err := presenceOnlyEntity(entry, f)
		if err != nil {
			return nil, err
		}
		entities = append(entities, entity)
	}
	return entities, nil
}

// confirmedHandle is the handle the environment confirms it still has, else nil. Only an
// environment that answered, and did not list the handle, takes it away.
// An agent with no handle keeps its id and its link (Rule 11).
func confirmedHandle(census CensusSnapshot, plexer *string, handle *string) *string {
	if handle == nil {
		return nil
	}
	if plexer == nil {
		return handle
	}
	held, answered := census[*plexer]
	if !answered {
		return handle
	}
	if _, listed := held[*handle]; listed {
		return handle
	}
	return nil
}

// entitiesFromStore are the agents the store knows that neither a pane nor a presence directory surfaced.
// An agent with no handle is one with no SHORTCUT: it is still orch's, still
// addressable, and still listed.
func entitiesFromStore(f fleet, entities []orchd.Entity) []orchd.Entity {
	listed := make(map[string]struct{}, len(entities))
	for _, entity := range entities {
		listed[entity.Key] = struct{}{}
	}
	found := make([]orchd.Entity, 0)
	for _, view := range f.order {
		key := shared.AddressOf(view, f.presenceByID)
		if _, already := listed[key]; already {
			continue
		}
		name := view.Name
		found = append(found, orchd.Entity{
			Key:           key,
			PaneId:        confirmedHandle(f.census, view.Environment.Plexer, view.Environment.Handle),
			Managed:       true,
			Ended:         view.EndedAt != nil,
			Name:          &name,
			TabLabel:      nil,
			Agent:         nil,
			Focused:       false,
			BackendStatus: nil,
			Backend:       view.Environment.Plexer,
			Presence:      nil,
			SessionPath:   nil,
			PresenceOnly:  true,
			Space:         view.Environment.Space,
			Host:          view.Environment.Host,
		})
	}
	return found
}

// BuildEntitiesOptions chooses what BuildEntities reads.
type BuildEntitiesOptions struct {
	// SkipBackends leaves the plexers unasked: only presence and the store's agents are listed.
	SkipBackends bool
}

// BuildEntities returns the fleet as entities. The views and the presence are the store's held reads.
func BuildEntities(ctx context.Context, db *store.Store, book *presence.Book, settings types.OrchSettings, censusOwner *Census, options ...BuildEntitiesOptions) ([]orchd.Entity, error) {
	skipBackends := false
	for _, option := range options {
		skipBackends = option.SkipBackends
	}
	order, err := db.AgentViews(ctx)
	if err != nil {
		return nil, err
	}
	views := store.ViewsByID(order)
	entries, err := book.PresenceList(ctx)
	if err != nil {
		return nil, err
	}
	held := shared.IndexPresenceByID(entries)
	// The map holds no order of its own, so the presence is read in key order.
	keys := slices.Sorted(maps.Keys(held))
	census, err := censusOwner.HeldCensus(ctx, db, settings, views)
	if err != nil {
		return nil, err
	}
	f := fleet{views: views, order: order, presence: held, presenceKeys: keys, presenceByID: shared.IndexPresenceByID(entries), census: census}
	usedPresence := map[string]struct{}{}
	backendEntities := make([]orchd.Entity, 0)
	if !skipBackends {
		for _, backend := range censusOwner.EnabledBackends(settings) {
			fromBackend, err := entitiesFromBackend(backend, f, usedPresence)
			if err != nil {
				return nil, err
			}
			backendEntities = append(backendEntities, fromBackend...)
		}
	}
	fromPresence, err := entitiesFromPresence(f, usedPresence)
	if err != nil {
		return nil, err
	}
	entities := append(backendEntities, fromPresence...)
	return append(entities, entitiesFromStore(f, entities)...), nil
}

var naturalPaneOrderPattern = regexp.MustCompile(`^([^\n\r\x{2028}\x{2029}]*?):p?([0-9]+)$`)

func naturalPaneOrder(id string) (string, float64) {
	match := naturalPaneOrderPattern.FindStringSubmatch(id)
	if match == nil {
		return id, 0
	}
	number, err := strconv.ParseFloat(match[2], 64)
	if err != nil {
		return id, 0
	}
	return match[1], number
}

// utf16Less orders two strings by their UTF-16 code units, as the TypeScript `<` does.
func utf16Less(left, right string) bool {
	leftUnits, rightUnits := utf16.Encode([]rune(left)), utf16.Encode([]rune(right))
	for index := 0; index < len(leftUnits) && index < len(rightUnits); index++ {
		if leftUnits[index] != rightUnits[index] {
			return leftUnits[index] < rightUnits[index]
		}
	}
	return len(leftUnits) < len(rightUnits)
}

// SortEntities puts the entities with a live pane first, in natural pane order, then the presence-only ones by key.
func SortEntities(entities []orchd.Entity) []orchd.Entity {
	live := make([]orchd.Entity, 0, len(entities))
	only := make([]orchd.Entity, 0, len(entities))
	for _, entity := range entities {
		if entity.PresenceOnly {
			only = append(only, entity)
		} else {
			live = append(live, entity)
		}
	}
	addressOf := func(entity orchd.Entity) string {
		if entity.PaneId != nil {
			return *entity.PaneId
		}
		return entity.Key
	}
	sort.SliceStable(live, func(i, j int) bool {
		leftGroup, leftNumber := naturalPaneOrder(addressOf(live[i]))
		rightGroup, rightNumber := naturalPaneOrder(addressOf(live[j]))
		if leftGroup == rightGroup {
			return leftNumber < rightNumber
		}
		return utf16Less(leftGroup, rightGroup)
	})
	sort.SliceStable(only, func(i, j int) bool { return utf16Less(only[i].Key, only[j].Key) })
	return append(live, only...)
}
