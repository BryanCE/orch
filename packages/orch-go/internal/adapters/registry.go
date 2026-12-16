package adapters

import (
	"context"
	"fmt"
	"strings"
	"sync"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// allAdapters returns every registered agent adapter in registration order.
func allAdapters(packageRoot string, book *presence.Book) []types.AgentAdapter {
	return []types.AgentAdapter{
		newPiAdapter(packageRoot, book).declared(),
		newOmpAdapter(packageRoot, book).declared(),
		codexAdapterValue(),
		newClaudeAdapter(packageRoot, book).declared(),
		opencodeAdapterValue(),
	}
}

// WarmAdapterCatalogues starts every harness's registry query at once and waits for none of them.
// A harness whose warm-up fails is logged: nothing waits on it, and a spawn asks the harness again.
func WarmAdapterCatalogues(ctx context.Context, catalogue types.ModelCatalogue, packageRoot string, book *presence.Book, logger types.Logger) {
	for _, adapter := range allAdapters(packageRoot, book) {
		if adapter.ModelWarm != nil {
			warm := adapter.ModelWarm
			go func() {
				if err := warm.WarmModels(ctx, catalogue); err != nil {
					logger.Warn("models.warm-failed", orchlog.Err(err))
				}
			}()
		}
	}
}

// RefreshAdapterCatalogues discards every stored catalogue and asks the harnesses again, resolving once they have all answered.
func RefreshAdapterCatalogues(ctx context.Context, catalogue types.ModelCatalogue, packageRoot string, book *presence.Book) error {
	if err := catalogue.Forget(); err != nil {
		return err
	}
	adapters := allAdapters(packageRoot, book)
	errors := make([]error, len(adapters))
	var wait sync.WaitGroup
	for i := range adapters {
		if adapters[i].ModelWarm == nil {
			continue
		}
		wait.Add(1)
		go func(index int, warm types.ModelWarmRole) {
			defer wait.Done()
			errors[index] = warm.WarmModels(ctx, catalogue)
		}(i, adapters[i].ModelWarm)
	}
	wait.Wait()
	for _, err := range errors {
		if err != nil {
			return err
		}
	}
	return nil
}

// SyncAdapterSettingsFiles rewrites each enabled harness's file that the settings no longer match: the paths written.
func SyncAdapterSettingsFiles(orchDir types.OrchDir, settings types.OrchSettings, packageRoot string, book *presence.Book) ([]string, error) {
	writtenFiles := make([]string, 0)
	for _, id := range settings.Enabled.Adapters {
		adapter, found := GetAdapter(id, packageRoot, book)
		if !found || adapter.SettingsFile == nil {
			continue
		}
		written, err := adapter.SettingsFile.Sync(orchDir, settings)
		if err != nil {
			return nil, err
		}
		if written != nil {
			writtenFiles = append(writtenFiles, *written)
		}
	}
	return writtenFiles, nil
}

// GetAdapter finds an adapter by id.
func GetAdapter(id types.AdapterId, packageRoot string, book *presence.Book) (*types.AgentAdapter, bool) {
	for _, adapter := range allAdapters(packageRoot, book) {
		if adapter.Id == id {
			return &adapter, true
		}
	}
	return nil, false
}

// ResolveAdapter finds an adapter by id, returning an actionable error for unknown ids.
func ResolveAdapter(id types.AdapterId, packageRoot string, book *presence.Book) (types.AgentAdapter, error) {
	adapter, found := GetAdapter(id, packageRoot, book)
	if found {
		return *adapter, nil
	}
	ids := allAdapters(packageRoot, book)
	supported := make([]string, 0, len(ids))
	for _, candidate := range ids {
		supported = append(supported, string(candidate.Id))
	}
	return types.AgentAdapter{}, fmt.Errorf("Unknown adapter %q. Supported adapters: %s.", id, strings.Join(supported, ", "))
}
