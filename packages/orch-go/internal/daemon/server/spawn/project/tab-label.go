// Package project provides spawn project helpers.
package project

import (
	"fmt"
	"math"
)

// tabLabelAttempts is the number of rolls before a spawn with no free label gives up.
const tabLabelAttempts = 100

// rollTabLabel returns one <first>-<second>-<NN> label, as elk-glacier-01.
func rollTabLabel(random func() float64) string {
	firstWords := []string{"elk", "snake", "otter", "fox", "wolf", "bear", "hawk", "owl", "lynx", "crow", "heron", "moose", "bison", "badger", "beaver", "raven", "falcon", "eagle", "gecko", "newt", "toad", "frog", "hare", "mole", "vole", "wren", "finch", "lark", "swan", "crane", "stork", "narwhal", "seal", "whale", "shark", "squid", "crab", "eel", "pike", "trout", "yak", "ibis", "puma", "tiger", "lion", "panda", "koala", "llama", "camel", "zebra"}
	secondWords := []string{"glacier", "tailwind", "ember", "canyon", "meadow", "river", "harbor", "summit", "tundra", "delta", "breeze", "thunder", "frost", "cinder", "drift", "dune", "fjord", "grove", "marsh", "mesa", "moss", "pebble", "prairie", "quartz", "rain", "reef", "ridge", "sleet", "spark", "spring", "storm", "stream", "sunrise", "tide", "timber", "valley", "vapor", "willow", "blizzard", "boulder", "cedar", "comet", "coral", "dawn", "dusk", "flint", "gale", "haze", "lagoon", "monsoon"}
	first := firstWords[rollIndex(len(firstWords), random)]
	second := secondWords[rollIndex(len(secondWords), random)]
	return fmt.Sprintf("%s-%s-%02d", first, second, rollIndex(99, random)+1)
}

func rollIndex(size int, random func() float64) int {
	return min(int(math.Floor(random()*float64(size))), size-1)
}

// FreeTabLabel returns a rolled label no live tab carries, rerolled on a collision.
func FreeTabLabel(taken map[string]struct{}, random func() float64) (string, error) {
	for attempt := 0; attempt < tabLabelAttempts; attempt++ {
		label := rollTabLabel(random)
		if _, exists := taken[label]; !exists {
			return label, nil
		}
	}
	return "", fmt.Errorf("no free tab label after %d rolls; name one with --tab <tab>", tabLabelAttempts)
}

// LiveTabLabels returns labels of tabs on this plexer that hold an alive agent presence.
func LiveTabLabels(backend string, views []AgentView, presence map[string]string, targets []PlacementTarget) map[string]struct{} {
	handles := map[string]struct{}{}
	for _, view := range views {
		if view.Plexer == backend && presence[view.ID] != "dead" {
			handles[view.Handle] = struct{}{}
		}
	}
	labels := map[string]struct{}{}
	for _, target := range targets {
		if _, ok := handles[target.Handle]; ok && target.GroupLabel != nil {
			labels[*target.GroupLabel] = struct{}{}
		}
	}
	return labels
}

// AgentView contains the fleet fields needed to identify a live tab.
type AgentView struct {
	ID     string
	Handle string
	Plexer string
}

// PlacementTarget contains one plexer target's tab label.
type PlacementTarget struct {
	Handle     string
	GroupLabel *string
}
