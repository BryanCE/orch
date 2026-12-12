package daemon

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
)

func serve(t *testing.T, orchDir string, handler http.Handler) {
	t.Helper()
	listener, err := net.Listen("unix", filepath.Join(orchDir, orchd.DaemonFilesSocket))
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: handler}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
}

func statusHandler(auth chan<- string) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if auth != nil {
			auth <- request.Header.Get("Authorization")
		}
		writer.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(writer, `{"pid":42}`)
	})
}

func TestClientSendsTheToken(t *testing.T) {
	orchDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(orchDir, orchd.DaemonFilesToken), []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	auth := make(chan string, 1)
	serve(t, orchDir, statusHandler(auth))
	client, err := Client(orchDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.DaemonStatusWithResponse(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := <-auth; got != "Bearer secret" {
		t.Errorf("Authorization = %q, want %q", got, "Bearer secret")
	}
	if response.JSON200 == nil || response.JSON200.Pid != 42 {
		t.Fatalf("DaemonStatus response = %#v, want pid 42", response.JSON200)
	}
}

func TestClientWithNoTokenSendsNone(t *testing.T) {
	orchDir := t.TempDir()
	auth := make(chan string, 1)
	serve(t, orchDir, statusHandler(auth))
	client, err := Client(orchDir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.DaemonStatusWithResponse(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := <-auth; got != "" {
		t.Errorf("Authorization = %q, want empty", got)
	}
}

func TestDirPrefersOrchDir(t *testing.T) {
	dir, err := Dir(func(string) string { return "/x" })
	if err != nil {
		t.Fatal(err)
	}
	if dir != "/x" {
		t.Errorf("Dir() = %q, want /x", dir)
	}
}

func TestNoDaemonIsAnError(t *testing.T) {
	_, err := Client(t.TempDir(), time.Second)
	if err == nil || !strings.Contains(err.Error(), orchd.DaemonFilesPort) {
		t.Fatalf("Client() error = %v, want error naming %s", err, orchd.DaemonFilesPort)
	}
}
