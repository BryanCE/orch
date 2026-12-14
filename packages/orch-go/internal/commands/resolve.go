package commands

// One target, resolved by orchd for this caller. The CLI never opens the store to find an agent.

import (
	"context"
	"os"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/identity"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ResolvedTarget is what orchd answers to resolve-target.
type ResolvedTarget = wire.ResolveTargetResult

// ResolvedLifecycle is what orchd answers to resolve-lifecycle.
type ResolvedLifecycle = wire.ResolveLifecycleResult

// DisplayName is the name, or the key when there is none.
func DisplayName(name *string, key string) string {
	if name != nil {
		return *name
	}
	return key
}

// TargetName is a resolved target's name: its agent row's, else the entity's, else its key.
func TargetName(resolved ResolvedTarget) string {
	name := resolved.Entity.Name
	if resolved.View != nil {
		name = &resolved.View.Name
	}
	return DisplayName(name, resolved.Entity.Key)
}

// LifecycleTargetName is a resolved lifecycle target's name: its agent row's, else the entity's, else its key.
func LifecycleTargetName(resolved ResolvedLifecycle) string {
	name := resolved.Entity.Name
	if resolved.View != nil {
		name = &resolved.View.Name
	}
	return DisplayName(name, resolved.Entity.Key)
}

// ResolveLifecycle is the lifecycle resolver, answered by orchd: the agent, who holds it, and where
// it runs. It hands out no backend. A verb that acts on the agent asks orchd, which acts where it runs.
func ResolveLifecycle(ctx context.Context, services types.DaemonClient, target string) (ResolvedLifecycle, error) {
	return ReadRpc[ResolvedLifecycle](ctx, services, "resolve-lifecycle", map[string]any{"caller": identity.CallerCredential(os.Getenv), "target": target}, nil)
}

// ResolveLifecycleArgument validates and resolves the first target in a lifecycle invocation.
func ResolveLifecycleArgument(ctx context.Context, services types.DaemonClient, invocation cli.Invocation) (ResolvedLifecycle, error) {
	if len(invocation.Positional) == 0 || invocation.Positional[0] == "" {
		return ResolvedLifecycle{}, cli.UsageErrorFor(invocation.Command, invocation.Path, nil)
	}
	return ResolveLifecycle(ctx, services, invocation.Positional[0])
}

// ResolveOwnedLifecycle resolves a target and refuses a foreign holder unless the caller steals it.
func ResolveOwnedLifecycle(ctx context.Context, services types.DaemonClient, self CallerSelf, target string, steal bool) (ResolvedLifecycle, error) {
	resolved, err := ResolveLifecycle(ctx, services, target)
	if err != nil {
		return ResolvedLifecycle{}, err
	}
	if err := RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, steal); err != nil {
		return ResolvedLifecycle{}, err
	}
	return resolved, nil
}

// OwnedAgentKeys returns the identity keys held by this orch, optionally limited to live agents.
func OwnedAgentKeys(ctx context.Context, services types.DaemonClient, live bool) ([]string, error) {
	owned, err := ReadRpc[wire.OwnedAgentsResult](ctx, services, "owned-agents", map[string]any{"caller": identity.CallerCredential(os.Getenv), "live": live}, nil)
	if err != nil {
		return nil, err
	}
	return owned.Keys, nil
}

// PlaceLabel is how a resolved agent is addressed in output: its pane handle here, else its key.
func PlaceLabel(resolved ResolvedLifecycle) string {
	kind, err := resolved.Place.Kind()
	if err == nil && kind == orchd.LifecyclePlaceKindHere {
		here, err := resolved.Place.AsHere()
		if err == nil {
			return shared.DescribeHandle(here.Handle)
		}
	}
	return resolved.Key
}

// ResolveOptions are the ways a resolution reaches past the caller's own fleet.
type ResolveOptions struct {
	All        bool
	CrossSpace bool
}

// RefuseForeignHolder refuses a target a live foreign holder owns, unless the caller passed --steal.
// It takes the resolved target's holder and whether the caller owns it.
func RefuseForeignHolder(self CallerSelf, target string, holder *string, callerOwns bool, override bool) error {
	if override {
		return RefuseNonOperatorOverride(self, "--steal")
	}
	if holder != nil && !callerOwns {
		return refusal.Die("Target \"" + target + "\" is owned by " + *holder + ". Use --steal to override.")
	}
	return nil
}

// ResolveEntity asks orchd to resolve one target for this caller.
func ResolveEntity(ctx context.Context, services types.DaemonClient, target string, options ResolveOptions) (ResolvedTarget, error) {
	params := map[string]any{"caller": identity.CallerCredential(os.Getenv), "target": target}
	if options.All {
		params["all"] = true
	}
	if options.CrossSpace {
		params["crossSpace"] = true
	}
	return ReadRpc[ResolvedTarget](ctx, services, "resolve-target", params, nil)
}

// ResolveOwnedOptions are the resolution options of ResolveOwnedTarget, and whether the caller overrides a holder.
type ResolveOwnedOptions struct {
	ResolveOptions
	Override bool
}

// ResolveOwnedTarget resolves, then refuses a target a live foreign holder owns unless the caller passed
// --steal. A steal or a space crossing is operator-only, refused before resolution so the message names the flag.
func ResolveOwnedTarget(ctx context.Context, services types.DaemonClient, self CallerSelf, target string, options ResolveOwnedOptions) (ResolvedTarget, error) {
	if options.CrossSpace {
		if err := RefuseNonOperatorOverride(self, "--space"); err != nil {
			return ResolvedTarget{}, err
		}
	}
	if options.Override {
		if err := RefuseNonOperatorOverride(self, "--steal"); err != nil {
			return ResolvedTarget{}, err
		}
	}
	resolved, err := ResolveEntity(ctx, services, target, options.ResolveOptions)
	if err != nil {
		return ResolvedTarget{}, err
	}
	if !options.Override {
		if err := RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, false); err != nil {
			return ResolvedTarget{}, err
		}
	}
	return resolved, nil
}
