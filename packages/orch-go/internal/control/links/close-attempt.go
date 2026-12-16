package links

import (
	"context"
	"fmt"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity"
	"github.com/BryanCE/orch/packages/orch-go/internal/retry"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// closeTarget is one agent a close was asked to end, with everything needed to end it.
type closeTarget struct {
	Backend    types.Backend[types.BackendHandle] `json:"-"`
	Name       string                             `json:"name"`
	Handle     types.BackendHandle                `json:"handle"`
	Key        string                             `json:"key"`
	Recorded   RecordedHere                       `json:"recorded"`
	PlaceKnown bool                               `json:"placeKnown"`
}

// closeAttempt describes how one target was ended, or why it could not be.
type closeAttempt struct {
	Failure         string `json:"failure,omitempty"`
	Signalled       bool   `json:"signalled"`
	ClosedByBackend bool   `json:"closedByBackend"`
	AlreadyAbsent   bool   `json:"alreadyAbsent"`
}

// RecordedHere describes whether a recorded process runs here, elsewhere, or is absent.
type RecordedHere interface {
	RecordedHereKind() string
	isRecordedHere()
}
type noRecordedProcess struct{}

func (noRecordedProcess) RecordedHereKind() string { return "none" }
func (noRecordedProcess) isRecordedHere()          {}

type processRecordedHere struct{ Process types.LocalProcess }

func (processRecordedHere) RecordedHereKind() string { return "here" }
func (processRecordedHere) isRecordedHere()          {}

type processRecordedElsewhere struct{ HostName string }

func (processRecordedElsewhere) RecordedHereKind() string { return "elsewhere" }
func (processRecordedElsewhere) isRecordedHere()          {}

type closeRoute struct {
	kind     string
	placer   types.PlacementRole[types.BackendHandle]
	process  types.ProcessRole[types.BackendHandle]
	handle   types.BackendHandle
	recorded types.LocalProcess
}

// ExitTiming is how a close waits for a process to be gone: how often it looks again, and for how long.
type ExitTiming struct {
	ExitPollMs  int64
	CloseExitMs int64
}

func processRemains(ctx context.Context, role types.ProcessRole[types.BackendHandle], recorded types.LocalProcess, timing ExitTiming) (bool, error) {
	attempts := max(int64(1), (timing.CloseExitMs+timing.ExitPollMs-1)/timing.ExitPollMs)
	policy := types.RetryPolicy{Attempts: attempts, DelayMs: timing.ExitPollMs, Backoff: 1, Retryable: retry.EachError}
	result, err := retry.RetryingSync("await closed process", func() (bool, error) {
		state, err := role.State(ctx, recorded)
		if err != nil {
			return false, err
		}
		return state != types.ProcessStateAlive, nil
	}, policy, retry.Options[bool]{RetryOnResult: func(exited bool) bool { return !exited }})
	return !result, err
}

func closeByProcess(ctx context.Context, role types.ProcessRole[types.BackendHandle], recorded types.LocalProcess, timing ExitTiming) closeAttempt {
	if err := role.Kill(ctx, recorded, "SIGTERM"); err != nil {
		return closeAttempt{Failure: err.Error()}
	}
	remains, err := processRemains(ctx, role, recorded, timing)
	if err != nil {
		return closeAttempt{Failure: err.Error(), Signalled: true}
	}
	failure := ""
	if remains {
		failure = fmt.Sprintf("process %d is still running after SIGTERM", recorded.Pid)
	}
	return closeAttempt{Failure: failure, Signalled: true}
}

func closeByPane(ctx context.Context, placer types.PlacementRole[types.BackendHandle], handle types.BackendHandle) closeAttempt {
	if err := placer.Close(ctx, handle); err != nil {
		message := err.Error()
		if strings.Contains(message, "pane_not_found") {
			return closeAttempt{ClosedByBackend: true, AlreadyAbsent: true}
		}
		return closeAttempt{Failure: message}
	}
	return closeAttempt{ClosedByBackend: true}
}

func stillListed(ctx context.Context, target closeTarget) string {
	if target.Handle == nil || target.Backend == nil {
		return ""
	}
	inventory := target.Backend.Roles().PlacementInventory
	if inventory == nil || *inventory == nil {
		return ""
	}
	entries, err := (*inventory).List(ctx)
	if err != nil {
		return ""
	}
	handle := shared.DescribeHandle(fmt.Sprint(target.Handle))
	for _, entry := range entries {
		if shared.DescribeHandle(fmt.Sprint(entry.Handle)) == handle {
			return fmt.Sprintf("%s is still listed by %s after the close", handle, target.Backend.ID())
		}
	}
	return ""
}

func chooseCloseRoute(ctx context.Context, target closeTarget, placer *types.PlacementRole[types.BackendHandle]) (closeRoute, error) {
	if placer != nil && *placer != nil && target.PlaceKnown && target.Handle != nil {
		return closeRoute{kind: "pane", placer: *placer, handle: target.Handle}, nil
	}
	if target.Backend == nil {
		return closeRoute{kind: "none"}, nil
	}
	role := target.Backend.Process()
	if role == nil {
		return closeRoute{kind: "none"}, nil
	}
	switch here := target.Recorded.(type) {
	case processRecordedHere:
		state, err := role.State(ctx, here.Process)
		if err != nil {
			return closeRoute{}, err
		}
		if state != types.ProcessStateAlive {
			return closeRoute{kind: "none"}, nil
		}
		return closeRoute{kind: "process", process: role, recorded: here.Process}, nil
	default:
		return closeRoute{kind: "none"}, nil
	}
}

func takeCloseRoute(ctx context.Context, route closeRoute, timing ExitTiming) closeAttempt {
	switch route.kind {
	case "pane":
		return closeByPane(ctx, route.placer, route.handle)
	case "process":
		return closeByProcess(ctx, route.process, route.recorded, timing)
	default:
		return closeAttempt{}
	}
}

// AttemptClose ends one agent by the strongest means available, and says what happened.
func AttemptClose(ctx context.Context, target closeTarget, timing ExitTiming) (closeAttempt, error) {
	var placer *types.PlacementRole[types.BackendHandle]
	if target.Backend != nil {
		placer = target.Backend.Roles().Placement
	}
	route, err := chooseCloseRoute(ctx, target, placer)
	if err != nil {
		return closeAttempt{}, err
	}
	attempt := takeCloseRoute(ctx, route, timing)
	if attempt.Failure != "" || route.kind != "pane" || attempt.AlreadyAbsent {
		return attempt, nil
	}
	if lingering := stillListed(ctx, target); lingering != "" {
		attempt.Failure = lingering
	}
	return attempt, nil
}

func recordedHere(wire orchd.CloseTarget) (RecordedHere, error) {
	host, err := hosts.HostIdentity()
	if err != nil {
		return nil, err
	}
	if wire.Host.Id != host.Id {
		return processRecordedElsewhere{HostName: wire.Host.Name}, nil
	}
	if wire.Recorded == nil {
		return noRecordedProcess{}, nil
	}
	process, err := processidentity.LocalProcessOf(orchd.HostedProcess{Host: wire.Host.Id, Pid: wire.Recorded.Pid, StartToken: wire.Recorded.StartToken})
	if err != nil {
		return nil, err
	}
	if process == nil {
		return noRecordedProcess{}, nil
	}
	return processRecordedHere{Process: *process}, nil
}

// CloseTargetOf resolves a close target's backend and recorded process location.
func CloseTargetOf(backends *registry.Registry, wire orchd.CloseTarget) (closeTarget, error) {
	recorded, err := recordedHere(wire)
	if err != nil {
		return closeTarget{}, err
	}
	var backend types.Backend[types.BackendHandle]
	if wire.BackendId.Set {
		if found, known := backends.GetBackend(types.BackendId(wire.BackendId.Value)); known {
			backend = found
		}
	}
	var handle types.BackendHandle
	if wire.Handle.Set {
		handle = types.PlacedHandle(wire.Handle.Value)
	}
	return closeTarget{Key: wire.Key, Name: wire.Name, PlaceKnown: wire.PlaceKnown, Backend: backend, Handle: handle, Recorded: recorded}, nil
}
