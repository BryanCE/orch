package commands

// What the CLI asks orchd about this machine: what each harness offers, which plexers are here,
// and how long to wait for an answer while settings.json may be absent or unreadable.

import (
	"context"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// MachineMs is how long a question about this machine waits for orchd; Effective gives the default while settings.json is absent or unreadable.
func MachineMs(services types.DaemonClient) int64 {
	return services.Settings.Effective().Timeouts.MachineMs
}

// adapterCommandMs is how long orchd waits for a harness's own command.
func adapterCommandMs(services types.DaemonClient) int64 {
	return services.Settings.Effective().Timeouts.AdapterCommandMs
}

// backendSet is the members of a list of backend ids as a set of their names.
func backendSet(items []orchd.BackendId) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[string(item)] = struct{}{}
	}
	return set
}

// SetupProbes are the wizard's questions, answered by orchd, which runs the adapters and the plexers.
func SetupProbes(out *output.Output, services types.DaemonClient, host orchd.Optional[string]) composition.SetupProbes {
	return composition.SetupProbes{
		Offers: func(ctx context.Context, harnesses []types.AdapterId) ([]composition.HarnessOffer, error) {
			timeout := adapterCommandMs(services)
			answer, err := AskDaemon(ctx, out, services, wire.HarnessCataloguesCall(wire.HarnessCataloguesParams{Harnesses: append([]types.AdapterId{}, harnesses...), Host: host}), &timeout)
			if err != nil {
				return nil, err
			}
			return answer.Catalogues, nil
		},
		Plexers: func(ctx context.Context) (composition.PlexerProbe, error) {
			answer, err := AskDaemon(ctx, out, services, wire.PlexersAvailableCall(), nil)
			if err != nil {
				return composition.PlexerProbe{}, err
			}
			return composition.PlexerProbe{Available: backendSet(answer.Plexers), Recommended: backendSet(answer.Recommended)}, nil
		},
	}
}
