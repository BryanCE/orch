package shared_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/shared"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

type installedVersionRoleFake struct {
	calls   int
	timeout int64
	version orchd.Optional[string]
}

func (f *installedVersionRoleFake) Installed(_ context.Context, timeout int64) orchd.Optional[string] {
	f.calls++
	f.timeout = timeout
	return f.version
}

func TestSpawnExtensionUsesVersionRole(t *testing.T) {
	required := ">=1.0.0"
	installed := "1.2.3"
	fake := &installedVersionRoleFake{version: orchd.Some(installed)}
	adapter := types.AgentAdapter{
		Id:         "fake",
		Version:    fake,
		Extensions: []types.ExtensionRole{{Id: "plugin", Supported: orchd.Some(required)}},
	}
	chosen := "plugin"
	got, err := shared.SpawnExtension(context.Background(), adapter, orchd.Some(chosen), 321, func(reason string) error { return fmt.Errorf("%s", reason) })
	if err != nil || string(got.Id) != chosen {
		t.Fatalf("SpawnExtension = %+v, %v", got, err)
	}
	if fake.calls != 1 || fake.timeout != 321 {
		t.Fatalf("version calls = %d at %dms, want one at 321ms", fake.calls, fake.timeout)
	}
}

func TestSpawnExtensionWithoutVersionRole(t *testing.T) {
	required := "<1.0.0"
	adapter := types.AgentAdapter{
		Id:         "fake",
		Extensions: []types.ExtensionRole{{Id: "plugin", Supported: orchd.Some(required)}},
	}
	chosen := "plugin"
	got, err := shared.SpawnExtension(context.Background(), adapter, orchd.Some(chosen), 321, func(reason string) error { return fmt.Errorf("%s", reason) })
	if err != nil || string(got.Id) != chosen {
		t.Fatalf("SpawnExtension without version role = %+v, %v", got, err)
	}
}
