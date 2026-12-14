package processplace

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const deadPid = 2147483646

type fakeProcessProbe struct{}

func (fakeProcessProbe) IsAlive(int) bool                 { return false }
func (fakeProcessProbe) StartToken(int) (string, bool)    { return "", false }
func NewTestPlacer(probe func(host orchd.HostId, process orchd.HostedProcess) (bool, error)) *Placer {
	return NewPlacer(fakeProcessProbe{}, probe)
}

// The wire shapes the TypeScript places marshal to: each place carries its kind as a field, which the
// Go places carry as a method.
type hereWire struct {
	Kind  string          `json:"kind"`
	Agent types.HereAgent `json:"agent"`
}

type linkedAgentWire struct {
	Kind  string           `json:"kind"`
	Agent types.AgentId    `json:"agent"`
	Host  types.LinkedHost `json:"host"`
}

type unreachableAgentWire struct {
	Kind  string        `json:"kind"`
	Agent types.AgentId `json:"agent"`
	Host  orchd.HostId  `json:"host"`
}

type localProcessWire struct {
	Kind    string  `json:"kind"`
	Process pidWire `json:"process"`
}

type pidWire struct {
	Pid        int64   `json:"pid"`
	StartToken *string `json:"startToken"`
}

type linkedProcessWire struct {
	Kind    string              `json:"kind"`
	Host    types.LinkedHost    `json:"host"`
	Process orchd.HostedProcess `json:"process"`
}

type unreachableProcessWire struct {
	Kind    string              `json:"kind"`
	Process orchd.HostedProcess `json:"process"`
}

func agentPlaceWire(place types.AgentPlace) any {
	switch p := place.(type) {
	case types.HereAgentPlace:
		return hereWire{Kind: "here", Agent: p.Agent}
	case types.LinkedAgentPlace:
		return linkedAgentWire{Kind: "linked", Agent: p.Agent, Host: p.Host}
	case types.UnreachableAgentPlace:
		return unreachableAgentWire{Kind: "unreachable", Agent: p.Agent, Host: p.Host}
	}
	return place
}

func processPlaceWire(place types.ProcessPlace) any {
	switch p := place.(type) {
	case types.LocalProcessPlace:
		return localProcessWire{Kind: "local", Process: pidWire{Pid: p.Process.Pid, StartToken: p.Process.StartToken}}
	case types.LinkedProcessPlace:
		return linkedProcessWire{Kind: "linked", Host: p.Host, Process: p.Process}
	case types.UnreachableProcessPlace:
		return unreachableProcessWire{Kind: "unreachable", Process: p.Process}
	}
	return place
}

// agentPlaceArg is an agent place as the TypeScript call passed it, read back into the Go place it names.
type agentPlaceArg struct {
	Kind  string          `json:"kind"`
	Agent json.RawMessage `json:"agent"`
	Host  json.RawMessage `json:"host"`
}

func decodeAgentPlace(t *testing.T, call parity.Call) types.AgentPlace {
	t.Helper()
	raw := parity.Arg[agentPlaceArg](t, call, 0)
	switch raw.Kind {
	case "here":
		var agent types.HereAgent
		unmarshal(t, raw.Agent, &agent)
		return types.HereAgentPlace{Agent: agent}
	case "linked":
		var agent types.AgentId
		var host types.LinkedHost
		unmarshal(t, raw.Agent, &agent)
		unmarshal(t, raw.Host, &host)
		return types.LinkedAgentPlace{Agent: agent, Host: host}
	case "unreachable":
		var agent types.AgentId
		var host orchd.HostId
		unmarshal(t, raw.Agent, &agent)
		unmarshal(t, raw.Host, &host)
		return types.UnreachableAgentPlace{Agent: agent, Host: host}
	}
	t.Fatalf("%s: the agent place is of unknown kind %q", call.Fn, raw.Kind)
	return nil
}

// processPlaceArg is a process place as the TypeScript call passed it.
type processPlaceArg struct {
	Kind    string          `json:"kind"`
	Host    json.RawMessage `json:"host"`
	Process json.RawMessage `json:"process"`
}

func decodeProcessPlace(t *testing.T, call parity.Call, index int) types.ProcessPlace {
	t.Helper()
	raw := parity.Arg[processPlaceArg](t, call, index)
	switch raw.Kind {
	case "local":
		var process types.LocalProcess
		unmarshal(t, raw.Process, &process)
		return types.LocalProcessPlace{Process: process}
	case "linked":
		var host types.LinkedHost
		var process orchd.HostedProcess
		unmarshal(t, raw.Host, &host)
		unmarshal(t, raw.Process, &process)
		return types.LinkedProcessPlace{Host: host, Process: process}
	case "unreachable":
		var process orchd.HostedProcess
		unmarshal(t, raw.Process, &process)
		return types.UnreachableProcessPlace{Process: process}
	}
	t.Fatalf("%s: argument %d is a process place of unknown kind %q", call.Fn, index, raw.Kind)
	return nil
}

func unmarshal(t *testing.T, data json.RawMessage, into any) {
	t.Helper()
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

// sameOrError records a Go error the way the TypeScript call recorded its thrown error.
func sameOrError(t *testing.T, call parity.Call, got any, err error) {
	t.Helper()
	if err != nil {
		parity.Same(t, call, err)
		return
	}
	parity.Same(t, call, got)
}

func linkedOf(t *testing.T, ctx context.Context, s *store.Store) map[orchd.HostId]store.LinkedHost {
	t.Helper()
	linked, err := s.LinkedHosts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return linked
}

// checkCall runs the Go function a TypeScript call names, over the arguments that call recorded, and
// compares its result with what the TypeScript function returned.
func checkCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) {
	t.Helper()
	switch call.Fn {
	case "placeProcess":
		process := parity.Arg[orchd.HostedProcess](t, call, 0)
		place, err := PlaceProcess(process, linkedOf(t, ctx, s))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, processPlaceWire(place))
	case "processLiveness":
		process := parity.Arg[orchd.HostedProcess](t, call, 0)
		liveness, err := ProcessLiveness(fakeProcessProbe{}, process, linkedOf(t, ctx, s))
		sameOrError(t, call, liveness, err)
	case "placeAgent":
		id := parity.Arg[string](t, call, 0)
		place, err := PlaceAgent(ctx, s, id, linkedOf(t, ctx, s))
		sameOrError(t, call, agentPlaceWire(place), err)
	case "placeAgentIfAny":
		id := parity.Arg[string](t, call, 0)
		place, err := PlaceAgentIfAny(ctx, s, id, linkedOf(t, ctx, s))
		sameOrError(t, call, agentPlaceWire(place), err)
	case "hereAgentIfAny":
		id := parity.Arg[string](t, call, 0)
		here, err := HereAgentIfAny(ctx, s, id)
		sameOrError(t, call, here, err)
	case "hereAgents":
		ids := parity.Arg[[]string](t, call, 0)
		here, err := HereAgents(ctx, s, ids)
		sameOrError(t, call, here, err)
	case "placeHere":
		id := parity.Arg[string](t, call, 0)
		here, err := PlaceHere(ctx, s, id)
		sameOrError(t, call, here, err)
	case "recordedProcessIsLive":
		id := parity.Arg[string](t, call, 0)
		live, err := RecordedProcessIsLive(fakeProcessProbe{}, ctx, s, id, linkedOf(t, ctx, s))
		sameOrError(t, call, live, err)
	case "hereIsLive":
		agent := parity.Arg[types.HereAgent](t, call, 0)
		live, err := HereIsLive(fakeProcessProbe{}, ctx, s, agent)
		sameOrError(t, call, live, err)
	case "agentLiveness":
		place := decodeAgentPlace(t, call)
		liveness, err := AgentLiveness(fakeProcessProbe{}, ctx, s, place, linkedOf(t, ctx, s))
		sameOrError(t, call, liveness, err)
	case "placedLiveness":
		place := decodeAgentPlace(t, call)
		liveness, err := PlacedLiveness(fakeProcessProbe{}, ctx, s, place, nil, linkedOf(t, ctx, s))
		sameOrError(t, call, liveness, err)
	case "hereOrNull":
		place := decodeAgentPlace(t, call)
		parity.Same(t, call, HereOrNull(place))
	case "hostOfPlace":
		place := decodeAgentPlace(t, call)
		host, err := HostOfPlace(place)
		sameOrError(t, call, host, err)
	case "placeLocation":
		id := parity.Arg[string](t, call, 0)
		location := parity.Arg[types.AgentLocation](t, call, 1)
		place, err := PlaceLocation(id, location, linkedOf(t, ctx, s))
		sameOrError(t, call, agentPlaceWire(place), err)
	case "processIsLiveNow":
		place := decodeProcessPlace(t, call, 0)
		live, err := NewTestPlacer(nil).ProcessIsLiveNow(ctx, place)
		sameOrError(t, call, live, err)
	default:
		t.Fatalf("unknown parity call %q", call.Fn)
	}
}

func TestProcessPlaceParity(t *testing.T) {
	ctx := t.Context()
	tsDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/process-place.ts", tsDir)
	s, err := store.Open(ctx, tsDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range calls {
		checkCall(t, ctx, s, call)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	goDir := t.TempDir()
	goStore, err := store.Open(ctx, goDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	here, err := hosts.HostIdentity()
	if err != nil {
		t.Fatal(err)
	}
	hostB := orchd.HostIdentity{Id: "host-b", Name: "beta", Os: "linux"}
	hostZ := orchd.HostIdentity{Id: "host-z", Name: "zeta", Os: "linux"}
	if err := goStore.EnsureHarness(ctx, "claude", "claude", nil); err != nil {
		t.Fatal(err)
	}
	for _, agent := range []struct {
		id   string
		host orchd.HostIdentity
		cwd  string
		at   float64
	}{
		{"agent-here", here, "/work/here", 1},
		{"agent-b", hostB, "/work/b", 2},
		{"agent-z", hostZ, "/work/z", 3},
	} {
		if _, err := goStore.InsertAgent(ctx, types.AgentInput{ID: agent.id, HarnessID: "claude", Host: agent.host, Cwd: agent.cwd, Name: agentName(agent.id), CreatedAt: agent.at}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := goStore.BindHostName(ctx, "beta", hostB, 4); err != nil {
		t.Fatal(err)
	}
	hereAgent, err := PlaceHere(ctx, goStore, "agent-here")
	if err != nil {
		t.Fatal(err)
	}
	if err := goStore.RecordProcess(ctx, hereAgent, 5, types.ProcessInstance{Pid: deadPid, StartToken: nil}); err != nil {
		t.Fatal(err)
	}
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}

	goCalls := parity.Calls(t, "scripts/parity/process-place.ts", goDir, "--read-only")
	if len(goCalls) != len(calls) {
		t.Fatalf("Go store returned %d calls; TypeScript store returned %d", len(goCalls), len(calls))
	}
	for i := range calls {
		if calls[i].Fn != goCalls[i].Fn {
			t.Fatalf("call %d = %q, want %q", i, goCalls[i].Fn, calls[i].Fn)
		}
		parity.Same(t, calls[i], goCalls[i].Result)
	}
}

func TestPlacerLinkedProcessProbe(t *testing.T) {
	process := orchd.HostedProcess{Host: "host-b", Pid: 7}
	place := types.LinkedProcessPlace{Host: types.LinkedHost{ID: "host-b", Name: "beta"}, Process: process}
	placer := NewTestPlacer(nil)
	if live, err := placer.ProcessIsLiveNow(t.Context(), place); err != nil || live {
		t.Fatalf("with no probe: live = %v, err = %v", live, err)
	}

	var asked orchd.HostId
	placer = NewTestPlacer(func(host orchd.HostId, got orchd.HostedProcess) (bool, error) {
		asked = host
		return got.Pid == 7, nil
	})
	if live, err := placer.ProcessIsLiveNow(t.Context(), place); err != nil || !live || asked != "host-b" {
		t.Fatalf("with a probe: live = %v, err = %v, asked = %q", live, err, asked)
	}

	placer = NewTestPlacer(func(orchd.HostId, orchd.HostedProcess) (bool, error) {
		return false, errors.New("link down")
	})
	if _, err := placer.ProcessIsLiveNow(t.Context(), place); err == nil {
		t.Fatal("a probe error was dropped")
	}
}

func agentName(id string) string {
	switch id {
	case "agent-here":
		return "here"
	case "agent-b":
		return "b"
	}
	return "z"
}
