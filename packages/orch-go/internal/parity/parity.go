// Package parity is the Go half of a parity test, which runs a TypeScript parity script and compares
// what a Go port returns with what the TypeScript function returned.
package parity

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// Call is one call recorded by a TypeScript parity script: the function's name, its arguments and
// what it returned. A result the TypeScript side left out (undefined) has no Result bytes.
type Call struct {
	Fn     string            `json:"fn"`
	Args   []json.RawMessage `json:"args"`
	Result json.RawMessage   `json:"result"`
}

// Calls runs the TypeScript parity script with `bun` from packages/orch, next to the Go module, and
// returns the calls it printed. A non-zero exit, bad JSON or an empty list fails the test.
func Calls(t *testing.T, script string, args ...string) []Call {
	t.Helper()
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("find the Go module root: %v", err)
	}
	cmd := exec.CommandContext(t.Context(), "bun", append([]string{script}, args...)...)
	cmd.Dir = filepath.Join(root, "..", "orch")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("bun %s: %v\n%s", script, err, stderr.String())
	}
	var out struct {
		Calls []Call `json:"calls"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatalf("bun %s: decode its output: %v", script, err)
	}
	if len(out.Calls) == 0 {
		t.Fatalf("bun %s: no calls", script)
	}
	return out.Calls
}

// moduleRoot walks up from the working directory to the first directory that holds a go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("no go.mod above the working directory")
		}
		dir = parent
	}
}

// Arg decodes the argument at index into T. A missing index or a decode error fails the test.
func Arg[T any](t *testing.T, call Call, index int) T {
	t.Helper()
	var value T
	if index < 0 || index >= len(call.Args) {
		t.Fatalf("%s: no argument %d (it has %d)", call.Fn, index, len(call.Args))
	}
	if err := json.Unmarshal(call.Args[index], &value); err != nil {
		t.Fatalf("%s: argument %d: %v", call.Fn, index, err)
	}
	return value
}

// Same checks that got, marshalled to JSON, equals the result the TypeScript function returned. A Go
// error is compared as {"error": <its text>}. A difference fails the test.
func Same(t *testing.T, call Call, got any) {
	t.Helper()
	if report := mismatch(call, got); report != "" {
		t.Error(report)
	}
}

// SameResult is Same for a function that returns a value and an error: the error is compared when
// there is one, the value otherwise.
func SameResult(t *testing.T, call Call, got any, err error) {
	t.Helper()
	if err != nil {
		Same(t, call, err)
		return
	}
	Same(t, call, got)
}

// mismatch returns the report for a difference between got and the recorded result, and "" when the
// two are equal. It is the comparison Same runs, kept apart so a test can check it without a failing
// sub-test, which would fail the parent test too.
func mismatch(call Call, got any) string {
	if err, ok := got.(error); ok {
		got = map[string]string{"error": err.Error()}
	}
	gotRaw, err := json.Marshal(got)
	if err != nil {
		return fmt.Sprintf("%s: marshal the Go result: %v", call.Fn, err)
	}
	have, err := decodeValue(gotRaw)
	if err != nil {
		return fmt.Sprintf("%s: decode the Go result: %v", call.Fn, err)
	}
	want, err := decodeValue(call.Result)
	if err != nil {
		return fmt.Sprintf("%s: decode the TypeScript result: %v", call.Fn, err)
	}
	if reflect.DeepEqual(have, want) {
		return ""
	}
	args, err := json.Marshal(call.Args)
	if err != nil {
		return fmt.Sprintf("%s: marshal the args: %v", call.Fn, err)
	}
	return fmt.Sprintf("%s(%s)\n got: %s\nwant: %s", call.Fn, args, indent(have), indent(want))
}

// decodeValue decodes JSON for comparison: numbers become float64, and object keys whose value is
// null are dropped at every depth. Empty bytes, an undefined result, decode as null.
func decodeValue(raw []byte) (any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return normalize(v), nil
}

// normalize drops null-valued object keys and turns json.Number values into float64, at every depth.
func normalize(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for key, item := range x {
			if item == nil {
				delete(x, key)
				continue
			}
			x[key] = normalize(item)
		}
		return x
	case []any:
		for i, item := range x {
			x[i] = normalize(item)
		}
		return x
	case json.Number:
		f, err := x.Float64()
		if err != nil {
			return x
		}
		return f
	default:
		return v
	}
}

// indent renders v as indented JSON for a failure report.
func indent(v any) string {
	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(out)
}
