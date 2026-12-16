package server_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/policy"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestForgetCapacity(t *testing.T) {
	settings := &types.OrchSettings{}
	cache := server.NewHeldCapacityCache(types.OrchDir("/orch"), settings, policy.HeldCapacity{Total: policy.CapacityTotal{Host: "local"}})
	cache.ForgetCapacity(types.OrchDir("/elsewhere"))
	if !cache.Held() {
		t.Fatal("forgetting another orch directory cleared the cache")
	}
	cache.ForgetCapacity(types.OrchDir("/orch"))
	if cache.Held() {
		t.Fatal("forgetting the cached orch directory retained capacity")
	}
}
