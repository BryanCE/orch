package project

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

func TestTabLabelParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/spawn/tab-label.ts") {
		index := 0
		var values []float64
		switch c.Fn {
		case "tabWords":
			parity.Same(t, c, map[string][]string{
				"first":  {"elk", "snake", "otter", "fox", "wolf", "bear", "hawk", "owl", "lynx", "crow", "heron", "moose", "bison", "badger", "beaver", "raven", "falcon", "eagle", "gecko", "newt", "toad", "frog", "hare", "mole", "vole", "wren", "finch", "lark", "swan", "crane", "stork", "narwhal", "seal", "whale", "shark", "squid", "crab", "eel", "pike", "trout", "yak", "ibis", "puma", "tiger", "lion", "panda", "koala", "llama", "camel", "zebra"},
				"second": {"glacier", "tailwind", "ember", "canyon", "meadow", "river", "harbor", "summit", "tundra", "delta", "breeze", "thunder", "frost", "cinder", "drift", "dune", "fjord", "grove", "marsh", "mesa", "moss", "pebble", "prairie", "quartz", "rain", "reef", "ridge", "sleet", "spark", "spring", "storm", "stream", "sunrise", "tide", "timber", "valley", "vapor", "willow", "blizzard", "boulder", "cedar", "comet", "coral", "dawn", "dusk", "flint", "gale", "haze", "lagoon", "monsoon"},
			})
			continue
		case "TAB_LABEL_ATTEMPTS":
			parity.Same(t, c, tabLabelAttempts)
			continue
		case "RollTabLabel":
			values = parity.Arg[[]float64](t, c, 0)
		case "FreeTabLabel":
			values = parity.Arg[[]float64](t, c, 1)
		}
		random := func() float64 {
			if index >= len(values) {
				return 0
			}
			value := values[index]
			index++
			return value
		}
		switch c.Fn {
		case "RollTabLabel":
			parity.Same(t, c, rollTabLabel(random))
		case "FreeTabLabel":
			takenValues := parity.Arg[[]string](t, c, 0)
			taken := map[string]struct{}{}
			for _, label := range takenValues {
				taken[label] = struct{}{}
			}
			label, err := FreeTabLabel(taken, random)
			if err != nil {
				parity.SameError(t, c, err)
			} else {
				parity.Same(t, c, label)
			}
		case "LiveTabLabels":
			var views []struct {
				ID          string `json:"id"`
				Environment struct {
					Plexer string `json:"plexer"`
					Handle string `json:"handle"`
				} `json:"environment"`
			}
			if err := json.Unmarshal(c.Args[0], &views); err != nil {
				t.Fatal(err)
			}
			var presencePairs [][]json.RawMessage
			if err := json.Unmarshal(c.Args[1], &presencePairs); err != nil {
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
			var targetValues []struct {
				Handle     string                 `json:"handle"`
				GroupLabel orchd.Optional[string] `json:"groupLabel"`
			}
			if err := json.Unmarshal(c.Args[2], &targetValues); err != nil {
				t.Fatal(err)
			}
			goViews := make([]AgentView, len(views))
			for i, view := range views {
				goViews[i] = AgentView{ID: view.ID, Plexer: view.Environment.Plexer, Handle: view.Environment.Handle}
			}
			targets := make([]PlacementTarget, len(targetValues))
			for i, target := range targetValues {
				targets[i] = PlacementTarget{Handle: target.Handle, GroupLabel: target.GroupLabel}
			}
			// The recorder turns a Set into a sorted array.
			labels := make([]string, 0)
			for label := range LiveTabLabels("tmux", goViews, presence, targets) {
				labels = append(labels, label)
			}
			sort.Strings(labels)
			parity.Same(t, c, labels)
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}
