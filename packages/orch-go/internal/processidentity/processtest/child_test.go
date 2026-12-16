package processtest_test

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/processidentity/processtest"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func TestStartChildKeepsTheChildAliveUntilItIsKilled(t *testing.T) {
	processtest.HoldChild()
	child := processtest.StartChild(t, "TestStartChildKeepsTheChildAliveUntilItIsKilled")
	if !util.PIDAlive(child.Process.Pid) {
		t.Fatal("the child is not alive after it started")
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatalf("kill the child: %v", err)
	}
	if err := child.Wait(); err == nil {
		t.Fatal("the killed child exited cleanly")
	}
}
