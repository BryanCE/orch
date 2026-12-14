package commands

import "testing"

// TestCLICatalogueDecodes asserts the table decoded from orchd.CLIJSON has commands and global flags, and that each command has a name and a summary.
func TestCLICatalogueDecodes(t *testing.T) {
	if len(Commands) == 0 {
		t.Fatal("orchd.CLIJSON decoded no commands")
	}
	if len(GlobalFlags) == 0 {
		t.Fatal("orchd.CLIJSON decoded no global flags")
	}
	for _, spec := range Commands {
		if spec.Name == "" || spec.Summary == "" {
			t.Fatalf("command %q has no name or no summary", spec.Name)
		}
	}
}
