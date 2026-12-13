package policy

import "github.com/BryanCE/orch/packages/orch-go/internal/orchd"

// ConcreteModel returns the resolved model a catalogue row runs, or its spec.
func ConcreteModel(model orchd.HarnessModel) string {
	if model.Resolved != nil {
		return *model.Resolved
	}
	return model.Spec
}

// WorkerPolicy is the worker policy with its launch compaction table.
type WorkerPolicy struct {
	InheritMcp      bool                      `json:"inheritMcp"`
	InheritSkills   bool                      `json:"inheritSkills"`
	BuiltinTools    bool                      `json:"builtinTools"`
	AllowTools      []string                  `json:"allowTools"`
	CompactAtTokens map[string]map[string]int `json:"compactAtTokens"`
	ReadOnly        any                       `json:"readOnly"`
}

// OfferedModels returns the models a harness offers now.
type OfferedModels map[string][]orchd.HarnessModel

func launchKeyed(points map[string]int, offered []orchd.HarnessModel) map[string]int {
	aliases := map[string]bool{}
	for _, model := range offered {
		if ConcreteModel(model) != model.Spec {
			aliases[model.Spec] = true
		}
	}
	out := map[string]int{}
	for model, tokens := range points {
		if !aliases[model] {
			out[model] = tokens
		}
	}
	for _, model := range offered {
		if tokens, ok := points[ConcreteModel(model)]; ok && aliases[model.Spec] {
			out[model.Spec] = tokens
		}
	}
	return out
}

// WithLaunchPoints keys each harness's points for the models it offers now.
func WithLaunchPoints(workers WorkerPolicy, offered OfferedModels) WorkerPolicy {
	table := map[string]map[string]int{}
	for harness, points := range workers.CompactAtTokens {
		models := offered[harness]
		table[harness] = launchKeyed(points, models)
	}
	workers.CompactAtTokens = table
	return workers
}
