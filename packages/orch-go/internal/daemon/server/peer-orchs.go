package server

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	selfid "github.com/BryanCE/orch/packages/orch-go/internal/identity/self"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy/authority"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// IsLeadingOrch is whether an agent is a harness session a human started: no spawner, or a raw terminal as its spawner.
func IsLeadingOrch(ctx context.Context, s *store.Store, row types.AgentRow) (bool, error) {
	if row.Kind != orchd.CallerKindSession {
		return false, nil
	}
	if !row.SpawnedBy.Set {
		return true, nil
	}
	spawner, err := s.AgentByID(ctx, types.AgentId(row.SpawnedBy.Value))
	if err != nil {
		return false, err
	}
	return spawner != nil && spawner.Kind == orchd.CallerKindOperator, nil
}

// joinsLeadingOrchs is whether both ends of a mail are leading orchs.
func joinsLeadingOrchs(ctx context.Context, s *store.Store, from, target string) (bool, error) {
	sender, err := s.AgentByID(ctx, types.AgentId(from))
	if err != nil || sender == nil {
		return false, err
	}
	recipient, err := s.AgentByID(ctx, types.AgentId(target))
	if err != nil || recipient == nil {
		return false, err
	}
	senderLeading, err := IsLeadingOrch(ctx, s, *sender)
	if err != nil || !senderLeading {
		return false, err
	}
	return IsLeadingOrch(ctx, s, *recipient)
}

// requirePaired returns an error unless the human paired these two leading orchs.
func requirePaired(ctx context.Context, s *store.Store, from, target string) error {
	paired, err := s.PairedOrchIDs(ctx, from)
	if err != nil {
		return err
	}
	for _, id := range paired {
		if id == target {
			return nil
		}
	}
	view, err := s.AgentView(ctx, types.AgentId(target))
	if err != nil {
		return err
	}
	name := target
	if view != nil {
		name = view.Name
	}
	return fmt.Errorf("%s is not paired with you. The human pairs two %ss from their own terminal with: orch orchs pair <orch> <orch>", name, policy.Term("orch"))
}

func leadingCallerID(ctx context.Context, thisHost hosts.Here, s *store.Store, credential orchd.Caller) (string, error) {
	self, err := selfid.SelfIdentityOf(ctx, thisHost, s, credential)
	if err != nil {
		return "", err
	}
	if self == nil {
		return "", fmt.Errorf("only a leading %s, a harness session a human started, may reach other %ss", policy.Term("orch"), policy.Term("orch"))
	}
	row, err := s.AgentByID(ctx, self.ID)
	if err != nil {
		return "", err
	}
	if row == nil {
		return "", fmt.Errorf("only a leading %s, a harness session a human started, may reach other %ss", policy.Term("orch"), policy.Term("orch"))
	}
	leading, err := IsLeadingOrch(ctx, s, *row)
	if err != nil {
		return "", err
	}
	if !leading {
		return "", fmt.Errorf("only a leading %s, a harness session a human started, may reach other %ss", policy.Term("orch"), policy.Term("orch"))
	}
	return string(self.ID), nil
}

func peerOrchOf(ctx context.Context, s *store.Store, id string) (*orchd.PeerOrch, error) {
	view, err := s.AgentView(ctx, types.AgentId(id))
	if err != nil || view == nil {
		return nil, err
	}
	cwd := view.Environment.Cwd
	project, err := authority.RepoRootOf(&cwd)
	if err != nil {
		return nil, err
	}
	projectPath := cwd
	if project.Set {
		projectPath = project.Value
	}
	return &orchd.PeerOrch{
		Id: id, Name: view.Name, Label: view.Label, Harness: view.HarnessId,
		Space: view.Environment.Space, Host: view.Environment.Host.Name,
		Cwd: cwd, Project: projectPath,
	}, nil
}

// PeerOrchs lists the live leading orchs a caller may see: every one for the operator, and the ones paired with it for a leading orch.
func PeerOrchs(ctx context.Context, thisHost hosts.Here, liveness *processplace.Liveness, s *store.Store, credential orchd.Caller) ([]orchd.PeerOrch, error) {
	kind, err := authority.CallerKindOf(ctx, thisHost, s, credential)
	if err != nil {
		return nil, err
	}
	var seen map[string]struct{}
	if kind != orchd.CallerKindOperator {
		seen, err = collectPairedOrchs(ctx, thisHost, s, credential)
		if err != nil {
			return nil, err
		}
	}
	rows, err := s.LiveAgents(ctx)
	if err != nil {
		return nil, err
	}
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		return nil, err
	}
	return shared.CollectNonNil(rows, func(row types.AgentRow) (*orchd.PeerOrch, error) {
		return findVisiblePeer(ctx, liveness, s, row, linked, seen)
	})
}

// collectPairedOrchs is the set of orch ids paired with the leading orch the caller speaks for.
func collectPairedOrchs(ctx context.Context, thisHost hosts.Here, s *store.Store, credential orchd.Caller) (map[string]struct{}, error) {
	id, err := leadingCallerID(ctx, thisHost, s, credential)
	if err != nil {
		return nil, err
	}
	ids, err := s.PairedOrchIDs(ctx, id)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(ids))
	for _, paired := range ids {
		seen[paired] = struct{}{}
	}
	return seen, nil
}

// findVisiblePeer returns the peer a live row is, or nil when the row is not a leading orch the caller may see.
// seen is nil when every leading orch is visible.
func findVisiblePeer(ctx context.Context, liveness *processplace.Liveness, s *store.Store, row types.AgentRow, linked map[orchd.HostId]store.LinkedHost, seen map[string]struct{}) (*orchd.PeerOrch, error) {
	leading, err := IsLeadingOrch(ctx, s, row)
	if err != nil {
		return nil, err
	}
	if !leading {
		return nil, nil
	}
	if seen != nil {
		if _, ok := seen[string(row.ID)]; !ok {
			return nil, nil
		}
	}
	live, err := liveness.AgentIsLive(ctx, row.ID, linked)
	if err != nil {
		return nil, err
	}
	if !live {
		return nil, nil
	}
	return peerOrchOf(ctx, s, string(row.ID))
}

func pairIDs(ids []string) ([2]string, error) {
	if len(ids) != 2 {
		return [2]string{}, errors.New("orchs must contain exactly two ids")
	}
	return [2]string{ids[0], ids[1]}, nil
}

func operatorPair(ctx context.Context, thisHost hosts.Here, s *store.Store, caller orchd.Caller, orchs []string, act string) (store.Pair, error) {
	if err := authority.RequireOperator(ctx, thisHost, s, caller, act); err != nil {
		return store.Pair{}, err
	}
	ids, err := pairIDs(orchs)
	if err != nil {
		return store.Pair{}, err
	}
	for _, id := range ids {
		row, err := s.AgentByID(ctx, types.AgentId(id))
		if err != nil {
			return store.Pair{}, err
		}
		if row == nil {
			return store.Pair{}, fmt.Errorf("%s is not a leading %s", id, policy.Term("orch"))
		}
		leading, err := IsLeadingOrch(ctx, s, *row)
		if err != nil {
			return store.Pair{}, err
		}
		if !leading {
			return store.Pair{}, fmt.Errorf("%s is not a leading %s", id, policy.Term("orch"))
		}
	}
	return store.OrchPair(ids[0], ids[1])
}

// PairOrchs pairs two leading orchs, so each may list and message the other.
func PairOrchs(ctx context.Context, thisHost hosts.Here, s *store.Store, params orchd.OrchPairRequest, now func() time.Time) (orchd.Ok, error) {
	pair, err := operatorPair(ctx, thisHost, s, params.Caller, params.Orchs, "orch orchs pair")
	if err != nil {
		return orchd.Ok{}, err
	}
	if err := s.InsertOrchPair(ctx, pair, now().UnixMilli()); err != nil {
		return orchd.Ok{}, err
	}
	return orchd.Ok{Ok: true}, nil
}

// UnpairOrchs parts two paired leading orchs.
func UnpairOrchs(ctx context.Context, thisHost hosts.Here, s *store.Store, params orchd.OrchPairRequest) (orchd.Ok, error) {
	pair, err := operatorPair(ctx, thisHost, s, params.Caller, params.Orchs, "orch orchs unpair")
	if err != nil {
		return orchd.Ok{}, err
	}
	deleted, err := s.DeleteOrchPair(ctx, pair)
	if err != nil {
		return orchd.Ok{}, err
	}
	if !deleted {
		ids, _ := pairIDs(params.Orchs)
		return orchd.Ok{}, fmt.Errorf("%s and %s are not paired", ids[0], ids[1])
	}
	return orchd.Ok{Ok: true}, nil
}
