package status

import (
	"context"
	"errors"
	"fmt"
	"github.com/BryanCE/orch/packages/orch-go/internal/output"
	"github.com/BryanCE/orch/packages/orch-go/internal/refusal"
	"os"
	"strings"
	"sync"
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

// refreshState is where a refresh controller stands.
type refreshState string

const (
	refreshStateIdle               refreshState = "idle"
	refreshStateRunning            refreshState = "running"
	refreshStateRunningWithPending refreshState = "running-with-pending"
)

// valid reports whether the refresh state is declared.
func (v refreshState) valid() bool {
	return v == refreshStateIdle || v == refreshStateRunning || v == refreshStateRunningWithPending
}

// refreshController serializes refreshes.
type refreshController struct {
	mu      sync.Mutex
	state   refreshState
	stopped bool
	read    func()
}

// createRefreshController serializes refreshes while collapsing every burst during a read to one follow-up.
func createRefreshController(read func()) *refreshController {
	return &refreshController{state: refreshStateIdle, read: read}
}

// settle runs after a read ends: a stopped controller goes idle, a burst during the read gets one follow-up.
func (c *refreshController) settle() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		c.state = refreshStateIdle
		return
	}
	if c.state == refreshStateRunningWithPending {
		c.startLocked()
		return
	}
	c.state = refreshStateIdle
}

// startLocked begins one read; the caller holds the lock.
func (c *refreshController) startLocked() {
	c.state = refreshStateRunning
	go func() {
		c.read()
		c.settle()
	}()
}

func (c *refreshController) State() refreshState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

// trigger starts a read, or queues one follow-up when a read is running.
func (c *refreshController) trigger() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.stopped {
		return
	}
	if c.state == refreshStateIdle {
		c.startLocked()
		return
	}
	c.state = refreshStateRunningWithPending
}

func (c *refreshController) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopped = true
	c.state = refreshStateIdle
}

// renderLiveStatus renders one frame of the live view: the header, an error line when there is one, and the table.
func renderLiveStatus(fleet orchd.FleetStatus, options statusTableOptions, date time.Time, errorText *string) string {
	options.Now = float64(date.UnixMilli())
	rendered := formatStatusTable(fleet, options)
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

// cmdStatusLive runs the terminal-bound live status view until the user quits or the process is signalled.
func cmdStatusLive(ctx context.Context, out *output.Output, services types.Services, options statusOptions) (err error) {
	if options.JSON {
		return refusal.Die("--live renders a terminal table; drop --json")
	}
	if !util.IsTerminal(os.Stdout) || !util.IsTerminal(os.Stdin) {
		return refusal.Die("--live needs a terminal")
	}
	view, err := openLiveView(ctx, out, services, options)
	if err != nil {
		return err
	}
	settings, err := services.Settings.Current()
	if err != nil {
		return err
	}
	view.refresher = createRefreshController(func() { view.redraw(ctx, out) })

	out.Print(tui.EnterAltScreen)
	defer func() { out.Print(tui.ExitAltScreen) }()
	subscribed := client.SubscribeEvents(ctx, string(services.OrchDir), client.SubscribeOptions{Logger: services.Logger, TimeoutMs: settings.Daemon.RequestTimeoutMS, ReconnectBaseMs: settings.Daemon.ReconnectBaseMS, ReconnectCapMs: settings.Daemon.ReconnectCapMS}, func(types.NotifyEvent, int64) { view.refresh() }, client.IgnoreRefusal)
	view.mu.Lock()
	view.subscription = subscribed
	view.mu.Unlock()
	defer view.closeSubscription()
	restore, err := tui.SetRawMode(os.Stdin)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, restore()) }()
	go view.watchKeys()
	stopResize := tui.OnResize(view.refresh)
	defer stopResize()
	signals, stopSignals := commands.TerminationSignals()
	defer stopSignals()
	go func() {
		select {
		case <-signals:
			view.stop()
		case <-view.done:
		}
	}()
	view.refresh()
	select {
	case <-view.done:
	case <-ctx.Done():
		view.stop()
	}
	return nil
}

// liveView is the running live status view: the fleet it last drew and how to stop it.
type liveView struct {
	services types.Services
	options  statusOptions
	caller   callerScope
	agentKey orchd.Optional[string]
	done     chan struct{}

	refresher *refreshController

	mu           sync.Mutex
	stopped      bool
	fleet        orchd.FleetStatus
	host         bool
	subscription *client.Subscription
}

// openLiveView reaches the daemon as a registered caller, checks the caller may use the options, and
// names the agent the view follows.
func openLiveView(ctx context.Context, out *output.Output, services types.Services, options statusOptions) (*liveView, error) {
	if err := client.EnsureDaemon(ctx, services.Now, services.Settings, services.Getenv, services.Environ, services.Start, services.OrchDir, services.Logger, out); err != nil {
		return nil, err
	}
	if err := commands.RegisterCaller(ctx, out, commands.DaemonClientOf(services)); err != nil {
		return nil, err
	}
	self, err := commands.WhoAmI(ctx, out, commands.DaemonClientOf(services))
	if err != nil {
		return nil, err
	}
	if options.All {
		if err := commands.RefuseNonOperatorOverride(self, "--all"); err != nil {
			return nil, err
		}
	}
	agentKey, err := resolveStatusAgent(ctx, out, commands.DaemonClientOf(services), options)
	if err != nil {
		return nil, err
	}
	return &liveView{
		services: services, options: options, caller: callerScopeOf(self), agentKey: agentKey, done: make(chan struct{}),
		fleet: orchd.FleetStatus{Names: orchd.FleetNames{Agents: map[string]string{}, Spaces: map[string]string{}}, Rows: []orchd.StatusRow{}},
	}, nil
}

// tableOptions are the table options for the host column as last read.
func (v *liveView) tableOptions() statusTableOptions {
	return statusTableOptions{All: v.options.All, Host: v.host, Human: v.options.Human, Columns: columnNames(v.options.Hide.Columns)}
}

// isStopped reports whether the view has stopped.
func (v *liveView) isStopped() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.stopped
}

// refresh asks for a redraw.
func (v *liveView) refresh() { v.refresher.trigger() }

// redraw reads the fleet and draws it, or draws the last fleet with a retry line when the daemon is
// unreachable.
func (v *liveView) redraw(ctx context.Context, out *output.Output) {
	if v.isStopped() {
		return
	}
	result, err := readStatusResult(ctx, out, commands.DaemonClientOf(v.services), v.options, v.caller, v.agentKey)
	if v.isStopped() {
		return
	}
	v.mu.Lock()
	if err != nil {
		frame := "daemon unreachable - retrying on next event"
		rendered := renderLiveStatus(v.fleet, v.tableOptions(), v.services.Now(), &frame)
		v.mu.Unlock()
		out.Print(rendered)
		return
	}
	v.fleet = result.FleetStatus
	v.host = result.host
	rendered := renderLiveStatus(v.fleet, v.tableOptions(), v.services.Now(), nil)
	v.mu.Unlock()
	out.Print(rendered)
}

// stop ends the view once: no more redraws, no subscription, and done closed.
func (v *liveView) stop() {
	v.mu.Lock()
	if v.stopped {
		v.mu.Unlock()
		return
	}
	v.stopped = true
	sub := v.subscription
	v.mu.Unlock()
	v.refresher.Stop()
	if sub != nil {
		sub.Close()
	}
	close(v.done)
}

// closeSubscription closes the event subscription, when there is one.
func (v *liveView) closeSubscription() {
	v.mu.Lock()
	sub := v.subscription
	v.mu.Unlock()
	if sub != nil {
		sub.Close()
	}
}

// watchKeys stops the view on q, escape or ctrl+c, until standard input ends.
func (v *liveView) watchKeys() {
	buffer := make([]byte, 1024)
	for {
		count, err := os.Stdin.Read(buffer)
		if count > 0 {
			input := string(buffer[:count])
			if strings.Contains(input, "q") || strings.Contains(input, "\x1b") || strings.Contains(input, tui.CtrlC) {
				v.stop()
				return
			}
		}
		if err != nil {
			return
		}
	}
}
