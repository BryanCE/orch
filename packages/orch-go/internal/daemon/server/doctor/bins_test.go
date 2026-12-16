package doctor_test

import (
	"context"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/doctor"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/host"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestBinsParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/doctor/bins.ts") {
		switch c.Fn {
		case "CheckBins":
			parity.Same(t, c, doctor.CheckBins(parity.Arg[types.BinaryStatus](t, c, 0), parity.Arg[[]string](t, c, 1)))
		case "CheckSingleInstall":
			parity.Same(t, c, doctor.CheckSingleInstall(parity.Arg[[]string](t, c, 0)))
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}

type fakeBindingProbe struct {
	identity doctor.BindingIdentity
	err      error
	got      types.AcpRole
	timeout  int64
}

func (f *fakeBindingProbe) Probe(_ context.Context, binding types.AcpRole, timeout int64) (doctor.BindingIdentity, error) {
	f.got = binding
	f.timeout = timeout
	return f.identity, f.err
}

type fakeServerProbe struct {
	identity doctor.BindingIdentity
	err      error
	got      types.SessionOpenContext
}

func (f *fakeServerProbe) Probe(_ context.Context, value types.SessionOpenContext) (doctor.BindingIdentity, error) {
	f.got = value
	return f.identity, f.err
}

func TestBindingPrerequisites(t *testing.T) {
	prerequisites, err := doctor.CheckBindingPrerequisites([]doctor.DoctorAdapter{{ID: "a", Binding: &doctor.BindingDefinition{Argv: []string{"bind"}}}, {ID: "b", Binding: &doctor.BindingDefinition{Argv: []string{"bind"}}}}, func(string) *string { return nil })
	if err != nil || len(prerequisites) != 1 || prerequisites[0].Status != types.CheckStatusWarn {
		t.Fatalf("prerequisites %#v, err %v", prerequisites, err)
	}
	if _, err := doctor.CheckBindingPrerequisites([]doctor.DoctorAdapter{{ID: "bad", Binding: &doctor.BindingDefinition{}}}, func(string) *string { return nil }); err == nil || err.Error() != "bad declares an empty binding argv" {
		t.Fatalf("empty argv error %v", err)
	}
}

func TestBindingAnswers(t *testing.T) {
	found := "/usr/bin/bind"
	probe := &fakeBindingProbe{identity: doctor.BindingIdentity{ProtocolVersion: 1}}
	adapters := []doctor.DoctorAdapter{{ID: "one", Binding: &doctor.BindingDefinition{Argv: []string{"bind"}, Value: nil}}, {ID: "two", Binding: &doctor.BindingDefinition{Argv: []string{"bind"}, Value: nil}}}
	results, err := doctor.CheckBindingAnswers(context.Background(), adapters, probe, 2000, func(string) *string { return &found })
	if err != nil || len(results) != 1 || probe.got != nil || probe.timeout != 2000 || results[0].Status != types.CheckStatusOk {
		t.Fatalf("binding results %#v, probe %#v, err %v", results, probe, err)
	}
	probe.err = errors.New("offline")
	results, err = doctor.CheckBindingAnswers(context.Background(), adapters, probe, 1000, func(string) *string { return &found })
	if err != nil || results[0].Detail != "bind found at /usr/bin/bind; not answering: offline" {
		t.Fatalf("result %#v, err %v", results, err)
	}
}

func TestServerAnswers(t *testing.T) {
	server := &fakeServerProbe{identity: doctor.BindingIdentity{Name: orchd.Some("agent"), Version: orchd.Some("1")}}
	open := types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }}
	got := doctor.CheckServerAnswers(context.Background(), []doctor.DoctorAdapter{{ID: "h", Server: server}}, open)
	want := []types.CheckResult{{CheckFinding: orchd.CheckFinding{Id: "server-h", Label: "h server", Status: types.CheckStatusOk, Detail: "agent 1 serves its API to orchd"}}}
	if !reflect.DeepEqual(got, want) || server.got.Settings == nil || server.got.Logger != open.Logger || server.got.Pipes != open.Pipes {
		t.Fatalf("server got %#v, want %#v", server.got, open)
	}
	server.err = errors.New("failed")
	got = doctor.CheckServerAnswers(context.Background(), []doctor.DoctorAdapter{{ID: "h", Server: server}}, open)
	if len(got) != 1 || got[0].Status != types.CheckStatusFail || got[0].Detail != "orchd could not start h's server: failed" {
		t.Fatalf("server failure %#v", got)
	}
}

func TestBinaryAndInstallPathHelpers(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"tool", "tool.EXE"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	onPath := func(key string) string {
		if key == "PATH" {
			return dir
		}
		return ""
	}
	if got := util.BinaryPaths(onPath, "tool", string(host.HostOsCurrent())); len(got) != 1 || filepath.Dir(got[0]) != dir {
		t.Fatalf("paths %v, want one tool in %s", got, dir)
	}
	if got := doctor.OrchInstalls([]string{"/one/bin/orch", "/one/bin/shim", "/two/orch"}); !reflect.DeepEqual(got, []string{filepath.Join("/one", "bin"), filepath.Join("/two")}) {
		t.Fatalf("installs %v", got)
	}
}
