package processplace_test

import (
	"context"
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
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

func (fakeProcessProbe) IsAlive(int) bool              { return false }
func (fakeProcessProbe) StartToken(int) (string, bool) { return "", false }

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
	Pid        int64                  `json:"pid"`
	StartToken orchd.Optional[string] `json:"startToken"`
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
		parity.SameError(t, call, err)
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
func checkCall(t *testing.T, ctx context.Context, s *store.Store, liveness *processplace.Liveness, call parity.Call) {
	t.Helper()
	if !checkPlacementCall(t, ctx, s, call) && !checkLivenessCall(t, ctx, s, liveness, call) {
		t.Fatalf("unknown parity call %q", call.Fn)
	}
}

// checkPlacementCall runs a placement call, the Go function a TypeScript placement call names, and compares it.
// It reports false for a call that is not a placement call.
func checkPlacementCall(t *testing.T, ctx context.Context, s *store.Store, call parity.Call) bool {
	t.Helper()
	switch call.Fn {
	case "placeProcess":
		process := parity.Arg[orchd.HostedProcess](t, call, 0)
		place, err := processplace.PlaceProcess(process, linkedOf(t, ctx, s))
		if err != nil {
			t.Fatal(err)
		}
		parity.Same(t, call, processPlaceWire(place))
	case "placeAgent":
		id := parity.Arg[string](t, call, 0)
		place, err := processplace.PlaceAgent(ctx, s, id, linkedOf(t, ctx, s))
		sameOrError(t, call, agentPlaceWire(place), err)
	case "placeAgentIfAny":
		id := parity.Arg[string](t, call, 0)
		place, err := processplace.PlaceAgentIfAny(ctx, s, id, linkedOf(t, ctx, s))
		sameOrError(t, call, agentPlaceWire(place), err)
	case "hereAgentIfAny":
		id := parity.Arg[string](t, call, 0)
		here, err := processplace.HereAgentIfAny(ctx, s, id)
		sameOrError(t, call, here, err)
	case "hereAgents":
		ids := parity.Arg[[]string](t, call, 0)
		here, err := processplace.HereAgents(ctx, s, ids)
		sameOrError(t, call, here, err)
	case "placeHere":
		id := parity.Arg[string](t, call, 0)
		here, err := processplace.PlaceHere(ctx, s, id)
		sameOrError(t, call, here, err)
	case "hereOrNull":
		place := decodeAgentPlace(t, call)
		parity.Same(t, call, processplace.HereOrNull(place))
	case "hostOfPlace":
		place := decodeAgentPlace(t, call)
		host, err := processplace.HostOfPlace(place)
		sameOrError(t, call, host, err)
	case "placeLocation":
		id := parity.Arg[string](t, call, 0)
		location := parity.Arg[types.AgentLocation](t, call, 1)
		place, err := processplace.PlaceLocation(id, location, linkedOf(t, ctx, s))
		sameOrError(t, call, agentPlaceWire(place), err)
	default:
		return false
	}
	return true
}

// checkLivenessCall runs a liveness call, the Go function a TypeScript liveness call names, and compares it.
// It reports false for a call that is not a liveness call.
func checkLivenessCall(t *testing.T, ctx context.Context, s *store.Store, liveness *processplace.Liveness, call parity.Call) bool {
	t.Helper()
	switch call.Fn {
	case "processLiveness":
		process := parity.Arg[orchd.HostedProcess](t, call, 0)
		liveness, err := liveness.Process(process, linkedOf(t, ctx, s))
		sameOrError(t, call, liveness, err)
	case "recordedProcessIsLive":
		id := parity.Arg[string](t, call, 0)
		live, err := liveness.AgentIsLive(ctx, types.AgentId(id), linkedOf(t, ctx, s))
		sameOrError(t, call, live, err)
	case "hereIsLive":
		agent := parity.Arg[types.HereAgent](t, call, 0)
		live, err := liveness.HereIsLive(ctx, agent)
		sameOrError(t, call, live, err)
	case "agentLiveness":
		place := decodeAgentPlace(t, call)
		liveness, err := liveness.Agent(ctx, place, linkedOf(t, ctx, s))
		sameOrError(t, call, liveness, err)
	case "placedLiveness":
		place := decodeAgentPlace(t, call)
		liveness, err := liveness.Placed(ctx, place, nil, linkedOf(t, ctx, s))
		sameOrError(t, call, liveness, err)
	default:
		return false
	}
	return true
}

// seedParityStore writes the agents, host binding and process the TypeScript parity script expects into a
// new Go store at dir, then closes it.
func seedParityStore(t *testing.T, ctx context.Context, dir string) {
	t.Helper()
	goStore, err := store.Open(ctx, dir, time.Second)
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
		id   types.AgentId
		host orchd.HostIdentity
		cwd  string
		at   float64
	}{
		{"agent-here", here, "/work/here", 1},
		{"agent-b", hostB, "/work/b", 2},
		{"agent-z", hostZ, "/work/z", 3},
	} {
		if _, err := goStore.InsertAgent(ctx, types.AgentInput{ID: agent.id, HarnessID: "claude", Host: agent.host, Cwd: agent.cwd, Name: agentName(string(agent.id)), CreatedAt: agent.at}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := goStore.BindHostName(ctx, "beta", hostB, 4); err != nil {
		t.Fatal(err)
	}
	hereAgent, err := processplace.PlaceHere(ctx, goStore, "agent-here")
	if err != nil {
		t.Fatal(err)
	}
	if err := goStore.RecordProcess(ctx, hereAgent, 5, types.ProcessInstance{Pid: deadPid}); err != nil {
		t.Fatal(err)
	}
	if err := goStore.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestProcessPlaceParity(t *testing.T) {
	ctx := t.Context()
	tsDir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/process-place.ts", tsDir)
	handle := storetest.Handle(t, tsDir)
	s := handle.Get()
	liveness := processplace.NewLiveness(fakeProcessProbe{}, handle)
	for _, call := range calls {
		checkCall(t, ctx, s, liveness, call)
	}
	goDir := t.TempDir()
	seedParityStore(t, ctx, goDir)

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

func agentName(id string) string {
	switch id {
	case "agent-here":
		return "here"
	case "agent-b":
		return "b"
	}
	return "z"
}
