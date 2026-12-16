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

// SettingsStorage reads settings text and serializes writes under a lock.
type SettingsStorage interface {
	File() types.SettingsFilePath
	Read() (orchd.Optional[string], error)
	WithLock(policy settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) error
}

// HeldSettingsStorage is settings text held in memory as a copy of a file another process owns.
type HeldSettingsStorage interface {
	SettingsStorage
	Change() *settingsChange
	Settle(text orchd.Optional[string])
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
func fileSettingsStorage(orchDir types.OrchDir) SettingsStorage {
	file := types.SettingsFilePath(filepath.Join(string(orchDir), "settings.json"))
	return fileStorage{file: file, ensureDir: func() error { return util.EnsurePrivateDir(string(orchDir), 0o700) }}
}

// projectSettingsStorage reads a project's settings file and makes its directory on write.
func projectSettingsStorage(file types.SettingsFilePath) SettingsStorage {
	return fileStorage{file: file, ensureDir: func() error { return os.MkdirAll(filepath.Dir(string(file)), 0o755) }}
}

func (s fileStorage) File() types.SettingsFilePath { return s.file }

func (s fileStorage) Read() (orchd.Optional[string], error) {
	data, err := os.ReadFile(string(s.file))
	if os.IsNotExist(err) {
		return orchd.Optional[string]{}, nil
	}
	if err != nil {
		return orchd.Optional[string]{}, err
	}
	return orchd.Some(string(data)), nil
}

func (s fileStorage) WithLock(policy settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) (err error) {
	if err := s.ensureDir(); err != nil {
		return err
	}
	lock := string(s.file) + ".lock"
	var handle *os.File
	failures := 0
	for handle == nil {
		opened, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			handle = opened
			_, err = fmt.Fprint(handle, os.Getpid())
			if err != nil {
				return errors.Join(err, handle.Close(), os.Remove(lock))
			}
			break
		}
		if !os.IsExist(err) {
			return err
		}
		info, statErr := os.Stat(lock)
		if statErr == nil && time.Since(info.ModTime()) > time.Duration(policy.StaleMs)*time.Millisecond {
			if removeErr := os.Remove(lock); removeErr != nil && !os.IsNotExist(removeErr) {
				return removeErr
			}
			continue
		}
		if statErr != nil && !os.IsNotExist(statErr) {
			return statErr
		}
		failures++
		if failures >= policy.Retries {
			return fmt.Errorf("%s: locked by another orch process (%s); retry, or delete the lock file if no orch is running", s.file, lock)
		}
		time.Sleep(time.Duration(policy.IntervalMs) * time.Millisecond)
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
	if err := os.Rename(temporary, string(s.file)); err != nil {
		return errors.Join(err, os.Remove(temporary))
	}
	return nil
}

type memoryStorage struct {
	file types.SettingsFilePath
	base orchd.Optional[string]
	held orchd.Optional[string]
}

// InMemorySettingsStorage holds settings text without reading or writing a file.
func InMemorySettingsStorage(text orchd.Optional[string], file types.SettingsFilePath) HeldSettingsStorage {
	return &memoryStorage{file: file, base: text, held: text}
}

func (s *memoryStorage) File() types.SettingsFilePath          { return s.file }
func (s *memoryStorage) Read() (orchd.Optional[string], error) { return s.held, nil }
func (s *memoryStorage) WithLock(_ settingsLockPolicy, fn func(orchd.Optional[string]) (string, error)) error {
	next, err := fn(s.held)
	if err == nil {
		s.held = orchd.Some(next)
	}
	return err
}
func (s *memoryStorage) Change() *settingsChange {
	if !s.held.Set || s.held == s.base {
		return nil
	}
	return &settingsChange{Base: s.base, Next: s.held.Value}
}
func (s *memoryStorage) Settle(text orchd.Optional[string]) { s.base, s.held = text, text }
