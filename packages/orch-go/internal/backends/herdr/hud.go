package herdr

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	client "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/notify"
	"github.com/BryanCE/orch/packages/orch-go/internal/orchd"
	"github.com/BryanCE/orch/packages/orch-go/internal/run"
	"github.com/BryanCE/orch/packages/orch-go/internal/shared"
	"github.com/BryanCE/orch/packages/orch-go/internal/text"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	herdrMetadataSource = "orch:bridge"
	customStatusMax     = 32
)

// hudState is the cached state for a Herdr pane HUD.
type hudState struct {
	mu          sync.Mutex
	reported    types.Null[string]
	resolved    bool
	metadataSeq int64
}

type herdrMetadataRequest struct {
	ID     requestID               `json:"id"`
	Method string                  `json:"method"`
	Params herdrMetadataParameters `json:"params"`
}

type herdrMetadataParameters struct {
	PaneID       types.PlacedHandle `json:"pane_id"`
	Source       string             `json:"source"`
	CustomStatus string             `json:"custom_status"`
	Seq          int64              `json:"seq"`
}

// socketRequest sends one JSON line to the socket at a path and returns the reply line.
type socketRequest func(ctx context.Context, socket string, payload json.RawMessage, timeoutMs int64) (string, error)

// HerdrHud is the Herdr plexer-side pane HUD provider.
type HerdrHud struct {
	backends.HudPaneRoleSet
	cli         herdrCLI
	environment shared.PlexerEnv
	now         func() time.Time
	request     socketRequest
	state       *hudState
	random      func() float64
	logger      types.Logger
}

// createHerdrHud builds the Herdr pane HUD provider over a herdr CLI, the process environment, a clock,
// the request that reaches herdr's socket, and a random source.
func createHerdrHud(ctx context.Context, cli herdrCLI, environment shared.PlexerEnv, now func() time.Time, request socketRequest, random func() float64, logger types.Logger) *HerdrHud {
	return &HerdrHud{
		HudPaneRoleSet: backends.HudPaneRoles(types.BackendIdHerdr),
		cli:            cli,
		environment:    environment,
		now:            now,
		request:        request,
		state:          &hudState{metadataSeq: now().UnixMilli() * 1000},
		random:         random,
		logger:         logger,
	}
}

// NewHerdrHud builds the HUD over the real herdr binary and this process's environment, timed by now,
// with observe told of every attempt to run herdr.
func NewHerdrHud(ctx context.Context, environ func() []string, now func() time.Time, random func() float64, observe func(types.ToolExecRecord), logger types.Logger) *HerdrHud {
	environment := shared.PlexerEnv{}
	for _, entry := range environ() {
		if name, value, ok := strings.Cut(entry, "="); ok {
			environment[name] = value
		}
	}
	request := func(ctx context.Context, socket string, payload json.RawMessage, timeoutMs int64) (string, error) {
		return client.RequestJsonLine(ctx, client.SocketPath(socket), payload, timeoutMs)
	}
	return createHerdrHud(ctx, createHerdrCli(ctx, run.Exec, now, observe), environment, now, request, random, logger)
}

// CreatePaneStatusReporter builds a reporter that sends changed status metadata to the current Herdr pane.
func (h *HerdrHud) CreatePaneStatusReporter(ctx context.Context, records *types.AgentRecords, id *string, paneID orchd.Optional[string]) func(types.PaneStatusSnapshot) {
	var last string
	return func(snapshot types.PaneStatusSnapshot) {
		socket := h.socketPath()
		if socket == nil || !paneID.Set || h.PaneHandle(ctx, records, id) != paneID {
			return
		}
		status := currentCustomStatus(snapshot)
		if status == "" || status == last {
			return
		}
		last = status
		h.sendMetadata(ctx, *socket, types.PlacedHandle(paneID.Value), status)
	}
}

// ReadPaneLabels reads this pane's and its tab's labels. The result channel carries false when this process is not in a Herdr pane.
func (h *HerdrHud) ReadPaneLabels(ctx context.Context, records *types.AgentRecords, id *string, apply func(orchd.PaneLabels)) <-chan bool {
	result := make(chan bool, 1)
	go func() {
		defer close(result)
		handle := h.PaneHandle(ctx, records, id)
		if !handle.Set {
			result <- false
			return
		}
		var panes []herdrPane
		var tabs map[tabID]herdrTab
		var paneErr, tabErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); panes, paneErr = h.cli.panes() }()
		go func() { defer wg.Done(); tabs, tabErr = h.cli.tabs() }()
		wg.Wait()
		labels := orchd.PaneLabels{}
		if paneErr == nil && tabErr == nil {
			pane := findHerdrPane(panes, types.PlacedHandle(handle.Value))
			if pane != nil {
				labels.Label = pane.Label
				if pane.TabID.Set {
					if tab, ok := tabs[tabID(pane.TabID.Value)]; ok {
						labels.TabLabel = tab.Label
					}
				}
			}
		}
		apply(labels)
		result <- true
	}()
	return result
}

// Notify sends a desktop notification through Herdr.
func (h *HerdrHud) Notify(ctx context.Context, event types.BridgeNotifyEvent, display types.NotificationSettings) {
	view, err := notify.ViewOf(event)
	if err != nil {
		return
	}
	formatted := notify.NotificationText(view, true, int(display.TitleChars))
	args := []string{"notification", "show", formatted.Title, "--body", formatted.Body, "--sound", "request", "--position", string(display.Position)}
	if _, err := h.cli.Answer(args, nil); err != nil {
		return
	}
}

func (h *HerdrHud) socketPath() *string {
	if herdrEnvironmentPresent(h.environment) {
		if socket, ok := h.environment["HERDR_SOCKET_PATH"]; ok && socket != "" {
			return &socket
		}
		return nil
	}
	h.state.mu.Lock()
	defer h.state.mu.Unlock()
	if !h.state.resolved {
		h.state.resolved = true
		if status, err := h.cli.serverStatus(); err == nil && status.Socket.Set {
			h.state.reported = types.Null[string]{Set: true, Value: status.Socket.Value}
		}
	}
	if !h.state.reported.Set {
		return nil
	}
	reported := h.state.reported.Value
	return &reported
}

func (h *HerdrHud) sendMetadata(ctx context.Context, socket string, paneID types.PlacedHandle, status string) {
	h.state.mu.Lock()
	h.state.metadataSeq++
	seq := h.state.metadataSeq
	h.state.mu.Unlock()
	payload := herdrMetadataRequest{
		ID:     requestID(fmt.Sprintf("%s:%d:%s", herdrMetadataSource, h.now().UnixMilli(), randomBase36(h.random))),
		Method: "pane.report_metadata",
		Params: herdrMetadataParameters{PaneID: paneID, Source: herdrMetadataSource, CustomStatus: status, Seq: seq},
	}
	encoded, err := orchjson.Stringify(payload, false)
	if err != nil {
		h.logger.Warn("hud.metadata-encode-failed", orchlog.Err(err))
		return
	}
	go func() {
		if _, err := h.request(ctx, socket, json.RawMessage(encoded), int64(backends.PlexerHudSocketMs)); err != nil {
			h.logger.Debug("hud.metadata-send-failed", orchlog.Err(err))
		}
	}()
}

func randomBase36(random func() float64) string {
	return strconv.FormatUint(uint64(random()*float64(^uint64(0))), 36)
}

func currentCustomStatus(snapshot types.PaneStatusSnapshot) string {
	if snapshot.State == "working" && snapshot.Task != "" {
		return text.Truncate(snapshot.Task, customStatusMax)
	}
	if (snapshot.State == "done" || snapshot.State == "idle") && snapshot.Cost > 0 {
		return fmt.Sprintf("$%.2f", snapshot.Cost)
	}
	return ""
}

func findHerdrPane(panes []herdrPane, handle types.PlacedHandle) *herdrPane {
	for i := range panes {
		if panes[i].PaneID == handle {
			return &panes[i]
		}
	}
	return nil
}
