package project_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/spawn/project"
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestTabLabelParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/spawn/tab-label.ts") {
		checkTabLabelCall(t, c)
	}
}

// checkTabLabelCall checks one recorded call of the tab-label script against the Go function it names.
func checkTabLabelCall(t *testing.T, c parity.Call) {
	switch c.Fn {
	case "tabWords":
		parity.Same(t, c, map[string][]string{
			"first":  {"elk", "snake", "otter", "fox", "wolf", "bear", "hawk", "owl", "lynx", "crow", "heron", "moose", "bison", "badger", "beaver", "raven", "falcon", "eagle", "gecko", "newt", "toad", "frog", "hare", "mole", "vole", "wren", "finch", "lark", "swan", "crane", "stork", "narwhal", "seal", "whale", "shark", "squid", "crab", "eel", "pike", "trout", "yak", "ibis", "puma", "tiger", "lion", "panda", "koala", "llama", "camel", "zebra"},
			"second": {"glacier", "tailwind", "ember", "canyon", "meadow", "river", "harbor", "summit", "tundra", "delta", "breeze", "thunder", "frost", "cinder", "drift", "dune", "fjord", "grove", "marsh", "mesa", "moss", "pebble", "prairie", "quartz", "rain", "reef", "ridge", "sleet", "spark", "spring", "storm", "stream", "sunrise", "tide", "timber", "valley", "vapor", "willow", "blizzard", "boulder", "cedar", "comet", "coral", "dawn", "dusk", "flint", "gale", "haze", "lagoon", "monsoon"},
		})
	case "TAB_LABEL_ATTEMPTS":
		parity.Same(t, c, project.TabLabelAttempts)
	case "RollTabLabel":
		parity.Same(t, c, project.RollTabLabel(sequenceOf(parity.Arg[[]float64](t, c, 0))))
	case "FreeTabLabel":
		checkFreeTabLabel(t, c)
	case "LiveTabLabels":
		checkLiveTabLabels(t, c)
	default:
		t.Fatalf("unknown parity function %q", c.Fn)
	}
}

// sequenceOf returns a random source that yields values in order, then zero once they run out.
func sequenceOf(values []float64) func() float64 {
	index := 0
	return func() float64 {
		if index >= len(values) {
			return 0
		}
		value := values[index]
		index++
		return value
	}
}

// checkFreeTabLabel checks a project.FreeTabLabel call, whose random values are its second argument.
func checkFreeTabLabel(t *testing.T, c parity.Call) {
	random := sequenceOf(parity.Arg[[]float64](t, c, 1))
	taken := map[string]struct{}{}
	for _, label := range parity.Arg[[]string](t, c, 0) {
		taken[label] = struct{}{}
	}
	label, err := project.FreeTabLabel(taken, random)
	if err != nil {
		parity.SameError(t, c, err)
		return
	}
	parity.Same(t, c, label)
}

// checkLiveTabLabels checks a project.LiveTabLabels call, whose views, presence and targets arrive as JSON arguments.
func checkLiveTabLabels(t *testing.T, c parity.Call) {
	goViews := liveTabViewsOf(t, c.Args[0])
	presence := livenessByAgentID(t, c.Args[1])
	targets := placementTargetsOf(t, c.Args[2])
	// The recorder turns a Set into a sorted array.
	labels := make([]string, 0)
	for label := range project.LiveTabLabels("tmux", goViews, presence, targets) {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	parity.Same(t, c, labels)
}

// liveTabViewsOf decodes the agent views of a project.LiveTabLabels call.
func liveTabViewsOf(t *testing.T, raw json.RawMessage) []project.AgentView {
	var views []struct {
		ID          types.AgentId `json:"id"`
		Environment struct {
			Plexer string `json:"plexer"`
			Handle string `json:"handle"`
		} `json:"environment"`
	}
	if err := json.Unmarshal(raw, &views); err != nil {
		t.Fatal(err)
	}
	goViews := make([]project.AgentView, len(views))
	for i, view := range views {
		goViews[i] = project.AgentView{ID: view.ID, Plexer: view.Environment.Plexer, Handle: view.Environment.Handle}
	}
	return goViews
}

// livenessByAgentID decodes the presence pairs of a project.LiveTabLabels call into liveness by agent id.
func livenessByAgentID(t *testing.T, raw json.RawMessage) map[string]string {
	var presencePairs [][]json.RawMessage
	if err := json.Unmarshal(raw, &presencePairs); err != nil {
		t.Fatal(err)
	}
	presence := map[string]string{}
	for _, pair := range presencePairs {
		var id string
		var entry struct {
			Liveness string `json:"liveness"`
		}
		if err := json.Unmarshal(pair[0], &id); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(pair[1], &entry); err != nil {
			t.Fatal(err)
		}
		presence[id] = entry.Liveness
	}
	return presence
}

// placementTargetsOf decodes the placement targets of a project.LiveTabLabels call.
func placementTargetsOf(t *testing.T, raw json.RawMessage) []project.PlacementTarget {
	var targetValues []struct {
		Handle     string                 `json:"handle"`
		GroupLabel orchd.Optional[string] `json:"groupLabel"`
	}
	if err := json.Unmarshal(raw, &targetValues); err != nil {
		t.Fatal(err)
	}
	targets := make([]project.PlacementTarget, len(targetValues))
	for i, target := range targetValues {
		targets[i] = project.PlacementTarget{Handle: target.Handle, GroupLabel: target.GroupLabel}
	}
	return targets
}
