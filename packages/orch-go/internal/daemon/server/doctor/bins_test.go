package doctor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestBinsParity(t *testing.T) {
	for _, c := range parity.Calls(t, "scripts/parity/daemon/server/doctor/bins.ts") {
		switch c.Fn {
		case "CheckBins":
			parity.Same(t, c, CheckBins(parity.Arg[types.BinaryStatus](t, c, 0), parity.Arg[[]string](t, c, 1)))
		case "CheckSingleInstall":
			parity.Same(t, c, CheckSingleInstall(parity.Arg[[]string](t, c, 0)))
		default:
			t.Fatalf("unknown parity function %q", c.Fn)
		}
	}
}

type fakeBindingProbe struct {
	identity BindingIdentity
	err      error
	got      types.AcpRole
	timeout  int64
}

func (f *fakeBindingProbe) Probe(_ context.Context, binding types.AcpRole, timeout int64) (BindingIdentity, error) {
	f.got = binding
	f.timeout = timeout
	return f.identity, f.err
}

type fakeServerProbe struct {
	identity BindingIdentity
	err      error
	got      types.SessionOpenContext
}

func (f *fakeServerProbe) Probe(_ context.Context, value types.SessionOpenContext) (BindingIdentity, error) {
	f.got = value
	return f.identity, f.err
}

func TestBindingAndServerProbes(t *testing.T) {
	found := "/usr/bin/bind"
	prerequisites, err := CheckBindingPrerequisites([]DoctorAdapter{{ID: "a", Binding: &BindingDefinition{Argv: []string{"bind"}}}, {ID: "b", Binding: &BindingDefinition{Argv: []string{"bind"}}}}, func(string) *string { return nil })
	if err != nil || len(prerequisites) != 1 || prerequisites[0].Status != types.CheckStatusWarn {
		t.Fatalf("prerequisites %#v, err %v", prerequisites, err)
	}
	if _, err := CheckBindingPrerequisites([]DoctorAdapter{{ID: "bad", Binding: &BindingDefinition{}}}, func(string) *string { return nil }); err == nil || err.Error() != "bad declares an empty binding argv" {
		t.Fatalf("empty argv error %v", err)
	}
	probe := &fakeBindingProbe{identity: BindingIdentity{ProtocolVersion: 1}}
	adapters := []DoctorAdapter{{ID: "one", Binding: &BindingDefinition{Argv: []string{"bind"}, Value: nil}}, {ID: "two", Binding: &BindingDefinition{Argv: []string{"bind"}, Value: nil}}}
	results, err := CheckBindingAnswers(context.Background(), adapters, probe, 2000, func(string) *string { return &found })
	if err != nil || len(results) != 1 || probe.got != nil || probe.timeout != 2000 || results[0].Status != types.CheckStatusOk {
		t.Fatalf("binding results %#v, probe %#v, err %v", results, probe, err)
	}
	probe.err = errors.New("offline")
	results, err = CheckBindingAnswers(context.Background(), adapters, probe, 1000, func(string) *string { return &found })
	if err != nil || results[0].Detail != "bind found at /usr/bin/bind; not answering: offline" {
		t.Fatalf("result %#v, err %v", results, err)
	}
	server := &fakeServerProbe{identity: BindingIdentity{Name: stringPointer("agent"), Version: stringPointer("1")}}
	open := types.SessionOpenContext{Settings: func() types.GlobalSettings { return types.GlobalSettings{} }}
	got := CheckServerAnswers(context.Background(), []DoctorAdapter{{ID: "h", Server: server}}, open)
	want := []types.CheckResult{{ID: "server-h", Label: "h server", Status: types.CheckStatusOk, Detail: "agent 1 serves its API to orchd"}}
	if !reflect.DeepEqual(got, want) || server.got.Settings == nil || server.got.Logger != open.Logger || server.got.Pipes != open.Pipes {
		t.Fatalf("server got %#v, want %#v", server.got, open)
	}
	server.err = errors.New("failed")
	got = CheckServerAnswers(context.Background(), []DoctorAdapter{{ID: "h", Server: server}}, open)
	if len(got) != 1 || got[0].Status != types.CheckStatusFail || got[0].Detail != "orchd could not start h's server: failed" {
		t.Fatalf("server failure %#v", got)
	}
}
func stringPointer(value string) *string { return &value }

func TestBinaryAndInstallPathHelpers(t *testing.T) {
	dir := t.TempDir()
	executable := filepath.Join(dir, "tool")
	if err := os.WriteFile(executable, []byte("x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got := BinaryPaths("tool", dir); !reflect.DeepEqual(got, []string{executable}) {
		t.Fatalf("paths %v", got)
	}
	if got := OrchInstalls([]string{"/one/bin/orch", "/one/bin/shim", "/two/orch"}); !reflect.DeepEqual(got, []string{"/one/bin", "/two"}) {
		t.Fatalf("installs %v", got)
	}
}
