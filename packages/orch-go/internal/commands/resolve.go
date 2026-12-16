package commands

// One target, resolved by orchd for this caller. The CLI never opens the store to find an agent.

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/identity"

	"github.com/BryanCE/orch/packages/orch-go/internal/cli"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ResolvedTarget is what orchd answers to resolve-target.
type ResolvedTarget = wire.ResolveTargetResult

// ResolvedLifecycle is what orchd answers to resolve-lifecycle.
type ResolvedLifecycle = wire.ResolveLifecycleResult

// TargetName is a resolved target's name: its agent row's, else the entity's, else its key.
func TargetName(resolved ResolvedTarget) string {
	name := resolved.Entity.Name
	if resolved.View != nil {
		name = orchd.Some(resolved.View.Name)
	}
	return shared.DisplayName(name, resolved.Entity.Key)
}

// LifecycleTargetName is a resolved lifecycle target's name: its agent row's, else the entity's, else its key.
func LifecycleTargetName(resolved ResolvedLifecycle) string {
	name := resolved.Entity.Name
	if resolved.View != nil {
		name = orchd.Some(resolved.View.Name)
	}
	return shared.DisplayName(name, resolved.Entity.Key)
}

// ResolveLifecycle is the lifecycle resolver, answered by orchd: the agent, who holds it, and where
// it runs. It hands out no backend. A verb that acts on the agent asks orchd, which acts where it runs.
func ResolveLifecycle(ctx context.Context, out *output.Output, services types.DaemonClient, target string) (ResolvedLifecycle, error) {
	return ReadRpc(ctx, out, services, wire.ResolveLifecycleCall(wire.ResolveLifecycleParams{Caller: identity.CallerCredential(services.Getenv), Target: target}), nil)
}

// ResolveLifecycleArgument validates and resolves the first target in a lifecycle invocation.
func ResolveLifecycleArgument(ctx context.Context, out *output.Output, services types.DaemonClient, invocation cli.Invocation) (ResolvedLifecycle, error) {
	if len(invocation.Positional) == 0 || invocation.Positional[0] == "" {
		return ResolvedLifecycle{}, cli.UsageErrorFor(invocation.Command, invocation.Path, "")
	}
	return ResolveLifecycle(ctx, out, services, invocation.Positional[0])
}

// ResolveOwnedLifecycle resolves a target and refuses a foreign holder unless the caller steals it.
func ResolveOwnedLifecycle(ctx context.Context, out *output.Output, services types.DaemonClient, self CallerSelf, target string, steal bool) (ResolvedLifecycle, error) {
	resolved, err := ResolveLifecycle(ctx, out, services, target)
	if err != nil {
		return ResolvedLifecycle{}, err
	}
	if err := RefuseForeignHolder(self, target, resolved.Holder, resolved.CallerOwns, steal); err != nil {
		return ResolvedLifecycle{}, err
	}
	return resolved, nil
}

// OwnedAgentKeys returns the identity keys held by this orch, optionally limited to live agents.
func OwnedAgentKeys(ctx context.Context, out *output.Output, services types.DaemonClient, live bool) ([]string, error) {
	owned, err := ReadRpc(ctx, out, services, wire.OwnedAgentsCall(wire.OwnedAgentsParams{Caller: identity.CallerCredential(services.Getenv), Live: live}), nil)
	if err != nil {
		return nil, err
	}
	return owned.Keys, nil
}

// PlaceLabel is how a resolved agent is addressed in output: its pane handle here, else its key.
func PlaceLabel(resolved ResolvedLifecycle) string {
	if variant, err := resolved.Place.Variant(); err == nil {
		switch here := variant.(type) {
		case orchd.LifecyclePlaceHere:
			return shared.DescribeHandle(here.Handle)
		case orchd.LifecyclePlaceHost:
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
func RefuseForeignHolder(self CallerSelf, target string, holder orchd.Optional[string], callerOwns bool, override bool) error {
	if override {
		return RefuseNonOperatorOverride(self, "--steal")
	}
	if holder.Set && !callerOwns {
		return refusal.Die("Target \"" + target + "\" is owned by " + holder.Value + ". Use --steal to override.")
	}
	return nil
}

// ResolveEntity asks orchd to resolve one target for this caller.
func ResolveEntity(ctx context.Context, out *output.Output, services types.DaemonClient, target string, options ResolveOptions) (ResolvedTarget, error) {
	params := wire.ResolveTargetParams{Caller: identity.CallerCredential(services.Getenv), Target: target}
	if options.All {
		params.All = orchd.Some(options.All)
	}
	if options.CrossSpace {
		params.CrossSpace = orchd.Some(options.CrossSpace)
	}
	return ReadRpc(ctx, out, services, wire.ResolveTargetCall(params), nil)
}

// ResolveOwnedOptions are the resolution options of ResolveOwnedTarget, and whether the caller overrides a holder.
type ResolveOwnedOptions struct {
	ResolveOptions
	Override bool
}

// ResolveOwnedTarget resolves, then refuses a target a live foreign holder owns unless the caller passed
// --steal. A steal or a space crossing is operator-only, refused before resolution so the message names the flag.
func ResolveOwnedTarget(ctx context.Context, out *output.Output, services types.DaemonClient, self CallerSelf, target string, options ResolveOwnedOptions) (ResolvedTarget, error) {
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
	resolved, err := ResolveEntity(ctx, out, services, target, options.ResolveOptions)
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
