package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/protocol"
)

func startServer(t *testing.T, listener net.Listener, handler http.Handler) {
	t.Helper()
	server := &http.Server{Handler: handler}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
}

func answer(t *testing.T, writer http.ResponseWriter, request *http.Request, rpcError *protocol.RPCError) {
	t.Helper()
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
	var line []byte
	if rpcError == nil {
		line, err = protocol.Reply(parsed.ID, protocol.Ok{Ok: protocol.LitTrue{}})
	} else {
		line, err = protocol.ErrorReply(parsed.ID, rpcError)
	}
	if err != nil {
		t.Errorf("build response: %v", err)
		return
	}
	writer.Header().Set("Content-Type", protocol.ContentTypesLines)
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(line)
}

func TestUnixSocketReplyAndError(t *testing.T) {
	orchDir := t.TempDir()
	socket := filepath.Join(orchDir, protocol.DaemonFilesSocket)
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	startServer(t, listener, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		answer(t, writer, request, nil)
	}))
	c, err := New(orchDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	result, err := Do(context.Background(), c, protocol.CallSettingsReload, protocol.NoParams{})
	if err != nil || result.Ok != (protocol.LitTrue{}) {
		t.Fatalf("Do() = %+v, %v", result, err)
	}

	errorClientDir := t.TempDir()
	errorListener, err := net.Listen("unix", filepath.Join(errorClientDir, protocol.DaemonFilesSocket))
	if err != nil {
		t.Fatal(err)
	}
	startServer(t, errorListener, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		answer(t, writer, request, &protocol.RPCError{Code: protocol.ErrorCodeUnknownAgent, Message: "x"})
	}))
	errorClient, err := New(errorClientDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Do(context.Background(), errorClient, protocol.CallSettingsReload, protocol.NoParams{})
	var rpcError *protocol.RPCError
	if !errors.As(err, &rpcError) || rpcError.Code != protocol.ErrorCodeUnknownAgent {
		t.Fatalf("Do() error = %v", err)
	}
}

func TestDoReadsReplyLineOverScannerLimit(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	startServer(t, listener, http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", protocol.ContentTypesLines)
		writer.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(writer, `{"kind":"reply","id":1,"result":"%s"}`+"\n", strings.Repeat("x", 70001))
	}))
	orchDir := t.TempDir()
	portPath := filepath.Join(orchDir, protocol.DaemonFilesPort)
	if err := os.WriteFile(portPath, []byte(strconv.Itoa(port)), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := New(orchDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Do(context.Background(), c, protocol.CallSettingsReload, protocol.NoParams{})
	if err == nil || !strings.Contains(err.Error(), "result") || strings.Contains(err.Error(), "token too long") {
		t.Fatalf("Do() with oversized result line error = %v", err)
	}
}

func TestTCPBearerToken(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	token := "tok"
	startServer(t, listener, http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer "+token {
			writer.WriteHeader(http.StatusUnauthorized)
			return
		}
		answer(t, writer, request, nil)
	}))

	orchDir := t.TempDir()
	portPath := filepath.Join(orchDir, protocol.DaemonFilesPort)
	if err := os.WriteFile(portPath, []byte(strconv.Itoa(port)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tokenPath := filepath.Join(orchDir, protocol.DaemonFilesToken)
	if err := os.WriteFile(tokenPath, []byte(token), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := New(orchDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Do(context.Background(), c, protocol.CallSettingsReload, protocol.NoParams{}); err != nil {
		t.Fatalf("Do() with token: %v", err)
	}
	if err := os.WriteFile(tokenPath, []byte("bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	badClient, err := New(orchDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Do(context.Background(), badClient, protocol.CallSettingsReload, protocol.NoParams{}); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("Do() with bad token error = %v", err)
	}
}
