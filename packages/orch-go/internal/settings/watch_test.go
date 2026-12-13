package settings

import (
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

func TestWatchSettingsChangeSignal(t *testing.T) {
	var loads atomic.Int64
	changed := make(chan struct{})
	updates := make(chan int64, 2)
	watch, err := WatchSettings(types.SettingsFilePath(t.TempDir()+"/settings.json"), SettingsWatchOptions[int64]{
		Debounce: 0,
		Load:     func() (int64, error) { return loads.Add(1), nil },
		OnChange: func(value int64) { updates <- value },
	}, changed)
	if err != nil {
		t.Fatal(err)
	}
	defer watch.Stop()
	if initial := <-updates; initial != 1 {
		t.Fatalf("initial update = %d", initial)
	}
	changed <- struct{}{}
	select {
	case value := <-updates:
		if value != 2 {
			t.Fatalf("change update = %d", value)
		}
	case <-time.After(time.Second):
		t.Fatal("change signal did not trigger a reload")
	}
}

func TestWatchSettingsKeepsLastGoodOnLoadError(t *testing.T) {
	changed := make(chan struct{})
	warnings := make(chan string, 1)
	updates := make(chan int, 2)
	var fail atomic.Bool
	watch, err := WatchSettings(types.SettingsFilePath(t.TempDir()+"/settings.json"), SettingsWatchOptions[int]{
		Debounce: 0,
		Load: func() (int, error) {
			if fail.Load() {
				return 0, os.ErrInvalid
			}
			return 1, nil
		},
		OnChange: func(value int) { updates <- value },
		OnWarn:   func(message string) { warnings <- message },
	}, changed)
	if err != nil {
		t.Fatal(err)
	}
	defer watch.Stop()
	<-updates
	fail.Store(true)
	changed <- struct{}{}
	select {
	case <-warnings:
	case <-time.After(time.Second):
		t.Fatal("load failure did not warn")
	}
	select {
	case value := <-updates:
		t.Fatalf("invalid settings published: %d", value)
	case <-time.After(10 * time.Millisecond):
	}
}
