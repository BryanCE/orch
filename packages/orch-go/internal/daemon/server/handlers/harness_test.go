package handlers

import (
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol/wire"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestHarnessCataloguesNoHarnesses(t *testing.T) {
	ctx, state := hostTestState(t)
	got, err := HarnessCatalogues(ctx, state, wire.HarnessCataloguesParams{}, types.RpcRequestContext{})
	if err != nil || len(got.Catalogues) != 0 {
		t.Fatalf("HarnessCatalogues = %+v, %v", got, err)
	}
}

func TestCataloguesRefuseAChainedHost(t *testing.T) {
	ctx, state := hostTestState(t)
	peer := orchd.HostId("peer-a")
	host := "far"
	request := types.RpcRequestContext{Peer: orchd.Some(peer)}
	_, err := HarnessCatalogues(ctx, state, wire.HarnessCataloguesParams{Host: orchd.Some(host)}, request)
	expectError(t, err, "a linked host's orchd cannot ask this one to reach far")
	_, err = RefreshCatalogues(ctx, state, wire.CatalogueRefreshParams{Host: orchd.Some(host)}, request)
	expectError(t, err, "a linked host's orchd cannot ask this one to reach far")
}

func TestCataloguesAskAnUnconfiguredHost(t *testing.T) {
	ctx, state := hostTestState(t)
	host := "ghost"
	_, err := HarnessCatalogues(ctx, state, wire.HarnessCataloguesParams{Host: orchd.Some(host)}, types.RpcRequestContext{})
	expectError(t, err, "no host named ghost in settings.hosts")
}
