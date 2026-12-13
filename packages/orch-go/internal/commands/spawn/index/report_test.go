package index

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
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

func TestStartupSignal(t *testing.T) {
	yes, no := true, false
	startup := func(signal string) *orchd.HarnessTraitsStartup {
		value := orchd.HarnessTraitsStartup(signal)
		return &value
	}
	bridge := startupSignal(orchd.HarnessTraits{Startup: startup("bridge")})
	if bridge == nil || !bridge(StatusWireRow{BridgeAttached: &yes}) || bridge(StatusWireRow{BridgeAttached: &no}) || bridge(StatusWireRow{}) {
		t.Error("a bridge harness is up exactly when its bridge is attached")
	}
	start := startupSignal(orchd.HarnessTraits{Startup: startup("start")})
	if start == nil || !start(StatusWireRow{}) || !start(StatusWireRow{StateFallback: no}) || start(StatusWireRow{StateFallback: yes}) {
		t.Error("a start harness is up exactly when its state is not a fallback")
	}
	if startupSignal(orchd.HarnessTraits{Startup: startup("none")}) != nil || startupSignal(orchd.HarnessTraits{}) != nil {
		t.Error("a harness with no start-up signal has no check")
	}
}

func TestUpKeys(t *testing.T) {
	always := func(StatusWireRow) bool { return true }
	if got := upKeys(nil, always); len(got) != 0 {
		t.Errorf("no answer is no keys, got %v", got)
	}
	answer := wire.StatusResult{Rows: []StatusWireRow{{Key: "a"}, {Key: "b"}}}
	got := upKeys(&answer, func(row StatusWireRow) bool { return row.Key == "b" })
	if len(got) != 1 || !got["b"] {
		t.Errorf("upKeys = %v", got)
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
