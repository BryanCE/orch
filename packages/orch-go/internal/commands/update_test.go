package commands

import (
	"os"
	"testing"
)

func TestCurrentDirectory(t *testing.T) {
	want, err := os.Getwd()
	if err != nil {
		t.Skip("no working directory")
	}
	if got := currentDirectory(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
