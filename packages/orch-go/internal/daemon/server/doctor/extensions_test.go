package doctor_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/buildstamp"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// TestCheckExtensionStalenessParity runs the same four cases as the TypeScript script. The TypeScript
// checkExtensionStaleness is async, so the script records a Promise and no result; the test checks the
// results the TypeScript source returns for each case. The agent the script registers runs under the
// script's own process, which has exited by now, so it is not alive and no hash counts as live.
func TestCheckExtensionStalenessParity(t *testing.T) {
	previousName, previousVersion := buildstamp.PackageName, buildstamp.PackageVersion
	t.Cleanup(func() { buildstamp.PackageName, buildstamp.PackageVersion = previousName, previousVersion })
	buildstamp.PackageName, buildstamp.PackageVersion = "@bryance/orch", "1.2.3"
	dir := t.TempDir()
	calls := parity.Calls(t, "scripts/parity/daemon/server/doctor/extensions.ts", dir)
	if len(calls) != 4 {
		t.Fatalf("the script recorded %d calls, want 4", len(calls))
	}
	const id, label = "extension-staleness", "Extension staleness"
	noLive := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusOk, Detail: "no live agents with extension hashes"}}
	badRoot := parity.Arg[string](t, calls[2], 0)
	want := []types.CheckResult{
		noLive,
		{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusWarn, Detail: "extension bundles are missing from the install; fix: npm install -g @bryance/orch"}},
		{CheckFinding: orchd.CheckFinding{Id: id, Label: label, Status: types.CheckStatusFail, Detail: filepath.Join(badRoot, "agents") + " is a file where the agents directory belongs; remove it so orch can create the agents directory"}},
		noLive,
	}
	for index, call := range calls {
		t.Run(call.Fn, func(t *testing.T) {
			orchDir := parity.Arg[string](t, call, 0)
			bundlePath := parity.Arg[string](t, call, 1)
			packageRoot := parity.Arg[string](t, call, 2)
			handle := storetest.Handle(t, orchDir)
			got, checkErr := doctor.CheckExtensionStaleness(context.Background(), types.OrchDir(orchDir), presence.NewBook(handle, types.OrchDir(orchDir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), packageRoot, bundlePath)
			if checkErr != nil {
				t.Fatal(checkErr)
			}
			if !reflect.DeepEqual(got, want[index]) {
				t.Errorf("call %d: got %+v, want %+v", index, got, want[index])
			}
		})
	}
}
