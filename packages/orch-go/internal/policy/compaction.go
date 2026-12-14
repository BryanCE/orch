package policy

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ConcreteModel returns the resolved model a catalogue row runs, or its spec.
func ConcreteModel(model orchd.HarnessModel) string {
	if model.Resolved != nil {
		return *model.Resolved
	}
	return model.Spec
}

// workerPolicy is the worker policy with its launch compaction table.
type workerPolicy = types.WorkerPolicy

// OfferedModels returns the models a harness offers now.
type OfferedModels map[string][]orchd.HarnessModel

func launchKeyed(points map[string]float64, offered []orchd.HarnessModel) map[string]float64 {
	aliases := map[string]bool{}
	for _, model := range offered {
		if ConcreteModel(model) != model.Spec {
			aliases[model.Spec] = true
		}
	}
	out := map[string]float64{}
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
func WithLaunchPoints(workers workerPolicy, offered OfferedModels) workerPolicy {
	table := map[string]map[string]float64{}
	for harness, points := range workers.CompactAtTokens {
		models := offered[harness]
		table[harness] = launchKeyed(points, models)
	}
	workers.CompactAtTokens = table
	return workers
}
