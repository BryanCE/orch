package entities

import (
	"context"
	"fmt"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// targetPlace is where a close target runs, read through the agent placed there.
type targetPlace struct {
	BackendID orchd.Optional[string]
	Handle    orchd.Optional[string]
	Recorded  *orchd.ProcessInstance
	Host      orchd.HostIdentity
}

// closeWarn reports an unknown backend for a close target.
type closeWarn func(address string, backendID orchd.Optional[string])

// ignoreWarn is the warn of a close that reports no unknown backend.
func ignoreWarn(string, orchd.Optional[string]) {}

// hereTarget is the machine-specific half of an agent this orchd runs: its pane, and the launch identity from its process interval.
func hereTarget(ctx context.Context, thisHost hosts.Here, db *store.Store, agent types.HereAgent) (targetPlace, error) {
	pane, err := db.PaneOf(ctx, agent)
	if err != nil {
		return targetPlace{}, err
	}
	process, err := db.CurrentProcess(ctx, agent)
	if err != nil {
		return targetPlace{}, err
	}
	host, err := thisHost.Identity()
	if err != nil {
		return targetPlace{}, err
	}
	var recorded *orchd.ProcessInstance
	if process != nil {
		recorded = &orchd.ProcessInstance{Pid: process.Pid, StartToken: process.StartToken}
	}
	return targetPlace{BackendID: pane.Plexer, Handle: pane.Handle, Recorded: recorded, Host: host}, nil
}

// targetPlaceFor resolves where a close target runs. An agent on another host carries only that host; a target with no agent row is a listed pane on this host.
func targetPlaceFor(ctx context.Context, thisHost hosts.Here, db *store.Store, key string, listed targetPlace, linked map[orchd.HostId]store.LinkedHost) (targetPlace, error) {
	place, err := processplace.PlaceAgentIfAny(ctx, thisHost, db, key, linked)
	if err != nil {
		return targetPlace{}, err
	}
	if place == nil {
		host, err := thisHost.Identity()
		if err != nil {
			return targetPlace{}, err
		}
		listed.Host = host
		listed.Recorded = nil
		return listed, nil
	}
	switch placed := place.(type) {
	case types.HereAgentPlace:
		return hereTarget(ctx, thisHost, db, placed.Agent)
	case *types.HereAgentPlace:
		return hereTarget(ctx, thisHost, db, placed.Agent)
	default:
		hostID, err := processplace.HostOfPlace(place)
		if err != nil {
			return targetPlace{}, err
		}
		host, err := db.HostByID(ctx, hostID)
		if err != nil {
			return targetPlace{}, err
		}
		if host == nil {
			return targetPlace{}, fmt.Errorf("%s runs on host %s, which the store does not hold", key, hostID)
		}
		return targetPlace{Host: *host}, nil
	}
}

// registeredBackend holds the backend registered under an id; it is empty when the id is unset or unknown.
type registeredBackend struct {
	backend registry.Backend
}

func (held registeredBackend) found() bool {
	return held.backend != nil
}

// findRegisteredBackend looks up the backend registered under id.
func findRegisteredBackend(backends *registry.Registry, id orchd.Optional[string]) registeredBackend {
	if !id.Set {
		return registeredBackend{}
	}
	if registered, known := backends.GetBackend(types.BackendId(id.Value)); known {
		return registeredBackend{backend: registered}
	}
	return registeredBackend{}
}

// readListedPaneState reports whether the backend's inventory lists the pane; nil when the backend cannot say.
func readListedPaneState(ctx context.Context, backend registeredBackend, handle orchd.Optional[string]) *bool {
	if !handle.Set || !backend.found() {
		return nil
	}
	targets, has, listErr := backend.backend.Inventory(ctx)
	if !has || listErr != nil {
		return nil
	}
	found := false
	for _, target := range targets {
		if fmt.Sprint(target.Handle) == handle.Value {
			found = true
			break
		}
	}
	return &found
}

// closeTargetAt builds one live agent as a close target, from where it runs alone.
func closeTargetAt(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, address, name string, place targetPlace, warn closeWarn) (orchd.CloseTarget, error) {
	local, err := thisHost.Identity()
	if err != nil {
		return orchd.CloseTarget{}, err
	}
	here := place.Host.Id == local.Id
	backend := findRegisteredBackend(backends, place.BackendID)
	if here && !backend.found() {
		warn(address, place.BackendID)
	}
	paneState := readListedPaneState(ctx, backend, place.Handle)
	return orchd.CloseTarget{
		BackendId: place.BackendID, Handle: place.Handle, Recorded: place.Recorded, Host: place.Host,
		Key: address, Name: name, PlaceKnown: place.Handle.Set && (paneState == nil || *paneState),
	}, nil
}

func presenceByID(entries map[string]types.PresenceEntry) map[string]orchd.PresenceEntry {
	result := make(map[string]orchd.PresenceEntry, len(entries))
	for _, entry := range entries {
		result[entry.Key] = entry
	}
	return result
}

func sweptCloseTargets(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, book *presence.Book, linked map[orchd.HostId]store.LinkedHost, warn closeWarn) ([]orchd.CloseTarget, error) {
	entries, err := book.LoadPresence(ctx)
	if err != nil {
		return nil, err
	}
	views, err := db.LiveAgentViews(ctx)
	if err != nil {
		return nil, err
	}
	indexed := presenceByID(entries)
	result := make([]orchd.CloseTarget, 0, len(views))
	for _, view := range views {
		address := shared.AddressOf(view, indexed)
		name := view.Name
		if name == "" {
			name = address
		}
		place, err := targetPlaceFor(ctx, thisHost, db, view.Id, targetPlace{}, linked)
		if err != nil {
			return nil, err
		}
		target, err := closeTargetAt(ctx, thisHost, backends, address, name, place, warn)
		if err != nil {
			return nil, err
		}
		result = append(result, target)
	}
	return result, nil
}

// CloseTargetOfAgent returns an agent this host runs as a close target; nil when it has no row or has already ended.
func CloseTargetOfAgent(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, book *presence.Book, agent types.HereAgent, warn closeWarn) (*orchd.CloseTarget, error) {
	view, err := db.AgentView(ctx, agent.ID)
	if err != nil || view == nil || view.EndedAt.Set {
		return nil, err
	}
	place, err := hereTarget(ctx, thisHost, db, agent)
	if err != nil {
		return nil, err
	}
	presenceEntries, err := book.LoadPresence(ctx)
	if err != nil {
		return nil, err
	}
	address := shared.AddressOf(*view, presenceByID(presenceEntries))
	target, err := closeTargetAt(ctx, thisHost, backends, address, view.Name, place, warn)
	if err != nil {
		return nil, err
	}
	return &target, nil
}

func namedCloseTargets(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, book *presence.Book, settings types.OrchSettings, credential orchd.Caller, positional []string, linked map[orchd.HostId]store.LinkedHost) ([]orchd.CloseTarget, error) {
	result := make([]orchd.CloseTarget, 0, len(positional))
	for _, targetName := range positional {
		resolved, err := LifecycleResolutionFor(ctx, thisHost, backends, db, book, settings, credential, targetName)
		if err != nil {
			return nil, err
		}
		listed := targetPlace{BackendID: resolved.BackendID}
		if resolved.Handle != "" {
			listed.Handle = orchd.Some(resolved.Handle)
		}
		place, err := targetPlaceFor(ctx, thisHost, db, resolved.Key, listed, linked)
		if err != nil {
			return nil, err
		}
		name := resolved.Entity.Name
		if !name.Set || name.Value == "" {
			name = orchd.Some(resolved.Key)
		}
		target, err := closeTargetAt(ctx, thisHost, backends, resolved.Key, name.Value, place, ignoreWarn)
		if err != nil {
			return nil, err
		}
		backend := findRegisteredBackend(backends, resolved.BackendID)
		target.PlaceKnown = checkPlaceOnBackend(ctx, backend, place.Handle.Set, resolved.Entity.PaneId.Set)
		result = append(result, target)
	}
	return result, nil
}

// checkPlaceOnBackend reports whether a named target's place is known: a backend with an inventory must list the pane, or the entity must carry one.
func checkPlaceOnBackend(ctx context.Context, backend registeredBackend, handleSet, paneSet bool) bool {
	if !backend.found() || !handleSet {
		return false
	}
	_, hasInventory, _ := backend.backend.Inventory(ctx)
	return !hasInventory || paneSet
}

// CloseTargetsFor resolves command-line close targets through the daemon's lifecycle seam.
func CloseTargetsFor(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, book *presence.Book, settings types.OrchSettings, credential orchd.Caller, positional []string, all bool, warn closeWarn) (orchd.CloseTargetsResult, error) {
	self, err := selfid.SelfIdentityOf(ctx, thisHost, db, credential)
	if err != nil {
		return orchd.CloseTargetsResult{}, err
	}
	kind, err := authority.CallerKindOf(ctx, thisHost, db, credential)
	if err != nil {
		return orchd.CloseTargetsResult{}, err
	}
	callerAuthority := authority.CallerAuthority(kind, self)
	if callerAuthority == nil {
		refusal := "cannot close: this caller is not the human and has no orch row. Run orch whoami to register it, then retry."
		return orchd.CloseTargetsResult{Targets: []orchd.CloseTarget{}, Refusal: orchd.Some(refusal)}, nil
	}
	linked, err := db.LinkedHosts(ctx)
	if err != nil {
		return orchd.CloseTargetsResult{}, err
	}
	named, err := namedCloseTargets(ctx, thisHost, backends, db, book, settings, credential, positional, linked)
	if err != nil {
		return orchd.CloseTargetsResult{}, err
	}
	refusal, err := findNamedRefusal(ctx, db, *callerAuthority, named)
	if err != nil {
		return orchd.CloseTargetsResult{}, err
	}
	if refusal.Set {
		return orchd.CloseTargetsResult{Targets: []orchd.CloseTarget{}, Refusal: refusal}, nil
	}
	swept := []orchd.CloseTarget{}
	if all && self != nil {
		swept, err = collectSweptTargets(ctx, thisHost, backends, db, book, self, linked, warn)
		if err != nil {
			return orchd.CloseTargetsResult{}, err
		}
	}
	return orchd.CloseTargetsResult{Targets: append(swept, named...)}, nil
}

// findNamedRefusal returns the first refusal the caller's authority gives for a named target; unset when none refuses.
func findNamedRefusal(ctx context.Context, db *store.Store, callerAuthority types.CloseAuthority, named []orchd.CloseTarget) (orchd.Optional[string], error) {
	for _, target := range named {
		refusal, err := authority.RefuseClose(ctx, db, callerAuthority, types.AgentId(target.Key))
		if err != nil {
			return orchd.Optional[string]{}, err
		}
		if refusal.Set {
			return refusal, nil
		}
	}
	return orchd.Optional[string]{}, nil
}

// collectSweptTargets returns the live agents the caller's self identity sweeps, never nil.
func collectSweptTargets(ctx context.Context, thisHost hosts.Here, backends *registry.Registry, db *store.Store, book *presence.Book, self *types.SelfIdentity, linked map[orchd.HostId]store.LinkedHost, warn closeWarn) ([]orchd.CloseTarget, error) {
	candidates, err := sweptCloseTargets(ctx, thisHost, backends, db, book, linked, warn)
	if err != nil {
		return nil, err
	}
	swept := []orchd.CloseTarget{}
	for _, candidate := range candidates {
		include, err := authority.Sweeps(ctx, db, self.ID, types.AgentId(candidate.Key))
		if err != nil {
			return nil, err
		}
		if include {
			swept = append(swept, candidate)
		}
	}
	return swept, nil
}
