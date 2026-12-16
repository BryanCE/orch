package doctor

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	orchsettings "github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestIsolatedTurnsAnErrorIntoItsOwnFailure(t *testing.T) {
	ok := types.CheckResult{ID: "x", Label: "X", Status: types.CheckStatusOk, Detail: "fine"}
	if got := isolated("x", "X", func() (types.CheckResult, error) { return ok, nil }); !reflect.DeepEqual(got, ok) {
		t.Fatalf("a passing check changed: %+v", got)
	}
	got := isolated("x", "X", func() (types.CheckResult, error) { return types.CheckResult{}, errors.New("boom") })
	if got.Status != types.CheckStatusFail || got.Detail != "boom" || got.ID != "x" || got.Label != "X" {
		t.Fatalf("an error became %+v", got)
	}
	plainResult := isolated("x", "X", runnerPlain(func() types.CheckResult { return ok }))
	if !reflect.DeepEqual(plainResult, ok) {
		t.Fatalf("a plain check changed: %+v", plainResult)
	}
}

func TestSettingsDependentRunsTheCheckWhenNoKeyIsUnreadable(t *testing.T) {
	reg, err := orchsettings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	var seen *types.OrchSettings
	current := &types.OrchSettings{}
	got := settingsDependent(reg, types.OrchDir(t.TempDir()), current, "x", "X", func(settings *types.OrchSettings) (types.CheckResult, error) {
		seen = settings
		return types.CheckResult{ID: "x", Label: "X", Status: types.CheckStatusOk}, nil
	})
	if seen != current || got.Status != types.CheckStatusOk {
		t.Fatalf("check was not run with the settings: %+v", got)
	}
}

func TestReadDoctorSettingsReadsNoneWhenThereIsNoFile(t *testing.T) {
	reg, err := orchsettings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	handler := orchsettings.CreateSettingsHandler(reg, orchsettings.FileSettingsManager(reg, types.OrchDir(t.TempDir())), func(string) {})
	t.Cleanup(handler.Stop)
	read, err := readDoctorSettings(DoctorContext{settingsRegistry: reg, SettingsFor: handler.ForProject, Project: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if read.settings != nil || read.projectFile != nil || len(read.enabledAdapters) != 0 || len(read.enabledBackends) != 0 || read.configuredBackend.Set {
		t.Fatalf("read = %+v", read)
	}
}

func TestGlobalSettingsOfCarriesTheInstallKeys(t *testing.T) {
	current := types.OrchSettings{Runtime: "deno"}
	current.Fleet.CrossSpace = true
	current.Timeouts.ACPProbeMS = 77
	install := orchsettings.GlobalSettingsOf(current)
	if install.Runtime != "deno" || !install.Fleet.CrossSpace || install.Timeouts.ACPProbeMS != 77 {
		t.Fatalf("install = %+v", install)
	}
}

func TestDoctorAdaptersOfAnAdapterWithNoRoles(t *testing.T) {
	doctors := DoctorAdaptersOf([]types.AgentAdapter{{Id: "pi"}})
	if len(doctors) != 1 || doctors[0].ID != "pi" || doctors[0].Binding != nil || doctors[0].Server != nil {
		t.Fatalf("doctors = %+v", doctors)
	}
}

func TestApplyFixesAppliesEachFixInOrder(t *testing.T) {
	var order []string
	fix := func(name string) *types.FixDescriptor {
		return &types.FixDescriptor{Description: name, Apply: func() error { order = append(order, name); return nil }}
	}
	applied, err := ApplyFixes([]types.CheckResult{{ID: "a", Fix: fix("first")}, {ID: "b"}, {ID: "c", Fix: fix("second")}})
	if err != nil {
		t.Fatal(err)
	}
	if len(applied.Applied) != 2 || applied.Applied[0] != "first" || applied.Applied[1] != "second" || len(order) != 2 {
		t.Fatalf("applied = %+v, order = %v", applied, order)
	}
	empty, err := ApplyFixes(nil)
	if err != nil || len(empty.Applied) != 0 {
		t.Fatalf("nothing to fix: %+v %v", empty, err)
	}
	failing := &types.FixDescriptor{Description: "bad", Apply: func() error { return errors.New("no") }}
	partial, err := ApplyFixes([]types.CheckResult{{ID: "a", Fix: fix("first")}, {ID: "b", Fix: failing}})
	if err == nil || len(partial.Applied) != 1 {
		t.Fatalf("a failing fix: %+v %v", partial, err)
	}
}

func TestApplyFixesUntilSettledStopsWhenNothingNewIsFixable(t *testing.T) {
	destructive := true
	count := 0
	fixes := map[string]*types.FixDescriptor{
		"a": {Description: "fix a", Apply: func() error { count++; return nil }},
		"b": {Description: "fix b", Apply: func() error { count++; return nil }},
		"d": {Description: "fix d", Apply: func() error { count++; return nil }, Destructive: orchd.Some(destructive)},
	}
	rounds := 0
	rerun := func() ([]types.CheckResult, error) {
		rounds++
		return []types.CheckResult{{ID: "a", Fix: fixes["a"]}, {ID: "b", Fix: fixes["b"]}, {ID: "d", Fix: fixes["d"]}}, nil
	}
	settled, err := ApplyFixesUntilSettled([]types.CheckResult{{ID: "a", Fix: fixes["a"]}, {ID: "d", Fix: fixes["d"]}}, rerun)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || rounds != 2 || len(settled.Applied) != 2 || settled.Applied[0] != "fix a" || settled.Applied[1] != "fix b" {
		t.Fatalf("count = %d, rounds = %d, settled = %+v", count, rounds, settled)
	}
	rerunFails := func() ([]types.CheckResult, error) { return nil, errors.New("rerun failed") }
	if _, err := ApplyFixesUntilSettled([]types.CheckResult{{ID: "a", Fix: fixes["a"]}}, rerunFails); err == nil {
		t.Fatal("a failing rerun was swallowed")
	}
	untouched, err := ApplyFixesUntilSettled(nil, rerun)
	if err != nil || len(untouched.Applied) != 0 {
		t.Fatalf("nothing to fix: %+v %v", untouched, err)
	}
}

func TestRefreshStaleShimsRefreshesNothingWithoutSettings(t *testing.T) {
	if refreshed := RefreshStaleShims(types.OrchDir(t.TempDir()), nil, []string{"pi"}, nil, "", nil); len(refreshed) != 0 {
		t.Fatalf("refreshed = %v", refreshed)
	}
	if refreshed := RefreshStaleShims(types.OrchDir(t.TempDir()), nil, []string{"pi"}, &types.OrchSettings{}, "", nil); len(refreshed) != 0 {
		t.Fatalf("refreshed = %v", refreshed)
	}
}

func TestRunDoctorWithNoSettingsReportsEveryCheckItCanRun(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	handle := storetest.Handle(t, dir)
	db := handle.Get()
	none := func(string) *string { return nil }
	reg, err := orchsettings.LoadRegistry()
	if err != nil {
		t.Fatal(err)
	}
	handler := orchsettings.CreateSettingsHandler(reg, orchsettings.FileSettingsManager(reg, types.OrchDir(dir)), func(string) {})
	t.Cleanup(handler.Stop)
	services := DoctorContext{
		OrchDir: types.OrchDir(dir), settingsRegistry: reg, SettingsFor: handler.ForProject, Project: t.TempDir(), Store: db, Presence: presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(testprobe.Process{}, handle), func(error) {}), Backends: registry.NewRegistryOf(), Lookup: none, HostOS: "linux",
		Getenv: func(string) string { return "" }, TempDir: t.TempDir(), Home: t.TempDir(),
		Alive: func(int64) bool { return false }, Now: time.Now,
	}
	results, err := RunDoctor(ctx, processplace.NewLiveness(testprobe.Process{}, handle), services)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 2 || results[0].ID != "bins" || results[1].ID != "orch-install" {
		t.Fatalf("results = %+v", results)
	}
	for _, result := range results {
		if result.ID == "runtime" && (result.Status != types.CheckStatusSkip || result.Detail != "settings unavailable") {
			t.Fatalf("runtime = %+v", result)
		}
	}
}
