package server_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// acpFakeRole is an AcpRole that names a fixed command.
type acpFakeRole struct {
	argv   []string
	env    map[string]string
	shares bool
}

func (r acpFakeRole) Argv(types.SpawnOpts) []string         { return r.argv }
func (r acpFakeRole) Env(types.SpawnOpts) map[string]string { return r.env }
func (r acpFakeRole) SharesSessions() bool                  { return r.shares }
func (r acpFakeRole) Install() types.Prerequisite           { return types.Prerequisite{} }

// acpFakeAgent is the agent behind a fake pipes provider: it answers newline-delimited JSON-RPC.
type acpFakeAgent struct {
	// answer is the initialize result, or empty to never answer.
	answer string
	// agentInfo is the agentInfo member of the initialize result.
	agentInfo string

	mu      sync.Mutex
	methods []string
	spawns  []types.PipesSpawn
	kills   int
}

// acpFakePipes is a PipesProvider whose every program is the fake agent.
type acpFakePipes struct {
	agent *acpFakeAgent
}

func newAcpFakePipes(answer string) (*acpFakePipes, *acpFakeAgent) {
	agent := &acpFakeAgent{answer: answer, agentInfo: `{"name":"fake","version":"0.1"}`}
	return &acpFakePipes{agent: agent}, agent
}

// Spawn starts the fake agent on a pair of pipes.
func (p *acpFakePipes) Spawn(request types.PipesSpawn) types.PipesProcess {
	agentReads, clientWrites := io.Pipe()
	clientReads, agentWrites := io.Pipe()
	exited := make(chan types.PipesExit, 1)
	agent := p.agent
	agent.mu.Lock()
	agent.spawns = append(agent.spawns, request)
	agent.mu.Unlock()
	go agent.serve(agentReads, agentWrites)
	var killOnce sync.Once
	return types.PipesProcess{
		PID:      4242,
		Input:    clientWrites,
		Output:   clientReads,
		OnStderr: func(func(string)) {},
		Exited:   exited,
		Kill: func() error {
			var closeErr error
			killOnce.Do(func() {
				agent.mu.Lock()
				agent.kills++
				agent.mu.Unlock()
				closeErr = errors.Join(agentReads.Close(), agentWrites.Close())
				exited <- types.PipesExit{}
				close(exited)
			})
			return closeErr
		},
	}
}

func (a *acpFakeAgent) serve(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	var writeMu sync.Mutex
	for scanner.Scan() {
		var line struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if json.Unmarshal(scanner.Bytes(), &line) != nil || line.Method == "" {
			continue
		}
		a.mu.Lock()
		a.methods = append(a.methods, line.Method)
		a.mu.Unlock()
		if len(line.ID) == 0 {
			continue
		}
		var result string
		switch line.Method {
		case "initialize":
			if a.answer == "" {
				continue
			}
			result = a.answer
		case "session/new":
			result = `{"sessionId":"s1","configOptions":[{"id":"model","name":"Model","type":"select","category":"model","currentValue":"fast","options":[{"value":"fast","name":"Fast"},{"value":"deep","name":"Deep"}]}]}`
		case "session/set_config_option":
			result = `{"configOptions":[{"id":"model","name":"Model","type":"select","category":"model","currentValue":"deep","options":[{"value":"fast","name":"Fast"},{"value":"deep","name":"Deep"}]}]}`
		default:
			result = `{}`
		}
		writeMu.Lock()
		_, _ = fmt.Fprintf(out, `{"jsonrpc":"2.0","id":%s,"result":%s}`+"\n", line.ID, result)
		writeMu.Unlock()
	}
}

// initializeAnswer is an initialize result with the agent's info and capabilities.
func (a *acpFakeAgent) initializeAnswer(capabilities string) string {
	return fmt.Sprintf(`{"protocolVersion":1,"agentCapabilities":%s,"agentInfo":%s}`, capabilities, a.agentInfo)
}

func (a *acpFakeAgent) killed() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.kills
}

func (a *acpFakeAgent) spawned() []types.PipesSpawn {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]types.PipesSpawn(nil), a.spawns...)
}

func (a *acpFakeAgent) seen(method string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, seen := range a.methods {
		if seen == method {
			return true
		}
	}
	return false
}

func TestEnvironMap(t *testing.T) {
	env := server.EnvironMap([]string{"A=1", "B=x=y", "C=", "NOEQUALS", "A=2"})
	if got := *env["A"]; got != "2" {
		t.Errorf("A = %q, want the later entry 2", got)
	}
	if got := *env["B"]; got != "x=y" {
		t.Errorf("B = %q, want x=y", got)
	}
	if got := *env["C"]; got != "" {
		t.Errorf("C = %q, want empty", got)
	}
	if _, ok := env["NOEQUALS"]; ok {
		t.Error("an entry without = was kept")
	}
}

func TestProbeBindingAnswersAndKillsTheChild(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	agent.answer = agent.initializeAnswer(`{"loadSession":true}`)
	role := acpFakeRole{argv: []string{"agent", "--acp"}, env: map[string]string{"OVERRIDE": "role"}}
	probe, err := server.ProbeBindingWithHooks(t.Context(), pipes, role, 5000, server.AcpProbeHooks{environ: func() []string { return []string{"KEEP=1", "OVERRIDE=process", "EMPTY=", "NOEQUALS"} }, getwd: func() (string, error) { return "/probe-cwd", nil }, manifest: func() (util.PackageManifest, error) { return util.PackageManifest{Name: "orch", Version: "9.9.9"}, nil }})
	if err != nil {
		t.Fatalf("probeBinding: %v", err)
	}
	if !probe.Name.Set || probe.Name.Value != "fake" || !probe.Load || probe.Resume {
		t.Errorf("probe = %+v, want fake with load only", probe)
	}
	if agent.killed() != 1 {
		t.Errorf("child killed %d times, want 1", agent.killed())
	}
	spawns := agent.spawned()
	if len(spawns) != 1 {
		t.Fatalf("got %d spawns, want 1", len(spawns))
	}
	if strings.Join(spawns[0].Argv, " ") != "agent --acp" || spawns[0].Cwd != "/probe-cwd" {
		t.Errorf("spawn = %+v, want agent --acp in /probe-cwd", spawns[0])
	}
	if spawns[0].Env["KEEP"] != "1" || spawns[0].Env["OVERRIDE"] != "role" {
		t.Errorf("spawn env = %v, want the process env overridden by the role", spawns[0].Env)
	}
}

func TestProbeBindingTimesOut(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	_, err := server.ProbeBindingWithHooks(t.Context(), pipes, acpFakeRole{argv: []string{"agent"}}, 50, server.AcpProbeHooks{environ: func() []string { return []string{"KEEP=1", "OVERRIDE=process", "EMPTY=", "NOEQUALS"} }, getwd: func() (string, error) { return "/probe-cwd", nil }, manifest: func() (util.PackageManifest, error) { return util.PackageManifest{Name: "orch", Version: "9.9.9"}, nil }})
	if err == nil || err.Error() != "no ACP initialize reply within 50 ms" {
		t.Fatalf("error = %v, want the timeout", err)
	}
	if agent.killed() != 1 {
		t.Errorf("child killed %d times, want 1", agent.killed())
	}
}

func TestProbeBindingStopsWhenTheCallerGivesUp(t *testing.T) {
	pipes, _ := newAcpFakePipes("")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := server.ProbeBindingWithHooks(ctx, pipes, acpFakeRole{argv: []string{"agent"}}, 5000, server.AcpProbeHooks{environ: func() []string { return []string{"KEEP=1", "OVERRIDE=process", "EMPTY=", "NOEQUALS"} }, getwd: func() (string, error) { return "/probe-cwd", nil }, manifest: func() (util.PackageManifest, error) { return util.PackageManifest{Name: "orch", Version: "9.9.9"}, nil }}); err == nil || strings.Contains(err.Error(), "no ACP initialize reply") {
		t.Fatalf("error = %v, want the caller's cancellation", err)
	}
}

func TestProbeBindingReportsAFailedManifest(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	hooks := server.AcpProbeHooks{environ: func() []string { return []string{"KEEP=1", "OVERRIDE=process", "EMPTY=", "NOEQUALS"} }, getwd: func() (string, error) { return "/probe-cwd", nil }, manifest: func() (util.PackageManifest, error) { return util.PackageManifest{Name: "orch", Version: "9.9.9"}, nil }}
	hooks.manifest = func() (util.PackageManifest, error) { return util.PackageManifest{}, fmt.Errorf("no manifest") }
	if _, err := server.ProbeBindingWithHooks(t.Context(), pipes, acpFakeRole{argv: []string{"agent"}}, 50, hooks); err == nil || err.Error() != "no manifest" {
		t.Fatalf("error = %v, want the manifest failure", err)
	}
	if agent.killed() != 1 {
		t.Errorf("child killed %d times, want 1", agent.killed())
	}
}

func TestProbeBindingUsesTheProcessHooks(t *testing.T) {
	hooks := server.NewAcpDriver(acpFakeRole{argv: []string{"agent"}}).hooks
	if hooks.environ == nil || hooks.getwd == nil || hooks.manifest == nil {
		t.Fatalf("hooks = %+v, want every hook set", hooks)
	}
	if cwd, err := hooks.getwd(); err != nil || cwd == "" {
		t.Errorf("getwd = %q, %v", cwd, err)
	}
	pipes, agent := newAcpFakePipes("")
	_ = agent
	if _, err := server.ProbeBinding(t.Context(), pipes, acpFakeRole{argv: []string{"agent"}}, 20); err == nil {
		t.Error("ProbeBinding of a silent agent succeeded")
	}
}
