package commands_test

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
)

func TestUnreachedOrchd(t *testing.T) {
	finding := commands.UnreachedOrchd(errors.New("socket gone"))
	if finding.Id != "orchd-reach" || finding.Label != "orchd reach" || string(finding.Status) != "fail" {
		t.Errorf("finding = %+v", finding)
	}
	if finding.Detail != "this CLI could not reach orchd: socket gone" {
		t.Errorf("detail = %q", finding.Detail)
	}
}

func TestCurrentProjectRoot(t *testing.T) {
	t.Setenv("ORCH_PROJECT", "/stamped")
	root, err := commands.CurrentProjectRoot(os.Getenv)
	if err != nil || root != "/stamped" {
		t.Errorf("root = %q, %v", root, err)
	}
	t.Setenv("ORCH_PROJECT", "")
	root, err = commands.CurrentProjectRoot(os.Getenv)
	cwd, _ := os.Getwd()
	if err != nil || root != cwd || strings.TrimSpace(root) == "" {
		t.Errorf("root = %q, %v", root, err)
	}
}
