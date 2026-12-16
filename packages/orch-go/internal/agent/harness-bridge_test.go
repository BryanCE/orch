package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// bridgeContext is a harness context whose model, usage and compaction a test sets.
type bridgeContext struct {
	types.HarnessContext
	model    *types.HarnessResolvedModel
	usage    *types.HarnessContextUsage
	compacts []types.HarnessCompactOptions
}

func (c *bridgeContext) Model() *types.HarnessResolvedModel { return c.model }

func (c *bridgeContext) GetContextUsage() *types.HarnessContextUsage { return c.usage }

func (c *bridgeContext) Compact(options types.HarnessCompactOptions) {
	c.compacts = append(c.compacts, options)
}

// bridgeHarness is a harness that keeps the handlers registered on it.
type bridgeHarness struct {
	types.HarnessApi
	handlers map[string]types.HarnessEventHandler
}

func (h *bridgeHarness) On(event string, handler types.HarnessEventHandler) {
	h.handlers[event] = handler
}

// bridgeSettings is a settings manager that holds only effective settings.
type bridgeSettings struct {
	types.SettingsManager
	tuned orchd.TunedSettings
}

func (s bridgeSettings) Effective() orchd.TunedSettings { return s.tuned }

func TestHashExtensionFileKeepsTwelveHexOfSha256(t *testing.T) {
	file := filepath.Join(t.TempDir(), "extension.js")
	if err := os.WriteFile(file, []byte("export {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("export {}\n"))
	want := hex.EncodeToString(sum[:])[:12]
	got, err := hashExtensionFile(file)
	if err != nil || got != want {
		t.Fatalf("hash = %q, err = %v, want %q", got, err, want)
	}
	if _, err := hashExtensionFile(filepath.Join(t.TempDir(), "missing.js")); err == nil {
		t.Fatal("a missing file hashed")
	}
}

func TestCompactionSettingsReadsPointForHarnessAndModel(t *testing.T) {
	var tuned orchd.TunedSettings
	tuned.Workers.CompactAtTokens = map[string]map[string]int64{"pi": {"p/m": 1000}}
	settings := compactionSettings{settings: bridgeSettings{tuned: tuned}}
	if got := settings.CompactAtTokens("pi", "p/m"); !got.Set || got.Value != 1000 {
		t.Fatalf("point = %v", got)
	}
	if got := settings.CompactAtTokens("pi", "p/other"); got.Set {
		t.Fatalf("a model with no entry kept a point: %v", got.Value)
	}
	if got := settings.CompactAtTokens("omp", "p/m"); got.Set {
		t.Fatalf("a harness with no entry kept a point: %v", got.Value)
	}
}

func TestCompactionHarnessRegistersTurnEndAndCompacts(t *testing.T) {
	harness := &bridgeHarness{handlers: map[string]types.HarnessEventHandler{}}
	var tuned orchd.TunedSettings
	tuned.Workers.CompactAtTokens = map[string]map[string]int64{"pi": {"p/m": 100}}
	RegisterCompaction(compactionHarness{harness: harness}, "pi", compactionSettings{settings: bridgeSettings{tuned: tuned}}.CompactAtTokens)
	handler := harness.handlers["turn_end"]
	if handler == nil {
		t.Fatal("no turn_end handler")
	}
	tokens := 150.0
	ctx := &bridgeContext{model: &types.HarnessResolvedModel{Provider: "p", ID: "m"}, usage: &types.HarnessContextUsage{Tokens: orchd.Some(tokens)}}
	handler(json.RawMessage("{}"), ctx)
	if len(ctx.compacts) != 1 {
		t.Fatalf("compacts = %d", len(ctx.compacts))
	}
	handler(json.RawMessage("{}"), ctx)
	if len(ctx.compacts) != 1 {
		t.Fatal("a second request went out before the first settled")
	}
	ctx.compacts[0].OnComplete()
	handler(json.RawMessage("{}"), ctx)
	if len(ctx.compacts) != 2 {
		t.Fatalf("compacts after settle = %d", len(ctx.compacts))
	}
	ctx.compacts[1].OnError(os.ErrClosed)
	low := 10.0
	ctx.usage = &types.HarnessContextUsage{Tokens: orchd.Some(low)}
	handler(json.RawMessage("{}"), ctx)
	if len(ctx.compacts) != 2 {
		t.Fatal("usage under the point compacted")
	}
}

func TestCompactionContextReportsModelAndTokens(t *testing.T) {
	empty := compactionContext{ctx: &bridgeContext{}}
	if empty.Model() != nil || empty.Tokens().Set || !empty.Compact() {
		t.Fatal("a context with no model or usage reported one")
	}
	tokens := 7.0
	full := compactionContext{ctx: &bridgeContext{model: &types.HarnessResolvedModel{Provider: "p", ID: "m"}, usage: &types.HarnessContextUsage{Tokens: orchd.Some(tokens)}}}
	if model := full.Model(); model == nil || model.Provider != "p" || model.ID != "m" {
		t.Fatalf("model = %#v", model)
	}
	if got := full.Tokens(); !got.Set || got.Value != 7 {
		t.Fatalf("tokens = %v", got)
	}
}

func TestHarnessBridgeOwnKeyIsNilUntilIdentified(t *testing.T) {
	presence := createAgentPresence(presenceOptions{Logger: logtest.Discard{}})
	bridge := harnessBridge{presence: presence, worker: true}
	if bridge.OwnKey() != nil || !bridge.Worker() {
		t.Fatal("a bridge with no key reported one")
	}
	presence.State.Key = "agent-1"
	if key := bridge.OwnKey(); key == nil || *key != "agent-1" {
		t.Fatalf("key = %v", key)
	}
}
