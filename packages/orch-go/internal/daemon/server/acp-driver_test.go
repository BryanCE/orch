package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// quietEvents is a SessionLinkEvents that ignores everything.
type quietEvents struct{}

func (quietEvents) OnTurnStarted(types.DeliveryId)        {}
func (quietEvents) OnEntries([]orchd.SessionViewEntry)    {}
func (quietEvents) OnTurnEnded(types.TurnOutcome, string) {}
func (quietEvents) OnAsk(types.SessionAsk) string         { return "" }
func (quietEvents) OnAsksSettled()                        {}
func (quietEvents) OnAskDropped(types.QuestionId)         {}
func (quietEvents) OnApplied(types.DeliveryId)            {}
func (quietEvents) OnOutcome(orchd.ControlOutcomeBody)    {}
func (quietEvents) OnError(error)                         {}
func (quietEvents) OnLoad()                               {}
func (quietEvents) OnReset(types.SessionId)               {}

// acpTestDriver builds a driver whose process facts are fixed.
func acpTestDriver(role types.AcpRole) server.AcpDriver {
	return server.AcpDriver{role: role, hooks: server.AcpProbeHooks{environ: func() []string { return []string{"KEEP=1", "OVERRIDE=process", "EMPTY=", "NOEQUALS"} }, getwd: func() (string, error) { return "/probe-cwd", nil }, manifest: func() (util.PackageManifest, error) { return util.PackageManifest{Name: "orch", Version: "9.9.9"}, nil }}}
}

func acpOpenContext(pipes types.PipesProvider, probeMs int64) types.SessionOpenContext {
	return types.SessionOpenContext{
		Pipes: pipes,
		Settings: func() types.GlobalSettings {
			return types.GlobalSettings{Timeouts: types.OrchSettingsTimeouts{ACPProbeMS: probeMs}}
		},
	}
}

func TestAcpDriverReportsItsRole(t *testing.T) {
	driver := server.NewAcpDriver(acpFakeRole{shares: true})
	if !driver.SharesSessions() {
		t.Error("SharesSessions = false, want the role's answer")
	}
	if driver.Terminal() != nil {
		t.Error("an ACP driver has a terminal")
	}
	if server.NewAcpDriver(acpFakeRole{}).SharesSessions() {
		t.Error("SharesSessions = true, want the role's answer")
	}
}

// checkAcpSpawnEnv fails the test unless the one spawn ran in /work with the process, call and role env.
func checkAcpSpawnEnv(t *testing.T, agent *acpFakeAgent) {
	t.Helper()
	spawns := agent.spawned()
	if len(spawns) != 1 || spawns[0].Cwd != "/work" || spawns[0].Env["FROM_ROLE"] != "r" || spawns[0].Env["FROM_CALL"] != "c" || spawns[0].Env["KEEP"] != "1" || spawns[0].Env["OVERRIDE"] != "call" {
		t.Fatalf("spawns = %+v, want /work with the process, call and role env", spawns)
	}
}

func TestAcpDriverConnectSpawnsAndOpensASession(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	agent.answer = agent.initializeAnswer(`{"sessionCapabilities":{"close":{}}}`)
	role := acpFakeRole{argv: []string{"agent", "--acp"}, env: map[string]string{"FROM_ROLE": "r"}}
	cwd, model := "/work", "deep"
	var opts types.BackendSpawnOpts
	opts.Cwd = cwd
	opts.Model = orchd.Some(model)
	connection, err := acpTestDriver(role).Connect(t.Context(), opts, map[string]string{"FROM_CALL": "c", "OVERRIDE": "call"}, acpOpenContext(pipes, 5000))
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	process := connection.Process()
	if process.Pid != 4242 || process.Shared {
		t.Errorf("process = %+v, want pid 4242, not shared", process)
	}
	checkAcpSpawnEnv(t, agent)
	held, err := connection.Open(t.Context(), types.SessionOpenNew{Cwd: "/work"}, quietEvents{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if held.SessionId != "s1" || held.Link == nil {
		t.Errorf("held = %+v, want session s1 with a link", held)
	}
	if !agent.seen("session/set_config_option") {
		t.Error("the spawn's model was not selected")
	}
	if err := held.Close(t.Context()); err != nil {
		t.Fatalf("held.Close: %v", err)
	}
	process.Release()
	process.Release()
	<-process.Exited
	if agent.killed() != 1 {
		t.Errorf("child killed %d times, want 1 for two releases", agent.killed())
	}
}

func TestAcpDriverConnectDefaultsTheWorkingDirectory(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	var opts types.BackendSpawnOpts
	connection, err := acpTestDriver(acpFakeRole{argv: []string{"agent"}}).Connect(t.Context(), opts, nil, acpOpenContext(pipes, 5000))
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	connection.Process().Release()
	if spawns := agent.spawned(); len(spawns) != 1 || spawns[0].Cwd != "/probe-cwd" {
		t.Errorf("spawns = %+v, want the process's directory", spawns)
	}
}

func TestAcpDriverOpenFailsForAnUnofferedModelAndClosesTheLink(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	agent.answer = agent.initializeAnswer(`{}`)
	model := "bogus"
	var opts types.BackendSpawnOpts
	opts.Model = orchd.Some(model)
	connection, err := acpTestDriver(acpFakeRole{argv: []string{"agent"}}).Connect(t.Context(), opts, nil, acpOpenContext(pipes, 5000))
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(connection.Process().Release)
	if _, err := connection.Open(t.Context(), types.SessionOpenNew{Cwd: "/work"}, quietEvents{}); err == nil {
		t.Fatal("Open selected a model the agent does not offer")
	}
}

func TestAcpDriverOpenSkipsAThinkingLevelTheAgentDoesNotOffer(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	agent.answer = agent.initializeAnswer(`{}`)
	level := types.ThinkingLevel("high")
	var opts types.BackendSpawnOpts
	opts.Thinking = orchd.Some(level)
	connection, err := acpTestDriver(acpFakeRole{argv: []string{"agent"}}).Connect(t.Context(), opts, nil, acpOpenContext(pipes, 5000))
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	t.Cleanup(connection.Process().Release)
	held, err := connection.Open(t.Context(), types.SessionOpenNew{Cwd: "/work"}, quietEvents{})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := held.Close(t.Context()); err != nil {
		t.Fatalf("held.Close: %v", err)
	}
}

func TestAcpDriverReopens(t *testing.T) {
	cases := []struct {
		name         string
		capabilities string
		silent       bool
		want         bool
	}{
		{"load", `{"loadSession":true}`, false, true},
		{"resume", `{"sessionCapabilities":{"resume":{}}}`, false, true},
		{"neither", `{}`, false, false},
		{"silent agent", `{}`, true, false},
	}
	for _, c := range cases {
		pipes, agent := newAcpFakePipes("")
		if !c.silent {
			agent.answer = agent.initializeAnswer(c.capabilities)
		}
		var settings types.OrchSettings
		settings.Timeouts.ACPProbeMS = 100
		got, err := acpTestDriver(acpFakeRole{argv: []string{"agent"}}).Reopens(t.Context(), pipes, settings)
		if err != nil || got != c.want {
			t.Errorf("%s: Reopens = %v, %v, want %v", c.name, got, err, c.want)
		}
	}
}

func TestAcpDriverProbeNamesTheAgent(t *testing.T) {
	pipes, agent := newAcpFakePipes("")
	agent.answer = agent.initializeAnswer(`{}`)
	identity, err := acpTestDriver(acpFakeRole{argv: []string{"agent", "--acp"}}).Probe(t.Context(), acpOpenContext(pipes, 5000))
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if identity.Name != "fake" || identity.Version != "0.1" {
		t.Errorf("identity = %+v, want fake 0.1", identity)
	}
}

func TestAcpDriverProbeFallsBackToTheCommandAndProtocol(t *testing.T) {
	pipes, agent := newAcpFakePipes(`{"protocolVersion":1}`)
	_ = agent
	identity, err := acpTestDriver(acpFakeRole{argv: []string{"agent", "--acp"}}).Probe(t.Context(), acpOpenContext(pipes, 5000))
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if identity.Name != "agent --acp" || identity.Version != "ACP protocol 1" {
		t.Errorf("identity = %+v, want the command and the protocol", identity)
	}
}

func TestAcpDriverProbeFailsWithoutAnAnswer(t *testing.T) {
	pipes, _ := newAcpFakePipes("")
	if _, err := acpTestDriver(acpFakeRole{argv: []string{"agent"}}).Probe(t.Context(), acpOpenContext(pipes, 50)); err == nil || err.Error() != "no ACP initialize reply within 50 ms" {
		t.Fatalf("Probe error = %v, want the timeout", err)
	}
}

func TestAcpOpenOf(t *testing.T) {
	if open, err := server.AcpOpenOf(types.SessionOpenNew{Cwd: "/a"}); err != nil || open.Kind() != "new" {
		t.Errorf("acpOpenOf(new) = %v, %v", open, err)
	}
	if open, err := server.AcpOpenOf(types.SessionOpenExisting{Cwd: "/a", SessionId: "s"}); err != nil || open.Kind() != "existing" {
		t.Errorf("acpOpenOf(existing) = %v, %v", open, err)
	}
	if _, err := server.AcpOpenOf(nil); err == nil {
		t.Error("acpOpenOf(nil) succeeded")
	}
}
