package server

import (
	"context"
	"encoding/json"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ReopenReplacedStore closes the connection to a replaced store so the next read opens the new file,
// and drops every bridge link so each bridge attaches again to the new rows.
func ReopenReplacedStore(ctx context.Context, handle *store.Handle, orchDir types.OrchDir, logger types.Logger) error {
	if err := handle.Reopen(ctx); err != nil {
		return err
	}
	path, err := json.Marshal(filepath.Join(string(orchDir), orchd.StoreFilesDatabase))
	if err != nil {
		return err
	}
	bridgesDropped, err := json.Marshal(links.DropLinks())
	if err != nil {
		return err
	}
	logger.Warn("store.replaced", map[string]types.LogValue{
		"path":           types.LogValue(path),
		"bridgesDropped": types.LogValue(bridgesDropped),
	}, nil)
	return nil
}
