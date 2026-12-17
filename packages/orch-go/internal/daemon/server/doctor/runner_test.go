package doctor_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends/registry"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	testprobe "github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/processplace"
	"github.com/BryanCE/orch/packages/orch-go/internal/store/storetest"

	"github.com/BryanCE/orch/packages/orch-go/internal/presence"
	orchsettings "github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestIsolatedTurnsAnErrorIntoItsOwnFailure(t *testing.T) {
	ok := types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "x", Label: "X", Status: types.CheckStatusOk, Detail: "fine"}}
	if got := doctor.Isolated("x", "X", func() (types.CheckResult, error) { return ok, nil }); !reflect.DeepEqual(got, ok) {
		t.Fatalf("a passing check changed: %+v", got)
	}
	got := doctor.Isolated("x", "X", func() (types.CheckResult, error) { return types.CheckResult{}, errors.New("boom") })
	if got.Status != types.CheckStatusFail || got.Detail != "boom" || got.Id != "x" || got.Label != "X" {
		t.Fatalf("an error became %+v", got)
	}
	plainResult := doctor.Isolated("x", "X", doctor.RunnerPlain(func() types.CheckResult { return ok }))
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
	got := doctor.SettingsDependent(reg, types.OrchDir(t.TempDir()), current, "x", "X", func(settings *types.OrchSettings) (types.CheckResult, error) {
		seen = settings
		return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: "x", Label: "X", Status: types.CheckStatusOk}}, nil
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
	read, err := doctor.ReadDoctorSettings(doctor.WithSettingsRegistry(doctor.DoctorContext{SettingsFor: handler.ForProject, Project: t.TempDir()}, reg))
	if err != nil {
		t.Fatal(err)
	}
	if !doctor.DoctorSettingsRead(read).None() {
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
	doctors := doctor.DoctorAdaptersOf([]types.AgentAdapter{{Id: "pi"}})
	if len(doctors) != 1 || doctors[0].ID != "pi" || doctors[0].Binding != nil || doctors[0].Server != nil {
		t.Fatalf("doctors = %+v", doctors)
	}
}

// fixable is a check result whose fix applies apply.
func fixable(id, description string, destructive bool, apply func() error) types.CheckResult {
	fix := &orchd.CheckFix{Description: description}
	if destructive {
		fix.Destructive = orchd.Some(true)
	}
	return types.CheckResult{CheckFinding: orchd.CheckFinding{Id: id, Fix: fix}, Apply: apply}
}

func TestApplyFixesAppliesEachFixInOrder(t *testing.T) {
	var order []string
	fix := func(id, name string) types.CheckResult {
		return fixable(id, name, false, func() error { order = append(order, name); return nil })
	}
	applied, err := doctor.ApplyFixes([]types.CheckResult{fix("a", "first"), {CheckFinding: orchd.CheckFinding{Id: "b"}}, fix("c", "second")})
	if err != nil {
		t.Fatal(err)
	}
	if len(applied.Applied) != 2 || applied.Applied[0] != "first" || applied.Applied[1] != "second" || len(order) != 2 {
		t.Fatalf("applied = %+v, order = %v", applied, order)
	}
	empty, err := doctor.ApplyFixes(nil)
	if err != nil || len(empty.Applied) != 0 {
		t.Fatalf("nothing to fix: %+v %v", empty, err)
	}
	failing := fixable("b", "bad", false, func() error { return errors.New("no") })
	partial, err := doctor.ApplyFixes([]types.CheckResult{fix("a", "first"), failing})
	if err == nil || len(partial.Applied) != 1 {
		t.Fatalf("a failing fix: %+v %v", partial, err)
	}
}

func TestApplyFixesUntilSettledStopsWhenNothingNewIsFixable(t *testing.T) {
	count := 0
	counted := func() error { count++; return nil }
	fixes := map[string]types.CheckResult{
		"a": fixable("a", "fix a", false, counted),
		"b": fixable("b", "fix b", false, counted),
		"d": fixable("d", "fix d", true, counted),
	}
	rounds := 0
	rerun := func() ([]types.CheckResult, error) {
		rounds++
		return []types.CheckResult{fixes["a"], fixes["b"], fixes["d"]}, nil
	}
	settled, err := doctor.ApplyFixesUntilSettled([]types.CheckResult{fixes["a"], fixes["d"]}, rerun)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || rounds != 2 || len(settled.Applied) != 2 || settled.Applied[0] != "fix a" || settled.Applied[1] != "fix b" {
		t.Fatalf("count = %d, rounds = %d, settled = %+v", count, rounds, settled)
	}
	rerunFails := func() ([]types.CheckResult, error) { return nil, errors.New("rerun failed") }
	if _, err := doctor.ApplyFixesUntilSettled([]types.CheckResult{fixes["a"]}, rerunFails); err == nil {
		t.Fatal("a failing rerun was swallowed")
	}
	untouched, err := doctor.ApplyFixesUntilSettled(nil, rerun)
	if err != nil || len(untouched.Applied) != 0 {
		t.Fatalf("nothing to fix: %+v %v", untouched, err)
	}
}

func TestRefreshStaleShimsRefreshesNothingWithoutSettings(t *testing.T) {
	if refreshed := doctor.RefreshStaleShims(context.Background(), types.OrchDir(t.TempDir()), nil, []string{"pi"}, nil, "", nil); len(refreshed) != 0 {
		t.Fatalf("refreshed = %v", refreshed)
	}
	if refreshed := doctor.RefreshStaleShims(context.Background(), types.OrchDir(t.TempDir()), nil, []string{"pi"}, &types.OrchSettings{}, "", nil); len(refreshed) != 0 {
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
	services := doctor.WithSettingsRegistry(doctor.DoctorContext{
		OrchDir: types.OrchDir(dir), SettingsFor: handler.ForProject, Project: t.TempDir(), Store: db, Presence: presence.NewBook(handle, types.OrchDir(dir), processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), func(error) {}), Backends: registry.NewRegistryOf(), Lookup: none, HostOS: "linux",
		Getenv: func(string) string { return "" }, Environ: func() []string { return nil }, TempDir: t.TempDir(), Home: t.TempDir(),
		Alive: func(int64) bool { return false }, Now: time.Now,
		CommandNames: func() ([]string, error) { return nil, nil },
	}, reg)
	results, err := doctor.RunDoctor(ctx, hoststest.Here(t), processplace.NewLiveness(hoststest.Here(t), testprobe.Process{}, handle), services)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 2 || results[0].Id != "bins" || results[1].Id != "orch-install" {
		t.Fatalf("results = %+v", results)
	}
	for _, result := range results {
		if result.Id == "runtime" && (result.Status != types.CheckStatusSkip || result.Detail != "settings unavailable") {
			t.Fatalf("runtime = %+v", result)
		}
	}
}
