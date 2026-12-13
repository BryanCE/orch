package commands

// What the CLI asks orchd about this machine: what each harness offers, which plexers are here,
// and how long to wait for an answer while settings.json may be absent or unreadable.

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/setup/composition"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// timeoutOf reads one key of the timeouts section of a settings value, as its JSON names it.
func timeoutOf(value any, key string) int64 {
	encoded, err := json.Marshal(value)
	if err != nil {
		return 0
	}
	var tree struct {
		Timeouts map[string]float64 `json:"timeouts"`
	}
	if json.Unmarshal(encoded, &tree) != nil {
		return 0
	}
	return int64(tree.Timeouts[key])
}

// TimeoutMs is a timeout from settings.json, or its default while setup has not written the file or
// doctor is reading a broken one: those two commands exist for exactly that state.
func TimeoutMs(services types.DaemonClient, key string) (ms int64) {
	defer func() {
		if recover() != nil {
			ms = timeoutOf(settings.SettingsDefaults(), key)
		}
	}()
	return timeoutOf(services.Settings.Effective(), key)
}

// stringSet is the members of a list as a set.
func stringSet[T comparable](items []T) map[T]struct{} {
	set := make(map[T]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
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
func SetupProbes(services types.DaemonClient, host *string) composition.SetupProbes {
	return composition.SetupProbes{
		Offers: func(ctx context.Context, harnesses []types.AdapterId) ([]composition.HarnessOffer, error) {
			timeout := TimeoutMs(services, "adapter_command_ms")
			answer, err := AskDaemon[wire.HarnessCataloguesResult](ctx, services, "harness-catalogues", map[string]any{"harnesses": append([]types.AdapterId{}, harnesses...), "host": host}, &timeout)
			if err != nil {
				return nil, err
			}
			return answer.Catalogues, nil
		},
		Plexers: func(ctx context.Context) (composition.PlexerProbe, error) {
			answer, err := AskDaemon[wire.PlexersAvailableResult](ctx, services, "plexers-available", nil, nil)
			if err != nil {
				return composition.PlexerProbe{}, err
			}
			return composition.PlexerProbe{Available: backendSet(answer.Plexers), Recommended: backendSet(answer.Recommended)}, nil
		},
	}
}

// JSONLine is one value as compact JSON and a newline, the way JSON.stringify writes it.
func JSONLine(value any) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "null\n"
	}
	return buffer.String()
}
