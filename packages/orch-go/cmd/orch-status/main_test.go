package main

import (
	"io"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
)

func TestRunReadsDaemonStatus(t *testing.T) {
	orchDir := t.TempDir()
	listener, err := net.Listen("unix", filepath.Join(orchDir, protocol.DaemonFilesSocket))
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer request.Body.Close()
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read request: %v", err)
			return
		}
		parsed, parseErr := protocol.ParseRequest(body)
		if parseErr != nil {
			t.Errorf("parse request: %v", parseErr)
			return
		}
		line, replyErr := protocol.Reply(parsed.ID, protocol.DaemonStatusResult{
			Pid: 42,
			Subsystems: protocol.DaemonStatusResultSubsystems{
				WorkLoop:      protocol.SubsystemRunning,
				LivenessTick:  protocol.SubsystemRunning,
				SettingsWatch: protocol.SubsystemRunning,
			},
		})
		if replyErr != nil {
			t.Errorf("build reply: %v", replyErr)
			return
		}
		writer.Header().Set("Content-Type", protocol.ContentTypesLines)
		_, _ = writer.Write(line)
	})}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })

	var stdout strings.Builder
	code := run(nil, map[string]string{protocol.OrchHomeEnv: orchDir}, &stdout)
	if code != 0 {
		t.Fatalf("run() = %d, output %q", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), `"pid": 42`) {
		t.Fatalf("output does not contain pid: %q", stdout.String())
	}
}
