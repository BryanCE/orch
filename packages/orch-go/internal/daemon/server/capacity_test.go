package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestForgetCapacity(t *testing.T) {
	settings := &types.OrchSettings{}
	cache := &server.CapacityCache{
		orchDir: types.OrchDir("/orch"),
		held:    &server.CapacityEntry{settings: settings, capacity: policy.HeldCapacity{Total: policy.CapacityTotal{Host: "local"}}},
	}
	cache.ForgetCapacity(types.OrchDir("/elsewhere"))
	if cache.held == nil {
		t.Fatal("forgetting another orch directory cleared the cache")
	}
	cache.ForgetCapacity(types.OrchDir("/orch"))
	if cache.held != nil {
		t.Fatal("forgetting the cached orch directory retained capacity")
	}
}
