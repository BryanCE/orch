package settings_test

import (
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// eventWait bounds how long a test waits for the directory event a write raises.
const eventWait = 2 * time.Second

// writeSettings writes the file as orch does: a temporary file renamed over settings.json.
func writeSettings(t *testing.T, file string, body string) {
	t.Helper()
	tmp := file + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	if err := os.WriteFile(tmp, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := util.ReplaceFile(tmp, file); err != nil {
		t.Fatal(err)
	}
}

func readNumber(file string) (int, error) {
	data, err := util.ReadShared(file)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(string(data))
}

func TestWatchSettingsReloadsOnTheDirectoryEvent(t *testing.T) {
	file := filepath.Join(t.TempDir(), settings.SETTINGS_FILE)
	writeSettings(t, file, "1")
	updates := make(chan int, 4)
	watch, err := settings.WatchSettings(types.SettingsFilePath(file), types.SettingsWatchOptions[int]{
		Load:     func() (int, error) { return readNumber(file) },
		OnChange: func(value int) { updates <- value },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer watch.Stop()
	if initial := <-updates; initial != 1 {
		t.Fatalf("initial update = %d", initial)
	}
	writeSettings(t, file, "2")
	select {
	case value := <-updates:
		if value != 2 {
			t.Fatalf("change update = %d", value)
		}
	case <-time.After(eventWait):
		t.Fatal("a settings write did not reload")
	}
}

func TestWatchSettingsKeepsLastGoodOnLoadError(t *testing.T) {
	file := filepath.Join(t.TempDir(), settings.SETTINGS_FILE)
	writeSettings(t, file, "1")
	warnings := make(chan string, 4)
	updates := make(chan int, 4)
	watch, err := settings.WatchSettings(types.SettingsFilePath(file), types.SettingsWatchOptions[int]{
		Load:     func() (int, error) { return readNumber(file) },
		OnChange: func(value int) { updates <- value },
		OnWarn:   func(message string) { warnings <- message },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer watch.Stop()
	<-updates
	writeSettings(t, file, "not a number")
	select {
	case <-warnings:
	case <-time.After(eventWait):
		t.Fatal("a broken write did not warn")
	}
	writeSettings(t, file, "3")
	select {
	case value := <-updates:
		if value != 3 {
			t.Fatalf("recovered update = %d", value)
		}
	case <-time.After(eventWait):
		t.Fatal("a fixed write did not reload")
	}
	if len(warnings) != 0 {
		t.Fatalf("warned %d more times for one broken write", len(warnings))
	}
}

func TestWatchSettingsReloadsWhenAsked(t *testing.T) {
	file := filepath.Join(t.TempDir(), settings.SETTINGS_FILE)
	writeSettings(t, file, "1")
	var loads atomic.Int64
	updates := make(chan int64, 4)
	watch, err := settings.WatchSettings(types.SettingsFilePath(file), types.SettingsWatchOptions[int64]{
		Load:     func() (int64, error) { return loads.Add(1), nil },
		OnChange: func(value int64) { updates <- value },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer watch.Stop()
	<-updates
	watch.Reload()
	if value := <-updates; value != 2 {
		t.Fatalf("asked reload = %d", value)
	}
}
