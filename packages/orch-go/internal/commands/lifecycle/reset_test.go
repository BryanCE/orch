package lifecycle_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/commands/lifecycle"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
)

func clearedFixture(handle, name, model string) lifecycle.ClearedTuning {
	return lifecycle.ClearedTuning{ClearedAgent: lifecycle.ClearedAgent{Key: "k-" + name, Handle: handle, Name: name}, Tuning: policy.Tuning{Model: model, Thinking: "high"}}
}

func TestResetResults(t *testing.T) {
	oneOutput, err := lifecycle.ResetResults([]lifecycle.ClearedTuning{clearedFixture("p1", "a", "pi/x")})
	if err != nil {
		t.Fatal(err)
	}
	one, err := json.Marshal(oneOutput)
	if err != nil || string(one) != `{"target":"p1","cleared":true,"ready":true}` {
		t.Errorf("one agent = %s, %v", one, err)
	}
	twoOutput, err := lifecycle.ResetResults([]lifecycle.ClearedTuning{clearedFixture("p1", "a", "pi/x"), clearedFixture("p2", "b", "pi/y")})
	if err != nil {
		t.Fatal(err)
	}
	two, err := json.Marshal(twoOutput)
	if err != nil || string(two) != `[{"target":"p1","cleared":true,"ready":true},{"target":"p2","cleared":true,"ready":true}]` {
		t.Errorf("two agents = %s, %v", two, err)
	}
	noneOutput, err := lifecycle.ResetResults(nil)
	if err != nil {
		t.Fatal(err)
	}
	none, err := json.Marshal(noneOutput)
	if err != nil || string(none) != `[]` {
		t.Errorf("no agents = %s, %v", none, err)
	}
}

func TestPinnedLine(t *testing.T) {
	got := lifecycle.PinnedLine(clearedFixture("p1", "alpha", "pi/x"))
	if got != "Pinned alpha to "+policy.ModelSpec("pi/x", orchd.Some("high"))+".\n" {
		t.Errorf("pinnedLine = %q", got)
	}
}

func TestPinTarget(t *testing.T) {
	target := lifecycle.PinTarget(clearedFixture("p1", "alpha", "pi/x"))
	if target.Key != "k-alpha" || target.Handle != "p1" || target.Name != "alpha" || target.Model != "pi/x" || string(target.Thinking) != "high" {
		t.Errorf("pinTarget = %+v", target)
	}
}
