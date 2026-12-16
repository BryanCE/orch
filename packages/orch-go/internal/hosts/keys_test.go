package hosts_test

import (
	"context"
	"github.com/BryanCE/orch/packages/orch-go/internal/hosts"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestKeysParity(t *testing.T) {
	for _, testCall := range parity.Calls(t, "scripts/parity/hosts/keys.ts") {
		switch testCall.Fn {
		case "orchSshFiles":
			parity.Same(t, testCall, hosts.OrchSshFiles(types.OrchDir(parity.Arg[string](t, testCall, 0))))
		case "destinationHost":
			parity.Same(t, testCall, hosts.DestinationHost(parity.Arg[string](t, testCall, 0)))
		default:
			t.Fatalf("unknown parity function %q", testCall.Fn)
		}
	}
}

func TestOrchPublicKeyRunsKeygenAndReadsPublicKey(t *testing.T) {
	orchDir := types.OrchDir(t.TempDir())
	files := hosts.OrchSshFiles(orchDir)
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		if err := os.WriteFile(files.Key, []byte("private"), 0o600); err != nil {
			return nil, err
		}
		if err := os.WriteFile(files.PublicKey, []byte("ssh-ed25519 AAAA comment\n"), 0o600); err != nil {
			return nil, err
		}
		return nil, nil
	}}
	got, err := hosts.OrchPublicKey(context.Background(), orchDir, hosts.Links{SshKeygenCommand: "ssh-keygen"}, func() string { return "machine" }, recorder.Run)
	if err != nil {
		t.Fatal(err)
	}
	if got != "ssh-ed25519 AAAA comment" {
		t.Fatalf("public key = %q", got)
	}
	want := []run.Recorded{{Name: "ssh-keygen", Args: []string{"-q", "-t", "ed25519", "-N", "", "-C", "orch@machine", "-f", files.Key}}}
	if !reflect.DeepEqual(recorder.Calls, want) {
		t.Fatalf("commands = %#v, want %#v", recorder.Calls, want)
	}
}

func TestScanHostKeysBuildsCommandsAndParsesOutput(t *testing.T) {
	port := int64(2222)
	recorder := &run.Recorder{Reply: func(command run.Command) ([]byte, error) {
		if command.Name == "ssh-keyscan" {
			return []byte("# host:2222 SSH-2.0-OpenSSH\nexample ssh-ed25519 AAAA\n"), nil
		}
		return []byte("256 SHA256:digest host (ED25519)\n"), nil
	}}
	got, err := hosts.ScanHostKeys(context.Background(), orchd.Host{Dest: "user@example", Port: orchd.Some(port)}, hosts.Links{SshKeyscanCommand: "ssh-keyscan", SshKeygenCommand: "ssh-keygen", ConnectTimeoutS: 9}, recorder.Run)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Banner.Set || got.Banner.Value != "SSH-2.0-OpenSSH" || len(got.Keys) != 1 || got.Keys[0].Fingerprint != "256 SHA256:digest host (ED25519)" {
		t.Fatalf("scan = %#v", got)
	}
	want := []run.Recorded{
		{Name: "ssh-keyscan", Args: []string{"-T", "9", "-p", "2222", "example"}},
		{Name: "ssh-keygen", Args: []string{"-lf", "-"}, Input: "example ssh-ed25519 AAAA\n"},
	}
	if !reflect.DeepEqual(recorder.Calls, want) {
		t.Fatalf("commands = %#v, want %#v", recorder.Calls, want)
	}
}

func TestTrustHostKeysReplacesAndWritesKnownHosts(t *testing.T) {
	orchDir := types.OrchDir(t.TempDir())
	files := hosts.OrchSshFiles(orchDir)
	if err := os.MkdirAll(filepath.Dir(files.KnownHosts), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(files.KnownHosts, []byte("old key\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	port := int64(2200)
	recorder := &run.Recorder{}
	err := hosts.TrustHostKeys(context.Background(), orchDir, orchd.Host{Dest: "user@example", Port: orchd.Some(port)}, hosts.Links{SshKeygenCommand: "ssh-keygen"}, []orchd.HostKey{{Line: "example ssh-ed25519 NEW"}}, recorder.Run)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(files.KnownHosts)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "old key\nexample ssh-ed25519 NEW\n" {
		t.Fatalf("known_hosts = %q", got)
	}
	want := []run.Recorded{{Name: "ssh-keygen", Args: []string{"-R", "[example]:2200", "-f", files.KnownHosts}}}
	if !reflect.DeepEqual(recorder.Calls, want) {
		t.Fatalf("commands = %#v, want %#v", recorder.Calls, want)
	}
}
