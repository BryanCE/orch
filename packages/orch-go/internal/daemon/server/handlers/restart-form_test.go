package handlers

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestFormRoleOfAFormWithNoStdio(t *testing.T) {
	role, err := formRoleOf(types.AgentAdapter{}, types.FormIdOneshot)
	if err != nil || role != nil {
		t.Fatalf("a form with no stdio has no role, got %v %v", role, err)
	}
}

func TestFormRoleOfATerminalWithNoResume(t *testing.T) {
	role, err := formRoleOf(types.AgentAdapter{}, types.FormIdTui)
	if err != nil || role != nil {
		t.Fatalf("a terminal form with no attach and no resume has no role, got %v %v", role, err)
	}
}

func TestFormRestartDefault(t *testing.T) {
	if (FormRestart{}).AwaitBridge {
		t.Fatal("a restart awaits no bridge until a harness reports through one")
	}
}
