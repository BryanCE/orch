package orchd

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/server"
	"github.com/BryanCE/orch/packages/orch-go/internal/pty"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

// reshape turns one value into another through the JSON both carry.
func reshape[T any](value any) (T, error) {
	var result T
	encoded, err := json.Marshal(value)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(encoded, &result); err != nil {
		return result, err
	}
	return result, nil
}

// installSettingsOf is the install keys of the settings orchd holds: what orchd reads of the install file
// alone.
func installSettingsOf(value types.OrchSettings) types.InstallSettings {
	return types.InstallSettings{
		Runtime: value.Runtime,
		Enabled: value.Enabled,
		Fleet: types.InstallSettingsFleet{
			MaxAgentsTotal:    value.Fleet.MaxAgentsTotal,
			MaxAgentsPerSpace: value.Fleet.MaxAgentsPerSpace,
			MinFreeMemoryMB:   value.Fleet.MinFreeMemoryMB,
			CrossSpace:        value.Fleet.CrossSpace,
		},
		Mail:           value.Mail,
		Queue:          value.Queue,
		Retention:      value.Retention,
		Logging:        value.Logging,
		Timeouts:       value.Timeouts,
		Servers:        value.Servers,
		Notify:         value.Notify,
		Notification:   value.Notification,
		Agents:         value.Agents,
		DeniedCommands: value.DeniedCommands,
		SettingsFile:   value.SettingsFile,
		Project:        value.Project,
		Hosts:          value.Hosts,
		Links:          value.Links,
		Spaces:         value.Spaces,
		Daemon:         value.Daemon,
		Pty:            value.Pty,
		Attach:         value.Attach,
		Doctor:         value.Doctor,
		Grants:         value.Grants,
		Update:         value.Update,
		Tiling:         value.Tiling,
		Counts:         value.Counts,
		Monitor:        value.Monitor,
		MonitorTool:    value.MonitorTool,
		GatedCommands:  value.GatedCommands,
		Questions:      value.Questions,
		Skills:         value.Skills,
	}
}

// installSettingsManager is a process's settings manager as orchd reads it: the install keys of what the
// manager holds.
type installSettingsManager struct {
	types.SettingsManager
}

func (m installSettingsManager) Current() (types.InstallSettings, error) {
	value, err := m.SettingsManager.Current()
	if err != nil {
		return types.InstallSettings{}, err
	}
	return installSettingsOf(value), nil
}

func (m installSettingsManager) CurrentOrNull() (*types.InstallSettings, error) {
	value, err := m.SettingsManager.CurrentOrNull()
	if err != nil || value == nil {
		return nil, err
	}
	install := installSettingsOf(*value)
	return &install, nil
}

func (m installSettingsManager) Reload() (*types.InstallSettings, error) {
	value, err := m.SettingsManager.Reload()
	if err != nil || value == nil {
		return nil, err
	}
	install := installSettingsOf(*value)
	return &install, nil
}

// wakeSignal is the work loop's view of orchd's wake signal: it waits in milliseconds.
type wakeSignal struct {
	*server.WakeSignal
}

func (w wakeSignal) Next(ctx context.Context, timeoutMs int64) error {
	return w.WakeSignal.Next(ctx, time.Duration(timeoutMs)*time.Millisecond)
}

// discardInput is the input of a program that never started: what is written to it is dropped.
type discardInput struct{ io.Writer }

func (discardInput) Close() error { return nil }

// nodePipesProvider starts programs on pipes. A program that cannot start comes back already ended, with the
// reason on its standard error.
type nodePipesProvider struct{}

func (nodePipesProvider) Spawn(request types.PipesSpawn) types.PipesProcess {
	process, err := pty.NodePipes(request)
	if err == nil {
		return process
	}
	reason := util.ErrorMessage(err)
	exited := make(chan types.PipesExit, 1)
	exited <- types.PipesExit{Signal: &reason}
	close(exited)
	return types.PipesProcess{
		Input:    discardInput{io.Discard},
		Output:   strings.NewReader(""),
		OnStderr: func(listener func(text string)) { listener(reason) },
		Exited:   exited,
		Kill:     func() {},
	}
}
