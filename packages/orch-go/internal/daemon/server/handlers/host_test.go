package handlers_test

import (
	"context"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/handlers"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server/servertest"
	"github.com/BryanCE/orch/packages/orch-go/internal/log/logtest"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/hoststest"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts/link"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// hostTestState is the daemon state over an empty store, with no host configured.
func hostTestState(t *testing.T) (context.Context, *server.DaemonState) {
	t.Helper()
	ctx, state := servertest.IdleState(t.Context(), t, t.TempDir())
	state.Services.Logger = logtest.Discard{}
	state.Services.SettingsFor = func(orchd.Optional[string]) (types.ProjectSettings, error) { return types.ProjectSettings{}, nil }
	state.Hosts = link.NewHostLinks(ctx, hoststest.Here(t), state.Directory, state.Store.Get(), func() types.GlobalSettings { return types.GlobalSettings{} }, logtest.Discard{}, func() time.Time { return time.UnixMilli(0) }, nil, nil, nil)
	t.Cleanup(state.Hosts.CloseAll)
	return ctx, state
}

func TestDriveWaitMs(t *testing.T) {
	timeouts := types.OrchSettingsTimeouts{AdapterCommandMS: 11, ResetReadyMS: 22, AbortGapMS: 33}
	cases := []struct {
		name  string
		build func() (orchd.PeerDrive, error)
		want  int64
	}{
		{"model", func() (orchd.PeerDrive, error) {
			return orchd.NewPeerDriveModel(orchd.PeerDriveModel{Action: orchd.PeerDriveModelActionModel})
		}, 11},
		{"clear", func() (orchd.PeerDrive, error) {
			return orchd.NewPeerDriveClear(orchd.PeerDriveClear{Action: orchd.PeerDriveClearActionClear})
		}, 22},
		{"abort", func() (orchd.PeerDrive, error) {
			return orchd.NewPeerDriveAbort(orchd.PeerDriveAbort{Action: orchd.PeerDriveAbortActionAbort})
		}, 33},
		{"lifecycle", func() (orchd.PeerDrive, error) {
			return orchd.NewPeerDriveLifecycle(orchd.PeerDriveLifecycle{Action: orchd.PeerDriveLifecycleActionLifecycle})
		}, 44},
		{"reap", func() (orchd.PeerDrive, error) {
			return orchd.NewPeerDriveReap(orchd.PeerDriveReap{Action: orchd.PeerDriveReapActionReap})
		}, 0},
		{"wait", func() (orchd.PeerDrive, error) {
			return orchd.NewPeerDriveWait(orchd.PeerDriveWait{Action: orchd.PeerDriveWaitActionWait, TimeoutMs: 55})
		}, 55},
	}
	for _, test := range cases {
		request, err := test.build()
		if err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		got, err := handlers.XDriveWaitMs(timeouts, request)
		if err != nil || got != test.want {
			t.Fatalf("%s: driveWaitMs = %d, %v, want %d", test.name, got, err, test.want)
		}
	}
}

func TestAnsweredFor(t *testing.T) {
	if !handlers.XAnsweredFor(orchd.PeerDriveResultKind("wait"), orchd.PeerDriveKindWait) {
		t.Fatal("a wait answer answers a wait")
	}
	if handlers.XAnsweredFor(orchd.PeerDriveResultKind("reap"), orchd.PeerDriveKindWait) {
		t.Fatal("a reap answer does not answer a wait")
	}
}

func TestCheckHostAndForgetHostRefuseAnUnconfiguredName(t *testing.T) {
	ctx, state := hostTestState(t)
	const want = "no host named ghost in settings.hosts; none are configured"
	_, err := handlers.CheckHost(ctx, state, wire.HostCheckParams{Name: "ghost"})
	expectError(t, err, want)
	_, err = handlers.ForgetHost(ctx, state, wire.HostForgetParams{Name: "ghost"})
	expectError(t, err, want)
}

func TestAgentReaderOf(t *testing.T) {
	_, state := hostTestState(t)
	reader := handlers.AgentReaderOf(state)
	if reader.OrchDir != state.Directory || reader.Store != state.Store.Get() || reader.Held == nil {
		t.Fatalf("AgentReaderOf = %+v", reader)
	}
}

func TestAtAgentHostRefusesAnUnknownAgent(t *testing.T) {
	ctx, state := hostTestState(t)
	_, err := handlers.AtAgentHost(ctx, state, "ghost", handlers.XAgentHostActs[int]{
		Here:  func(context.Context, types.HereAgent) (int, error) { return 1, nil },
		There: func(context.Context, *link.HostLink, types.LinkedHost) (int, error) { return 2, nil },
	})
	if err == nil {
		t.Fatal("an agent with no place was acted on")
	}
}

func TestReadAgentAnywhereNeedsAKnownCaller(t *testing.T) {
	ctx, state := hostTestState(t)
	_, err := handlers.ReadAgentAnywhere(ctx, state, wire.AgentReadParams{Key: "ghost"})
	if err == nil {
		t.Fatal("an unknown agent was read")
	}
}
