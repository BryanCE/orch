package doctor

import (
	"context"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/adapters"
	daemonclient "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// shippedBundleHashes returns the hashes of the bridge bundles currently on disk.
func shippedBundleHashes(packageRoot, bundlePath string) (map[string]struct{}, []string) {
	paths := []string{bundlePath}
	if bundlePath == "" {
		paths = adapters.ExtensionBundlePaths(packageRoot)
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
func CheckExtensionStaleness(ctx context.Context, orchDir types.OrchDir, book *presence.Book, packageRoot, bundlePath string) (types.CheckResult, error) {
	id, label := "extension-staleness", "Extension staleness"
	if fault := presence.PresenceRootFault(orchDir); fault != nil {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: *fault + "; remove it so orch can create the agents directory"}}, nil
	}
	entries, err := book.LoadPresence(ctx)
	if err != nil {
		return types.CheckResult{}, err
	}
	if len(entries) == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "no live agents with extension hashes"}}, nil
	}

	diskHashes, orderedHashes := shippedBundleHashes(packageRoot, bundlePath)
	if len(diskHashes) == 0 {
		manifest, err := util.PackageManifestAt()
		if err != nil {
			return types.CheckResult{}, err
		}
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: "extension bundles are missing from the install; fix: " + util.ReinstallCommand(manifest.Name)}}, nil
	}
	stale, liveWithHash := staleExtensionAgents(entries, diskHashes)
	if len(stale) > 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: staleExtensionDetail(stale)}}, nil
	}
	if liveWithHash == 0 {
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "no live agents with extension hashes"}}, nil
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "all live extension hashes match a shipped bundle (" + strings.Join(orderedHashes, ", ") + ")"}}, nil
}

// staleExtensionAgents is each live agent whose extension hash matches no shipped bundle, and how many
// live agents report a hash at all.
func staleExtensionAgents(entries map[string]types.PresenceEntry, diskHashes map[string]struct{}) ([]string, int) {
	stale := make([]string, 0)
	liveWithHash := 0
	for _, entry := range entries {
		if entry.Liveness != orchd.LivenessAlive || entry.Status == nil || !entry.Status.ExtensionHash.Set {
			continue
		}
		liveWithHash++
		if _, ok := diskHashes[entry.Status.ExtensionHash.Value]; !ok {
			stale = append(stale, entry.Key)
		}
	}
	return stale, liveWithHash
}

// staleExtensionDetail names the stale agents and the reload that fixes each.
func staleExtensionDetail(stale []string) string {
	reloads := make([]string, 0, len(stale))
	for _, name := range stale {
		reloads = append(reloads, "orch reload "+name)
	}
	return "stale extension panes: " + strings.Join(stale, ", ") + "; hint: " + strings.Join(reloads, "; ")
}
