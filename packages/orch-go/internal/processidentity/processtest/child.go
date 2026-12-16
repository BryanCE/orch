package processtest

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"testing"
)

// childEnv marks a test binary that StartChild started.
const childEnv = "ORCH_PROCESSTEST_CHILD"

// StartChild starts this test binary again as a child that runs only the test named test. The child
// stays alive until it is killed or the parent test ends.
func StartChild(t *testing.T, test string) *exec.Cmd {
	t.Helper()
	child := exec.Command(os.Args[0], "-test.run=^"+test+"$")
	child.Env = append(os.Environ(), childEnv+"=1")
	held, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := held.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
			t.Error(err)
		}
		if child.ProcessState != nil {
			return
		}
		if err := child.Wait(); err != nil {
			t.Errorf("the child of %s: %v", test, err)
		}
	})
	return child
}

// HoldChild keeps a child that StartChild started alive until its parent test ends, then exits it: 1 when
// its stdin fails, else 0. In any other process it returns at once.
func HoldChild() {
	if os.Getenv(childEnv) != "1" {
		return
	}
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}
