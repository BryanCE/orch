// Package registry selects the grant layer that guards an orch dir.
package registry

import (
	"context"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/grants"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/garm/terminal"
	"github.com/BryanCE/orch/packages/orch-go/internal/grants/orch"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// GuardOf returns the grant system for orchDir: garm while it holds a signer; otherwise orch's own grants.
func GuardOf(ctx context.Context, orchDir types.OrchDir, db *store.Store, settings types.GrantSettings, now func() time.Time, getenv func(string) string, environment []string, packageRoot, goos, goarch string, runner run.Runner) (ComposedGuard, error) {
	layer, err := db.SelectGrantLayer(ctx)
	if err != nil {
		return ComposedGuard{}, err
	}
	binary := terminal.GarmBinary(getenv, packageRoot, goos, goarch)
	garmPort := garm.GarmOf(orchDir, settings, binary, environment, runner)
	held, err := garm.HeldSigner(ctx, garmPort, layer != nil && *layer == types.GrantLayerGarm, binary)
	if err != nil {
		return ComposedGuard{}, err
	}
	var active types.GrantLayerGuard
	if held != nil {
		active = garm.GarmLayer(garmPort, *held)
	} else {
		active = orch.OrchGrants(ctx, db, settings, layer != nil && *layer == types.GrantLayerOrch, now)
	}
	return ComposedGuard{GrantLayerGuard: active, db: db, guard: garmPort, held: held, now: now}, nil
}

// GuardFor returns the grants of the host that asked for agent's work, when another host did; otherwise this host's own.
func GuardFor(ctx context.Context, orchDir types.OrchDir, db *store.Store, settings types.GrantSettings, agent types.AgentId, now func() time.Time, getenv func(string) string, environment []string, packageRoot, goos, goarch string, runner run.Runner) (types.Guard, error) {
	origin, err := db.OriginOf(ctx, agent)
	if err != nil {
		return nil, err
	}
	if origin == nil {
		guard, err := GuardOf(ctx, orchDir, db, settings, now, getenv, environment, packageRoot, goos, goarch, runner)
		if err != nil {
			return nil, err
		}
		return guard, nil
	}
	return grants.OriginGrants(ctx, db, origin.AskedBy, now), nil
}

// ComposedGuard is the active grant layer with the signer flow over garm and the store.
type ComposedGuard struct {
	types.GrantLayerGuard
	db    *store.Store
	guard garm.Garm
	held  *types.GrantSigner
	now   func() time.Time
}

func (g ComposedGuard) Pending(ctx context.Context) ([]orchd.GrantRequest, error) {
	requests, err := g.GrantLayerGuard.Pending(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]orchd.GrantRequest, 0, len(requests))
	for _, request := range requests {
		if !grants.IsLinkedRequest(request) {
			filtered = append(filtered, request)
		}
	}
	return filtered, nil
}

func (g ComposedGuard) SetSigning(ctx context.Context, to types.SigningChoice, key *orchd.EnrolledKey) (types.SigningStep, error) {
	if to == types.SigningChoice("orch") {
		if g.held != nil {
			step, err := g.guard.SetSigning(ctx, types.SigningChoice("off"), nil)
			if err != nil || step.State != "set" {
				return step, err
			}
		}
		if err := g.db.ChooseGrantLayer(ctx, types.GrantLayerOrch, g.now().UnixMilli()); err != nil {
			return types.SigningStep{}, err
		}
		return types.SigningStep{State: "set", Signing: &types.GrantSigning{Kind: types.SignerKind("orch")}}, nil
	}
	step, err := g.guard.SetSigning(ctx, to, key)
	if err != nil || step.State != "set" {
		return step, err
	}
	if step.Signing == nil || step.Signing.Kind == types.SignerKind("off") {
		return types.SigningStep{}, fmt.Errorf("garm set signing off when asked for %s", to)
	}
	if err := g.db.ChooseGrantLayer(ctx, types.GrantLayerGarm, g.now().UnixMilli()); err != nil {
		return types.SigningStep{}, err
	}
	return step, nil
}
