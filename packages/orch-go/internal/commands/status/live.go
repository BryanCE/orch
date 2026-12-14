package status

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/commands"
	"github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/tui"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
	"github.com/BryanCE/orch/packages/orch-go/internal/util"
)

func twoDigits(value int) string {
	return fmt.Sprintf("%02d", value)
}

func clockTime(date time.Time) string {
	return twoDigits(date.Hour()) + ":" + twoDigits(date.Minute()) + ":" + twoDigits(date.Second())
}

func liveHeader(rowCount int, date time.Time) string {
	return fmt.Sprintf(" orch status - live  -  %d agents  -  updated %s  -  q to quit", rowCount, clockTime(date))
}

// RefreshState is where a refresh controller stands.
type RefreshState string

const (
	RefreshStateIdle               RefreshState = "idle"
	RefreshStateRunning            RefreshState = "running"
	RefreshStateRunningWithPending RefreshState = "running-with-pending"
)

// Valid reports whether the refresh state is declared.
func (v RefreshState) Valid() bool {
	return v == RefreshStateIdle || v == RefreshStateRunning || v == RefreshStateRunningWithPending
}

// RefreshController serializes refreshes.
type RefreshController interface {
	State() RefreshState
	Trigger()
	Stop()
}

type refreshController struct {
	mu      sync.Mutex
	state   RefreshState
	stopped bool
	read    func()
}

// CreateRefreshController serializes refreshes while collapsing every burst during a read to one follow-up.
func CreateRefreshController(read func()) RefreshController {
	return &refreshController{state: RefreshStateIdle, read: read}
}

// settle runs after a read ends: a stopped controller goes idle, a burst during the read gets one follow-up.
func (c *refreshController) settle() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		c.state = RefreshStateIdle
		return
	}
	if c.state == RefreshStateRunningWithPending {
		c.startLocked()
		return
	}
	c.state = RefreshStateIdle
}

// startLocked begins one read; the caller holds the lock.
func (c *refreshController) startLocked() {
	c.state = RefreshStateRunning
	go func() {
		func() {
			defer func() { _ = recover() }()
			c.read()
		}()
		c.settle()
	}()
}

func (c *refreshController) State() RefreshState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *refreshController) Trigger() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return
	}
	if c.state == RefreshStateIdle {
		c.startLocked()
		return
	}
	c.state = RefreshStateRunningWithPending
}

func (c *refreshController) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopped = true
	c.state = RefreshStateIdle
}

// RenderLiveStatus renders one frame of the live view: the header, an error line when there is one, and the table.
func RenderLiveStatus(fleet orchd.FleetStatus, options StatusTableOptions, date time.Time, errorText *string) string {
	rendered := FormatStatusTable(fleet, options)
	errorLine := ""
	if errorText != nil {
		errorLine = *errorText + "\n"
	}
	ending := ""
	if rendered != "" {
		ending = "\n"
	}
	return tui.ClearScreen + tui.Dim(liveHeader(len(fleet.Rows), date)) + "\n" + errorLine + rendered + ending
}

// CmdStatusLive runs the terminal-bound live status view until the user quits or the process is signalled.
func CmdStatusLive(ctx context.Context, services types.Services, options StatusOptions) error {
	if options.JSON {
		return commands.Die("--live renders a terminal table; drop --json")
	}
	if !util.IsTerminal(os.Stdout) || !util.IsTerminal(os.Stdin) {
		return commands.Die("--live needs a terminal")
	}
	if err := client.EnsureDaemon(ctx, os.Getenv, services.OrchDir, services.Logger, commands.Stdout); err != nil {
		return err
	}
	if err := commands.RegisterCaller(ctx, commands.DaemonClientOf(services)); err != nil {
		return err
	}
	self, err := commands.WhoAmI(ctx, commands.DaemonClientOf(services))
	if err != nil {
		return err
	}
	caller := CallerScopeOf(self)
	if options.All {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return err
		}
	}
	agentKey, err := ResolveStatusAgent(ctx, commands.DaemonClientOf(services), options)
	if err != nil {
		return err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}

	var mu sync.Mutex
	stopped := false
	done := make(chan struct{})
	fleet := orchd.FleetStatus{Names: orchd.FleetNames{Agents: map[string]string{}, Spaces: map[string]string{}}, Rows: []orchd.StatusRow{}}
	host := false
	tableOptions := func() StatusTableOptions {
		return StatusTableOptions{All: options.All, Host: host, Human: options.Human, Columns: columnNames(options.Hide.Columns)}
	}
	isStopped := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return stopped
	}
	refreshController := CreateRefreshController(func() {
		if isStopped() {
			return
		}
		result, err := ReadStatusResult(ctx, commands.DaemonClientOf(services), options, caller, agentKey)
		if isStopped() {
			return
		}
		mu.Lock()
		if err != nil {
			frame := "daemon unreachable - retrying on next event"
			rendered := RenderLiveStatus(fleet, tableOptions(), time.Now(), &frame)
			mu.Unlock()
			fmt.Fprint(commands.Stdout, rendered)
			return
		}
		fleet = result.FleetStatus
		host = result.Host
		rendered := RenderLiveStatus(fleet, tableOptions(), time.Now(), nil)
		mu.Unlock()
		fmt.Fprint(commands.Stdout, rendered)
	})
	refresh := func() { refreshController.Trigger() }
	var subscription types.EventSubscription
	stop := func() {
		mu.Lock()
		if stopped {
			mu.Unlock()
			return
		}
		stopped = true
		sub := subscription
		mu.Unlock()
		refreshController.Stop()
		if sub != nil {
			sub.Close()
		}
		close(done)
	}

	fmt.Fprint(commands.Stdout, tui.EnterAltScreen)
	defer fmt.Fprint(commands.Stdout, tui.ExitAltScreen)
	reconnectBaseMs, reconnectCapMs := settings.Daemon.ReconnectBaseMS, settings.Daemon.ReconnectCapMS
	subscribed := client.SubscribeEvents(ctx, string(services.OrchDir), client.SubscribeOptions{Logger: services.Logger, TimeoutMs: settings.Daemon.RequestTimeoutMS, ReconnectBaseMs: &reconnectBaseMs, ReconnectCapMs: &reconnectCapMs}, func(types.NotifyEvent, int64) { refresh() }, nil)
	mu.Lock()
	subscription = subscribed
	mu.Unlock()
	defer func() {
		mu.Lock()
		sub := subscription
		mu.Unlock()
		if sub != nil {
			sub.Close()
		}
	}()
	restore, err := tui.SetRawMode(os.Stdin)
	if err != nil {
		return err
	}
	defer restore()
	go func() {
		buffer := make([]byte, 1024)
		for {
			count, err := os.Stdin.Read(buffer)
			if count > 0 {
				input := string(buffer[:count])
				if strings.Contains(input, "q") || strings.Contains(input, "\x1b") || strings.Contains(input, tui.CtrlC) {
					stop()
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	stopResize := tui.OnResize(refresh)
	defer stopResize()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	go func() {
		select {
		case <-signals:
			stop()
		case <-done:
		}
	}()
	refresh()
	select {
	case <-done:
	case <-ctx.Done():
		stop()
	}
	commands.ExitCode = orchd.ExitCodeSuccess
	return nil
}
