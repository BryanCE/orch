package adapters

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// AllAdapters returns every registered agent adapter in registration order.
func AllAdapters(packageRoot string, db *store.Store, book *presence.Book) []types.AgentAdapter {
	return []types.AgentAdapter{
		NewPiAdapter(packageRoot, db, book).Declared(),
		NewOmpAdapter(packageRoot, db, book).Declared(),
		CodexAdapterValue(),
		NewClaudeAdapter(packageRoot, db, book).Declared(),
		OpencodeAdapterValue(),
	}
}

// WarmAdapterCatalogues starts every harness's registry query at once and waits for none of them.
func WarmAdapterCatalogues(ctx context.Context, catalogue types.ModelCatalogue, packageRoot string, db *store.Store, book *presence.Book) {
	for _, adapter := range AllAdapters(packageRoot, db, book) {
		if adapter.ModelWarm != nil {
			warm := adapter.ModelWarm
			go func() { _ = warm.WarmModels(ctx, catalogue) }()
		}
	}
}

// RefreshAdapterCatalogues discards every stored catalogue and asks the harnesses again, resolving once they have all answered.
func RefreshAdapterCatalogues(ctx context.Context, catalogue types.ModelCatalogue, packageRoot string, db *store.Store, book *presence.Book) error {
	catalogue.Forget()
	adapters := AllAdapters(packageRoot, db, book)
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
func SyncAdapterSettingsFiles(orchDir types.OrchDir, settings types.OrchSettings, packageRoot string, db *store.Store, book *presence.Book) ([]string, error) {
	writtenFiles := make([]string, 0)
	for _, id := range settings.Enabled.Adapters {
		adapter, found := GetAdapter(id, packageRoot, db, book)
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
func GetAdapter(id types.AdapterId, packageRoot string, db *store.Store, book *presence.Book) (*types.AgentAdapter, bool) {
	for _, adapter := range AllAdapters(packageRoot, db, book) {
		if adapter.Id == id {
			return &adapter, true
		}
	}
	return nil, false
}

// ResolveAdapter finds an adapter by id, returning an actionable error for unknown ids.
func ResolveAdapter(id types.AdapterId, packageRoot string, db *store.Store, book *presence.Book) (types.AgentAdapter, error) {
	adapter, found := GetAdapter(id, packageRoot, db, book)
	if found {
		return *adapter, nil
	}
	ids := AllAdapters(packageRoot, db, book)
	supported := make([]string, 0, len(ids))
	for _, candidate := range ids {
		supported = append(supported, string(candidate.Id))
	}
	return types.AgentAdapter{}, fmt.Errorf("Unknown adapter %q. Supported adapters: %s.", id, strings.Join(supported, ", "))
}
