package doctor

import (
	"context"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/bridge-bundles"
	daemonclient "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/store"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// shippedBundleHashes returns the hashes of the bridge bundles currently on disk.
func shippedBundleHashes(packageRoot, bundlePath string) (map[string]struct{}, []string) {
	paths := []string{bundlePath}
	if bundlePath == "" {
		paths = make([]string, 0, len(bridgebundles.ExtensionNames))
		for _, name := range bridgebundles.ExtensionNames {
			paths = append(paths, bridgebundles.ExtensionBundlePath(packageRoot, name))
		}
	}
	hashes := make(map[string]struct{}, len(paths))
	ordered := make([]string, 0, len(paths))
	for _, path := range paths {
		hash, err := daemonclient.ComputeCodeHash(path)
		if err == nil {
			if _, exists := hashes[hash]; !exists {
				hashes[hash] = struct{}{}
				ordered = append(ordered, hash)
			}
		}
	}
	return hashes, ordered
}

// CheckExtensionStaleness verifies each harness's orch hooks are installed and target this checkout's shim.
func CheckExtensionStaleness(ctx context.Context, orchDir types.OrchDir, db *store.Store, packageRoot, bundlePath string) (types.CheckResult, error) {
	id, label := "extension-staleness", "Extension staleness"
	if fault := presence.PresenceRootFault(orchDir); fault != nil {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusFail, Detail: *fault + "; remove it so orch can create the agents directory"}, nil
	}
	entries, err := presence.LoadPresence(ctx, db)
	if err != nil {
		return types.CheckResult{}, err
	}
	if len(entries) == 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "no live agents with extension hashes"}, nil
	}

	diskHashes, orderedHashes := shippedBundleHashes(packageRoot, bundlePath)
	if len(diskHashes) == 0 {
		manifest, err := util.PackageManifestAt(packageRoot)
		if err != nil {
			return types.CheckResult{}, err
		}
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn, Detail: "extension bundles are missing from the install; fix: " + util.ReinstallCommand(manifest.Name)}, nil
	}
	stale := make([]string, 0)
	liveWithHash := 0
	for _, entry := range entries {
		if entry.Liveness != orchd.LivenessAlive || entry.Status == nil || entry.Status.ExtensionHash == nil {
			continue
		}
		liveWithHash++
		if _, ok := diskHashes[*entry.Status.ExtensionHash]; !ok {
			stale = append(stale, entry.Key)
		}
	}
	if len(stale) > 0 {
		detail := "stale extension panes: "
		for index, name := range stale {
			if index > 0 {
				detail += ", "
			}
			detail += name
		}
		detail += "; hint: "
		for index, name := range stale {
			if index > 0 {
				detail += "; "
			}
			detail += "orch reload " + name
		}
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusWarn, Detail: detail}, nil
	}
	if liveWithHash == 0 {
		return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "no live agents with extension hashes"}, nil
	}
	return types.CheckResult{ID: id, Label: label, Status: types.CheckStatusOk, Detail: "all live extension hashes match a shipped bundle (" + strings.Join(orderedHashes, ", ") + ")"}, nil
}
