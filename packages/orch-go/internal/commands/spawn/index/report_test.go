package index

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type taggedLogger struct{ agent string }

func (l *taggedLogger) SetLevel(types.LogLevel)                                    {}
func (l *taggedLogger) Error(string, map[string]types.LogValue, *types.LogContext) {}
func (l *taggedLogger) Warn(string, map[string]types.LogValue, *types.LogContext)  {}
func (l *taggedLogger) Info(string, map[string]types.LogValue, *types.LogContext)  {}
func (l *taggedLogger) Debug(string, map[string]types.LogValue, *types.LogContext) {}
func (l *taggedLogger) Trace(string, map[string]types.LogValue, *types.LogContext) {}
func (l *taggedLogger) ForCorrelation(string) types.Logger                         { return l }
func (l *taggedLogger) ForAgent(agentID string) types.Logger                       { return &taggedLogger{agent: agentID} }

func TestSpawnLogger(t *testing.T) {
	base := &taggedLogger{}
	if got := spawnLogger(base, "abcdefghij").(*taggedLogger); got.agent != "abcdefghij" {
		t.Errorf("a good id gets its agent logger, got %q", got.agent)
	}
	if got := spawnLogger(base, "not an id"); got != types.Logger(base) {
		t.Error("a malformed key keeps the plain logger")
	}
	if got := spawnLogger(base, ""); got != types.Logger(base) {
		t.Error("an empty key keeps the plain logger")
	}
}

func TestUpUntilCarriesTheStartupSignal(t *testing.T) {
	until, err := upUntil(orchd.Bridge)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(until)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"kind":"up","startup":"bridge"}`; string(raw) != want {
		t.Errorf("upUntil marshals to %s, want %s", raw, want)
	}
}

func TestConfirmAgentsCameUpWithoutStartupSignalWaitsForNoAgent(t *testing.T) {
	services := types.DaemonClient{Logger: &taggedLogger{}}
	up, known, err := confirmAgentsCameUp(context.Background(), services, orchd.HarnessTraits{Id: "pi"}, []SpawnedAgent{{Key: "a"}}, false)
	if err != nil {
		t.Fatal(err)
	}
	if known || up != nil {
		t.Errorf("a harness with no start-up signal is unknown and has no agents up, got known %v up %v", known, up)
	}
}

func TestRegisteredCount(t *testing.T) {
	agent := SpawnedAgent{Key: "a"}
	if got := registeredCount(nil); got == nil || *got != 0 {
		t.Errorf("an empty fleet registered 0, got %v", got)
	}
	known := []HarnessConfirmation{{Up: []SpawnedAgent{agent, agent}, Known: true}, {Up: []SpawnedAgent{agent}, Known: true}}
	if got := registeredCount(known); got == nil || *got != 3 {
		t.Errorf("registeredCount = %v", got)
	}
	unknown := append(known, HarnessConfirmation{Known: false})
	if got := registeredCount(unknown); got != nil {
		t.Errorf("a harness that cannot say makes the count unknown, got %v", *got)
	}
}

func TestCreatedAgents(t *testing.T) {
	branch := "orch/x"
	agents := []SpawnedAgent{{Key: "k", Handle: "h", Name: "n", Cwd: "/c", Branch: &branch}}
	views := createdAgents(agents)
	if len(views) != 1 || views[0].Key != "k" || views[0].Handle != "h" || views[0].Name != "n" || views[0].Cwd != "/c" || views[0].Branch != &branch {
		t.Errorf("createdAgents = %+v", views)
	}
	if len(createdAgents(nil)) != 0 {
		t.Error("no agents is no views")
	}
	targets := pinTargets(agents)
	if len(targets) != 1 || targets[0].Key != "k" || targets[0].Name != "n" {
		t.Errorf("pinTargets = %+v", targets)
	}
}

func TestReportShortfallPlacedEnough(t *testing.T) {
	reportShortfall(&taggedLogger{}, 2, 2)
	reportShortfall(&taggedLogger{}, 2, 3)
}

func TestWriteNotes(t *testing.T) {
	WriteNotes(nil)
}
