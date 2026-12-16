package server

import (
	"context"
	"path/filepath"

	"github.com/BryanCE/orch/packages/orch-go/internal/control/links"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// ReopenReplacedStore closes the connection to a replaced store so the next read opens the new file,
// and drops every bridge link so each bridge attaches again to the new rows.
func ReopenReplacedStore(ctx context.Context, held *links.Held, handle *store.Handle, orchDir types.OrchDir, logger types.Logger) error {
	if err := handle.Reopen(ctx); err != nil {
		return err
	}
	logger.Warn("store.replaced", orchlog.Text("path", filepath.Join(string(orchDir), orchd.StoreFilesDatabase)), orchlog.Int("bridgesDropped", int64(held.DropLinks())))
	return nil
}
