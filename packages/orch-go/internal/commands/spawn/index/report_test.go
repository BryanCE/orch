package index_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/spawn/index"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

type taggedLogger struct{ agent string }

func (l *taggedLogger) SetLevel(types.LogLevel)                         {}
func (l *taggedLogger) Error(string, ...types.LogField)                 {}
func (l *taggedLogger) Warn(string, ...types.LogField)                  {}
func (l *taggedLogger) Info(string, ...types.LogField)                  {}
func (l *taggedLogger) Debug(string, ...types.LogField)                 {}
func (l *taggedLogger) Trace(string, ...types.LogField)                 {}
func (l *taggedLogger) ForCorrelation(types.CorrelationId) types.Logger { return l }
func (l *taggedLogger) ForAgent(agentID types.AgentId) types.Logger {
	return &taggedLogger{agent: string(agentID)}
}

func TestSpawnLogger(t *testing.T) {
	base := &taggedLogger{}
	var got *taggedLogger
	switch held := shared.AgentLogger(base, "abcdefghij").(type) {
	case *taggedLogger:
		got = held
	default:
		t.Fatal("a good id gets a tagged logger")
	}
	if got.agent != "abcdefghij" {
		t.Errorf("a good id gets its agent logger, got %q", got.agent)
	}
	if got := shared.AgentLogger(base, "not an id"); got != types.Logger(base) {
		t.Error("a malformed key keeps the plain logger")
	}
	if got := shared.AgentLogger(base, ""); got != types.Logger(base) {
		t.Error("an empty key keeps the plain logger")
	}
}

func TestConfirmAgentsCameUpWithoutStartupSignalWaitsForNoAgent(t *testing.T) {
	services := types.DaemonClient{Logger: &taggedLogger{}, Getenv: func(string) string { return "" }, Environ: func() []string { return nil }, Now: time.Now}
	up, known, err := index.ConfirmAgentsCameUp(context.Background(), output.New(&bytes.Buffer{}), services, orchd.HarnessTraits{Id: "pi"}, []index.SpawnedAgent{{Key: "a"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if known || up != nil {
		t.Errorf("a harness with no start-up signal is unknown and has no agents up, got known %v up %v", known, up)
	}
}

func TestRegisteredCount(t *testing.T) {
	agent := index.SpawnedAgent{Key: "a"}
	if got := index.RegisteredCount(nil); got == nil || *got != 0 {
		t.Errorf("an empty fleet registered 0, got %v", got)
	}
	known := []index.HarnessConfirmation{{Up: []index.SpawnedAgent{agent, agent}, Known: true}, {Up: []index.SpawnedAgent{agent}, Known: true}}
	if got := index.RegisteredCount(known); got == nil || *got != 3 {
		t.Errorf("registeredCount = %v", got)
	}
	unknown := append(known, index.HarnessConfirmation{Known: false})
	if got := index.RegisteredCount(unknown); got != nil {
		t.Errorf("a harness that cannot say makes the count unknown, got %v", *got)
	}
}

func TestCreatedAgents(t *testing.T) {
	branch := "orch/x"
	agents := []index.SpawnedAgent{{Key: "k", Handle: "h", Name: "n", Cwd: "/c", Branch: orchd.Some(branch)}}
	views := index.CreatedAgents(agents)
	if len(views) != 1 || views[0].Key != "k" || views[0].Handle != "h" || views[0].Name != "n" || views[0].Cwd != "/c" || !views[0].Branch.Set || views[0].Branch.Value != branch {
		t.Errorf("createdAgents = %+v", views)
	}
	if len(index.CreatedAgents(nil)) != 0 {
		t.Error("no agents is no views")
	}
	targets := index.PinTargets(agents, orchd.Optional[orchd.StartupSignal]{})
	if len(targets) != 1 || targets[0].Key != "k" || targets[0].Name != "n" {
		t.Errorf("pinTargets = %+v", targets)
	}
}

func TestReportShortfallReturnsExitStatus(t *testing.T) {
	if err := index.ReportShortfall(output.New(&bytes.Buffer{}), &taggedLogger{}, 2, 2); err != nil {
		t.Fatal(err)
	}
	var status commands.ExitStatus
	err := index.ReportShortfall(output.New(&bytes.Buffer{}), &taggedLogger{}, 3, 2)
	if !errors.As(err, &status) || status != commands.ExitStatus(orchd.ExitCodeFailure) {
		t.Fatalf("shortfall error = %v, want exit status %d", err, orchd.ExitCodeFailure)
	}
}

// servePinAnswers starts a fake orchd that answers agent-wait as reached says and set-model with an applied model.
func servePinAnswers(t *testing.T, reached bool) (types.DaemonClient, *clienttest.Fake) {
	t.Helper()
	restore := util.RunAs(filepath.Join(clienttest.Dir(t), "orch-go"))
	t.Cleanup(restore)
	dir, err := os.MkdirTemp("", "orch-pin-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	fake := clienttest.ServeRequests(t, dir, func(request string) clienttest.Reply {
		var req waitRequest
		if err := json.Unmarshal([]byte(request), &req); err != nil {
			return clienttest.Reply{Refused: true}
		}
		switch req.Method {
		case "daemon-status":
			return clienttest.Reply{Result: `{"pid":1,"startedAt":"","uptimeSec":0,"codeHash":"","socket":"","subsystems":{"workLoop":"running","livenessTick":"running","settingsWatch":"running"},"held":0}`}
		case "set-model":
			return clienttest.Reply{Result: `{"ok":true,"applied":"m"}`}
		default:
			return clienttest.Reply{Result: fmt.Sprintf(`{"reached":%t,"state":null}`, reached)}
		}
	})
	var settings types.OrchSettings
	settings.Timeouts.SpawnAttachMS = 5000
	settings.Daemon.RequestTimeoutMS = 5000
	settings.Links.ConnectTimeoutS = 1
	settings.Links.RequestTimeoutMS = 5000
	return types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: fixedSettings{settings: settings}, Logger: &taggedLogger{}, Getenv: func(string) string { return "" }, Environ: func() []string { return nil }, Now: time.Now}, fake
}

// requestMethods is the method of each request line the fake was sent, in order.
func requestMethods(t *testing.T, fake *clienttest.Fake) []string {
	t.Helper()
	methods := []string{}
	for _, line := range fake.Sent() {
		var req waitRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			t.Fatal(err)
		}
		methods = append(methods, req.Method)
	}
	return methods
}

func TestAgentCameUpHoldsUntilTheStartupSignal(t *testing.T) {
	services, fake := servePinAnswers(t, true)
	up, err := spawn.AgentCameUp(t.Context(), services, "agent-up", orchd.Bridge)
	if err != nil {
		t.Fatal(err)
	}
	if !up {
		t.Fatal("an agent that answers reached came up")
	}
	var wait waitRequest
	if err := json.Unmarshal([]byte(fake.Sent()[0]), &wait); err != nil {
		t.Fatal(err)
	}
	if got := string(wait.Params.Until); got != `{"kind":"up","startup":"bridge"}` {
		t.Errorf("agent-wait until = %s, want the bridge start-up signal", got)
	}
}

func TestPinModelsWaitsForTheAgentThenSetsItOnce(t *testing.T) {
	services, fake := servePinAnswers(t, true)
	startup := orchd.Bridge
	var warnings []string
	var buffer bytes.Buffer
	out := output.New(&buffer)
	warnings = spawn.PinModels(t.Context(), out, services, &taggedLogger{}, []spawn.ModelPin{{Key: "agent-up", Handle: "agent-up", Name: "agent-up", Model: "m", Thinking: "off", Startup: orchd.Some(startup)}})
	if buffer.String() != "" || len(warnings) != 0 {
		t.Fatalf("a pin that lands warns nothing: stdout %q, warnings %v", buffer.String(), warnings)
	}
	if got := requestMethods(t, fake); !slices.Equal(got, []string{"agent-wait", "set-model"}) {
		t.Errorf("requests = %v, want the wait then one set-model", got)
	}
}

func TestPinModelsAgentThatNeverComesUpReportsAndSetsNothing(t *testing.T) {
	services, fake := servePinAnswers(t, false)
	startup := orchd.Bridge
	var warnings []string
	warnings = spawn.PinModels(t.Context(), output.New(&bytes.Buffer{}), services, &taggedLogger{}, []spawn.ModelPin{{Key: "agent-stalled", Handle: "agent-stalled", Name: "agent-stalled", Model: "m", Thinking: "off", Startup: orchd.Some(startup)}})
	if len(warnings) != 1 || !strings.HasSuffix(warnings[0], "agent-stalled did not come up") {
		t.Errorf("warnings = %v, want the agent that did not come up", warnings)
	}
	if got := requestMethods(t, fake); !slices.Equal(got, []string{"agent-wait"}) {
		t.Errorf("requests = %v, want the wait alone", got)
	}
}

func TestPinModelsWithoutStartupSignalSetsAtOnce(t *testing.T) {
	services, fake := servePinAnswers(t, false)
	var warnings []string
	warnings = spawn.PinModels(t.Context(), output.New(&bytes.Buffer{}), services, &taggedLogger{}, []spawn.ModelPin{{Key: "agent-plain", Handle: "agent-plain", Name: "agent-plain", Model: "m", Thinking: "off"}})
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none", warnings)
	}
	if got := requestMethods(t, fake); !slices.Equal(got, []string{"set-model"}) {
		t.Errorf("requests = %v, want one set-model and no wait", got)
	}
}

func TestWriteNotes(t *testing.T) {
	index.WriteNotes(output.New(&bytes.Buffer{}), nil)
}

// headlessFleetJSON is the fleet orchd answers a headless launch of two pi agents with, on a bridge start-up signal.
const headlessFleetJSON = `{"outcome":"spawned","backend":"headless","headless":true,"host":null,"tab":null,"requested":2,` +
	`"agents":[{"key":"agent-up","handle":"agent-up","name":"agent-up","cwd":"/work","branch":null,"harness":"pi","model":"m","thinking":"off"},` +
	`{"key":"agent-stalled","handle":"agent-stalled","name":"agent-stalled","cwd":"/work","branch":null,"harness":"pi","model":"m","thinking":"off"}],` +
	`"panes":[],"harnesses":[{"id":"pi","startup":"bridge","takesModel":false}],"notes":[]}`

// waitRequest is the part of a request line the attach tests read: its method, and for agent-wait its target and until.
type waitRequest struct {
	Method string `json:"method"`
	Params struct {
		Target string          `json:"target"`
		Until  json.RawMessage `json:"until"`
	} `json:"params"`
}

// fixedSettings is a settings manager that holds the settings the test gives.
type fixedSettings struct {
	zeroSettings
	settings types.OrchSettings
}

// Current returns the settings the test gives.
func (f fixedSettings) Current() (types.OrchSettings, error) {
	return f.settings, nil
}

// replyReachingAgentUp answers an agent-wait: agent-up is reached, every other agent is not.
func replyReachingAgentUp(request string) clienttest.Reply {
	var wait waitRequest
	if err := json.Unmarshal([]byte(request), &wait); err != nil {
		return clienttest.Reply{Refused: true}
	}
	if wait.Params.Target == "agent-up" {
		return clienttest.Reply{Result: `{"reached":true,"state":null}`}
	}
	return clienttest.Reply{Result: `{"reached":false,"state":null}`}
}

// agentWaitTargets lists the target of each agent-wait sent, and fails the test for a wait that
// does not ask for the bridge start-up signal.
func agentWaitTargets(t *testing.T, sent []string) []string {
	targets := []string{}
	for _, line := range sent {
		var wait waitRequest
		if err := json.Unmarshal([]byte(line), &wait); err != nil {
			t.Fatal(err)
		}
		if wait.Method != "agent-wait" {
			continue
		}
		targets = append(targets, wait.Params.Target)
		if got := string(wait.Params.Until); got != `{"kind":"up","startup":"bridge"}` {
			t.Errorf("agent-wait until = %s, want the bridge start-up signal", got)
		}
	}
	return targets
}

// TestTwoAgentsOneReachedAndOneNotCountsTheOne has orchd reach one agent and not the other: the report counts the one
// reached, and holds one agent-wait for each agent until it comes up.
func TestTwoAgentsOneReachedAndOneNotCountsTheOne(t *testing.T) {
	dir := clienttest.Dir(t)
	fake := clienttest.ServeRequests(t, dir, replyReachingAgentUp)
	var settings types.OrchSettings
	settings.Timeouts.SpawnAttachMS = 5000
	settings.Daemon.RequestTimeoutMS = 5000
	settings.Links.ConnectTimeoutS = 1
	settings.Links.RequestTimeoutMS = 5000
	services := types.DaemonClient{OrchDir: types.OrchDir(dir), Settings: fixedSettings{settings: settings}, Getenv: func(string) string { return "" }, Environ: func() []string { return nil }, Now: time.Now, Logger: &taggedLogger{}}
	var spawned index.Spawned
	if err := json.Unmarshal([]byte(headlessFleetJSON), &spawned); err != nil {
		t.Fatal(err)
	}

	var buffer bytes.Buffer
	out := output.New(&buffer)
	reportErr := index.ReportHeadlessSpawn(t.Context(), out, services, spawn.SpawnRequest{JSON: true}, spawned)
	var status commands.ExitStatus
	if !errors.As(reportErr, &status) || status != commands.ExitStatus(orchd.ExitCodeFailure) {
		t.Fatalf("stalled fleet error = %v, want exit status %d", reportErr, orchd.ExitCodeFailure)
	}
	if !strings.Contains(buffer.String(), "STALLED agent-stalled  agent-stalled - never came up") {
		t.Fatalf("stalled output = %q", buffer.String())
	}

	targets := agentWaitTargets(t, fake.Sent())
	slices.Sort(targets)
	if !slices.Equal(targets, []string{"agent-stalled", "agent-up"}) {
		t.Errorf("agent-wait targets = %v, want one wait per agent", targets)
	}
}
