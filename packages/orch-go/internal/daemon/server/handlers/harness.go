// Harness questions only an adapter can answer: what each harness can run, and the files orch's
// settings build for it. The adapters run here, in orchd; the CLI asks and prints.
package handlers

import (
	"context"
	"sync"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// harnessCatalogue is what one harness reports it can run.
type harnessCatalogue = struct {
	Compaction bool                 `json:"compaction"`
	Error      *string              `json:"error"`
	Id         orchd.AdapterId      `json:"id"`
	Models     []orchd.HarnessModel `json:"models"`
	SignIn     *string              `json:"signIn"`
	Suggested  *string              `json:"suggested"`
}

// HarnessCatalogues answers what each named harness reports it can run, the model it suggests by
// default, and whether it takes a compaction point. A harness that warms its catalogue in the background
// is warmed first. One that cannot enumerate lists nothing rather than borrowing another harness's
// catalogue; one that fails says why.
func HarnessCatalogues(ctx context.Context, state *server.DaemonState, params wire.HarnessCataloguesParams, request types.RpcRequestContext) (wire.HarnessCataloguesResult, error) {
	if params.Host != nil {
		if err := RefuseChained(request, *params.Host); err != nil {
			return wire.HarnessCataloguesResult{}, err
		}
		hostLink, err := state.Hosts.Link(*params.Host)
		if err != nil {
			return wire.HarnessCataloguesResult{}, err
		}
		return link.Call[wire.HarnessCataloguesResult](ctx, hostLink, "harness-catalogues", wire.HarnessCataloguesParams{Harnesses: params.Harnesses, Host: nil}, 0)
	}
	logger := state.Services.Logger
	models := state.Services.Models
	catalogues := make([]harnessCatalogue, len(params.Harnesses))
	failures := make([]error, len(params.Harnesses))
	var group sync.WaitGroup
	for index, id := range params.Harnesses {
		group.Add(1)
		go func() {
			defer group.Done()
			adapter, err := adapters.ResolveAdapter(string(id), state.PackageRoot(), state.Store.Get())
			if err != nil {
				failures[index] = err
				return
			}
			var suggested *string
			if adapter.DefaultModel != nil {
				suggested = adapter.DefaultModel.DefaultModelString()
			}
			compaction := adapter.Compaction != nil
			signIn := adapter.Install.SignIn
			var warmed error
			if adapter.ModelWarm != nil {
				warmed = adapter.ModelWarm.WarmModels(ctx, models)
			}
			if warmed != nil {
				message := util.ErrorMessage(warmed)
				logger.Error("models.catalogue-failed", leaseLogFields(map[string]any{"adapter": id, "error": message}), nil)
				catalogues[index] = harnessCatalogue{Id: id, Models: []orchd.HarnessModel{}, Suggested: suggested, Compaction: compaction, SignIn: signIn, Error: &message}
				return
			}
			listed := []orchd.HarnessModel{}
			if adapter.Models != nil {
				listed = append(listed, adapter.Models.ListModels(models)...)
			}
			catalogues[index] = harnessCatalogue{Id: id, Models: listed, Suggested: suggested, Compaction: compaction, SignIn: signIn, Error: nil}
		}()
	}
	group.Wait()
	for _, failure := range failures {
		if failure != nil {
			return wire.HarnessCataloguesResult{}, failure
		}
	}
	return wire.HarnessCataloguesResult{Catalogues: catalogues}, nil
}

// RefreshCatalogues asks every harness again, for a model installed minutes ago.
func RefreshCatalogues(ctx context.Context, state *server.DaemonState, params wire.CatalogueRefreshParams, request types.RpcRequestContext) (wire.CatalogueRefreshResult, error) {
	if params.Host != nil {
		if err := RefuseChained(request, *params.Host); err != nil {
			return wire.CatalogueRefreshResult{}, err
		}
		hostLink, err := state.Hosts.Link(*params.Host)
		if err != nil {
			return wire.CatalogueRefreshResult{}, err
		}
		return link.Call[wire.CatalogueRefreshResult](ctx, hostLink, "catalogue-refresh", wire.CatalogueRefreshParams{Host: nil}, 0)
	}
	if err := adapters.RefreshAdapterCatalogues(ctx, state.Services.Models, state.PackageRoot(), state.Store.Get()); err != nil {
		return wire.CatalogueRefreshResult{}, err
	}
	return wire.CatalogueRefreshResult{Ok: true}, nil
}

// SyncHarnessFiles brings each enabled harness's file in step with settings.json as it is on disk now:
// the CLI calls this right after it wrote the file, before orchd's watcher has seen the edit.
func SyncHarnessFiles(ctx context.Context, state *server.DaemonState) (wire.HarnessFilesSyncResult, error) {
	state.Mu.Lock()
	watch := state.SettingsWatch
	state.Mu.Unlock()
	if watch == nil {
		if _, err := state.Services.Settings.Reload(); err != nil {
			return wire.HarnessFilesSyncResult{}, err
		}
	} else {
		watch.Reload()
	}
	settings, err := server.InstallSettings(ctx, state)
	if err != nil {
		return wire.HarnessFilesSyncResult{}, err
	}
	written := adapters.SyncAdapterSettingsFiles(state.Directory, settings, state.PackageRoot(), state.Store.Get())
	return wire.HarnessFilesSyncResult{Written: written}, nil
}
