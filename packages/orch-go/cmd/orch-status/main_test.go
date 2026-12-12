package main

import (
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func serveStatus(t *testing.T, orchDir string, status int, body string) {
	t.Helper()
	listener, err := net.Listen("unix", filepath.Join(orchDir, orchd.DaemonFilesSocket))
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(status)
		_, _ = fmt.Fprint(writer, body)
	})}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
}

func TestRunReadsDaemonStatus(t *testing.T) {
	orchDir := t.TempDir()
	serveStatus(t, orchDir, http.StatusOK, `{"pid":42}`)

	var stdout strings.Builder
	code := run(nil, func(string) string { return orchDir }, &stdout)
	if code != 0 {
		t.Fatalf("run() = %d, output %q", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), `"pid": 42`) {
		t.Fatalf("output does not contain pid: %q", stdout.String())
	}
}

func TestRunPrintsRPCError(t *testing.T) {
	orchDir := t.TempDir()
	serveStatus(t, orchDir, http.StatusNotFound, `{"code":"UNKNOWN_AGENT","message":"no such agent"}`)

	var stdout strings.Builder
	code := run(nil, func(string) string { return orchDir }, &stdout)
	if code != 1 {
		t.Fatalf("run() = %d, want 1; output %q", code, stdout.String())
	}
	if got, want := stdout.String(), "orch-status: UNKNOWN_AGENT: no such agent\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
