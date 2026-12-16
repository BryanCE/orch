package settings_test

import (
	"encoding/json"
	"github.com/BryanCE/orch/packages/orch-go/internal/settings"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/parity"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

// changeWait is how long a scenario waits for a change it caused before it records that none came.
const changeWait = 5 * time.Second

type handlerScene struct {
	t       *testing.T
	global  string
	project string
	handler *types.SettingsHandler
}

func (s handlerScene) writeJSON(file string, values map[string]any) {
	s.t.Helper()
	body := map[string]any{"schemaVersion": settings.SETTINGS_SCHEMA}
	for key, value := range values {
		body[key] = value
	}
	data, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		s.t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(file, append(data, '\n'), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

func (s handlerScene) writeGlobal(values map[string]any) {
	s.t.Helper()
	values["runtime"] = "node"
	s.writeJSON(string(settings.SettingsPath(s.global)), values)
}

func (s handlerScene) writeProject(values map[string]any) {
	s.t.Helper()
	s.writeJSON(filepath.Join(s.project, ".orch", "settings.json"), values)
}

func (s handlerScene) forProject() types.ProjectSettings {
	s.t.Helper()
	value, err := s.handler.ForProject(orchd.Some(s.project))
	if err != nil {
		s.t.Fatal(err)
	}
	return value
}

// nextChange subscribes now and returns the wait for the change it hears, as a scenario records it.
func (s handlerScene) nextChange() func() any {
	heard := make(chan types.SettingsChange, 1)
	unsubscribe := s.handler.Subscribe(func(change types.SettingsChange) {
		select {
		case heard <- change:
		default:
		}
	})
	return func() any {
		defer unsubscribe()
		select {
		case change := <-heard:
			if change.Kind == types.SettingsChangeGlobal {
				return map[string]any{"kind": "global"}
			}
			directory := change.Directory
			if absolute, _ := filepath.Abs(s.project); directory == absolute {
				directory = "<project>"
			}
			return map[string]any{"kind": "project", "directory": directory}
		case <-time.After(changeWait):
			return nil
		}
	}
}

func runHandlerScenario(t *testing.T, global map[string]any, run func(handlerScene) []any) []any {
	root := t.TempDir()
	orchDir := filepath.Join(root, "orch")
	scene := handlerScene{t: t, global: orchDir, project: filepath.Join(root, "project")}
	if err := os.MkdirAll(scene.project, 0o755); err != nil {
		t.Fatal(err)
	}
	scene.writeGlobal(global)
	scene.handler = settings.CreateSettingsHandler(settings.TestRegistry(t), settings.FileSettingsManager(settings.TestRegistry(t), types.OrchDir(orchDir)), func(string) {})
	defer scene.handler.Stop()
	return run(scene)
}

func handlerScenarios() map[string]func(*testing.T) []any {
	return map[string]func(*testing.T) []any{
		"ProjectEdit": func(t *testing.T) []any {
			return runHandlerScenario(t, map[string]any{"fleet": map[string]any{"max_depth": 2}}, func(s handlerScene) []any {
				s.writeProject(map[string]any{"fleet": map[string]any{"max_depth": 3}})
				before := s.forProject().Settings.Fleet.MaxDepth
				changed := s.nextChange()
				s.writeProject(map[string]any{"fleet": map[string]any{"max_depth": 5}})
				change := changed()
				return []any{before, change, s.forProject().Settings.Fleet.MaxDepth}
			})
		},
		"ProjectDirectoryAppears": func(t *testing.T) []any {
			return runHandlerScenario(t, map[string]any{"fleet": map[string]any{"max_depth": 2}}, func(s handlerScene) []any {
				before := s.forProject().State.Kind
				changed := s.nextChange()
				s.writeProject(map[string]any{"fleet": map[string]any{"max_depth": 4}})
				change := changed()
				return []any{before, change, s.forProject().Settings.Fleet.MaxDepth}
			})
		},
		"GlobalEdit": func(t *testing.T) []any {
			return runHandlerScenario(t, map[string]any{"fleet": map[string]any{"max_depth": 2, "max_agents_per_tab": 4}}, func(s handlerScene) []any {
				s.writeProject(map[string]any{"fleet": map[string]any{"max_depth": 3}})
				if err := s.handler.FollowGlobal(); err != nil {
					t.Fatal(err)
				}
				following := s.handler.Following()
				before := s.forProject().Settings.Fleet.MaxAgentsPerTab
				changed := s.nextChange()
				s.writeGlobal(map[string]any{"fleet": map[string]any{"max_depth": 2, "max_agents_per_tab": 7}})
				change := changed()
				merged := s.forProject().Settings.Fleet
				return []any{following, before, change, merged.MaxAgentsPerTab, merged.MaxDepth}
			})
		},
		"MalformedInstallKeepsLastGood": func(t *testing.T) []any {
			return runHandlerScenario(t, map[string]any{"fleet": map[string]any{"max_depth": 2, "max_agents_per_tab": 4}}, func(s handlerScene) []any {
				s.writeProject(map[string]any{"fleet": map[string]any{"max_depth": 3}})
				if err := s.handler.FollowGlobal(); err != nil {
					t.Fatal(err)
				}
				held := func() []any {
					global, err := s.handler.ForProject(orchd.Optional[string]{})
					if err != nil {
						t.Fatal(err)
					}
					return []any{global.Settings.Fleet.MaxAgentsPerTab, s.forProject().Settings.Fleet.MaxDepth}
				}
				before := held()
				if err := os.WriteFile(string(settings.SettingsPath(s.global)), []byte("{not json"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := s.handler.Reload(); err != nil {
					t.Fatal(err)
				}
				return []any{before, held()}
			})
		},
		"Reload": func(t *testing.T) []any {
			return runHandlerScenario(t, map[string]any{"fleet": map[string]any{"max_depth": 2}}, func(s handlerScene) []any {
				changed := s.nextChange()
				if err := s.handler.Reload(); err != nil {
					t.Fatal(err)
				}
				return []any{s.handler.Following(), changed()}
			})
		},
	}
}

func TestSettingsHandlerParity(t *testing.T) {
	scenarios := handlerScenarios()
	for _, call := range parity.Calls(t, "scripts/parity/settings/handler.ts") {
		run, ok := scenarios[call.Fn]
		if !ok {
			t.Fatalf("no Go scenario %s", call.Fn)
		}
		parity.Same(t, call, run(t))
	}
}

func TestSettingsHandlerStopEndsEveryWatch(t *testing.T) {
	runHandlerScenario(t, map[string]any{"fleet": map[string]any{"max_depth": 2}}, func(s handlerScene) []any {
		s.writeProject(map[string]any{"fleet": map[string]any{"max_depth": 3}})
		if err := s.handler.FollowGlobal(); err != nil {
			t.Fatal(err)
		}
		s.forProject()
		heard := make(chan types.SettingsChange, 4)
		s.handler.Subscribe(func(change types.SettingsChange) { heard <- change })
		s.handler.Stop()
		if s.handler.Following() {
			t.Fatal("still following after Stop")
		}
		s.writeProject(map[string]any{"fleet": map[string]any{"max_depth": 6}})
		s.writeGlobal(map[string]any{"fleet": map[string]any{"max_depth": 6}})
		select {
		case change := <-heard:
			t.Fatalf("heard %v after Stop", change)
		case <-time.After(300 * time.Millisecond):
		}
		return nil
	})
}
