package commands

import (
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

// TestCLICatalogueDecodes asserts the table decoded from orchd.CLIJSON has commands and global flags, and that each command has a name and a summary.
func TestCLICatalogueDecodes(t *testing.T) {
	if len(orchd.CLI().Commands) == 0 {
		t.Fatal("orchd.CLIJSON decoded no commands")
	}
	if len(orchd.CLI().GlobalFlags) == 0 {
		t.Fatal("orchd.CLIJSON decoded no global flags")
	}
	for _, spec := range orchd.CLI().Commands {
		if spec.Name == "" || spec.Summary == "" {
			t.Fatalf("command %q has no name or no summary", spec.Name)
		}
	}
}
