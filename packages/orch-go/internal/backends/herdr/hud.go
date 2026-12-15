package herdr

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BryanCE/orch/packages/orch-go/internal/backends"
	client "github.com/BryanCE/orch/packages/orch-go/internal/daemon/client"
	orchjson "github.com/BryanCE/orch/packages/orch-go/internal/json"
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
	ID     string                  `json:"id"`
	Method string                  `json:"method"`
	Params herdrMetadataParameters `json:"params"`
}

type herdrMetadataParameters struct {
	PaneID       types.PlacedHandle `json:"pane_id"`
	Source       string             `json:"source"`
	CustomStatus string             `json:"custom_status"`
	Seq          int64              `json:"seq"`
}

// herdrHudDeps supplies machine operations used by the Herdr pane HUD.
type herdrHudDeps struct {
	Environment shared.PlexerEnv
	Now         func() time.Time
	Request     func(context.Context, string, json.RawMessage, int64) (string, error)
}

// HerdrHud is the Herdr plexer-side pane HUD provider.
type HerdrHud struct {
	backends.HudPaneRoleSet
	cli    HerdrCLI
	deps   herdrHudDeps
	state  *hudState
	random func() float64
}

// createHerdrHud builds the Herdr pane HUD provider. Every dependency in deps is required.
func createHerdrHud(cli HerdrCLI, deps herdrHudDeps, random func() float64) *HerdrHud {
	return &HerdrHud{
		HudPaneRoleSet: backends.HudPaneRoles(types.BackendIdHerdr),
		cli:            cli,
		deps:           deps,
		state:          &hudState{metadataSeq: deps.Now().UnixMilli() * 1000},
		random:         random,
	}
}

// NewHerdrHud builds the HUD over the real herdr binary and this process's environment, timed by now,
// with observe told of every attempt to run herdr.
func NewHerdrHud(now func() time.Time, random func() float64, observe func(types.ToolExecRecord)) *HerdrHud {
	environment := shared.PlexerEnv{}
	for _, entry := range os.Environ() {
		if name, value, ok := strings.Cut(entry, "="); ok {
			environment[name] = value
		}
	}
	request := func(ctx context.Context, socket string, payload json.RawMessage, timeoutMs int64) (string, error) {
		return client.RequestJsonLine(ctx, client.SocketPath(socket), payload, timeoutMs)
	}
	return createHerdrHud(CreateHerdrCli(context.Background(), run.Exec, now, observe), herdrHudDeps{Environment: environment, Now: now, Request: request}, random)
}

// CreatePaneStatusReporter builds a reporter that sends changed status metadata to the current Herdr pane.
func (h *HerdrHud) CreatePaneStatusReporter(ctx context.Context, records types.AgentRecords, id *string, paneID *string) func(types.PaneStatusSnapshot) {
	var last string
	return func(snapshot types.PaneStatusSnapshot) {
		socket := h.socketPath()
		if socket == nil || paneID == nil {
			return
		}
		current := h.PaneHandle(ctx, records, id)
		if current == nil || *current != *paneID {
			return
		}
		status := currentCustomStatus(snapshot)
		if status == "" || status == last {
			return
		}
		last = status
		h.sendMetadata(ctx, *socket, *paneID, status)
	}
}

// ReadPaneLabels reads this pane's and its tab's labels. The result channel carries false when this process is not in a Herdr pane.
func (h *HerdrHud) ReadPaneLabels(ctx context.Context, records types.AgentRecords, id *string, apply func(orchd.PaneLabels)) <-chan bool {
	result := make(chan bool, 1)
	go func() {
		defer close(result)
		handle := h.PaneHandle(ctx, records, id)
		if handle == nil {
			result <- false
			return
		}
		var panes []herdrPane
		var tabs map[string]herdrTab
		var paneErr, tabErr error
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); panes, paneErr = h.cli.Panes() }()
		go func() { defer wg.Done(); tabs, tabErr = h.cli.Tabs() }()
		wg.Wait()
		labels := orchd.PaneLabels{}
		if paneErr == nil && tabErr == nil {
			pane := findHerdrPane(panes, types.PlacedHandle(*handle))
			if pane != nil {
				labels.Label = pane.Label
				if pane.TabID != nil {
					if tab, ok := tabs[*pane.TabID]; ok {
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
	if HerdrEnvironmentPresent(h.deps.Environment) {
		if socket, ok := h.deps.Environment["HERDR_SOCKET_PATH"]; ok && socket != "" {
			return &socket
		}
		return nil
	}
	h.state.mu.Lock()
	defer h.state.mu.Unlock()
	if !h.state.resolved {
		h.state.resolved = true
		if status, err := h.cli.ServerStatus(); err == nil && status.Socket != nil {
			h.state.reported = types.Null[string]{Set: true, Value: *status.Socket}
		}
	}
	if !h.state.reported.Set {
		return nil
	}
	reported := h.state.reported.Value
	return &reported
}

func (h *HerdrHud) sendMetadata(ctx context.Context, socket, paneID, status string) {
	h.state.mu.Lock()
	h.state.metadataSeq++
	seq := h.state.metadataSeq
	h.state.mu.Unlock()
	payload := herdrMetadataRequest{
		ID:     fmt.Sprintf("%s:%d:%s", herdrMetadataSource, h.deps.Now().UnixMilli(), randomBase36(h.random)),
		Method: "pane.report_metadata",
		Params: herdrMetadataParameters{PaneID: types.PlacedHandle(paneID), Source: herdrMetadataSource, CustomStatus: status, Seq: seq},
	}
	encoded, err := orchjson.Stringify(payload, false)
	if err != nil {
		return
	}
	go func() {
		_, _ = h.deps.Request(ctx, socket, json.RawMessage(encoded), int64(backends.PlexerHudSocketMs))
	}()
}

func randomBase36(random func() float64) string {
	return strconv.FormatUint(uint64(random()*float64(^uint64(0))), 36)
}

func currentCustomStatus(snapshot types.PaneStatusSnapshot) string {
	if snapshot.State == "working" && snapshot.Task != nil && *snapshot.Task != "" {
		return text.Truncate(*snapshot.Task, customStatusMax)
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
