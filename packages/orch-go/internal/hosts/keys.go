// Package hosts reads and trusts SSH keys for linked hosts.
package hosts

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/BryanCE/orch/packages/orch-go/internal/js"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// Links holds the SSH settings used by host-key operations.
type Links struct {
	SshKeygenCommand  string
	SshKeyscanCommand string
	ConnectTimeoutS   int64
}

// hostScan contains the keys a host presented and its SSH server banner.
type hostScan struct {
	Keys   []orchd.HostKey        `json:"keys"`
	Banner orchd.Optional[string] `json:"banner"`
}

// orchSshFiles names orch's SSH key and known_hosts files.
type sshFiles struct {
	Dir        string `json:"dir"`
	Key        string `json:"key"`
	PublicKey  string `json:"publicKey"`
	KnownHosts string `json:"knownHosts"`
}

// orchSshFiles returns the paths to orch's SSH key and known_hosts files.
func orchSshFiles(orchDir types.OrchDir) sshFiles {
	dir := filepath.Join(string(orchDir), "ssh")
	return sshFiles{Dir: dir, Key: filepath.Join(dir, "id_ed25519"), PublicKey: filepath.Join(dir, "id_ed25519.pub"), KnownHosts: filepath.Join(dir, "known_hosts")}
}

// destinationHost returns the machine a destination names, without the user.
func destinationHost(dest string) string { return dest[strings.LastIndex(dest, "@")+1:] }

// OrchPublicKey returns orch's public key, made the first time it is asked for.
func OrchPublicKey(ctx context.Context, orchDir types.OrchDir, links Links, name func() string, runner run.Runner) (string, error) {
	files := orchSshFiles(orchDir)
	if _, err := os.Stat(files.Key); errors.Is(err, os.ErrNotExist) {
		if err := ensureSshDir(files); err != nil {
			return "", err
		}
		_, err := runner(ctx, run.Command{Name: links.SshKeygenCommand, Args: []string{"-q", "-t", "ed25519", "-N", "", "-C", "orch@" + name(), "-f", files.Key}})
		if err != nil {
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	publicKey, err := os.ReadFile(files.PublicKey)
	if err != nil {
		return "", err
	}
	return js.Trim(string(publicKey)), nil
}

// ScanHostKeys returns the keys a host presents right now and their fingerprints.
func ScanHostKeys(ctx context.Context, host orchd.Host, links Links, runner run.Runner) (hostScan, error) {
	args := []string{"-T", strconv.FormatInt(links.ConnectTimeoutS, 10)}
	if host.Port.Set {
		args = append(args, "-p", strconv.FormatInt(host.Port.Value, 10))
	}
	args = append(args, destinationHost(host.Dest))
	scanned, err := runner(ctx, run.Command{Name: links.SshKeyscanCommand, Args: args})
	if err != nil {
		return hostScan{}, err
	}
	lines := strings.FieldsFunc(string(scanned), func(r rune) bool { return r == '\n' || r == '\r' })
	trimmed := make([]string, 0, len(lines))
	for _, line := range lines {
		if line = js.Trim(line); line != "" {
			trimmed = append(trimmed, line)
		}
	}
	var banner orchd.Optional[string]
	for _, line := range trimmed {
		if strings.HasPrefix(line, "#") {
			fields := js.Fields(line)
			if len(fields) >= 3 {
				banner = orchd.Some(fields[2])
				break
			}
		}
	}
	keys := make([]orchd.HostKey, 0)
	for _, line := range trimmed {
		if strings.HasPrefix(line, "#") {
			continue
		}
		fingerprint, err := runner(ctx, run.Command{Name: links.SshKeygenCommand, Args: []string{"-lf", "-"}, Input: line + "\n"})
		if err != nil {
			return hostScan{}, err
		}
		keys = append(keys, orchd.HostKey{Line: line, Fingerprint: js.Trim(string(fingerprint))})
	}
	return hostScan{Keys: keys, Banner: banner}, nil
}

// TrustHostKeys trusts these keys for a host's links from now on, replacing what it presented before.
func TrustHostKeys(ctx context.Context, orchDir types.OrchDir, host orchd.Host, links Links, keys []orchd.HostKey, runner run.Runner) error {
	files := orchSshFiles(orchDir)
	if err := ensureSshDir(files); err != nil {
		return err
	}
	if _, err := os.Stat(files.KnownHosts); err == nil {
		if _, err := runner(ctx, run.Command{Name: links.SshKeygenCommand, Args: []string{"-R", knownHostsName(host), "-f", files.KnownHosts}}); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	file, err := os.OpenFile(files.KnownHosts, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if _, err := fmt.Fprintf(file, "%s\n", key.Line); err != nil {
			return errors.Join(err, file.Close())
		}
	}
	return file.Close()
}

func ensureSshDir(files sshFiles) error {
	if err := os.MkdirAll(files.Dir, 0o700); err != nil {
		return err
	}
	return os.Chmod(files.Dir, 0o700)
}

func knownHostsName(host orchd.Host) string {
	name := destinationHost(host.Dest)
	if !host.Port.Set || host.Port.Value == 22 {
		return name
	}
	return fmt.Sprintf("[%s]:%d", name, host.Port.Value)
}
