package client_test

import (
	"encoding/json"
	"errors"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client/clienttest"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
)

// scenarioArg is the case a socket parity call runs in, as the TypeScript script records it: the orch dir it names
// with the <dir> placeholder, the fake it serves, and the files it starts with.
type scenarioArg struct {
	Dir       string            `json:"dir"`
	Serve     *string           `json:"serve"`
	Transport string            `json:"transport"`
	Files     map[string]string `json:"files"`
}

// setUp makes the case's orch dir with its files and starts the fake the case serves, if any. It returns the orch dir.
func setUp(t *testing.T, base string, call parity.Call) (string, *clienttest.Fake) {
	t.Helper()
	arg := parity.Arg[scenarioArg](t, call, 0)
	dir := inBase(arg.Dir, base)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range arg.Files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if arg.Serve == nil {
		return dir, nil
	}
	return dir, clienttest.Serve(t, dir, clienttest.Mode(*arg.Serve), arg.Transport)
}

// sentOf returns the request lines a fake was sent, then closes it. A case with no fake was sent none.
func sentOf(t *testing.T, fake *clienttest.Fake) []string {
	if fake == nil {
		return []string{}
	}
	sent := fake.Sent()
	if err := fake.Close(); err != nil {
		t.Fatal(err)
	}
	return sent
}

// withSent is one async case's recorded result: what the call returned, and the request lines the fake was sent.
type withSent struct {
	Value any      `json:"value"`
	Sent  []string `json:"sent"`
}

// outcome is what a call that returns undefined in TypeScript records: nothing when the call found no answer, else its
// value.
func outcome[T any](value T, err error) any {
	if errors.Is(err, client.ErrNoAnswer) {
		return nil
	}
	if err != nil {
		return map[string]string{"error": err.Error()}
	}
	return value
}

// inBase puts the temporary directory back where the <dir> placeholder stands in a recorded value.
func inBase(value string, base string) string {
	return strings.ReplaceAll(value, "<dir>", base)
}

// sameScrubbed checks got against the recorded result after the temporary directory's path is replaced with <dir>,
// the placeholder the TypeScript script wrote in its place. The path is replaced in its JSON form, where a Windows
// path's backslashes are doubled.
func sameScrubbed(t *testing.T, call parity.Call, base string, got any) {
	t.Helper()
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("%s: marshal the Go result: %v", call.Fn, err)
	}
	quoted, err := orchjson.Stringify(base, false)
	if err != nil {
		t.Fatalf("%s: encode the temporary directory: %v", call.Fn, err)
	}
	escaped := strings.TrimSuffix(strings.TrimPrefix(quoted, `"`), `"`)
	parity.Same(t, call, json.RawMessage(strings.ReplaceAll(string(raw), escaped, "<dir>")))
}
