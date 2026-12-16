package settings

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// settingsLockPolicy controls retries while another process owns the settings lock.
type settingsLockPolicy struct {
	Retries    int
	IntervalMs int64
	StaleMs    int64
}

// storageOperations is what a settings storage does: it reads settings text and serializes writes under a lock.
type storageOperations interface {
	File() types.SettingsFilePath
	Read() (orchd.Optional[string], error)
	WithLock(policy settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) error
}

// SettingsStorage reads settings text and serializes writes under a lock: each field is one of its operations.
type SettingsStorage struct {
	file     func() types.SettingsFilePath
	read     func() (orchd.Optional[string], error)
	withLock func(policy settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) error
}

// LendStorage lends a storage's operations as a SettingsStorage.
func LendStorage(storage storageOperations) SettingsStorage {
	return SettingsStorage{file: storage.File, read: storage.Read, withLock: storage.WithLock}
}

// settingsChange holds the original and edited settings text.
type settingsChange struct {
	Base orchd.Optional[string]
	Next string
}

type fileStorage struct {
	file      types.SettingsFilePath
	ensureDir func() error
}

// fileSettingsStorage reads and writes $orchDir/settings.json.
func fileSettingsStorage(orchDir types.OrchDir) fileStorage {
	file := types.SettingsFilePath(filepath.Join(string(orchDir), "settings.json"))
	return fileStorage{file: file, ensureDir: func() error { return util.EnsurePrivateDir(string(orchDir), 0o700) }}
}

// projectSettingsStorage reads a project's settings file and makes its directory on write.
func projectSettingsStorage(file types.SettingsFilePath) SettingsStorage {
	return LendStorage(fileStorage{file: file, ensureDir: func() error { return os.MkdirAll(filepath.Dir(string(file)), 0o755) }})
}

func (s fileStorage) File() types.SettingsFilePath { return s.file }

func (s fileStorage) Read() (orchd.Optional[string], error) {
	return ReadProjectFile(string(s.file))
}

func (s fileStorage) WithLock(policy settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) (err error) {
	if err := s.ensureDir(); err != nil {
		return err
	}
	lock := string(s.file) + ".lock"
	handle, err := s.acquireLock(lock, policy)
	if err != nil {
		return err
	}
	defer func() {
		closeErr := handle.Close()
		removeErr := os.Remove(lock)
		if removeErr != nil && os.IsNotExist(removeErr) {
			removeErr = nil
		}
		err = errors.Join(err, closeErr, removeErr)
	}()
	if err := s.ensureDir(); err != nil {
		return err
	}
	return s.rewrite(fn)
}

// acquireLock creates the lock file with this process's id in it, clearing a stale one and retrying
// a held one as the policy says.
func (s fileStorage) acquireLock(lock string, policy settingsLockPolicy) (*os.File, error) {
	failures := 0
	for {
		handle, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			if _, err := fmt.Fprint(handle, os.Getpid()); err != nil {
				return nil, errors.Join(err, handle.Close(), os.Remove(lock))
			}
			return handle, nil
		}
		if !os.IsExist(err) {
			return nil, err
		}
		cleared, err := clearStaleLock(lock, policy)
		if err != nil {
			return nil, err
		}
		if cleared {
			continue
		}
		failures++
		if failures >= policy.Retries {
			return nil, fmt.Errorf("%s: locked by another orch process (%s); retry, or delete the lock file if no orch is running", s.file, lock)
		}
		time.Sleep(time.Duration(policy.IntervalMs) * time.Millisecond)
	}
}

// clearStaleLock removes a lock file older than the policy's stale age and reports whether it did.
func clearStaleLock(lock string, policy settingsLockPolicy) (bool, error) {
	info, statErr := os.Stat(lock)
	if statErr == nil && time.Since(info.ModTime()) > time.Duration(policy.StaleMs)*time.Millisecond {
		if removeErr := os.Remove(lock); removeErr != nil && !os.IsNotExist(removeErr) {
			return false, removeErr
		}
		return true, nil
	}
	if statErr != nil && !os.IsNotExist(statErr) {
		return false, statErr
	}
	return false, nil
}

// rewrite replaces the file with what fn makes of its current text, through a temporary file.
func (s fileStorage) rewrite(fn func(orchd.Optional[string]) (string, error)) error {
	current, err := s.Read()
	if err != nil {
		return err
	}
	next, err := fn(current)
	if err != nil {
		return err
	}
	temporary := fmt.Sprintf("%s.%d.tmp", s.file, os.Getpid())
	if err := os.WriteFile(temporary, []byte(next), 0o600); err != nil {
		return err
	}
	if err := util.ReplaceFile(temporary, string(s.file)); err != nil {
		return errors.Join(err, os.Remove(temporary))
	}
	return nil
}

// HeldSettingsStorage is settings text held in memory as a copy of a file another process owns.
type HeldSettingsStorage struct {
	file types.SettingsFilePath
	base orchd.Optional[string]
	held orchd.Optional[string]
}

// InMemorySettingsStorage holds settings text without reading or writing a file.
func InMemorySettingsStorage(text orchd.Optional[string], file types.SettingsFilePath) *HeldSettingsStorage {
	return &HeldSettingsStorage{file: file, base: text, held: text}
}

func (s *HeldSettingsStorage) File() types.SettingsFilePath          { return s.file }
func (s *HeldSettingsStorage) Read() (orchd.Optional[string], error) { return s.held, nil }
func (s *HeldSettingsStorage) WithLock(_ settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) error {
	next, err := fn(s.held)
	if err == nil {
		s.held = orchd.Some(next)
	}
	return err
}
func (s *HeldSettingsStorage) Change() *settingsChange {
	if !s.held.Set || s.held == s.base {
		return nil
	}
	return &settingsChange{Base: s.base, Next: s.held.Value}
}
func (s *HeldSettingsStorage) Settle(text orchd.Optional[string]) { s.base, s.held = text, text }
